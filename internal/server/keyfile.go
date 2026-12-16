// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The warning that the key file is not in the server's backups (AP
// ServerTrust v1.1, Block 2, D20-D; docs/store.md, "The key file and
// the backups"). A backup holds identity.key only where the server was
// started with the option that includes it (serve -key-in-backups,
// MASSIMO_KEY_IN_BACKUPS=on); without it a restore of users and sign-in
// on another box needs the key file kept somewhere else, and a box that
// is lost with its key file loses them. The warning is the log's
// key_file line at warn, which stays a log alert, with an audit row of
// the system, raised on four occasions (store.Occasion…), each once:
//
//   - the first start without the option on a store that has a backup, a
//     target or a key of the backups;
//   - the first backup configuration (a target or a key) on a box that
//     starts without the option;
//   - a start without the option after one that had it;
//   - a new key file (massimo store new-key), which the store marks and
//     this start writes.
//
// It is settled by a start with the option, or by a holder of
// backup.server (POST /api/v1/server-backups/key-file/settle); both
// write the key_file_ok line that settles the alert. The standard
// settle of a log alert (POST /api/v1/log/alerts/{id}/settle) does not
// settle it, since a person who marks it seen has not kept the file. The
// state is the box's own (store.KeyWarning): no restore replaces it.

import (
	"context"
	"encoding/json"
	"net/http"

	"go.metaworx.ch/massimo/internal/store"
)

// actionKeyFileWarning is the audit row of the warning's raise.
const actionKeyFileWarning = "serverbackup.key_file_warning"

// keyFileNewKeyMessage is the line of the warning in serve's log for a new
// key file, keyFileMessage the line for every other occasion, which also
// says what older backups hold.
const (
	keyFileNewKeyMessage = "the key file (identity.key) is not in the server's backups: a restore of users and sign-in on another box needs it kept elsewhere, " +
		"or serve started with -key-in-backups (MASSIMO_KEY_IN_BACKUPS=on)"
	keyFileMessage = keyFileNewKeyMessage + "; " + store.OlderBackupsNote
)

// keyFileOKMessage is the line that settles it.
const keyFileOKMessage = "the key file's warning settled"

// checkKeyFile is the start's part of the warning: it notes the option
// this start has, settles an open warning where the option is on, raises
// the occasions that a start brings (the first start, the option gone),
// and writes the log line of a warning the store marked while the server
// was stopped. The first start after a new key also logs the new keys'
// fingerprints (store new-key).
func (s *Server) checkKeyFile(ctx context.Context) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() || st.Keys() == nil {
		return
	}
	if fp, ok, err := st.TakeNewKeyNotice(ctx); err != nil {
		s.log.Warn("store: the new key's fingerprints not noted", "error", err)
	} else if ok {
		s.log.Info("store: the box has a new key file", "ca", fp.CA, "signing", fp.Signing, "opaque", fp.Opaque)
	}
	was, err := st.NoteKeyInBackups(ctx, s.opts.KeyInBackups)
	if err != nil {
		s.log.Warn("store: the key file's option not noted", "error", err)
		return
	}
	w, err := st.KeyWarning(ctx)
	if err != nil {
		s.log.Warn("store: the key file's warning not read", "error", err)
		return
	}
	if s.opts.KeyInBackups {
		if w.Open {
			s.settleKeyFile(ctx, 0, "option")
		}
		return
	}
	switch {
	case was:
		s.raiseKeyFile(ctx, store.OccasionOptionGone)
	case w.Raised.IsZero() && w.Settled.IsZero() && s.hasBackupConfig(ctx):
		s.raiseKeyFile(ctx, store.OccasionFirstStart)
	}
	if w, err := st.KeyWarning(ctx); err == nil && w.Open && w.Pending {
		s.tellKeyFile(ctx, w.Occasion)
	}
}

// hasBackupConfig reports whether the store has a backup, a target or a
// key of the server's backups.
func (s *Server) hasBackupConfig(ctx context.Context) bool {
	st := s.opts.Store
	if bs, err := st.ServerBackups(ctx); err == nil && len(bs) > 0 {
		return true
	}
	if ts, err := st.ServerBackupTargets(ctx); err == nil && len(ts) > 0 {
		return true
	}
	if ks, err := st.ServerBackupKeys(ctx); err == nil && len(ks) > 0 {
		return true
	}
	return false
}

// keyFileConfigured is called after a target or a key of the backups was
// added: the first backup configuration of a box that starts without the
// option raises the warning.
func (s *Server) keyFileConfigured(ctx context.Context) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() || st.Keys() == nil || s.opts.KeyInBackups {
		return
	}
	w, err := st.KeyWarning(ctx)
	if err != nil || !w.Raised.IsZero() || !w.Settled.IsZero() {
		return
	}
	s.raiseKeyFile(ctx, store.OccasionFirstConfig)
}

// raiseKeyFile opens the warning for an occasion in the store and tells
// it, where it was not open before.
func (s *Server) raiseKeyFile(ctx context.Context, occasion string) {
	st := s.opts.Store
	raised, err := st.RaiseKeyWarning(ctx, occasion)
	if err != nil {
		s.log.Warn("store: the key file's warning not raised", "error", err)
		return
	}
	if raised {
		s.tellKeyFile(ctx, occasion)
	}
}

// tellKeyFile writes the log line of the warning and its audit row, and
// marks the warning as logged.
func (s *Server) tellKeyFile(ctx context.Context, occasion string) {
	st := s.opts.Store
	ev := systemEvent("key_file", 0, map[string]any{"occasion": occasion})
	ev.Level = "warn"
	s.logServer(ev)
	what := map[string]any{"occasion": occasion}
	if occasion != store.OccasionNewKey {
		what["note"] = store.OlderBackupsNote
	}
	detail, _ := json.Marshal(what)
	if _, err := st.Audit(context.WithoutCancel(ctx), store.AuditEntry{Action: actionKeyFileWarning, Target: "identity.key", Detail: detail}); err != nil {
		s.log.Error("api: audit row not written", "action", actionKeyFileWarning, "error", err)
	}
	if err := st.KeyWarningLogged(ctx); err != nil {
		s.log.Warn("store: the key file's warning not marked logged", "error", err)
	}
}

// settleKeyFile settles the warning where it is open, and writes the line
// that settles its alert: how is "option" for a start with the option,
// "hand" for a holder of backup.server. It reports whether one was open.
func (s *Server) settleKeyFile(ctx context.Context, userID int64, how string) bool {
	st := s.opts.Store
	settled, err := st.SettleKeyWarning(ctx)
	if err != nil {
		s.log.Warn("store: the key file's warning not settled", "error", err)
		return false
	}
	if settled {
		s.logServer(systemEvent("key_file_ok", userID, map[string]any{"how": how}))
	}
	return settled
}

// settleKeyFileRoute handles POST /api/v1/server-backups/key-file/settle:
// a holder of backup.server settles the warning that the key file is not
// in the backups, whoever has kept the file; answers whether one was open.
func (s *Server) settleKeyFileRoute(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.sbStore(); err != nil {
		return err
	}
	settled := s.settleKeyFile(r.Context(), principalOf(r).userID(), "hand")
	writeJSON(w, http.StatusOK, map[string]any{"settled": settled})
	return nil
}

// keyFileView is what GET /api/v1/server-backups says of the key file's
// warning.
type keyFileView struct {
	// InBackups is whether this server was started with the option that
	// puts the key file into its backups.
	InBackups bool `json:"in_backups"`
	// Warning is whether the warning is open, and Occasion what raised it.
	Warning  bool   `json:"warning"`
	Occasion string `json:"occasion,omitempty"`
	// Note says, while the warning is open, what any backup made before
	// still holds (store.OlderBackupsNote); not for a new key file.
	Note string `json:"note,omitempty"`
}

// keyFileState is the key file's state for the answer of the backups' list.
func (s *Server) keyFileState(ctx context.Context) keyFileView {
	v := keyFileView{InBackups: s.opts.KeyInBackups}
	if st := s.opts.Store; st != nil {
		if w, err := st.KeyWarning(ctx); err == nil {
			v.Warning, v.Occasion = w.Open, w.Occasion
			if w.Open && w.Occasion != store.OccasionNewKey {
				v.Note = store.OlderBackupsNote
			}
		}
	}
	return v
}
