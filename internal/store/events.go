// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The Cubes' events (docs/store.md section 9 (d)): what the server's
// event stream sends, kept in the log table (the events table before
// migration 0014, and a view of it since) so that the log survives
// a restart and reaches back further than the 500 events the server
// held in memory. AddEvent never blocks: it hands the event to one
// goroutine, RunEvents, which writes a batch in one transaction at 100
// events or a second after the first, before every read of the log and
// every server backup (FlushEvents) and at its stop, so that a burst
// after a reconnect is one write to the SD card rather than hundreds.
// The same goroutine prunes the events older than log.keep_days, and the
// audit's rows older than audit.keep_days, at its start, daily and when a
// setting changes, and the finished commands older than
// commands.keep_days when that changes (PruneCommandsSoon), in chunks, so
// that the one connection is never held for long. The server never runs
// VACUUM: the pages freed are reused by the next days' events, and store
// backup writes a compact copy.

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// LogKeepDaysKey is the setting that says how many days the events are
// kept; 0 keeps them, unset is DefaultLogKeepDays.
const LogKeepDaysKey = "log.keep_days"

// DefaultLogKeepDays is the events' retention when the setting is unset
// (docs/store.md section 10, decision 5).
const DefaultLogKeepDays = 30

// The writer's tuning; variables so that the tests may lower them.
var (
	flushAt     = 100              // pending events that start a write
	flushAfter  = time.Second      // the longest an event waits for its write
	eventBuffer = 4096             // events handed over and not yet taken
	pruneEvery  = 24 * time.Hour   // between two prunes
	pruneChunk  = 5000             // rows a prune deletes per statement
	warnEvery   = time.Minute      // between two warnings of one kind
	eventsQuiet = 10 * time.Second // how long FlushEvents waits for the writer's answer
)

// pruneStep runs after each chunk of a prune, nil but in the tests.
var pruneStep func()

// MaxEventsPage is the most events a page of Events holds.
const MaxEventsPage = 1000

// The levels of an event, slog's numbers (migration 0009), so that "this
// level and above" is level >= ?.
const (
	LevelDebug = -4
	LevelInfo  = 0
	LevelWarn  = 4
	LevelError = 8
)

// warnTerm is the WHERE of migration 0011's index of the warnings and
// errors, events_cube_warn, as a page's query writes it (eventsQuery).
var warnTerm = fmt.Sprintf("level >= %d", LevelWarn)

// LevelName is a level's name as MASSIMO_LOG_LEVEL and the API write it.
func LevelName(level int) string {
	switch {
	case level < LevelInfo:
		return "debug"
	case level < LevelWarn:
		return "info"
	case level < LevelError:
		return "warn"
	}
	return "error"
}

// ParseLevel reads a level's name, in any case.
func ParseLevel(name string) (int, bool) {
	switch strings.ToLower(name) {
	case "debug":
		return LevelDebug, true
	case "info":
		return LevelInfo, true
	case "warn", "warning":
		return LevelWarn, true
	case "error":
		return LevelError, true
	}
	return 0, false
}

// The visibilities of a row: read for what a user with read sees, audit
// for the rows only a user with audit sees (migration 0014).
const (
	VisibilityRead  = "read"
	VisibilityAudit = "audit"
)

// Event is one row of the log: a Cube's, or with CubeID 0 the server's.
type Event struct {
	ID     int64
	CubeID int64 // 0: the server's, cube_id NULL
	Time   time.Time
	Kind   string
	Source string // device, cube, system or config
	Level  int    // LevelDebug … LevelError
	Device string // a radio address, "" for an event of no device
	Serial string // the device's serial number, or the Cube's for its own lines
	// EffectiveUserID is the user whose rights it was started with, 0 for
	// nobody; RealUserID who started it, the same user but where an
	// integration acted for a user linked to its own (migration 0024),
	// EffectiveUserID where 0.
	EffectiveUserID int64
	RealUserID      int64
	Data            json.RawMessage
	// CommandID is the command the row belongs to, 0 for none; the
	// prune of the command clears it.
	CommandID int64
	// RoomID is the room the row belongs to, the rooms.id of the device's
	// room when the event was emitted, or of the room itself for a room's
	// own event; 0 for none (migration 0300).
	RoomID int64
	// DeviceID is the device's life the row belongs to, the devices.id;
	// 0 for none (migration 0400).
	DeviceID int64
	// UnitID is the unit the row belongs to, the units.id; 0 for none
	// (migration 0500).
	UnitID int64
	// Visibility is VisibilityRead or VisibilityAudit; "" is read.
	Visibility string
	// ReadRoomID is the room a row of a windowed page is read by, which is
	// RoomID but for a row written during a move (S3: effectiveRoom); 0 for
	// none, and on any page without windows.
	ReadRoomID int64
	// SetBy is who or what changed a setpoint, on the row of a setpoint
	// change alone; "" for any other row (migration 0300).
	SetBy string
	// SettledByID is the line that settled a warning or an error, its own
	// id where it ended by its time, 0 where it is open or no alert
	// (settle.go). The store sets it.
	SettledByID int64
	// Ref, where set, is filled with the row's id once it is written.
	Ref *LogRef
	// Like, where set, is a row written before: its id is added to the
	// summary of Data as "like", where the writer has it.
	Like *LogRef
}

// LogRef is the id of a row of the log that may not be written yet: the
// writer gives the id, so that a later row can name the row (AP
// ProxyLimits, Block 1). A nil LogRef, and one of a row dropped, has
// none.
type LogRef struct{ id atomic.Int64 }

// ID is the row's id, 0 where it has none.
func (r *LogRef) ID() int64 {
	if r == nil {
		return 0
	}
	return r.id.Load()
}

// Set gives the row its id.
func (r *LogRef) Set(id int64) { r.id.Store(id) }

// withLike is data with id as its summary's "like"; data as it is where
// it cannot be read.
func withLike(data json.RawMessage, id int64) json.RawMessage {
	var ev, summary map[string]json.RawMessage
	if json.Unmarshal(data, &ev) != nil || (ev["summary"] != nil && json.Unmarshal(ev["summary"], &summary) != nil) {
		return data
	}
	if summary == nil {
		summary = map[string]json.RawMessage{}
	}
	summary["like"] = json.RawMessage(strconv.FormatInt(id, 10))
	ev["summary"], _ = json.Marshal(summary)
	out, err := json.Marshal(ev)
	if err != nil {
		return data
	}
	return out
}

// EventQuery selects a page of a Cube's events, or of several Cubes'
// (CubeIDs), and with Server the server's as well: those after an id,
// before an id or a time and at or after a time, of a kind, a source, a
// device, a serial, a room, a user and a command, the setpoint changes
// alone, at and above a level, of the
// read visibility and with Audit of the audit's too, at most Limit
// (MaxEventsPage): the newest of them, or with Forward the oldest.
type EventQuery struct {
	CubeID int64
	// CubeIDs, where given, are the Cubes whose rows the page holds, in
	// place of CubeID: one walk each, merged by id.
	CubeIDs []int64
	Server  bool  // the server's events too (cube_id NULL)
	AfterID int64 // 0: no bound; else the events whose id is above it
	// Forward walks from the oldest row the bounds let in, oldest first,
	// for a page after a cursor (AfterID); without it the walk is from
	// the newest, newest first.
	Forward   bool
	BeforeID  int64     // 0: no bound
	Before    time.Time // zero: no bound
	Since     time.Time // zero: no bound; the events at or after it
	Kind      string    // "": every kind
	Source    string    // "": every source
	Device    string    // "": every device; a radio address, which no index serves
	Serial    string    // "": every device; a serial number
	UserID    int64     // 0: anyone's and no one's; else the rows of its effective or real user
	CommandID int64     // 0: any command's and none's
	MinLevel  *int      // nil: every level
	Audit     bool      // the rows of the audit visibility too
	// Windows, where not nil, hold the page to the rows of a room within
	// one of its windows, a row of a move read by the room it left
	// (windowTerm; AP Apartments v1.5, Block 12): a scoped user's log, with
	// no server row. An empty list is no row at all, nil no limit.
	Windows []LogWindow
	// SetpointUsers, with Windows and a CommandID, are the users whose
	// setpoint changes the command finds: another user's or a proxy's, which
	// a scoped reader reads as "other" without a command id, is found by
	// neither (AP Apartments v1.6, Block 19 item 2).
	SetpointUsers []int64
	// AuditKinds, without Audit, are the kinds whose rows of the audit
	// visibility are read all the same.
	AuditKinds []string
	// Units, where not nil, judges the rows of heating units by the units
	// the caller sees instead of by their visibility (UnitRows). Without it
	// they are rows like any other, which are stored as the audit's: every
	// reader of the log that answers a caller gives it.
	Units *UnitRows
	Open  bool // the warnings and errors that nothing has settled alone
	Limit int
	// byReal makes a walk of UserID's rows by their real user alone
	// (Events).
	byReal bool
	// upTo is the newest row a walk reads, the page's bound (pageBound);
	// 0 for none.
	upTo int64

	RoomID int64 // 0: any room's and none's; else a room's rows (rooms.id)
	// Setpoints keeps the setpoint changes alone, the rows with a SetBy.
	// NoProgram leaves out the week programme's ("program", and "linked",
	// another device's passed on), and with or without Setpoints every row
	// that is no setpoint change.
	Setpoints bool
	NoProgram bool
}

// eventWriter is the state of the writer goroutine.
type eventWriter struct {
	// queue holds pointers: its room is taken as the store opens, and an
	// event is some 200 bytes, so eventBuffer of them would take nearly a
	// megabyte a store. The tests' runner keeps the stores of a package's
	// finished tests until its end, which a 32-bit process has no room for.
	queue chan *Event
	flush chan chan error
	prune chan struct{}
	// pruneCommands asks for a prune of the finished commands
	// (PruneCommandsSoon).
	pruneCommands chan struct{}

	mu   sync.Mutex
	done chan struct{} // closed when the running writer stops; nil without one

	written, dropped, flushes atomic.Int64

	warnMu   sync.Mutex
	lastWarn map[string]time.Time
}

func (w *eventWriter) init() {
	w.queue = make(chan *Event, eventBuffer)
	w.flush = make(chan chan error)
	w.prune = make(chan struct{}, 1)
	w.pruneCommands = make(chan struct{}, 1)
	w.lastWarn = map[string]time.Time{}
}

// warn reports whether a warning of a kind is due: once a minute.
func (s *Store) warn(kind string) bool {
	w := &s.ev
	w.warnMu.Lock()
	defer w.warnMu.Unlock()
	now := time.Now()
	if now.Sub(w.lastWarn[kind]) < warnEvery {
		return false
	}
	w.lastWarn[kind] = now
	return true
}

// AddEvent hands an event to the writer and returns at once; one of
// CubeID 0 is the server's. An event with data that is not JSON is
// dropped, as is one the writer has no room for, or one for a store
// opened read-only; a drop is counted (EventStats) and warned of once a
// minute.
func (s *Store) AddEvent(e Event) {
	if len(e.Data) == 0 || !json.Valid(e.Data) {
		s.log.Debug("store: event dropped: no JSON", "kind", e.Kind)
		s.ev.dropped.Add(1)
		return
	}
	if err := s.writable(); err != nil {
		s.ev.dropped.Add(1)
		if s.warn("readonly") {
			s.log.Error("store: event dropped", "error", err)
		}
		return
	}
	select {
	case s.ev.queue <- &e:
	default:
		n := s.ev.dropped.Add(1)
		if s.warn("full") {
			s.log.Warn("store: events dropped, the writer is behind", "dropped", n)
		}
	}
}

// EventStats returns how many events were written, how many dropped, and
// in how many transactions.
func (s *Store) EventStats() (written, dropped, flushes int64) {
	return s.ev.written.Load(), s.ev.dropped.Load(), s.ev.flushes.Load()
}

// StartEvents starts the writer, which writes the events AddEvent hands
// over and prunes them, until ctx ends, then writes what is pending. It
// returns the channel that is closed once the writer has stopped, and the
// writer is registered before it returns: from then on FlushEvents waits
// for it, where it returned at once while the writer's goroutine had not
// run yet. One runs at a time, and a store opened read-only has none; in
// either case (the second is logged) the channel it returns is closed.
func (s *Store) StartEvents(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	if s.readOnly {
		close(done)
		return done
	}
	w := &s.ev
	w.mu.Lock()
	if w.done != nil {
		w.mu.Unlock()
		s.log.Error("store: an events writer runs already")
		close(done)
		return done
	}
	w.done = done
	w.mu.Unlock()
	go s.runEvents(ctx, done)
	return done
}

// RunEvents is StartEvents that returns once the writer has stopped.
func (s *Store) RunEvents(ctx context.Context) { <-s.StartEvents(ctx) }

// runEvents is the writer, registered as w.done by StartEvents; it closes
// done as it stops.
func (s *Store) runEvents(ctx context.Context, done chan struct{}) {
	w := &s.ev
	defer func() {
		w.mu.Lock()
		w.done = nil
		w.mu.Unlock()
		close(done)
	}()

	var batch []Event
	var timer *time.Timer
	var due <-chan time.Time
	write := func() error {
		if timer != nil {
			timer.Stop()
			timer, due = nil, nil
		}
		if len(batch) == 0 {
			return nil
		}
		// a row refused is dropped and logged: the others are readable
		_, err := s.insertEvents(context.WithoutCancel(ctx), batch)
		batch = batch[:0]
		return err
	}
	drain := func() {
		for {
			select {
			case e := <-w.queue:
				batch = append(batch, *e)
			default:
				return
			}
		}
	}
	// Between two chunks of a prune the writer goes on with its work: it
	// answers a flush, writes what is due, and ends the prune once ctx is
	// done, so that neither a read nor a shutdown waits for all of it.
	between := func() bool {
		drain()
		select {
		case reply := <-w.flush:
			reply <- write()
		case <-due:
			write()
		default:
			if len(batch) >= flushAt {
				write()
			} else if len(batch) > 0 && due == nil {
				timer = time.NewTimer(flushAfter)
				due = timer.C
			}
		}
		return ctx.Err() == nil
	}
	prune := func() {
		if err := s.settleEnded(context.WithoutCancel(ctx), s.now(), between); err != nil && s.warn("settle ended") {
			s.log.Error("store: the alerts that ended not marked", "error", err)
		}
		if ctx.Err() != nil {
			return
		}
		if _, err := s.pruneEvents(context.WithoutCancel(ctx), s.now(), between); err != nil && s.warn("prune") {
			s.log.Error("store: events not pruned", "error", err)
		}
		if ctx.Err() != nil {
			return
		}
		if _, err := s.pruneAudit(context.WithoutCancel(ctx), s.now(), between); err != nil && s.warn("prune audit") {
			s.log.Error("store: audit not pruned", "error", err)
		}
	}
	prune()
	ticker := time.NewTicker(pruneEvery)
	defer ticker.Stop()
	for {
		select {
		case e := <-w.queue:
			batch = append(batch, *e)
			if len(batch) >= flushAt {
				write()
			} else if due == nil {
				timer = time.NewTimer(flushAfter)
				due = timer.C
			}
		case <-due:
			write()
		case reply := <-w.flush:
			drain()
			reply <- write()
		case <-w.prune:
			drain()
			write()
			prune()
		case <-w.pruneCommands:
			drain()
			write()
			if _, err := s.pruneCommandChunks(context.WithoutCancel(ctx), s.now(), between); err != nil && s.warn("prune commands") {
				s.log.Error("store: finished commands not pruned; the next write prunes them", "error", err)
			}
		case <-ticker.C:
			drain()
			write()
			prune()
		case <-ctx.Done():
			drain()
			write()
			return
		}
	}
}

// writeEvents writes a batch in one transaction (insertEvents); the
// error is the batch's, or the first row's the store refused.
func (s *Store) writeEvents(ctx context.Context, batch []Event) error {
	refused, err := s.insertEvents(ctx, batch)
	return cmp.Or(err, refused)
}

// insertEvents writes a batch in one transaction. A row that names a
// command, a user, a room, a device or a unit a restore removed while it waited
// is kept without that reference (clearGone; AP Apartments v1.5, D68-B).
// A row the store still refuses for what it holds (refusedRow), such as
// one of a removed Cube, is dropped alone, as AddEvent drops one without
// JSON: refused is the first such row's error, and the rest of the batch
// is written. Any other failure, err, drops the batch. Either drop is
// counted and logged once a minute. With a Settler, each line settles in
// the same transaction what it settles (settleLine).
func (s *Store) insertEvents(ctx context.Context, batch []Event) (refused, err error) {
	var bad Event // the first row refused
	n := 0        // the rows refused
	kept := 0     // the rows kept without a reference
	err = func() error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		stmt, err := tx.PrepareContext(ctx, insertEvent)
		if err != nil {
			return err
		}
		defer stmt.Close()
		by := s.settler()
		var open map[openGroup]bool
		if by != nil {
			if open, err = s.openKinds(ctx, tx); err != nil {
				return err
			}
		}
		// The ids of the batch's rows that are referred to, given to their
		// refs once the batch is committed.
		ids := map[*LogRef]int64{}
		insert := func(e *Event) error {
			res, err := stmt.ExecContext(ctx, eventValues(*e)...)
			if err == nil {
				e.ID, err = res.LastInsertId()
			}
			return err
		}
		for _, e := range batch {
			e = s.eventDefaults(e)
			if e.Like != nil {
				id, ok := ids[e.Like]
				if !ok {
					id = e.Like.ID()
				}
				if id != 0 {
					e.Data = withLike(e.Data, id)
				}
			}
			given := e
			err := insert(&e)
			cleared := false
			if foreignKeyFailed(err) {
				var lookErr error
				if cleared, lookErr = clearGone(ctx, tx, &e); lookErr != nil {
					return lookErr
				}
				if cleared {
					err = insert(&e)
				}
			}
			switch {
			case err == nil:
				if cleared {
					kept++
				}
				if e.Ref != nil {
					ids[e.Ref] = e.ID
				}
				if by == nil {
					continue
				}
				if err := s.settleLine(ctx, tx, by, e, open); err != nil {
					return err
				}
			case refusedRow(err):
				if n++; refused == nil {
					bad, refused = given, fmt.Errorf("store: events: %w", err)
				}
			default:
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		for ref, id := range ids {
			ref.Set(id)
		}
		return nil
	}()
	if err != nil {
		s.forgetOpenKinds()
		s.ev.dropped.Add(int64(len(batch)))
		if s.warn("write") {
			s.log.Error("store: events not written", "events", len(batch), "error", err)
		}
		return nil, fmt.Errorf("store: events: %w", err)
	}
	if kept > 0 {
		s.log.Info("store: events kept without a reference to a removed row", "events", kept)
	}
	if n > 0 {
		s.ev.dropped.Add(int64(n))
		if s.warn("refused") {
			s.log.Warn("store: events dropped, the store refused their rows", "events", n, "kind", bad.Kind, "cube_id", bad.CubeID,
				"user_id", bad.EffectiveUserID, "command_id", bad.CommandID, "error", refused)
		}
	}
	s.ev.written.Add(int64(len(batch) - n))
	s.ev.flushes.Add(1)
	return refused, nil
}

// clearGone clears the references of e, a row a foreign key refused, to
// rows the store no longer holds, and reports whether the row is to be
// inserted again. The command, the room, the device and the unit are cleared
// each alone. The users are cleared both where one of them is gone, and the
// row's data says "user_lost": a NULL real user reads as the effective
// one (server.rowUsers), so clearing one alone would name the other as
// who did it, and no user at all reads as the server's own act. A row
// whose data is no object to mark is not inserted again. The Cube is never
// cleared: a row of a removed Cube is refused again and dropped, as that
// Cube's written lines went with it.
func clearGone(ctx context.Context, tx *sql.Tx, e *Event) (bool, error) {
	var effective, byReal, command, room, device, unit bool
	err := tx.QueryRowContext(ctx, `SELECT
		?1 = 0 OR EXISTS (SELECT 1 FROM users WHERE id = ?1),
		?2 = 0 OR EXISTS (SELECT 1 FROM users WHERE id = ?2),
		?3 = 0 OR EXISTS (SELECT 1 FROM commands WHERE id = ?3),
		?4 = 0 OR EXISTS (SELECT 1 FROM rooms WHERE id = ?4),
		?5 = 0 OR EXISTS (SELECT 1 FROM devices WHERE id = ?5),
		?6 = 0 OR EXISTS (SELECT 1 FROM units WHERE id = ?6)`,
		e.EffectiveUserID, e.RealUserID, e.CommandID, e.RoomID, e.DeviceID, e.UnitID).
		Scan(&effective, &byReal, &command, &room, &device, &unit)
	if err != nil || effective && byReal && command && room && device && unit {
		return false, err
	}
	if !effective || !byReal {
		var data map[string]json.RawMessage
		if json.Unmarshal(e.Data, &data) != nil || data == nil {
			return false, nil
		}
		data["user_lost"] = json.RawMessage("true")
		if e.Data, err = json.Marshal(data); err != nil {
			return false, err
		}
		e.EffectiveUserID, e.RealUserID = 0, 0
	}
	if !command {
		e.CommandID = 0
	}
	if !room {
		e.RoomID = 0
	}
	if !device {
		e.DeviceID = 0
	}
	if !unit {
		e.UnitID = 0
	}
	return true, nil
}

// refusedRow reports whether err is a constraint of the log that a row
// broke, a reference to a row the store no longer holds among them:
// SQLite then undoes that insert alone, and the transaction goes on.
func refusedRow(err error) bool {
	var coded interface{ Code() int }
	return errors.As(err, &coded) && coded.Code()&0xff == sqliteConstraint
}

// foreignKeyFailed reports whether err is a row refused for a reference
// to a row the store does not hold.
func foreignKeyFailed(err error) bool {
	var coded interface{ Code() int }
	return errors.As(err, &coded) && coded.Code() == sqliteConstraintForeignKey
}

// SQLite's result codes SQLITE_CONSTRAINT, the primary one, and
// SQLITE_CONSTRAINT_FOREIGNKEY, an extended one.
const (
	sqliteConstraint           = 19
	sqliteConstraintForeignKey = 787
)

// insertEvent inserts one row of the log, with eventValues.
const insertEvent = `INSERT INTO log (uuid, cube_id, time, kind, source, level, device, serial, effective_user_id, real_user_id, data, command_id, visibility, room_id, device_id, unit_id, set_by)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

// eventDefaults is e as it is written: its time, visibility and real user
// filled where not given.
func (s *Store) eventDefaults(e Event) Event {
	if e.Time.IsZero() {
		e.Time = s.now()
	}
	if e.Visibility == "" {
		e.Visibility = VisibilityRead
	}
	if e.RealUserID == 0 {
		e.RealUserID = e.EffectiveUserID
	}
	return e
}

// eventValues are the values of insertEvent for e, with a new uuid.
func eventValues(e Event) []any {
	return []any{newUUID(), nullID(e.CubeID), formatTime(e.Time), e.Kind, e.Source, e.Level, e.Device, e.Serial,
		nullID(e.EffectiveUserID), nullID(e.RealUserID), string(e.Data), nullID(e.CommandID), e.Visibility, nullID(e.RoomID), nullID(e.DeviceID), nullID(e.UnitID),
		sql.NullString{String: e.SetBy, Valid: e.SetBy != ""}}
}

// writeEvent writes one event by q, the transaction of the change it is of;
// its Ref, where set, gets the row's id at once, committed or not.
func (s *Store) writeEvent(ctx context.Context, q execer, e Event) error {
	if len(e.Data) == 0 || !json.Valid(e.Data) {
		return errors.New("store: an event without JSON")
	}
	res, err := q.ExecContext(ctx, insertEvent, eventValues(s.eventDefaults(e))...)
	if err != nil {
		return fmt.Errorf("store: events: %w", err)
	}
	if e.Ref != nil {
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("store: events: %w", err)
		}
		e.Ref.Set(id)
	}
	return nil
}

// InsertEvent writes one event at once, without the writer: for a
// process that runs none, the command line's massimo user.
func (s *Store) InsertEvent(ctx context.Context, e Event) error {
	if len(e.Data) == 0 || !json.Valid(e.Data) {
		return errors.New("store: an event without JSON")
	}
	if err := s.writable(); err != nil {
		return err
	}
	return s.writeEvents(ctx, []Event{e})
}

// FlushEvents asks the writer to write what is pending and waits until
// it is readable; without a writer it returns at once, and it gives up
// after eventsQuiet, the handover to the writer included.
func (s *Store) FlushEvents(ctx context.Context) error {
	w := &s.ev
	w.mu.Lock()
	done := w.done
	w.mu.Unlock()
	if done == nil {
		return nil
	}
	quiet := time.NewTimer(eventsQuiet)
	defer quiet.Stop()
	reply := make(chan error, 1)
	select {
	case w.flush <- reply:
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-quiet.C:
		return errors.New("store: the events writer did not answer")
	}
	select {
	case err := <-reply:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-quiet.C:
		return errors.New("store: the events writer did not answer")
	}
}

// PruneEventsSoon asks the writer to prune now, after a change of
// log.keep_days.
func (s *Store) PruneEventsSoon() {
	select {
	case s.ev.prune <- struct{}{}:
	default: // one is pending already
	}
}

// LogKeepDays returns the events' retention in days; 0 keeps them.
func (s *Store) LogKeepDays(ctx context.Context) (int, error) {
	n, ok, err := s.SettingInt(ctx, LogKeepDaysKey)
	if err != nil {
		return 0, err
	}
	if !ok {
		return DefaultLogKeepDays, nil
	}
	return n, nil
}

// PruneEvents removes the events older than log.keep_days before now,
// per Cube and then the server's, in chunks, and returns how many it
// removed. It keeps the log's newest row, of any Cube or the server's,
// whatever its age (AP LogEdges, D5-A): log.id has no AUTOINCREMENT, so
// SQLite gives a new row the highest id plus one, and a log the prune
// emptied would give its ids out again. With the newest row kept, the
// highest id never falls; each chunk reads it anew, and the row kept
// goes at a later chunk or prune, once a newer one is written.
//
// With a Settler it spares the open rows a person settles, however old
// (AP AlertsStored, D8-A), but those of Settler.ByAge (D9-A), and it waits until BackfillSettled is through:
// it would take a line of before the backfill has read what it settles,
// and the row would stay open for good.
func (s *Store) PruneEvents(ctx context.Context, now time.Time) (int, error) {
	return s.pruneEvents(ctx, now, nil)
}

// pruneEvents is PruneEvents with between, when given, run after each
// chunk that removed rows; the prune stops where it returns false.
func (s *Store) pruneEvents(ctx context.Context, now time.Time, between func() bool) (_ int, err error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	// after the rows, the deleted units they named last
	defer func() {
		if err == nil {
			_, err = s.PruneUnits(ctx)
		}
	}()
	days, err := s.LogKeepDays(ctx)
	if err != nil || days <= 0 {
		return 0, err
	}
	by := s.settler()
	if by != nil && !s.AlertsSettled() {
		return 0, nil
	}
	cutoff := formatTime(now.Add(-time.Duration(days) * 24 * time.Hour))
	cubes, err := readCubeIDs(ctx, s.db)
	if err != nil {
		return 0, fmt.Errorf("store: prune events: %w", err)
	}
	cubes = append(cubes, 0) // the server's, cube_id NULL
	removed, stopped := 0, false
cubes:
	for _, cube := range cubes {
		for from := ""; ; {
			query, args := pruneWalk(cube, from, cutoff, by)
			n, last, err := pruneOnce(ctx, s.db, query, args...)
			if err != nil {
				return removed, fmt.Errorf("store: prune events: %w", err)
			}
			from = max(from, last)
			removed += n
			if pruneStep != nil {
				pruneStep()
			}
			if n == 0 {
				break
			}
			if between != nil && !between() {
				stopped = true
				break cubes
			}
		}
	}
	if removed > 0 || stopped {
		s.log.Info("events pruned", "removed", removed, "keep_days", days, "stopped", stopped)
	}
	if removed > 0 {
		s.logPruned(removed, days, now)
	}
	return removed, nil
}

// logPruned writes the prune's own line, an event of the server's
// (source system) as the server's log.go writes them (AP Logging v1.1,
// Block 5): the store prunes by itself, without a request.
func (s *Store) logPruned(removed, days int, now time.Time) {
	data, _ := json.Marshal(map[string]any{"kind": "log_pruned", "source": "system", "level": "info",
		"summary": map[string]any{"removed": removed, "keep_days": days}, "time": now})
	s.AddEvent(Event{Kind: "log_pruned", Source: "system", Level: LevelInfo, Time: now, Data: data})
}

// readCubeIDs lists the store's Cubes by id.
func readCubeIDs(ctx context.Context, db rowsQueryer) ([]int64, error) {
	rows, err := db.QueryContext(ctx, `SELECT id FROM cubes ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// pruneWalk is the statement of a prune's chunk of a Cube's rows, the
// server's for cube 0: the rows before the cutoff in the order of their
// times by log_cube_time, but the log's newest row (PruneEvents), whose
// max(id) SQLite reads at the table's end, and with a Settler the open
// rows it spares. It begins at from, the time of the last row the chunk
// before took, so that the prune walks over the rows it spares once, and
// not once a chunk; it returns the times of the rows it took.
func pruneWalk(cube int64, from, cutoff string, by *Settler) (string, []any) {
	spare, args := "", cubeArgs(cube, from, cutoff)
	if by != nil {
		taken := append(slices.Clone(by.NotByHand), by.ByAge...)
		spare = ` AND NOT (` + openTerm + ` AND kind NOT IN (` + marks(len(taken)) + `))`
		args = append(args, texts(taken)...)
	}
	return `DELETE FROM log WHERE id IN (SELECT id FROM log INDEXED BY log_cube_time WHERE ` + cubeTerm(cube) + ` AND time >= ? AND time < ?
		AND id < (SELECT max(id) FROM log)` + spare + ` ORDER BY time LIMIT ?) RETURNING time`, append(args, pruneChunk)
}

// pruneOnce runs a chunk of pruneWalk: how many rows it took, and the
// newest time of one.
func pruneOnce(ctx context.Context, db rowsQueryer, query string, args ...any) (n int, last string, err error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, "", err
	}
	defer rows.Close()
	for ; rows.Next(); n++ {
		var at string
		if err := rows.Scan(&at); err != nil {
			return n, last, err
		}
		last = max(last, at)
	}
	return n, last, rows.Err()
}

// cubeTerm is the term of a Cube's rows, the server's for cube 0;
// cubeArgs puts the Cube's id, where the term binds one, before args.
func cubeTerm(cube int64) string {
	if cube == 0 {
		return "cube_id IS NULL"
	}
	return "cube_id = ?"
}

func cubeArgs(cube int64, args ...any) []any {
	if cube == 0 {
		return args
	}
	return append([]any{cube}, args...)
}

// ErrBeyondNewest is a page forward whose cursor (EventQuery.AfterID) is
// beyond the log's newest row: an id the log never gave out, or gave out
// before a restore from an older copy, which gives it out again. The
// prune makes none, since it keeps the newest row (PruneEvents).
var ErrBeyondNewest = errors.New("store: the cursor is beyond the log's newest row")

// Events returns a page of a Cube's events, or of the Cubes of
// q.CubeIDs, and with q.Server the server's as well, newest first: at
// most q.Limit (MaxEventsPage, 1 at least) after q.AfterID, before
// q.BeforeID and q.Before and not before q.Since, of q.Kind, q.Source,
// q.Device, q.Serial and q.UserID, at and above q.MinLevel, where given;
// with q.Forward the oldest q.Limit of them, oldest first, and
// ErrBeyondNewest for a q.AfterID beyond the newest row. Each Cube's
// rows and the server's are a walk of their own in id order, merged:
// one query for all would sort them. The walks are statements of their
// own, between which the writer may commit; so that each sees the same
// rows, every walk of a page forward, of the open rows or of more than one walk stops at
// the newest row read before them (pageBound). A row at or below it is
// committed, since ids are given out in the order of the commits: a page
// leaves no row out below its last, and a page forward from its last
// row misses none. A caller that wants the events added so far in the
// page writes them first (FlushEvents).
func (s *Store) Events(ctx context.Context, q EventQuery) ([]Event, error) {
	limit := q.Limit
	if limit <= 0 || limit > MaxEventsPage {
		limit = MaxEventsPage
	}
	cubes, queries, bounded := pageWalks(q)
	if bounded {
		newest, err := s.NewestEventID(ctx)
		if err != nil {
			return nil, err
		}
		if q.Forward && q.AfterID > newest {
			return nil, ErrBeyondNewest
		}
		if newest == 0 {
			return []Event{}, nil // nothing at or below it
		}
		for i := range queries {
			queries[i] = pageBound(queries[i], newest)
		}
	}
	walks := make([][]Event, 0, len(cubes)*len(queries))
	for _, cube := range cubes {
		for _, wq := range queries {
			out, err := s.eventsWalk(ctx, wq, cube, limit)
			if err != nil {
				return nil, err
			}
			walks = append(walks, out)
		}
	}
	if len(walks) == 1 {
		return walks[0], nil
	}
	return mergeWalks(walks, limit, q.Forward), nil
}

// pageWalks are the walks of a page: the Cubes whose rows it reads, the
// server's as 0, each with each of the queries, and whether Events
// bounds them by the newest row (pageBound): a page forward, one of the
// open rows, whose groups are read before them, and one of
// more than one walk. A user's rows are two walks of each Cube's, each
// by its index (log_user, log_real_user): those made with its rights,
// and those it made acting as another user (an integration's user
// linked to one).
func pageWalks(q EventQuery) (cubes []int64, queries []EventQuery, bounded bool) {
	cubes = []int64{q.CubeID}
	if len(q.CubeIDs) > 0 {
		cubes = slices.Compact(slices.Sorted(slices.Values(q.CubeIDs)))
	}
	// the server's rows are no room's: a page of windows has none of them
	if q.Server && q.Windows == nil && !slices.Contains(cubes, 0) {
		cubes = append(cubes, 0)
	}
	queries = []EventQuery{q}
	if q.UserID != 0 {
		byReal := q
		byReal.byReal = true
		queries = append(queries, byReal)
	}
	return cubes, queries, q.Forward || q.Open || len(cubes)*len(queries) > 1
}

// pageBound is a walk's query bounded by the newest row read before the
// walks of its page (Events), 1 at least: no row above it, whatever the
// writer commits meanwhile.
func pageBound(q EventQuery, newest int64) EventQuery {
	q.upTo = newest
	return q
}

// mergeWalks merges walks, each newest first, into one page newest first
// of at most limit rows; with forward, walks and page oldest first.
func mergeWalks(walks [][]Event, limit int, forward bool) []Event {
	n := 0
	for _, w := range walks {
		n += len(w)
	}
	merged := make([]Event, 0, min(limit, n))
	at := make([]int, len(walks))
	for len(merged) < limit {
		next := -1
		for k, w := range walks {
			if at[k] < len(w) && (next < 0 || (w[at[k]].ID > walks[next][at[next]].ID) != forward) {
				next = k
			}
		}
		if next < 0 {
			break
		}
		merged, at[next] = append(merged, walks[next][at[next]]), at[next]+1
	}
	return merged
}

// lastStateQuery is the state rows of one device of a Cube, newest first:
// a walk of log_cube_serial from its end (+kind, so that SQLite does not
// take log_cube_kind and read every state row of the Cube).
const lastStateQuery = `SELECT data FROM log WHERE cube_id = ? AND serial = ? AND +kind = 'state' ORDER BY id DESC`

// LastStates returns, per serial number of serials, the data of the
// Cube's newest state row of that device with a valid state; a serial
// without one has no entry. One indexed read each, which stops at that
// row, so that its cost does not grow with the log.
func (s *Store) LastStates(ctx context.Context, cubeID int64, serials []string) (map[string]json.RawMessage, error) {
	if err := s.FlushEvents(ctx); err != nil {
		return nil, err
	}
	out := map[string]json.RawMessage{}
	for _, serial := range serials {
		data, err := s.lastState(ctx, cubeID, serial)
		if err != nil {
			return nil, fmt.Errorf("store: last states: %w", err)
		}
		if data != nil {
			out[serial] = data
		}
	}
	return out, nil
}

// lastState is LastStates of one device, nil for none. What the data
// holds is looked at here and not in the query, which filters on no
// content (TestNoFilterOnContent).
func (s *Store) lastState(ctx context.Context, cubeID int64, serial string) (json.RawMessage, error) {
	rows, err := s.db.QueryContext(ctx, lastStateQuery, cubeID, serial)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var data string
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		if holdsState(data) {
			return json.RawMessage(data), nil
		}
	}
	return nil, rows.Err()
}

// holdsState reports whether a state row's data holds a valid state: one
// with a mode. Data that is no JSON holds none.
func holdsState(data string) bool {
	var row struct {
		State struct {
			State struct {
				Mode *string `json:"mode"`
			} `json:"state"`
		} `json:"state"`
	}
	return json.Unmarshal([]byte(data), &row) == nil && row.State.State.Mode != nil
}

// eventsWalk reads one walk of a page: the rows of cube, the server's
// for 0, newest first, or oldest first with q.Forward.
func (s *Store) eventsWalk(ctx context.Context, q EventQuery, cube int64, limit int) ([]Event, error) {
	if q.Open {
		return s.openWalk(ctx, q, cube, limit)
	}
	query, args := eventsQuery(q, cube, limit)
	out, err := readEvents(ctx, s.db, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: events: %w", err)
	}
	return out, nil
}

// openWalk is eventsWalk of the open rows alone: of the groups that q
// takes, whatever is open of the others.
func (s *Store) openWalk(ctx context.Context, q EventQuery, cube int64, limit int) ([]Event, error) {
	groups, err := readOpenGroups(ctx, s.db, cube, func(g openGroup) bool {
		return (q.Kind == "" || g.kind == q.Kind) && (q.MinLevel == nil || g.level >= *q.MinLevel) &&
			(q.Audit || g.visibility == VisibilityRead || slices.Contains(q.AuditKinds, g.kind) ||
				// its rows are judged one by one (openQuery, unitTerm)
				q.Units != nil && slices.Contains(q.Units.Kinds, g.kind))
	})
	if err == nil && len(groups) == 0 {
		return []Event{}, nil
	}
	var out []Event
	if err == nil {
		query, args := openQuery(q, cube, groups, limit)
		out, err = readEvents(ctx, s.db, query, args...)
	}
	if err != nil {
		return nil, fmt.Errorf("store: open events: %w", err)
	}
	return out, nil
}

// openQuery is eventsQuery of the open rows of groups, whose kind, level
// and visibility q takes. Its ids alone bound a walk of log_open: with
// Since, Before, Source, Serial or UserID it goes through a group's open
// rows until the page is full, all of them where few match, so that no
// caller may count on such a read past a flood of open rows.
func openQuery(q EventQuery, cube int64, groups []openGroup, limit int) (string, []any) {
	var where []string
	var args []any
	add := func(term string, value any) { where, args = append(where, term), append(args, value) }
	if q.AfterID > 0 {
		add("id > ?", q.AfterID)
	}
	if q.BeforeID > 0 {
		add("id < ?", q.BeforeID)
	}
	if q.upTo > 0 {
		add("id <= ?", q.upTo)
	}
	if !q.Before.IsZero() {
		add("time < ?", formatTime(q.Before))
	}
	if !q.Since.IsZero() {
		add("time >= ?", formatTime(q.Since))
	}
	more, values := rowTerms(q, cube)
	where, args = append(where, more...), append(args, values...)
	if q.Units != nil {
		// The visibility of the rows that are no unit's was the groups'.
		term, a := unitTerm(q, "", nil)
		where, args = append(where, term), append(args, a...)
	}
	term, order := "", "DESC"
	if len(where) > 0 {
		term = " AND " + strings.Join(where, " AND ")
	}
	if q.Forward {
		order = "ASC"
	}
	columns := eventColumns
	if q.Windows != nil {
		columns = eventColumnsRead + effectiveRoom
	}
	return openRowsQuery(columns, cube, groups, term, args, order, limit)
}

// eventColumnsRead are the columns of a SELECT that readEvents scans, but
// the last, the room a row is read by: a page of windows gives it
// (effectiveRoom), every other read none (eventColumns).
const eventColumnsRead = `id, cube_id, time, kind, source, level, device, serial, effective_user_id, real_user_id, data, command_id, visibility, room_id, set_by, settled_by_id,
	coalesce((SELECT p.merged_into FROM devices p WHERE p.id = log.device_id), device_id), unit_id, `

const eventColumns = eventColumnsRead + `NULL`

// settleColumns are eventColumns for the settling's own reads, which ask
// no life's merge and so read no devices row.
const settleColumns = `id, cube_id, time, kind, source, level, device, serial, effective_user_id, real_user_id, data, command_id, visibility, room_id, set_by, settled_by_id, device_id, unit_id, NULL`

type rowsQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// readEvents reads the rows of a SELECT of eventColumns, to its end.
func readEvents(ctx context.Context, db rowsQueryer, query string, args ...any) ([]Event, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		var cubeID, userID, realID, commandID, roomID, settledBy, deviceID, unitID, readRoom sql.NullInt64
		var at, setBy sql.NullString
		var data string
		if err := rows.Scan(&e.ID, &cubeID, &at, &e.Kind, &e.Source, &e.Level, &e.Device, &e.Serial, &userID, &realID, &data, &commandID, &e.Visibility, &roomID, &setBy, &settledBy, &deviceID, &unitID, &readRoom); err != nil {
			return nil, err
		}
		e.CubeID, e.EffectiveUserID, e.RealUserID, e.CommandID, e.SettledByID = cubeID.Int64, userID.Int64, realID.Int64, commandID.Int64, settledBy.Int64
		e.RoomID, e.DeviceID, e.ReadRoomID = roomID.Int64, deviceID.Int64, readRoom.Int64
		e.UnitID = unitID.Int64
		e.SetBy = setBy.String
		e.Time, e.Data = parseTime(at), json.RawMessage(data)
		out = append(out, e)
	}
	return out, rows.Err()
}

// eventsQuery is the SELECT of one walk of a page, the rows of cube (the
// server's for 0) with only the terms q gives, every value bound, so
// that SQLite walks one index in id order from the end, or with
// q.Forward from the start, instead of sorting all of the Cube's rows:
// each index carries the rowid after its columns, so an id bound, after
// or before, is a range of the same walk. A time bound becomes an id
// bound first, the newest id before that time or the oldest at or after
// it, and stays a filter without its index (+time), which keeps the id
// order; the level is such a filter always, a range having no index.
// A page at warn or above adds the literal level >= 4, the WHERE of the
// partial index of the warnings and errors (migration 0011): SQLite
// takes a partial index only for terms that imply its WHERE, and cannot
// tell that of a bound value. The page then reads those rows alone
// instead of every row of the Cube. A page of the open rows alone is
// openQuery's.
func eventsQuery(q EventQuery, cube int64, limit int) (string, []any) {
	// A page of windows reads the id range between the earliest start and
	// the latest end of the windows of its Cube, as it reads Since and
	// Before, and the windows themselves are a filter (windowTerm): the
	// walk keeps its own index and the id order (AP Apartments v1.5,
	// Block 12).
	var ws []LogWindow
	if q.Windows != nil {
		ws = windowsOfCube(q.Windows, cube)
		from, to := windowsBounds(ws)
		if from.After(q.Since) {
			q.Since = from
		}
		if !to.IsZero() && (q.Before.IsZero() || to.Before(q.Before)) {
			q.Before = to
		}
	}
	where, args := []string{cubeTerm(cube)}, cubeArgs(cube)
	// The rows of one room of a page of windows are looked up by id
	// (roomRows): the time bounds are then a filter alone, their id bounds
	// a scan of the Cube's whole time range for nothing.
	byRoom := q.Windows != nil && q.RoomID != 0 && q.CommandID == 0
	if q.AfterID > 0 {
		where, args = append(where, "id > ?"), append(args, q.AfterID)
	}
	if q.BeforeID > 0 {
		where, args = append(where, "id < ?"), append(args, q.BeforeID)
	}
	if q.upTo > 0 {
		// A filter (+id), not a range of the walk's index: SQLite would
		// take the range for selective and walk the Cube's rows by
		// log_cube in place of a kind's or a source's index. Few rows lie
		// above it, those committed since the page began.
		where, args = append(where, "+id <= ?"), append(args, q.upTo)
	}
	if !q.Before.IsZero() {
		at := formatTime(q.Before)
		if !byRoom {
			where = append(where, "id <= (SELECT max(id) FROM log INDEXED BY log_cube_time WHERE "+cubeTerm(cube)+" AND time < ?)")
			args = append(args, cubeArgs(cube, at)...)
		}
		where, args = append(where, "+time < ?"), append(args, at)
	}
	if !q.Since.IsZero() {
		at := formatTime(q.Since)
		if !byRoom {
			where = append(where, "id >= (SELECT min(id) FROM log INDEXED BY log_cube_time WHERE "+cubeTerm(cube)+" AND time >= ?)")
			args = append(args, cubeArgs(cube, at)...)
		}
		where, args = append(where, "+time >= ?"), append(args, at)
	}
	if q.Kind != "" {
		where, args = append(where, "kind = ?"), append(args, q.Kind)
	}
	more, values := rowTerms(q, cube)
	where, args = append(where, more...), append(args, values...)
	var read string // the term of the visibility, "" for every row
	var readArgs []any
	if !q.Audit {
		// A filter, as the level: few rows are the audit's.
		read = "+visibility = '" + VisibilityRead + "'"
		if len(q.AuditKinds) > 0 {
			read = "(" + read + " OR +kind IN (" + marks(len(q.AuditKinds)) + "))"
		}
		readArgs = texts(q.AuditKinds)
	}
	if q.Units != nil {
		term, a := unitTerm(q, read, readArgs)
		where, args = append(where, term), append(args, a...)
	} else if read != "" {
		where, args = append(where, read), append(args, readArgs...)
	}
	if q.MinLevel != nil {
		if *q.MinLevel >= LevelWarn {
			where = append(where, warnTerm)
		}
		where, args = append(where, "+level >= ?"), append(args, *q.MinLevel)
	}
	order := "DESC"
	if q.Forward {
		order = "ASC"
	}
	columns, from := eventColumns, "log"
	if q.Windows != nil {
		columns = eventColumnsRead + effectiveRoom
	}
	if byRoom {
		// The room's rows by id, looked up by the rowid alone: a walk of
		// the Cube's index would read the whole Cube for a quiet room. A
		// command's few rows are read by log_command as they are.
		term, a := roomRows(q, cube)
		where, args = append(where, term), append(args, a...)
		from = "log NOT INDEXED"
	}
	return `SELECT ` + columns + ` FROM ` + from + ` WHERE ` + strings.Join(where, " AND ") +
		` ORDER BY id ` + order + ` LIMIT ?`, append(args, limit)
}

// rowTerms are the terms of a page that are neither a bound nor a row's
// kind, level or visibility.
func rowTerms(q EventQuery, cube int64) (where []string, args []any) {
	if q.Source != "" {
		where, args = append(where, "source = ?"), append(args, q.Source)
	}
	if q.Device != "" {
		where, args = append(where, "device = ?"), append(args, q.Device)
	}
	if q.Serial != "" {
		where, args = append(where, "serial = ?"), append(args, q.Serial)
	}
	if q.RoomID != 0 {
		// A page of windows reads a row by the room it is read by
		// (effectiveRoom), so that a move's row never answers for the room
		// the device went to.
		term := "room_id = ?"
		if q.Windows != nil {
			term = effectiveRoom + " = ?"
		}
		where, args = append(where, term), append(args, q.RoomID)
	}
	// The literal term: SQLite takes the partial indexes of the setpoint
	// changes (migration 0300, log_set and log_set_room) only for terms
	// that imply their WHERE.
	// With windows and a command (a scoped reader's) the term is a filter:
	// log_command reads the command's few rows, not log_set every
	// setpoint change of the Cube.
	if q.Setpoints || q.NoProgram {
		term := "set_by IS NOT NULL"
		if q.Windows != nil && q.CommandID != 0 {
			term = "+set_by IS NOT NULL"
		}
		where = append(where, term)
	}
	if q.NoProgram {
		term := "+set_by NOT IN ('program', 'linked')"
		if q.Windows != nil {
			// A scoped reader is told "other" for a linked row of a move,
			// read by the room the device left, so the row stays: dropping
			// it would tell that it was linked.
			term = "(" + term + " OR +set_by = 'linked' AND " + effectiveRoom + " IS NOT log.room_id)"
		}
		where = append(where, term)
	}
	if q.UserID != 0 {
		if q.byReal {
			// The rows the user made acting as another: the first walk
			// has those made with its rights, its own included.
			where, args = append(where, "real_user_id = ?", "+effective_user_id <> ?"), append(args, q.UserID, q.UserID)
		} else {
			where, args = append(where, "effective_user_id = ?"), append(args, q.UserID)
		}
	}
	if q.CommandID != 0 {
		where, args = append(where, "command_id = ?"), append(args, q.CommandID)
		if q.Windows != nil {
			users, _ := json.Marshal(append([]int64{}, q.SetpointUsers...))
			where = append(where, "+(set_by IS NULL OR set_by NOT IN ('user', 'proxy') OR set_by = 'user' AND effective_user_id IN (SELECT value FROM json_each(?)))")
			args = append(args, string(users))
		}
	}
	if q.Windows != nil {
		term, a := windowTerm(windowsOfCube(q.Windows, cube))
		where, args = append(where, term), append(args, a...)
		// A settings run and a restore are the house's: their lines name
		// rooms and devices, and none of them is a scoped reader's (AP
		// HouseSettings).
		where = append(where, "+kind NOT IN ('config_run', 'config_run_room', 'restore_step', 'restore_done')")
	}
	return where, args
}

// roomRows is the term of a windowed page of one room (RoomID) that names
// the rows that can be read by it (effectiveRoom), by an index of the
// room: those that lie in it, or in the room a device that left it went
// to, a move's row lying there, and, for a device that left it for no
// room, the device's rows with no room. The terms of the room and of the
// windows still hold each row.
func roomRows(q EventQuery, cube int64) (string, []any) {
	const left = `FROM devices l JOIN devices n ON n.cube_id = l.cube_id AND n.device_key = l.device_key
		AND n.started_at = l.ended_at WHERE l.room_id = ?`
	const rooms = `(SELECT ? UNION ALL SELECT n.room_id ` + left + ` AND n.room_id IS NOT NULL)`
	var inRooms string
	var args []any
	if q.Setpoints || q.NoProgram {
		inRooms = "SELECT id FROM log INDEXED BY log_set_room WHERE " + cubeTerm(cube) + " AND room_id IN " + rooms + " AND set_by IS NOT NULL"
		args = append(cubeArgs(cube), q.RoomID, q.RoomID)
	} else {
		inRooms = "SELECT id FROM log INDEXED BY log_room_time WHERE room_id IN " + rooms
		args = []any{q.RoomID, q.RoomID}
		if !q.Since.IsZero() {
			inRooms, args = inRooms+" AND time >= ?", append(args, formatTime(q.Since))
		}
		if !q.Before.IsZero() {
			inRooms, args = inRooms+" AND time < ?", append(args, formatTime(q.Before))
		}
	}
	roomless := "SELECT id FROM log INDEXED BY log_cube_serial WHERE " + cubeTerm(cube) +
		" AND serial IN (SELECT l.serial " + left + " AND n.room_id IS NULL" +
		// a row of such a device may name no serial
		" UNION ALL SELECT '' WHERE EXISTS (SELECT 1 " + left + " AND n.room_id IS NULL)) AND room_id IS NULL"
	args = append(append(args, cubeArgs(cube)...), q.RoomID, q.RoomID)
	return "id IN (" + inRooms + " UNION ALL " + roomless + ")", args
}

// NewestEventID is the id of the log's newest row, of any Cube, the
// server's or the audit's, 0 for an empty log: the highest id a page can
// have given out, against which a page after a cursor finds one the log
// never gave out, and at which the walks of a page stop (Events). The
// rows the writer holds are not yet counted (FlushEvents).
func (s *Store) NewestEventID(ctx context.Context) (int64, error) {
	var id int64
	if err := s.db.QueryRowContext(ctx, `SELECT coalesce(max(id), 0) FROM log`).Scan(&id); err != nil {
		return 0, fmt.Errorf("store: newest event: %w", err)
	}
	return id, nil
}
