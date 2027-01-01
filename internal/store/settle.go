// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Whether a warning or an error of the log is settled, on its row
// (log.settled_by_id, migration 0303; docs/store.md section 9 (d), "The
// open alerts"; AP AlertsStored v1.3, Block 1). What settles what is the
// server's to say, in its Settler; the store applies it in the
// transaction that writes the settling line, to the rows that were there
// before in the background (BackfillSettled), and to those that end by
// their time once a day (settleEnded). The Settler is asked about rows
// and never reads the store: the store has one connection, which the
// transaction holds, so that a call of the Store would wait for itself.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// Settler says which lines of the log settle which warnings and errors.
// Its functions decode the rows' JSON; an error of theirs is a row they
// cannot read, which is passed over, and warned of once a minute.
type Settler struct {
	// Rules is the version of the rules, 1 or above: raised by a change of
	// them, so that BackfillSettled runs again over the rows still open.
	Rules int
	// Kinds are the kinds of line that may settle a row.
	Kinds []string
	// Settles is what a line of one of Kinds settles.
	Settles func(line Event) (Settling, error)
	// Timed are the kinds that end by their time, and Ends when one does.
	Timed []string
	Ends  func(alert Event) (time.Time, error)
	// NotByHand are the kinds no person settles: a line that names a row
	// (Settling.Line) settles none of them, and the prune takes them open
	// as settled. It spares the open rows of every other kind but ByAge,
	// whatever their age, until somebody settles them.
	NotByHand []string
	// ByAge are kinds a person settles whose rows the prune takes by their
	// age all the same: those that anybody on the network has written, who
	// would else fill the store with rows that never go.
	ByAge []string
}

// Settling is what one line of the log settles, of the same Cube's rows,
// or the server's for a line of the server's, with an id below its own.
type Settling struct {
	// Line is the id of the one row a person settled by this line, 0 for
	// none.
	Line int64
	// Kinds are the kinds of the open rows Match is asked about, those of
	// the line's device alone with SameDevice.
	Kinds      []string
	SameDevice bool
	// Match says whether the line settles an open row of Kinds; nil for
	// all of them.
	Match func(alert Event) (bool, error)
}

// SettledKey is the setting that says how far BackfillSettled is; no
// API's setting, never restored, and deleted by a restore of the log and
// by both directions of migration 0303.
const SettledKey = "log.settled"

// settledState is SettledKey's value: the rules the rows up to Through
// were brought to, and the newest row there was when it began, above
// which the rows are the writer's.
type settledState struct {
	Rules   int   `json:"rules"`
	Through int64 `json:"through"`
	End     int64 `json:"end"`
	Done    bool  `json:"done"`
}

// The tuning of the settling; variables so that the tests may lower them.
var (
	settlePage    = 500                    // open rows read at a time
	backfillChunk = 5000                   // ids a transaction of the backfill covers
	backfillPage  = 100                    // lines it reads for one: those past backfillFor are read again
	backfillFor   = 200 * time.Millisecond // after which, the lines read, it ends at the next one
)

// backfillStep runs after each transaction of the backfill, nil but in
// the tests.
var backfillStep func()

// openTerm is the WHERE of migration 0303's index of the open rows,
// log_open, in literals as warnTerm: a warning or an error nothing has
// settled. The + is the index's too: without it SQLite may take level >= 4
// for a range of the index in place of the one level a read names. The index has the open rows of a Cube by openGroup, each
// group's in the order of the ids, with the device: a read names the
// groups it wants, and what is open of the others costs it nothing.
var openTerm = "+" + warnTerm + " AND settled_by_id IS NULL"

// fromOpen is the FROM of a read of the open rows alone. The index is
// named, since SQLite would take a kind's or a user's for as good.
const fromOpen = " FROM log INDEXED BY log_open WHERE "

// openGroup are the open rows of a Cube, or of the server for cube 0,
// that log_open has together, in the order of their ids.
type openGroup struct {
	cube       int64
	kind       string
	visibility string
	level      int
}

// openGroupsQuery lists a Cube's groups of open rows by log_open, three
// seeks for each at most, however many rows they have: after a group comes
// the next level of its kind and visibility, else the next visibility of
// its kind, else the next kind.
func openGroupsQuery(cube int64) (string, []any) {
	open := fromOpen + cubeTerm(cube) + ` AND ` + openTerm
	return `WITH RECURSIVE g(kind, visibility, level) AS (
		SELECT * FROM (SELECT kind, visibility, level` + open + ` ORDER BY kind, visibility, level LIMIT 1)
		UNION ALL
		SELECT l.kind, l.visibility, l.level FROM g CROSS JOIN log l WHERE l.id = coalesce(
			(SELECT id` + open + ` AND kind = g.kind AND visibility = g.visibility AND level > g.level ORDER BY level LIMIT 1),
			(SELECT id` + open + ` AND kind = g.kind AND visibility > g.visibility ORDER BY visibility, level LIMIT 1),
			(SELECT id` + open + ` AND kind > g.kind ORDER BY kind, visibility, level LIMIT 1)))
		SELECT kind, visibility, level FROM g`, slices.Concat(cubeArgs(cube), cubeArgs(cube), cubeArgs(cube), cubeArgs(cube))
}

// readOpenGroups reads the groups of a Cube's open rows that want, where
// given, takes.
func readOpenGroups(ctx context.Context, db rowsQueryer, cube int64, want func(openGroup) bool) ([]openGroup, error) {
	query, args := openGroupsQuery(cube)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []openGroup
	for rows.Next() {
		g := openGroup{cube: cube}
		if err := rows.Scan(&g.kind, &g.visibility, &g.level); err != nil {
			return nil, err
		}
		if want == nil || want(g) {
			out = append(out, g)
		}
	}
	return out, rows.Err()
}

// openRowsQuery is a page of the open rows of a Cube's groups, one at
// least, that term with its args takes, in the order (ASC, DESC) of their
// ids: of each group the first limit ids by log_open, of those the first
// limit, and their rows. Of one group it is one walk, which costs half as
// much to prepare: the writer reads one at a time.
func openRowsQuery(columns string, cube int64, groups []openGroup, term string, args []any, order string, limit int) (string, []any) {
	page := ` ORDER BY id ` + order + ` LIMIT ?`
	walk := fromOpen + cubeTerm(cube) + ` AND kind = ? AND visibility = ? AND level = ? AND ` + openTerm + term + page
	if len(groups) == 1 {
		g := groups[0]
		return `SELECT ` + columns + walk, append(append(cubeArgs(cube, g.kind, g.visibility, g.level), args...), limit)
	}
	var walks []string
	var all []any
	for _, g := range groups {
		walks = append(walks, `SELECT id FROM (SELECT id`+walk+`)`)
		all = append(append(append(all, cubeArgs(cube, g.kind, g.visibility, g.level)...), args...), limit)
	}
	return `SELECT ` + columns + ` FROM log WHERE id IN (SELECT id FROM (` + strings.Join(walks, ` UNION ALL `) + `)` + page + `) ORDER BY id ` + order, append(all, limit)
}

// settleState is the store's settling: its Settler and what it knows of
// the rows.
type settleState struct {
	run sync.Mutex // held by the one backfill that runs

	mu   sync.Mutex
	by   *Settler
	done bool // every row says whether it is settled
	// resets counts the restores of the log, so that a backfill that ends
	// as one commits does not call the restored rows done.
	resets int
	// open are the groups that may have an open row, nil where not read:
	// most lines of a settling kind settle nothing, and one whose kinds
	// have none here reads nothing. One too many costs a read; version is
	// the file's data_version they hold for, which another connection's
	// commit moves.
	open    map[openGroup]bool
	version int64
}

// ErrSettlerSet is a second Settler for a store that has one.
var ErrSettlerSet = errors.New("store: settler: there is one already")

// SetSettler gives the store the rules of what settles a row, once,
// before the first line is written; a second is refused. Without one (the
// command line) a row is written open and settles nothing. Where it
// cannot read how far the backfill is, the store has the rules all the
// same, so that no line is written without them, and is not settled until
// BackfillSettled, which reads it again, is through.
func (s *Store) SetSettler(ctx context.Context, by Settler) error {
	if by.Rules < 1 || by.Settles == nil || len(by.Timed) > 0 && by.Ends == nil {
		return errors.New("store: settler: no rules")
	}
	st, newest, err := s.settledState(ctx)
	if err != nil {
		s.log.Warn("store: how far the log's alerts are settled is not read; the backfill looks again", "error", err)
	}
	w := &s.settle
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.by != nil {
		return ErrSettlerSet
	}
	w.by, w.done = &by, err == nil && (newest == 0 || st.Done && st.Rules == by.Rules)
	return nil
}

// settledState reads how far the backfill is, and the newest row's id.
func (s *Store) settledState(ctx context.Context) (st settledState, newest int64, err error) {
	raw, ok, err := s.Setting(ctx, SettledKey)
	if err != nil {
		return st, 0, err
	}
	if ok && json.Unmarshal(raw, &st) != nil {
		st = settledState{} // not one of ours: from the first row
	}
	newest, err = s.NewestEventID(ctx)
	return st, newest, err
}

func (s *Store) settler() *Settler {
	s.settle.mu.Lock()
	defer s.settle.mu.Unlock()
	return s.settle.by
}

// AlertsSettled reports whether every row of the log says whether it is
// settled: false without a Settler, and until BackfillSettled is through,
// after an update as after a restore of the log.
func (s *Store) AlertsSettled() bool {
	s.settle.mu.Lock()
	defer s.settle.mu.Unlock()
	return s.settle.by != nil && s.settle.done
}

// logReplaced is a restore of the log committed: the rows are others, and
// the backfill starts again. The caller holds the connection.
func (s *Store) logReplaced() {
	w := &s.settle
	w.mu.Lock()
	defer w.mu.Unlock()
	w.done, w.open = false, nil
	w.resets++
}

// openKinds are the marks of settleState.open within tx, read where they
// are not known or another connection has written since.
func (s *Store) openKinds(ctx context.Context, tx *sql.Tx) (map[openGroup]bool, error) {
	var version int64
	if err := tx.QueryRowContext(ctx, `PRAGMA data_version`).Scan(&version); err != nil {
		return nil, err
	}
	w := &s.settle
	w.mu.Lock()
	open := w.open
	if w.version != version {
		open = nil
	}
	w.mu.Unlock()
	if open == nil {
		var err error
		if open, err = readOpenKinds(ctx, tx); err != nil {
			return nil, err
		}
		w.mu.Lock()
		w.open, w.version = open, version
		w.mu.Unlock()
	}
	return open, nil
}

// readOpenKinds reads the groups that have open rows, every Cube's and the
// server's.
func readOpenKinds(ctx context.Context, tx *sql.Tx) (map[openGroup]bool, error) {
	cubes, err := readCubeIDs(ctx, tx)
	if err != nil {
		return nil, err
	}
	out := map[openGroup]bool{}
	for _, cube := range append(cubes, 0) {
		groups, err := readOpenGroups(ctx, tx, cube, nil)
		if err != nil {
			return nil, err
		}
		for _, g := range groups {
			out[g] = true
		}
	}
	return out, nil
}

// forgetOpenKinds has the marks read again at the next batch: after one
// that failed, whose rows are not there, and once a day.
func (s *Store) forgetOpenKinds() {
	s.settle.mu.Lock()
	defer s.settle.mu.Unlock()
	s.settle.open = nil
}

// settleLine applies the rules to a line written, in its transaction: the
// open rows it settles take its id, then a warning or an error is open
// itself. Its error is SQL's; a row the rules cannot read is passed over.
func (s *Store) settleLine(ctx context.Context, tx *sql.Tx, by *Settler, line Event, open map[openGroup]bool) error {
	if slices.Contains(by.Kinds, line.Kind) {
		what, err := by.Settles(line)
		if err != nil {
			s.unread(line, err)
			what = Settling{}
		}
		if what.Line > 0 && what.Line < line.ID {
			args := append([]any{line.ID, what.Line}, cubeArgs(line.CubeID, texts(by.NotByHand)...)...)
			if _, err := tx.ExecContext(ctx, `UPDATE log SET settled_by_id = ? WHERE id = ? AND `+cubeTerm(line.CubeID)+` AND `+openTerm+
				` AND kind NOT IN (`+marks(len(by.NotByHand))+`)`, args...); err != nil {
				return err
			}
		}
		if err := s.settleOpen(ctx, tx, line, what, open); err != nil {
			return err
		}
	}
	if line.Level >= LevelWarn {
		open[openGroup{line.CubeID, line.Kind, line.Visibility, line.Level}] = true
	}
	return nil
}

// settleOpen settles the open rows of what's kinds that match. It reads
// nothing where none of them is marked open, and takes the mark of a kind
// that has no open row left.
func (s *Store) settleOpen(ctx context.Context, tx *sql.Tx, line Event, what Settling, open map[openGroup]bool) error {
	var groups []openGroup
	for g := range open {
		if g.cube == line.CubeID && slices.Contains(what.Kinds, g.kind) {
			groups = append(groups, g)
		}
	}
	if len(groups) == 0 {
		return nil
	}
	var device *string
	if what.SameDevice {
		device = &line.Device
	}
	for _, g := range groups {
		left := false
		for below := line.ID; ; {
			query, args := settleQuery(g, below, device)
			page, err := readEvents(ctx, tx, query, args...)
			if err != nil {
				return err
			}
			for _, alert := range page {
				below = alert.ID
				ok := true
				if what.Match != nil {
					if ok, err = what.Match(alert); err != nil {
						s.unread(alert, err)
						ok = false
					}
				}
				if !ok {
					left = true
				} else if err := setSettled(ctx, tx, alert.ID, line.ID); err != nil {
					return err
				}
			}
			if len(page) < settlePage {
				break
			}
		}
		if !left && !what.SameDevice {
			delete(open, g)
		}
	}
	return nil
}

// settleQuery is a page of the open rows of a group below an id, of one
// device ("" for the rows of none) where given, newest first.
func settleQuery(g openGroup, below int64, device *string) (string, []any) {
	term, args := " AND id < ?", []any{below}
	if device != nil {
		term, args = term+" AND device = ?", append(args, *device)
	}
	return openRowsQuery(settleColumns, g.cube, []openGroup{g}, term, args, "DESC", settlePage)
}

func setSettled(ctx context.Context, tx *sql.Tx, id, by int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE log SET settled_by_id = ? WHERE id = ? AND `+openTerm, by, id)
	return err
}

// unread warns, once a minute, of a row the rules cannot read.
func (s *Store) unread(e Event, err error) {
	if s.warn("settle") {
		s.log.Warn("store: a line of the log not read for what it settles", "id", e.ID, "kind", e.Kind, "error", err)
	}
}

// texts are strings as a statement's arguments, marks their n places.
func texts(list []string) []any {
	out := make([]any, len(list))
	for i, v := range list {
		out[i] = v
	}
	return out
}

func marks(n int) string { return strings.TrimSuffix(strings.Repeat("?, ", n), ", ") }

// settleEnded marks the open rows of the timed kinds that have ended by
// now as settled by themselves, a page a transaction, with between, when
// given, run after each: the writer's daily pass, so that the open rows
// of a busy box stay few.
func (s *Store) settleEnded(ctx context.Context, now time.Time, between func() bool) error {
	by := s.settler()
	if by == nil || len(by.Timed) == 0 {
		return nil
	}
	s.forgetOpenKinds()
	cubes, err := readCubeIDs(ctx, s.db)
	if err != nil {
		return fmt.Errorf("store: settle ended: %w", err)
	}
	for _, cube := range append(cubes, 0) {
		for after := int64(0); ; {
			n, err := s.settleEndedPage(ctx, by, cube, now, &after)
			if err != nil {
				return fmt.Errorf("store: settle ended: %w", err)
			}
			if n < settlePage {
				break
			}
			if between != nil && !between() {
				return nil
			}
		}
	}
	return nil
}

// endedQuery is a page of the open rows of a Cube's groups, of the timed
// kinds, above an id, oldest first.
func endedQuery(cube, after int64, groups []openGroup) (string, []any) {
	return openRowsQuery(settleColumns, cube, groups, " AND id > ?", []any{after}, "ASC", settlePage)
}

// settleEndedPage reads the next page of a Cube's open rows of the timed
// kinds after an id, marks those that ended, and moves after on.
func (s *Store) settleEndedPage(ctx context.Context, by *Settler, cube int64, now time.Time, after *int64) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	groups, err := readOpenGroups(ctx, tx, cube, func(g openGroup) bool { return slices.Contains(by.Timed, g.kind) })
	if err != nil || len(groups) == 0 {
		return 0, err
	}
	query, args := endedQuery(cube, *after, groups)
	page, err := readEvents(ctx, tx, query, args...)
	if err != nil {
		return 0, err
	}
	for _, alert := range page {
		*after = alert.ID
		end, err := by.Ends(alert)
		if err != nil {
			s.unread(alert, err)
		} else if !end.After(now) {
			if err := setSettled(ctx, tx, alert.ID, alert.ID); err != nil {
				return 0, err
			}
		}
	}
	return len(page), tx.Commit()
}

// BackfillSettled brings the rows that were there before the writer had
// the rules to the state the writer keeps: the lines that settle a row,
// in id order from where an earlier run stopped, each in the transaction
// that also says how far it is, so that a stop loses nothing. It ends at
// the newest row there was when it began, since the rows after it are the
// writer's; the two agree in any order, each settling only rows still
// open. Rules of another version start it again, over the rows still
// open: a row settled is never opened. It does nothing on a log it has
// done, and is refused without a Settler. The prune waits for it
// (pruneEvents) and is asked for at its end.
func (s *Store) BackfillSettled(ctx context.Context) error {
	if err := s.writable(); err != nil {
		return err
	}
	by := s.settler()
	if by == nil {
		return errors.New("store: backfill: no settler")
	}
	s.settle.run.Lock()
	defer s.settle.run.Unlock()
	if s.AlertsSettled() {
		if st, _, err := s.settledState(ctx); err == nil && st.Done && st.Rules == by.Rules {
			return nil
		}
	}
	// The rows that ended first: open, each would be read by every line.
	if err := s.settleEnded(ctx, s.now(), func() bool { return ctx.Err() == nil }); err != nil {
		return err
	}
	began := time.Now()
	var open map[openGroup]bool
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		st, err := s.backfillNext(ctx, by, &open)
		if err != nil {
			return fmt.Errorf("store: backfill: %w", err)
		}
		if backfillStep != nil {
			backfillStep()
		}
		if st.Done {
			s.log.Info("the log's alerts brought to their stored state", "rows", st.End, "rules", st.Rules, "took", time.Since(began).Round(time.Millisecond))
			s.PruneEventsSoon()
			return nil
		}
	}
}

// backfillNext is one transaction of the backfill. open are its own marks
// of the groups with an open row at or below where it is, and where it
// goes on from an earlier run those of the rows above too, one too many
// costing a read.
func (s *Store) backfillNext(ctx context.Context, by *Settler, open *map[openGroup]bool) (settledState, error) {
	// Short, and never cut by the caller's end, which BackfillSettled asks
	// for between two (beginHeld says why).
	ctx = context.WithoutCancel(ctx)
	var st settledState
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return st, err
	}
	defer tx.Rollback()
	s.settle.mu.Lock()
	resets := s.settle.resets
	s.settle.mu.Unlock()
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ? AND deleted_at IS NULL`, SettledKey).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return st, err
	}
	if err != nil || json.Unmarshal([]byte(raw), &st) != nil || st.Rules != by.Rules || st.Rules == 0 {
		st, *open = settledState{Rules: by.Rules}, nil
		if err := tx.QueryRowContext(ctx, `SELECT coalesce(max(id), 0) FROM log`).Scan(&st.End); err != nil {
			return st, err
		}
	}
	if *open == nil {
		*open = map[openGroup]bool{}
		if st.Through > 0 {
			if *open, err = readOpenKinds(ctx, tx); err != nil {
				return st, err
			}
		}
	}
	upTo := min(st.Through+int64(backfillChunk), st.End)
	query, args := backfillQuery(st.Through, upTo, by.Kinds)
	page, err := readEvents(ctx, tx, query, args...)
	if err != nil {
		return st, err
	}
	through := upTo
	if len(page) == backfillPage {
		through = page[len(page)-1].ID
	}
	// From here, so that a slow computer does more in each transaction than
	// read a page to settle its first line.
	began := time.Now()
	for _, line := range page {
		if err := s.settleLine(ctx, tx, by, line, *open); err != nil {
			*open = nil
			return st, err
		}
		if time.Since(began) > backfillFor {
			through = line.ID
			break
		}
	}
	st.Through, st.Done = through, through >= st.End
	if err := s.putSetting(ctx, tx, SettledKey, st); err != nil {
		return st, err
	}
	if err := tx.Commit(); err != nil {
		*open = nil
		return st, err
	}
	if st.Done {
		s.settle.mu.Lock()
		if s.settle.resets == resets {
			s.settle.done = true
		} else {
			st.Done = false // the log was restored meanwhile
		}
		s.settle.mu.Unlock()
	}
	return st, nil
}

// backfillQuery is a page of the log's rows above an id and up to one, in
// id order: those of the kinds that may settle a row, and the open ones,
// which are what they settle.
func backfillQuery(after, upTo int64, kinds []string) (string, []any) {
	return `SELECT ` + settleColumns + ` FROM log WHERE id > ? AND id <= ? AND (+kind IN (` + marks(len(kinds)) + `) OR ` + openTerm + `) ORDER BY id LIMIT ?`,
		append(append([]any{after, upTo}, texts(kinds)...), backfillPage)
}

// OpenEvent is the row of an id where it is a warning or an error that
// nothing has settled, of any visibility.
func (s *Store) OpenEvent(ctx context.Context, id int64) (Event, bool, error) {
	page, err := readEvents(ctx, s.db, `SELECT `+eventColumns+` FROM log WHERE id = ? AND `+openTerm, id)
	if err != nil {
		return Event{}, false, fmt.Errorf("store: open event: %w", err)
	}
	if len(page) == 0 {
		return Event{}, false, nil
	}
	return page[0], true, nil
}

// OpenLevel is the highest level of the open rows of the Cubes of cubes
// and the server's, with audit those of the audit's visibility too, the
// kinds of but left out; 0 where there is none. It reads the groups, and
// so no more where many rows are open.
func (s *Store) OpenLevel(ctx context.Context, cubes []int64, audit bool, but []string) (int, error) {
	worst := 0
	for _, cube := range append(slices.Clone(cubes), 0) {
		groups, err := readOpenGroups(ctx, s.db, cube, func(g openGroup) bool {
			return (audit || g.visibility == VisibilityRead) && !slices.Contains(but, g.kind)
		})
		if err != nil {
			return 0, fmt.Errorf("store: open level: %w", err)
		}
		for _, g := range groups {
			worst = max(worst, g.level)
		}
	}
	return worst, nil
}
