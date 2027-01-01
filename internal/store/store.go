// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package store is the persistent store of massimo serve: one SQLite
// file, massimo.db, in the data directory, with the Cubes, the server's
// settings and, in later stages, the users, the log, the audit and the
// backup history (docs/store.md). The engine is modernc.org/sqlite, pure
// Go, so every release target builds without cgo; nothing outside this
// package sees database/sql.
//
// Open creates the file (mode 0600) on the first start, applies the
// embedded migrations (migrate.go) and creates the node identity
// (identity.go). The typed accessors are per concern: Cubes (cubes.go),
// Settings (settings.go), and Seed (seed.go), which takes the values the
// settings file holds.
package store

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bytemare/opaque"
	"github.com/google/uuid"
	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// FileName is the database's name in the data directory.
const FileName = "massimo.db"

// timeLayout is how the store writes times: RFC 3339 in UTC with the Z
// suffix and milliseconds, fixed width, so that text order is time order.
const timeLayout = "2006-01-02T15:04:05.000Z"

// ErrRefused is the error of a file the store will not open: one it did
// not create, or one written by a newer binary that an older one cannot
// read.
var ErrRefused = errors.New("store: file refused")

// Options configure Open.
type Options struct {
	// Version is the massimo version string, written to schema_version
	// with every migration.
	Version string
	// Logger receives the store's notices (created, migrated, seeded);
	// nil is slog.Default().
	Logger *slog.Logger
	// Now is the clock; nil is time.Now. For tests.
	Now func() time.Time

	// NoKeys opens the store without the key file: no OPAQUE keys, no
	// sealing key, no signing key, and no key file read, made or
	// checked. For a store whose rows are read alone, as the test kit's
	// template and a backup's copy that is opened to learn what it holds.
	NoKeys bool
	// IdentityKey, 96 bytes, is the key file's bytes where the store's
	// directory holds none: a backup that lacks the key file, opened
	// with the file the admin named. No key file is read, made or
	// written, and the store's record of the keys is checked against it.
	IdentityKey []byte

	// migrations replaces the embedded migrations, for tests.
	migrations fs.FS
	// readerVersion replaces the schema version this binary is built for,
	// for tests.
	readerVersion int
	// euid replaces os.Geteuid, for tests.
	euid func() int
}

// Store is an open massimo.db.
type Store struct {
	db       *sql.DB
	euid     func() int // os.Geteuid; a test replaces it (Options)
	dir      string
	path     string
	log      *slog.Logger
	now      func() time.Time
	version  string
	readOnly bool
	// proxyEnabledKnown is set once cubes has its column proxy_enabled
	// (cubeCols).
	proxyEnabledKnown atomic.Bool
	// exclusive opens the file with locking_mode EXCLUSIVE, for a
	// command that needs it alone (Downgrade).
	exclusive bool
	hashes    *hashGate // the password hashes at once
	// zoneWarned holds the values of the setting server.time_zone that
	// did not load and were said so already (serverZone).
	zoneWarned sync.Map
	// scopeWarned holds the users whose scope chain was cut and said so
	// already, once per user and cause (scope.go).
	scopeWarned sync.Map
	// readWait is how long CheckPassword's read of the user may wait
	// inside its hold of hashes: userReadWait, which a test may shorten
	// on its own store.
	readWait time.Duration
	// stall logs the reads of readWait that ended at their deadline
	// (readstall.go); Close stops it.
	stall *readStallLog

	schema    int // the file's schema version after Open
	minReader int
	created   bool // the file was created by this Open

	nodeID string
	key    nodeKey
	opq    *opaque.Server // the OPAQUE keys (opaque.go); nil when read-only
	// keys is what derives from the key file (identitykey.go), nil where
	// the store holds none; former are the signing keys the box's record
	// lists besides the current.
	keys   *KeySet
	former []ed25519.PublicKey
	// keyMu holds the read and the write of keys.record and keys.warning
	// together (keywarning.go, NoteKeyInBackups), so that two callers
	// raise one warning.
	keyMu sync.Mutex

	// secret is the key of the sealed secrets (secret.go), derived from
	// opaque.key when it is read; nil where it could not be. legacy is
	// secret.key, read where a sealed secret needs it.
	secretMu sync.Mutex
	secret   []byte
	mark     []byte // of the outbox's forgotten recipients (markKey)
	legacy   []byte

	// replaced is the sealing key a restore gave the store, under
	// secretMu; nil where it is the one the process holds (KeyReplaced).
	replaced []byte

	// decoy is what a one-time code is judged against where there is none
	// (decoyCode, setupcodes.go), made once; codesJudged counts the codes
	// opened and compared, which a test reads.
	decoyOnce   sync.Once
	decoy       string
	codesJudged atomic.Int64

	// commandsPruned is when a write or PruneCommands last pruned the
	// commands, or PruneCommandsSoon handed the writer a prune, in Unix
	// nanoseconds of the store's clock; 0 before the first and after a
	// PruneCommands that failed or was stopped, so that the next write
	// prunes.
	commandsPruned atomic.Int64

	// fileHash is the hash of the settings file's MASSIMO_API_TOKEN that
	// Bootstrap last applied, nil before it ran and "" for none: the
	// heirs of a revoke pass over that key (revokeHeirs, AP KeyLife,
	// Block 2), and so does the idle limit (lifeRule, Block 3, D3-A).
	fileHash atomic.Pointer[string]

	// seenWritten holds the serials whose last_seen this run has
	// written, see NoteDiscovered.
	seenMu      sync.Mutex
	seenWritten map[string]bool

	// The events' writer, events.go, and what settles an alert, settle.go.
	ev     eventWriter
	settle settleState

	// newKeyFinished says that this open finished a new key that had
	// stopped half-way; newKeyStop lets a test stop one, newkey.go.
	newKeyFinished bool
	newKeyStop     func(step string) error
	// retiredKey is the file that keeps the key a new key replaced.
	retiredKey string
}

// Path returns the database file of the data directory dir.
func Path(dir string) string { return filepath.Join(dir, FileName) }

// Open opens massimo.db in dir, creating dir and the file when they do
// not exist, applies the pending migrations and makes sure the node
// identity exists.
func Open(dir string, o Options) (*Store, error) {
	s := newStore(dir, o)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	// SQLite would create the file with 0644 less the umask; the store
	// creates it empty with 0600 first, and the WAL and SHM files take
	// the database's mode.
	f, err := os.OpenFile(s.path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	switch {
	case err == nil:
		f.Close()
		s.created = true
	case !errors.Is(err, fs.ErrExist):
		return nil, fmt.Errorf("store: %w", err)
	}
	if err := s.open(false); err != nil {
		return nil, err
	}
	if s.created {
		s.log.Info("store created", "path", s.path)
	}
	if err := s.start(o); err != nil {
		s.db.Close()
		return nil, err
	}
	return s, nil
}

// start makes an opened store ready: the pending migrations applied, the
// node identity and the OPAQUE keys read or made, the plain secrets
// sealed.
func (s *Store) start(o Options) error {
	if err := s.migrate(context.Background(), o.migrations, o.readerVersion); err != nil {
		return err
	}
	if err := s.loadIdentity(); err != nil {
		return err
	}
	if err := s.loadKeys(context.Background(), o); err != nil {
		return err
	}
	return s.sealPlainSecrets(context.Background())
}

// OpenAlone opens the existing massimo.db in dir as Open does, and holds
// it alone until Close, as Downgrade does: a running serve, or any other
// program that has it open, makes it fail with ErrInUse, and while it is
// open nobody else opens the file. For massimo server restore on the
// store, which must not replace scopes beside a serve. A missing file is
// fs.ErrNotExist.
func OpenAlone(dir string, o Options) (*Store, error) {
	s := newStore(dir, o)
	s.exclusive = true
	if _, err := os.Stat(s.path); err != nil {
		return nil, err
	}
	if err := s.open(false); err != nil {
		return nil, s.inUse(err)
	}
	if err := s.lockAlone(context.Background()); err != nil {
		s.db.Close()
		return nil, err
	}
	if err := s.start(o); err != nil {
		s.db.Close()
		return nil, err
	}
	return s, nil
}

// OpenReadOnly opens an existing massimo.db in dir without creating,
// migrating or writing anything, for massimo server settings and massimo store
// info. A file that does not exist is fs.ErrNotExist.
func OpenReadOnly(dir string, o Options) (*Store, error) {
	s := newStore(dir, o)
	s.readOnly = true
	if _, err := os.Stat(s.path); err != nil {
		return nil, err
	}
	if err := s.open(true); err != nil {
		return nil, err
	}
	if err := s.check(context.Background(), o.readerVersion); err != nil {
		s.db.Close()
		return nil, err
	}
	s.nodeID, _ = s.SettingString(context.Background(), NodeIDKey)
	if err := s.loadKeys(context.Background(), o); err != nil {
		s.log.Warn("store: the keys are not read", "error", err)
	}
	return s, nil
}

func newStore(dir string, o Options) *Store {
	s := &Store{dir: dir, path: Path(dir), log: o.Logger, now: o.Now, version: o.Version, hashes: defaultHashGate(), readWait: userReadWait, seenWritten: map[string]bool{}}
	if s.euid = o.euid; s.euid == nil {
		s.euid = os.Geteuid
	}
	s.ev.init()
	if s.log == nil {
		s.log = slog.Default()
	}
	s.stall = newReadStallLog(func() *slog.Logger { return s.log })
	if s.now == nil {
		s.now = time.Now
	}
	if s.version == "" {
		s.version = "unknown"
	}
	return s
}

// open opens the database with the engine settings of docs/store.md
// section 3: WAL, synchronous=NORMAL, a busy timeout, foreign keys, and
// one connection, which is the one writer; with s.exclusive the
// connection keeps the file's lock from its first write on.
func (s *Store) open(readOnly bool) error {
	q := url.Values{}
	busy := "busy_timeout(5000)"
	if s.exclusive {
		// A serve's open holds the lock for milliseconds; one that runs
		// holds it for good, and need not be waited for long.
		q.Add("_pragma", "locking_mode(EXCLUSIVE)")
		busy = "busy_timeout(2000)"
	}
	for _, p := range []string{busy, "foreign_keys(1)"} {
		q.Add("_pragma", p)
	}
	if readOnly {
		q.Set("mode", "ro")
	} else {
		q.Add("_pragma", "journal_mode(WAL)")
		q.Add("_pragma", "synchronous(NORMAL)")
	}
	q.Set("_txlock", "immediate")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(s.path)+"?"+q.Encode())
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("store: %s: %w", s.path, err)
	}
	s.db = db
	return nil
}

// Close brings the WAL into massimo.db (Checkpoint) and closes the
// database. SQLite checkpoints at the last close by itself, but not
// while another program has the file open, such as massimo server settings or
// sqlite3; then massimo.db alone would stay behind the WAL. A checkpoint
// that cannot finish is an error, and the database is closed anyway:
// the WAL keeps what it holds, and the next open reads it. It stops the
// log of stalled password reads first: no line of it follows the close.
func (s *Store) Close() error {
	s.stall.stop()
	var cerr error
	if ck, err := s.Checkpoint(context.Background()); err != nil {
		cerr = err
	} else if ck.Busy {
		cerr = fmt.Errorf("store: checkpoint at the close: %s is being read; massimo.db-wal keeps the latest changes", s.path)
	}
	return errors.Join(cerr, s.db.Close())
}

// Checkpoint is what Checkpoint did.
type Checkpoint struct {
	// WALBytes is the -wal file's size before the checkpoint.
	WALBytes int64
	// Busy reports a checkpoint that a reader kept from copying the
	// whole WAL into massimo.db within the busy timeout.
	Busy bool
}

// Checkpoint copies the WAL into massimo.db and empties it, so that the
// file alone holds everything committed; the running server can ask for
// one at any time. A store opened read-only checkpoints nothing.
func (s *Store) Checkpoint(ctx context.Context) (Checkpoint, error) {
	if s.readOnly {
		return Checkpoint{}, nil
	}
	var ck Checkpoint
	if fi, err := os.Stat(s.path + "-wal"); err == nil {
		ck.WALBytes = fi.Size()
	}
	// TRUNCATE answers 0|0|0 once it has copied and emptied the WAL; its
	// first column is 1 when it could not.
	var busy, frames, done int
	if err := s.db.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &frames, &done); err != nil {
		return ck, fmt.Errorf("store: checkpoint: %w", err)
	}
	ck.Busy = busy != 0
	return ck, nil
}

// Dir returns the data directory.
func (s *Store) Dir() string { return s.dir }

// File returns the database file's path.
func (s *Store) File() string { return s.path }

// Created reports whether this Open created the file.
func (s *Store) Created() bool { return s.created }

// SchemaVersion returns the file's schema version and its min_reader.
func (s *Store) SchemaVersion() (version, minReader int) { return s.schema, s.minReader }

// ReadOnly reports whether the store was opened read-only, so that
// nothing may be written.
func (s *Store) ReadOnly() bool { return s.readOnly }

// formatTime writes t as the store keeps times.
func formatTime(t time.Time) string { return t.UTC().Format(timeLayout) }

// parseTime reads a time the store wrote; "" or NULL is the zero time.
func parseTime(v sql.NullString) time.Time {
	if !v.Valid || v.String == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, v.String)
	if err != nil {
		return time.Time{}
	}
	return t
}

// nowText is the store's clock as text.
func (s *Store) nowText() string { return formatTime(s.now()) }

// newUUID returns a UUIDv7, the identifier of every replicated row.
func newUUID() string {
	u, err := uuid.NewV7()
	if err != nil {
		// NewV7 fails only when the system's random source does.
		panic(fmt.Sprintf("store: uuid: %v", err))
	}
	return u.String()
}

// writable refuses writes on a store opened read-only.
func (s *Store) writable() error {
	if s.readOnly {
		return errors.New("store: opened read-only")
	}
	return nil
}

// beginHeld begins a transaction on conn, a connection the caller holds
// to change it around the transaction (a database attached, the foreign
// keys off) and to change it back after. ctx ends the statements run
// with it, and not the transaction, whose end is the caller's Rollback
// or commitHeld alone: database/sql rolls a transaction begun with ctx
// back from a goroutine of its own once ctx ends, and the caller's
// Rollback then returns at once, maybe before that one is done. What the
// caller does next on conn would run inside the transaction, where
// SQLite refuses the DETACH and ignores PRAGMA foreign_keys, and the
// store's one connection would keep both for every request after.
func beginHeld(ctx context.Context, conn *sql.Conn) (*sql.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return conn.BeginTx(context.WithoutCancel(ctx), nil)
}

// commitHeld commits a transaction of beginHeld, unless ctx has ended
// meanwhile: then it is ctx's error, and the caller's Rollback takes the
// transaction back.
func commitHeld(ctx context.Context, tx *sql.Tx) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
