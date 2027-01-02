// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

// The restore of a server backup by scope (AP ServerBackup v1.0, Block 5,
// D6-A and D7-A; docs/store.md, "Restore by scope"): the backup opened
// with the owner's key, held in memory alone, into a temporary directory
// in the data directory; its store migrated there where older, refused
// where newer; a pinned local backup taken first; each scope replaced
// whole in one transaction (internal/store, Restore); the key file
// (identity.key, and opaque.key beside it) with users and sign-in
// (identitykey.go), the env file and the TLS files where asked for, each
// file replaced kept beside as <name>.before-restore, but for the key of
// the server's own certificate; the hand-over statements of the box's
// node where it has none. The identity takes node.id and tenant.id and no
// key. Plan answers what a restore would do, and
// CheckKey opens a backup and checks its store, changing nothing. Who
// may restore is the caller's to decide: the owner's routes, or a new
// box's first-owner window (Block 11).

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/safefile"
	"go.metaworx.ch/massimo/internal/store"
)

// ErrNewerSchema is a backup whose store is of a newer schema than this
// server's: it is restored once this server is updated (D6-A).
var ErrNewerSchema = errors.New("serverbackup: the backup's store is newer than this server's; update first")

// ErrRestrictedUnitsOnly is the units alone asked of a restricted backup,
// whose restore never takes them.
var ErrRestrictedUnitsOnly = errors.New("serverbackup: this backup is from before this box's key, so its heating units are not restored: " +
	"each integration sends its own again; nothing else is asked for and nothing is changed")

// ErrRestrictedBackup is the env file, the TLS files or the identity asked
// of a restricted backup (restrictedBackup), which gives none of them.
var ErrRestrictedBackup = errors.New("serverbackup: this backup is from before this box's key, so nothing of it that lets someone in is restored: " +
	"its env file, its TLS files and its identity stay out")

// BeforeRestoreSuffix is added to the name of a file a restore replaced,
// which stays beside.
const BeforeRestoreSuffix = ".before-restore"

// maxRestoredFile bounds a file a restore puts in place: a key file, the
// env file or a TLS file, read whole.
const maxRestoredFile = 1 << 20

// TLSPlace is where a restore puts a backup's TLS files on this box: the
// certificate and its key (files mode's, or the self-signed pair's), and
// the ACME directory, which takes its files by their names.
type TLSPlace struct {
	Cert, Key string
	ACMEDir   string
	// KeyIssued is a Key that is the key of the server's own certificate,
	// which it issues anew at will and which is none of the box's key
	// files: a restore keeps no copy of the one it replaces, a key the
	// box's CA vouches for.
	KeyIssued bool
}

// RestoreOptions ask for a restore, its plan or a check with the key.
type RestoreOptions struct {
	// Backup is a backup of the catalogue, by its uuid, read from a
	// target that holds it; File a backup file. One of the two.
	Backup string
	File   string
	// Key is the key file's text, an age identity or an OpenSSH
	// Ed25519 key (ParseIdentities): held in memory for this call
	// alone, never written (D4-A).
	Key []byte
	// Scopes are the scopes (ParseScopes); a plan with none plans
	// every one.
	Scopes []string
	// Identity takes the backup's node id and tenant id; without, this
	// box keeps its own (D7-A). It takes no key: the key file travels
	// with users and sign-in alone.
	Identity bool
	// IdentityKey is the text of a key file, identity.key or opaque.key,
	// named for a backup that holds none: held in memory for this call
	// alone, checked against the backup's record of the keys, and placed
	// with users and sign-in. Where the backup holds a key file, that is
	// the one taken.
	IdentityKey []byte
	// Env puts the backup's env file at the catalogue's EnvFile, and
	// TLS its TLS files at TLSPlace, each on its own, since a new box's
	// paths can differ.
	Env      bool
	TLS      bool
	TLSPlace TLSPlace
	// AccountsConfirm confirms what users and sign-in of a restricted
	// backup bring back: the Hash of the list its plan answered
	// (store.AccountsOnly).
	AccountsConfirm string
	// UserID is who restores, for the backup taken first.
	UserID int64
	// NoBackupFirst skips the pinned local backup every restore takes
	// first (D6-A): for a new box started from a backup (Block 11),
	// which has nothing to keep and no key to encrypt it for.
	NoBackupFirst bool
	// NoUsers refuses the restore, and its plan, with store.ErrHasUsers
	// where this store has a regular user, counted in the store's own
	// transaction: a new box's first-owner window (Block 11), which a
	// first owner made meanwhile closes, is never restored over; and,
	// with users and sign-in, a backup without an enabled owner is
	// store.ErrRestoreNoOwner (store.RestoreSelection.NoUsers).
	NoUsers bool
	// NoData refuses them with store.ErrRestoreHasData where this store
	// holds a configured Cube, a room or an integration, which a restore
	// without a backup first would lose (store.NewBoxHolds).
	NoData bool
	// OnBox is the command's restore on the box, into the store itself
	// (store.RestoreSelection.OnBox). No route of the server sets it.
	OnBox bool
}

// PlannedFile is a file of the backup a restore would put in place, or
// put: its role, its name in the payload, and where it goes on this box;
// Before is where the file it replaced stays, "" where there was none or
// it was the same.
type PlannedFile struct {
	Role   Role   `json:"role"`
	Name   string `json:"name"`
	To     string `json:"to"`
	Before string `json:"before,omitempty"`

	// data is what the file holds where it is made, not read from the
	// payload: a key file chosen among the places (identitykey.go), the
	// hand-over statements of this node.
	data []byte
	// noCopy keeps no copy of the file replaced (TLSPlace.KeyIssued).
	noCopy bool
}

// PlanCube is a Cube the backup holds, and whether this store holds it.
type PlanCube struct {
	Serial string `json:"serial"`
	Name   string `json:"name"`
	Live   bool   `json:"live"`
}

// RestorePlan is what a restore would do.
type RestorePlan struct {
	Manifest Manifest `json:"manifest"`
	// ThisBox is a backup this box signed; NodeID is the backup's node
	// id, which a box that still answers on the network announces.
	ThisBox bool   `json:"this_box"`
	NodeID  string `json:"node_id"`
	// Migrated is a backup of an older schema, brought to this one's.
	Migrated  bool      `json:"migrated"`
	Selection Selection `json:"selection"`
	// Restricted is a backup that names this box and is not signed with
	// its current key: nothing of it that lets someone in is restored, and
	// users and sign-in come back as Report.AccountsOnly lists them, once
	// confirmed.
	Restricted bool `json:"restricted"`
	// Cubes are every Cube the backup holds.
	Cubes []PlanCube `json:"cubes"`
	// Env is a backup that holds an env file, Files the files the
	// options would put in place, Keys what the box's keys are
	// afterwards.
	Env   bool          `json:"env"`
	TLS   int           `json:"tls"`
	Files []PlannedFile `json:"files"`
	Keys  PlanKeys      `json:"keys"`
	// EnvRefused and TLSRefused say why the env file or the TLS files
	// the backup holds could not be put in place on this box, whether
	// the options ask for them or not; "" where they could, or where the
	// backup holds none.
	EnvRefused string `json:"env_refused,omitempty"`
	TLSRefused string `json:"tls_refused,omitempty"`
	// IdentityRefused says why the backup's identity cannot be taken.
	IdentityRefused string `json:"identity_refused,omitempty"`
	// Report is what the selection would do of the store; Refused why
	// the restore would be refused, "" for not.
	Report  store.RestoreReport `json:"report"`
	Refused string              `json:"refused,omitempty"`
	// RefusedBy, EnvRefusedBy and TLSRefusedBy are the errors whose
	// words Refused, EnvRefused and TLSRefused are, nil where they say
	// nothing, for the code a page says each by.
	RefusedBy         error `json:"-"`
	EnvRefusedBy      error `json:"-"`
	TLSRefusedBy      error `json:"-"`
	IdentityRefusedBy error `json:"-"`
}

// Restored is what a restore did.
type Restored struct {
	// Before is the pinned local backup taken first, and Steps what its
	// making did; zero with NoBackupFirst.
	Before    store.ServerBackup  `json:"-"`
	Steps     []Outcome           `json:"-"`
	Selection Selection           `json:"selection"`
	Report    store.RestoreReport `json:"report"`
	// Files are the files put in place.
	Files []PlannedFile `json:"files"`
	// Committed says that the server was changed: the store's restore
	// committed, or a file put in place. From then on the server is to
	// restart, also where an error follows (Restore's error).
	Committed bool `json:"-"`
	// BackupTime is when the backup was made; Restricted says it is one
	// from before the box's key, whose rows are not trusted.
	BackupTime time.Time `json:"-"`
	Restricted bool      `json:"-"`
	// At is when the store was restored. What the server wrote between
	// the backup taken first (Before.Time) and then is in neither.
	At time.Time `json:"-"`
}

// KeyCheck is what CheckKey found: the backup opened with the key, its
// files, and its store's PRAGMA integrity_check, "ok" where sound.
type KeyCheck struct {
	Manifest  Manifest    `json:"manifest"`
	ThisBox   bool        `json:"this_box"`
	Files     []InnerFile `json:"files"`
	Integrity []string    `json:"integrity"`
	OK        bool        `json:"ok"`
}

// openedBackup is a backup opened into a temporary directory.
type openedBackup struct {
	tmp   string // removed by close: it holds the store in plain
	dir   string // the payload's files, the backup's data directory
	m     Manifest
	sig   Signature
	files []InnerFile
	// key is the backup's key file's 96 bytes where one is found
	// (chooseKey), keySource where from, rec and hasRec the backup's
	// record of the keys (none for a backup of the layout before the key
	// file).
	key       []byte
	keySource KeySource
	rec       store.KeyRecord
	hasRec    bool
	// migrated, nodeID and cubes are the store's, once opened.
	migrated bool
	nodeID   string
	cubes    []store.Cube
	// restricted is restrictedBackup's answer.
	restricted bool
}

func (o *openedBackup) close() { os.RemoveAll(o.tmp) }

// file is the payload's file of a role, the first.
func (o *openedBackup) file(role Role) (InnerFile, bool) {
	for _, f := range o.files {
		if f.Role == role {
			return f, true
		}
	}
	return InnerFile{}, false
}

// openBackup opens the backup the options name with their key into a
// temporary directory in the data directory, a backup of a newer schema
// than the store's refused first; with migrate its store is opened there
// and brought to this store's schema.
func (c *Catalogue) openBackup(ctx context.Context, o RestoreOptions, migrate bool) (*openedBackup, error) {
	ids, err := ParseIdentities(o.Key)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, errors.New("serverbackup: no key to open the backup with")
	}
	var f File
	var size int64
	switch {
	case o.Backup != "" && o.File != "":
		return nil, errors.New("serverbackup: a backup of the catalogue or a file, not both")
	case o.Backup != "":
		if f, size, _, err = c.OpenCopy(ctx, o.Backup); err != nil {
			return nil, err
		}
	case o.File != "":
		fh, err := os.Open(o.File)
		if err != nil {
			return nil, fmt.Errorf("serverbackup: %w", err)
		}
		fi, err := fh.Stat()
		if err != nil {
			fh.Close()
			return nil, fmt.Errorf("serverbackup: %w", err)
		}
		f, size = fh, fi.Size()
	default:
		return nil, errors.New("serverbackup: no backup named")
	}
	defer f.Close()
	m, _, _, err := ReadManifest(f, size)
	if err != nil {
		return nil, err
	}
	live, _ := c.Store.SchemaVersion()
	if m.Schema.Version > live {
		return nil, fmt.Errorf("%w (the backup's schema version %d, this server's %d)", ErrNewerSchema, m.Schema.Version, live)
	}
	removeStale(c.Store.Dir(), time.Now())
	tmp, err := os.MkdirTemp(c.Store.Dir(), tempPrefix+"restore-*")
	if err != nil {
		return nil, fmt.Errorf("serverbackup: %w", err)
	}
	ob := &openedBackup{tmp: tmp, dir: filepath.Join(tmp, "backup")}
	opened, err := Open(f, size, ids, ob.dir)
	if err != nil {
		ob.close()
		return nil, err
	}
	ob.m, ob.sig, ob.files = opened.Manifest, opened.Signature, opened.Files
	if !migrate {
		return ob, nil
	}
	// The backup's store, opened where it was opened: its migrations
	// run on this copy alone, and its own key file is read, or the one
	// chosen for it (chooseKey).
	sopts, err := c.chooseKey(ob, o)
	if err != nil {
		ob.close()
		return nil, err
	}
	st, err := store.Open(ob.dir, sopts)
	if err != nil {
		ob.close()
		return nil, asKeyMismatch(fmt.Errorf("serverbackup: the backup's store: %w", err))
	}
	v, _ := st.SchemaVersion()
	ob.migrated = v > m.Schema.Version
	ob.nodeID = st.NodeID()
	ob.cubes, err = st.Cubes(ctx)
	if cerr := st.Close(); err == nil {
		err = cerr
	}
	if err == nil && v != live {
		err = fmt.Errorf("the backup's store is of schema version %d, this server's of %d", v, live)
	}
	if err != nil {
		ob.close()
		return nil, fmt.Errorf("serverbackup: the backup's store: %w", err)
	}
	if ob.restricted, err = c.restrictedBackup(ctx, ob); err != nil {
		ob.close()
		return nil, err
	}
	return ob, nil
}

// storeSelection is what the store replaces for the options: the scopes,
// the identity's with Identity, and the key file with users and sign-in,
// from the place chosen for it (chooseKey).
func storeSelection(sel Selection, o RestoreOptions, ob *openedBackup, dry bool) store.RestoreSelection {
	scopes := slices.Clone(sel.Scopes)
	if o.Identity {
		scopes = append(scopes, ScopeIdentity)
	}
	take := sel.Has(ScopeUsers) && !ob.restricted
	return store.RestoreSelection{Restricted: ob.restricted, AccountsConfirm: o.AccountsConfirm, Scopes: scopes, Serials: sel.Serials, Source: ob.dir, SourceKey: ob.key, TakeKey: take, DryRun: dry, NoUsers: o.NoUsers,
		NoData: o.NoData, MergeFormer: take && ob.proves(), SignedBy: ob.sig.publicKey, OnBox: o.OnBox}
}

// placeFiles are the files of the backup the options put in place, and
// where: the key file with users and sign-in, as identity.key and, beside
// it, opaque.key, so that a build before this one finds its own; the env
// file and the TLS files where asked for. Users and sign-in without a
// key file found (chooseKey) are refused (ErrNoIdentityKey). A file
// asked for that the backup lacks, or that has no place on this box, is
// an error.
func (c *Catalogue) placeFiles(ob *openedBackup, sel Selection, o RestoreOptions) ([]PlannedFile, error) {
	var out []PlannedFile
	dataDir := c.Store.Dir()
	if ob.restricted && (o.Env || o.TLS || o.Identity) {
		return nil, ErrRestrictedBackup
	}
	if sel.Has(ScopeUsers) && !ob.restricted {
		if ob.key == nil {
			return nil, ErrNoIdentityKey
		}
		out = append(out,
			PlannedFile{Role: RoleIdentityKey, Name: store.IdentityKeyFileName, To: store.IdentityKeyPath(dataDir), data: store.EncodeIdentityKey(ob.key)},
			PlannedFile{Role: RoleOpaqueKey, Name: store.OpaqueKeyFileName, To: store.OpaqueKeyPath(dataDir), data: store.EncodeOpaqueKey(ob.key)})
	}
	if o.Env {
		f, ok := ob.file(RoleEnv)
		switch {
		case !ok:
			return nil, ErrNoEnvFile
		case !envTarget(c.EnvFile):
			return nil, ErrNoEnvPlace
		}
		out = append(out, PlannedFile{Role: f.Role, Name: f.Name, To: c.EnvFile})
	}
	if o.TLS {
		n := 0
		for _, f := range ob.files {
			if !f.Role.TLS() {
				continue
			}
			n++
			var to string
			noCopy := false
			switch {
			case f.Role == RoleTLSCert:
				to = o.TLSPlace.Cert
			case f.Role == RoleTLSKey:
				to, noCopy = o.TLSPlace.Key, o.TLSPlace.KeyIssued
			case o.TLSPlace.ACMEDir != "":
				to = filepath.Join(o.TLSPlace.ACMEDir, acmeName(f))
			}
			if to == "" {
				return nil, fault(ErrNoTLSPlace, map[string]any{"file": f.Name, "role": string(f.Role)},
					"serverbackup: this server has no place for the TLS file %s (%s)", f.Name, f.Role)
			}
			out = append(out, PlannedFile{Role: f.Role, Name: f.Name, To: to, noCopy: noCopy})
		}
		if n == 0 {
			return nil, ErrNoTLSFiles
		}
	}
	for _, f := range out {
		if err := writable(filepath.Dir(f.To)); err != nil {
			return nil, fault(ErrUnwritable, map[string]any{"path": f.To, "reason": err},
				"serverbackup: this server cannot write %s (%v); a service's protection keeps such a place read-only to it "+
					"(the systemd unit's ProtectSystem): put the file in place by hand, from massimo server backups decrypt", f.To, err)
		}
	}
	return out, nil
}

// handover is the backup's hand-over statements where this box takes
// them: those that name the node it has after the restore, into a box
// that has none of its own, whatever else the restore takes, so that a
// box set up on a new disk with its kept key still leads apps over.
// Where the place cannot be written they are left, and logged.
func (c *Catalogue) handover(ob *openedBackup, o RestoreOptions) []PlannedFile {
	f, ok := ob.file(RoleHandover)
	// The statements of a restricted backup are not this box's to serve:
	// whoever signed it could have signed them.
	if !ok || ob.restricted {
		return nil
	}
	to := certs.HandoverPath(c.Store.Dir())
	if _, err := os.Lstat(to); !errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	node := c.Store.NodeID()
	if o.Identity {
		node = ob.nodeID
	}
	b, err := readInner(ob.dir, f.Name)
	if err != nil {
		c.log().Warn("the backup's hand-over statements are left", "error", err)
		return nil
	}
	data, ok := certs.StatementsOfNode(b, node)
	if !ok {
		return nil
	}
	if err := writable(filepath.Dir(to)); err != nil {
		c.log().Warn("the backup's hand-over statements are left: this server cannot write their place", "path", to, "error", err)
		return nil
	}
	return []PlannedFile{{Role: f.Role, Name: f.Name, To: to, data: data}}
}

// writable reports whether this process may make a file in dir, a
// directory made where it is missing as the restore would: by making a
// hidden empty file there and removing it, which also finds a read-only
// file system.
func writable(dir string) error {
	probe := dir
	for {
		if _, err := os.Stat(probe); err == nil {
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	f, err := os.CreateTemp(probe, ".massimo-restore-check-*")
	if err != nil {
		return err
	}
	f.Close()
	return os.Remove(f.Name())
}

// envTarget reports whether path is a place for the env file: a regular
// file, or none yet in a directory that exists; not "" nor /dev/null.
func envTarget(path string) bool {
	if path == "" {
		return false
	}
	fi, err := os.Stat(path)
	if err == nil {
		return fi.Mode().IsRegular()
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	d, err := os.Stat(filepath.Dir(path))
	return err == nil && d.IsDir()
}

// acmeName is the name an ACME file takes in this box's ACME directory:
// its name on the box that made the backup, where that is one a backup
// carries, else its name in the payload.
func acmeName(f InnerFile) string {
	if base := filepath.Base(strings.ReplaceAll(f.Source, `\`, "/")); validTLSName(base) {
		return base
	}
	return strings.TrimPrefix(f.Name, TLSDir+"/")
}

// Plan answers what a restore of the options would do, changing nothing:
// the backup opened with the key, its store migrated beside where older,
// and the restore run and rolled back. A restore the store would refuse,
// a reference missing or no owner left, is answered in Refused, with
// the report's list. Whether the env file and the TLS files the backup
// holds could be put in place is answered for each, asked for or not
// (EnvRefused, TLSRefused), so that a caller offers only what can go.
func (c *Catalogue) Plan(ctx context.Context, o RestoreOptions) (RestorePlan, error) {
	sel, err := ParseScopes(o.Scopes)
	if err != nil {
		return RestorePlan{}, err
	}
	if len(sel.Scopes) == 0 {
		sel.Scopes = slices.Clone(Scopes)
	}
	ob, err := c.openBackup(ctx, o, true)
	if err != nil {
		return RestorePlan{}, err
	}
	defer ob.close()
	p := RestorePlan{Manifest: ob.m, ThisBox: ob.sig.Verdict(c.Store.NodeKeys()...) == ThisBox, NodeID: ob.nodeID, Migrated: ob.migrated,
		Selection: sel, Env: ob.m.Files.Env, TLS: ob.m.Files.TLS, Restricted: ob.restricted}
	if ob.restricted {
		p.Keys = c.planKeys(ctx, ob, Selection{})
		p.Keys.Source = ""
		p.IdentityRefused, p.IdentityRefusedBy = ErrRestrictedBackup.Error(), ErrRestrictedBackup
	} else {
		p.Keys = c.planKeys(ctx, ob, sel)
	}
	live := map[string]bool{}
	if cs, err := c.Store.Cubes(ctx); err == nil {
		for _, cb := range cs {
			live[cb.Serial] = true
		}
	}
	for _, cb := range ob.cubes {
		p.Cubes = append(p.Cubes, PlanCube{Serial: cb.Serial, Name: cb.Name, Live: live[cb.Serial]})
	}
	if p.Env {
		if _, err := c.placeFiles(ob, Selection{}, RestoreOptions{Env: true}); err != nil {
			p.EnvRefused, p.EnvRefusedBy = err.Error(), err
		}
	}
	if p.TLS > 0 {
		if _, err := c.placeFiles(ob, Selection{}, RestoreOptions{TLS: true, TLSPlace: o.TLSPlace}); err != nil {
			p.TLSRefused, p.TLSRefusedBy = err.Error(), err
		}
	}
	if p.Files, err = c.placeFiles(ob, sel, o); err != nil {
		p.Refused, p.RefusedBy = err.Error(), err
		return p, nil
	}
	if onlyLeftOut(ob, sel) {
		p.Refused, p.RefusedBy = ErrRestrictedUnitsOnly.Error(), ErrRestrictedUnitsOnly
		return p, nil
	}
	p.Files = append(p.Files, c.handover(ob, o)...)
	p.Report, err = c.Store.Restore(ctx, storeSelection(sel, o, ob, true))
	switch {
	case errors.Is(err, store.ErrRestoreNoSourceKey):
		err = noKeyFor(err)
		p.Refused, p.RefusedBy = err.Error(), err
	case errors.Is(err, store.ErrRestoreMissing), errors.Is(err, store.ErrRestoreNoOwner), errors.Is(err, store.ErrKeyReplaced),
		errors.Is(err, store.ErrRestoreKeyHeld),
		errors.Is(err, store.ErrRestoreAccountsNoUsers), errors.Is(err, store.ErrRestoreAccountsRole):
		p.Refused, p.RefusedBy = err.Error(), err
	case err != nil:
		return p, fmt.Errorf("serverbackup: %w", err)
	}
	p.Selection.Scopes = taken(p.Selection.Scopes, p.Report)
	return p, nil
}

// onlyLeftOut reports whether sel asks for nothing but what the restore of
// ob leaves out: the units of a restricted backup. Such a restore would
// change nothing and is refused (ErrRestrictedUnitsOnly). The identity and
// the files are refused of a restricted backup before (placeFiles).
func onlyLeftOut(ob *openedBackup, sel Selection) bool {
	return ob.restricted && slices.Equal(sel.Scopes, []string{store.ScopeUnits})
}

// taken are the scopes without those the store's report names as left out,
// which an answer does not name as restored.
func taken(scopes []string, rep store.RestoreReport) []string {
	return slices.DeleteFunc(slices.Clone(scopes), func(s string) bool { return slices.Contains(rep.LeftOut, s) })
}

// noKeyFor is the store's refusal of sealed rows without a key file, as
// ErrNoIdentityKey, whose words and code the answer has.
func noKeyFor(err error) error {
	return fmt.Errorf("%w (%v)", ErrNoIdentityKey, err)
}

// Restore restores the options' scopes and files from a backup (see the
// file's comment): the restore planned first, so that a refusal takes no
// backup; then the pinned local backup; then the store, in one
// transaction; then the files. The server is to restart after: its store
// keeps opaque.key and its node in memory. A refusal of the store is
// store.ErrRestoreMissing or store.ErrRestoreNoOwner, with the report.
func (c *Catalogue) Restore(ctx context.Context, o RestoreOptions) (Restored, error) {
	sel, err := ParseScopes(o.Scopes)
	if err != nil {
		return Restored{}, err
	}
	if len(sel.Scopes) == 0 && !o.Identity && !o.Env && !o.TLS {
		return Restored{}, errNothing
	}
	ob, err := c.openBackup(ctx, o, true)
	if err != nil {
		return Restored{}, err
	}
	defer ob.close()
	res := Restored{Selection: sel, BackupTime: ob.m.Created, Restricted: ob.restricted}
	files, err := c.placeFiles(ob, sel, o)
	if err != nil {
		return res, err
	}
	if onlyLeftOut(ob, sel) {
		return res, ErrRestrictedUnitsOnly
	}
	files = append(files, c.handover(ob, o)...)
	data := make([][]byte, len(files))
	for i, f := range files {
		if f.data != nil {
			data[i] = f.data
		} else if data[i], err = readInner(ob.dir, f.Name); err != nil {
			return res, err
		}
		if f.Role == RoleEnv {
			// The option that includes the key file is the box's own.
			box, _ := os.ReadFile(c.EnvFile)
			data[i] = keepKeyOption(data[i], box)
		}
	}
	ss := storeSelection(sel, o, ob, true)
	if len(ss.Scopes) > 0 {
		if res.Report, err = c.Store.Restore(ctx, ss); err != nil {
			if errors.Is(err, store.ErrRestoreNoSourceKey) {
				err = noKeyFor(err)
			}
			return res, err
		}
		// Refused before the backup taken first; the restore itself asks
		// again, of what it then brings back.
		if ob.restricted && (sel.Has(ScopeUsers) || sel.Has(ScopeIntegrations)) {
			if err := store.ConfirmAccounts(o.AccountsConfirm, res.Report.AccountsOnly); err != nil {
				return res, err
			}
		}
	}
	// Every file is written beside its place before anything changes,
	// so that nothing but a rename is left once the store is restored.
	staged, err := stageFiles(files, data, c.now())
	if err != nil {
		return res, err
	}
	defer func() {
		for _, st := range staged {
			// A key file staged and not placed after the commit is the
			// only copy of the key the store now names: it stays.
			st.discard(res.Committed)
		}
	}()
	if !o.NoBackupFirst {
		// A restore that changes the box's key takes a backup that holds
		// the key it replaces, whatever the box's option says, so that
		// the old key is never the one thing lost.
		keys := c.planKeys(ctx, ob, sel)
		if ob.restricted {
			keys = PlanKeys{}
		}
		b, outs, err := c.Make(ctx, MakeRequest{Trigger: TriggerBeforeRestore, UserID: o.UserID, Local: true, PinFor: PinBefore,
			KeyInBackups: keys.Taken && keys.Changes})
		res.Before, res.Steps = b, outs
		if err != nil {
			return res, fmt.Errorf("serverbackup: the backup before the restore: %w", err)
		}
	}
	if len(ss.Scopes) > 0 {
		ss.DryRun = false
		if res.Report, err = c.Store.Restore(ctx, ss); err != nil {
			return res, err
		}
	}
	res.Selection.Scopes = taken(sel.Scopes, res.Report)
	res.Committed, res.At = true, c.now()
	var failed []error
	rename := safefile.Rename
	if c.renameStaged != nil {
		rename = c.renameStaged
	}
	for i := range staged {
		f, err := staged[i].commit(rename)
		if err != nil {
			if kept := staged[i].keptKey(); kept != "" {
				err = fmt.Errorf("%w (the key file stays staged as %s: with the server stopped, rename it to %s before the next start)", err, kept, f.To)
			}
			failed = append(failed, fmt.Errorf("%s: %w", f.To, err))
			continue
		}
		res.Files = append(res.Files, f)
	}
	c.log().Info("server restored from a backup", "backup", ob.m.UUID, "scopes", strings.Join(taken(ss.Scopes, res.Report), ","), "files", len(res.Files))
	if len(failed) > 0 {
		why := errors.Join(failed...)
		return res, fault(ErrFilesNotPlaced, map[string]any{"reason": why}, "serverbackup: the store is restored, but not every file: %w", why)
	}
	return res, nil
}

// readInner reads a file of the opened payload, whole.
func readInner(dir, name string) ([]byte, error) {
	p, ok := innerPath(dir, name)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotABackup, quoted(name))
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, fmt.Errorf("serverbackup: %w", err)
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxRestoredFile+1))
	if err != nil {
		return nil, fmt.Errorf("serverbackup: %s: %w", name, err)
	}
	if len(b) > maxRestoredFile {
		return nil, fmt.Errorf("serverbackup: %s is longer than %d bytes", name, maxRestoredFile)
	}
	return b, nil
}

// stagedFile is a file of a restore written beside its place: the new
// one, and a copy of the one it replaces, each renamed into place once
// the store is restored.
type stagedFile struct {
	f         PlannedFile
	tmp       string // the new file; "" where the place holds it already
	tmpBefore string // the copy of the file replaced; "" for none
	now       time.Time
}

// stageFiles writes each file beside its place, mode the replaced
// file's or 0600, with a copy of the replaced one, fsynced; where one
// fails, those written are removed and nothing else has changed.
func stageFiles(files []PlannedFile, data [][]byte, now time.Time) ([]stagedFile, error) {
	var out []stagedFile
	fail := func(err error) ([]stagedFile, error) {
		for _, st := range out {
			st.discard(false)
		}
		return nil, fmt.Errorf("serverbackup: %w", err)
	}
	for i, f := range files {
		st := stagedFile{f: f, now: now}
		old, err := os.ReadFile(f.To)
		mode := os.FileMode(0o600)
		switch {
		case err == nil && bytes.Equal(old, data[i]):
			out = append(out, st)
			continue
		case err == nil:
			// A key file is 0600 whatever mode the one replaced had.
			if fi, err := os.Stat(f.To); err == nil && !f.Role.keyFile() {
				mode = fi.Mode().Perm()
			}
			if f.noCopy {
				break
			}
			if st.tmpBefore, err = writeBeside(f.To, old, 0o600, "restore-before-"); err != nil {
				return fail(err)
			}
		case !errors.Is(err, fs.ErrNotExist):
			return fail(err)
		default:
			if err := os.MkdirAll(filepath.Dir(f.To), 0o700); err != nil {
				return fail(err)
			}
		}
		if st.tmp, err = writeBeside(f.To, data[i], mode, "restore-"); err != nil {
			st.discard(false)
			return fail(err)
		}
		out = append(out, st)
	}
	return out, nil
}

// writeBeside writes b to a new hidden file beside path, named for the
// file and kind ("restore-" for the new file, "restore-before-" for the
// copy of the one replaced; internal/store looks for the first among the
// key files at a start that finds them wrong), fsynced, and returns its
// name.
func writeBeside(path string, b []byte, mode os.FileMode, kind string) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"."+kind+"*")
	if err != nil {
		return "", err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// commit renames the staged files into place: the copy of the file
// replaced to path.before-restore first, then the new one over path.
func (st *stagedFile) commit(rename func(from, to string, wait time.Duration) error) (PlannedFile, error) {
	f := st.f
	if st.tmpBefore != "" {
		before := f.To + BeforeRestoreSuffix
		if f.Role.keyFile() {
			before = freeBeforeName(before, st.now)
		}
		if err := rename(st.tmpBefore, before, 0); err != nil {
			return f, err
		}
		st.tmpBefore, f.Before = "", before
	}
	if st.tmp != "" {
		if err := rename(st.tmp, f.To, 0); err != nil {
			return f, err
		}
		st.tmp = ""
	}
	return f, nil
}

// freeBeforeName is the name the copy of a replaced key file takes: the
// plain <name>.before-restore where none is there, else with the day
// and, on a day's second, a number after it, so that the key a restore
// replaced is never overwritten by the next restore's.
func freeBeforeName(name string, now time.Time) string {
	free := func(p string) bool {
		_, err := os.Lstat(p)
		return errors.Is(err, fs.ErrNotExist)
	}
	if free(name) {
		return name
	}
	dated := name + "." + now.UTC().Format("2006-01-02")
	if free(dated) {
		return dated
	}
	for n := 2; ; n++ {
		if p := dated + "." + strconv.Itoa(n); free(p) {
			return p
		}
	}
}

// keptKey is the staged new key file that a failed placing leaves
// behind, "" for a file that is no key file or is placed.
func (st stagedFile) keptKey() string {
	if st.f.Role.keyFile() {
		return st.tmp
	}
	return ""
}

// discard removes what is still staged; with keepKeys a staged key file
// stays, the new one and the copy of the one it replaces, which a
// failed rename after the store's commit has left as the only places
// the keys are.
func (st stagedFile) discard(keepKeys bool) {
	if keepKeys && st.f.Role.keyFile() {
		return
	}
	for _, p := range []string{st.tmp, st.tmpBefore} {
		if p != "" {
			os.Remove(p)
		}
	}
}

// CheckKey opens a backup with the key into a temporary directory and
// checks its store with PRAGMA integrity_check, without migrating it or
// changing anything (D4-A: "Check with the key"); the directory goes
// when it returns.
func (c *Catalogue) CheckKey(ctx context.Context, o RestoreOptions) (KeyCheck, error) {
	ob, err := c.openBackup(ctx, o, false)
	if err != nil {
		return KeyCheck{}, err
	}
	defer ob.close()
	lines, err := store.IntegrityCheck(ctx, filepath.Join(ob.dir, store.FileName))
	if err != nil {
		return KeyCheck{}, err
	}
	return KeyCheck{Manifest: ob.m, ThisBox: ob.sig.Verdict(c.Store.NodeKeys()...) == ThisBox, Files: ob.files, Integrity: lines,
		OK: len(lines) == 1 && lines[0] == "ok"}, nil
}
