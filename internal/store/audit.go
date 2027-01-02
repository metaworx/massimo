// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The audit (docs/store.md section 5): every write, who, when, what,
// the refused ones included; append-only, and the command it belongs
// to by command_id. Nothing in detail is a secret: the server removes
// passwords and tokens before the row is written. The events' writer
// prunes the rows older than audit.keep_days beside the log (events.go).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// The results of an audited request.
const (
	ResultOK      = "ok"
	ResultRefused = "refused"
	ResultFailed  = "failed"
)

// RemoteCLI is the remote of a row written by a massimo command rather
// than a client.
const RemoteCLI = "cli"

// AuditKeepDaysKey is the setting that says how many days the audit's
// rows are kept; 0 keeps them, unset is DefaultAuditKeepDays.
const AuditKeepDaysKey = "audit.keep_days"

// DefaultAuditKeepDays is the audit's retention when the setting is
// unset (AP OneLog v1.1, D7-A): a year.
const DefaultAuditKeepDays = 365

// AuditKeepDays returns the audit's retention in days; 0 keeps it.
func (s *Store) AuditKeepDays(ctx context.Context) (int, error) {
	n, ok, err := s.SettingInt(ctx, AuditKeepDaysKey)
	if err != nil {
		return 0, err
	}
	if !ok {
		return DefaultAuditKeepDays, nil
	}
	return n, nil
}

// PruneAudit removes the audit's rows older than audit.keep_days before
// now, in chunks, and returns how many it removed.
func (s *Store) PruneAudit(ctx context.Context, now time.Time) (int, error) {
	return s.pruneAudit(ctx, now, nil)
}

// pruneAudit is PruneAudit with between, when given, run after each
// chunk that removed rows; the prune stops where it returns false. A
// chunk walks audit_time from its start.
func (s *Store) pruneAudit(ctx context.Context, now time.Time, between func() bool) (int, error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	days, err := s.AuditKeepDays(ctx)
	if err != nil || days <= 0 {
		return 0, err
	}
	cutoff := formatTime(now.Add(-time.Duration(days) * 24 * time.Hour))
	removed, stopped := 0, false
	for {
		res, err := s.db.ExecContext(ctx, `DELETE FROM audit WHERE id IN (SELECT id FROM audit WHERE time < ? LIMIT ?)`, cutoff, pruneChunk)
		if err != nil {
			return removed, fmt.Errorf("store: prune audit: %w", err)
		}
		n, _ := res.RowsAffected()
		removed += int(n)
		if n == 0 {
			break
		}
		if between != nil && !between() {
			stopped = true
			break
		}
	}
	if removed > 0 || stopped {
		s.log.Info("audit pruned", "removed", removed, "keep_days", days, "stopped", stopped)
	}
	if removed > 0 {
		data, _ := json.Marshal(map[string]any{"kind": "audit_pruned", "source": "system", "level": "info",
			"summary": map[string]any{"removed": removed, "keep_days": days}, "time": now})
		s.AddEvent(Event{Kind: "audit_pruned", Source: "system", Level: LevelInfo, Time: now, Data: data})
	}
	return removed, nil
}

// AuditEntry is one row of audit, with the user's name and the Cube's
// serial joined in.
type AuditEntry struct {
	ID   int64
	UUID string
	Time time.Time
	// EffectiveUserID is the user whose rights the request had, 0 for no
	// authentication or the command line; RealUserID who made it, the
	// same user but where an integration acted for a user linked to its
	// own (migration 0024), EffectiveUserID where 0.
	EffectiveUserID int64
	RealUserID      int64
	User            string // the effective user's login name, "" for none
	TokenID         int64
	Remote          string
	Action          string
	CubeID          int64
	Cube            string // the serial, "" for none
	Target          string
	Detail          json.RawMessage
	Result          string
	CommandID       int64
}

// Audit writes a row; the time is e.Time, or now.
func (s *Store) Audit(ctx context.Context, e AuditEntry) (int64, error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	return s.writeAudit(ctx, s.db, e)
}

// writeAudit is Audit's insert, by q: the store, or the transaction of
// the change the row is of.
func (s *Store) writeAudit(ctx context.Context, q execer, e AuditEntry) (int64, error) {
	switch e.Result {
	case ResultOK, ResultRefused, ResultFailed:
	case "":
		e.Result = ResultOK
	default:
		return 0, fmt.Errorf("store: audit result %q", e.Result)
	}
	at := e.Time
	if at.IsZero() {
		at = s.now()
	}
	detail := "{}"
	if len(e.Detail) > 0 {
		if !json.Valid(e.Detail) {
			return 0, fmt.Errorf("store: audit detail is not JSON")
		}
		detail = string(e.Detail)
	}
	realID := e.RealUserID
	if realID == 0 {
		realID = e.EffectiveUserID
	}
	res, err := q.ExecContext(ctx, `INSERT INTO audit (uuid, time, effective_user_id, real_user_id, token_id, remote, action, cube_id, target, detail, result, command_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		newUUID(), formatTime(at), nullID(e.EffectiveUserID), nullID(realID), nullID(e.TokenID), e.Remote, e.Action, nullID(e.CubeID), e.Target, detail, e.Result, nullID(e.CommandID))
	if err != nil {
		return 0, fmt.Errorf("store: audit: %w", err)
	}
	id, _ := res.LastInsertId()
	return id, nil
}

// AuditList returns the newest rows first, by time, then id (auditPage):
// those before a time (zero: from the newest), at most limit (at most
// 1000), and those of one user's name when given.
func (s *Store) AuditList(ctx context.Context, before time.Time, limit int, user string) ([]AuditEntry, error) {
	return s.AuditListSeen(ctx, before, limit, user, nil)
}

// AuditUnits is how AuditListSeen judges the rows of heating units, for a
// caller through an integration (AP HeatSource v1.3, Block 5, D38-A). A
// unit's row is one with the target unit:<something>, or of a request
// below /api/v1/units/, which a refusal made before the route was matched
// names in its detail alone.
type AuditUnits struct {
	// Visible are the uuids of the units the caller sees. A unit's row is
	// listed only where its target is unit:<uuid> of one of them.
	Visible []string
}

// auditUnitTerm is the term of AuditUnits; its argument is the targets of
// the visible units, as JSON. The columns have a +, so that SQLite walks
// the index it walks without the term, in its order, and reads the term
// off each row: a page is full where the rows are there.
//
// A detail nested deeper than SQLite reads (1,000; a request's body kept in
// it may be deeper) is one json_valid refuses and json_extract fails the
// whole query on, so CASE asks the first before the second is run: such a
// row is listed only where it has a target that is no unit's.
const auditUnitTerm = `((substr(+a.target, 1, 5) <> 'unit:' AND
	CASE WHEN json_valid(+a.detail) THEN substr(coalesce(json_extract(+a.detail, '$.path'), ''), 1, 14) <> '/api/v1/units/' ELSE +a.target <> '' END)
	OR +a.target IN (SELECT value FROM json_each(?)))`

// AuditListSeen is AuditList with the rows of heating units judged by
// units, nil for every row. The term is in the query, so that a row left
// out takes no place on a page.
func (s *Store) AuditListSeen(ctx context.Context, before time.Time, limit int, user string, units *AuditUnits) ([]AuditEntry, error) {
	if limit <= 0 || limit > 1000 {
		limit = 1000
	}
	bound := ""
	if !before.IsZero() {
		bound = formatTime(before)
	}
	where, args := auditBefore, []any{bound, bound}
	if user = NormalName(user); user != "" {
		// By the user's id, which the indexes audit_user and audit_real_user
		// serve; a join on
		// the name would read the whole audit. A name is the user's that is
		// not removed, else the one removed last.
		id, ok, err := s.UserIDByName(ctx, user)
		if err != nil {
			return nil, fmt.Errorf("store: audit: %w", err)
		}
		if !ok {
			return []AuditEntry{}, nil
		}
		where, args = auditByUser, []any{id, id, bound, bound}
	}
	if units != nil {
		targets := []string{}
		for _, uuid := range units.Visible {
			targets = append(targets, "unit:"+uuid)
		}
		list, _ := json.Marshal(targets)
		where, args = where+" AND "+auditUnitTerm, append(args, string(list))
	}
	return s.auditRows(ctx, where, auditPage, append(args, limit)...)
}

// auditBefore is the WHERE of the rows before a time, the empty text:
// from the newest. Its arguments are the time twice.
const auditBefore = `(? = '' OR a.time < ?)`

// auditByUser is the WHERE of one user's rows before a time (the empty
// text: from the newest): the rows made with its rights or by it, as an
// integration's user acting as a Massimo user (real_user_id). Its
// arguments are the user's id twice and the time twice.
const auditByUser = `(a.effective_user_id = ? OR a.real_user_id = ?) AND (? = '' OR a.time < ?)`

// auditPage is the order of AuditList's pages: by time, then id, both
// descending, as the before cut is by time. The server writes a row when
// its request is answered with the time it came, and a row of refused
// requests at its minute's end with the time of the minute's first (the
// server's audit.go): after rows of requests that came later. In id
// order a page ending on such a row would put those rows behind the next
// page's cut, on no page. Rows of one millisecond that a page's end
// divides stay so: the next page, before that time, has none of them.
// audit_time, whose entries end with the id, gives the order unsorted.
const auditPage = `a.time DESC, a.id DESC`

// RekeyAudit returns the audit's row of the new secret the API key tokenID
// took at secretAt (the token's secret_at, AP MobileApp D143-A): the
// token.rekey row of that target made within two minutes of it, the
// latest, which names who made it (User) and from which address
// (Remote); false for none (the row pruned, or the secret given where no
// row was written). It reads a time range of audit_time, never the whole
// audit.
func (s *Store) RekeyAudit(ctx context.Context, tokenID int64, secretAt time.Time) (AuditEntry, bool, error) {
	if secretAt.IsZero() {
		return AuditEntry{}, false, nil
	}
	const window = 2 * time.Minute
	rows, err := s.auditRows(ctx, `a.time >= ? AND a.time <= ? AND a.action = 'token.rekey' AND a.target = ? AND a.result = ?`, auditPage,
		formatTime(secretAt.Add(-window)), formatTime(secretAt.Add(window)), "token:"+strconv.FormatInt(tokenID, 10), ResultOK, 1)
	if err != nil || len(rows) == 0 {
		return AuditEntry{}, false, err
	}
	return rows[0], true, nil
}

// AuditOfCommand returns the audit's row of a command, the request that
// is the command; false for none (a proxy client's, or one pruned). It
// is one row, which audit_command finds without a sort, in id order.
func (s *Store) AuditOfCommand(ctx context.Context, commandID int64) (AuditEntry, bool, error) {
	rows, err := s.auditRows(ctx, `a.command_id = ?`, `a.id DESC`, commandID, 1)
	if err != nil || len(rows) == 0 {
		return AuditEntry{}, false, err
	}
	return rows[0], true, nil
}

// auditSelect reads an audit row with its user's name and its Cube's
// serial, as auditRows scans it.
const auditSelect = `SELECT a.id, a.uuid, a.time, a.effective_user_id, a.real_user_id, coalesce(u.name, ''), a.token_id, a.remote, a.action, a.cube_id,
		coalesce(c.serial, ''), a.target, a.detail, a.result, a.command_id
		FROM audit a LEFT JOIN users u ON u.id = a.effective_user_id LEFT JOIN cubes c ON c.id = a.cube_id`

// auditQuery is auditRows' statement: the rows of a WHERE in an order,
// at most a limit, its last argument.
func auditQuery(where, order string) string {
	return auditSelect + ` WHERE ` + where + ` ORDER BY ` + order + ` LIMIT ?`
}

// auditRows reads the audit's rows of a WHERE in an order, with the
// user's name and the Cube's serial joined in; args end with the limit.
func (s *Store) auditRows(ctx context.Context, where, order string, args ...any) ([]AuditEntry, error) {
	// where and order are the callers' own text, never input.
	rows, err := s.db.QueryContext(ctx, auditQuery(where, order), args...)
	if err != nil {
		return nil, fmt.Errorf("store: audit: %w", err)
	}
	defer rows.Close()
	out := []AuditEntry{}
	for rows.Next() {
		var e AuditEntry
		var at sql.NullString
		var userID, realID, tokenID, cubeID, commandID sql.NullInt64
		var detail string
		if err := rows.Scan(&e.ID, &e.UUID, &at, &userID, &realID, &e.User, &tokenID, &e.Remote, &e.Action, &cubeID, &e.Cube, &e.Target, &detail, &e.Result, &commandID); err != nil {
			return nil, fmt.Errorf("store: audit: %w", err)
		}
		e.Time, e.EffectiveUserID, e.RealUserID, e.TokenID, e.CubeID, e.CommandID = parseTime(at), userID.Int64, realID.Int64, tokenID.Int64, cubeID.Int64, commandID.Int64
		e.Detail = json.RawMessage(detail)
		out = append(out, e)
	}
	return out, rows.Err()
}
