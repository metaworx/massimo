// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// settledDoc is what the tests' and the benchmark's settler reads of a
// row: the shapes of the server's own rules, by what a row says.
type settledDoc struct {
	Key  string `json:"key"`
	OK   bool   `json:"ok"`
	Ends string `json:"ends"`
	Line int64  `json:"line"`
}

// testSettler is a Settler of five rules: a "backup" at info settles the
// backups of its key that failed, a "command" with ok those of its device and key, a
// "settled" line the row it names, and a "hold" ends by its time; a
// "slots" of any level settles the ones before it. As the server's, it
// says from the line alone that a command without ok settles nothing, and
// asks for the rows of the command's device only.
func testSettler() Settler {
	read := func(e Event) (settledDoc, error) {
		var row struct { // the whole row, as the server's rules read it
			settledDoc
			State   any
			Changes map[string]any
			Summary map[string]any
		}
		err := json.Unmarshal(e.Data, &row)
		return row.settledDoc, err
	}
	sameKey := func(key string) func(Event) (bool, error) {
		return func(alert Event) (bool, error) {
			a, err := read(alert)
			return a.Key == key, err
		}
	}
	return Settler{
		Rules: 1,
		Kinds: []string{"backup", "command", "settled", "slots"},
		Settles: func(line Event) (Settling, error) {
			d, err := read(line)
			switch {
			case err != nil:
				return Settling{}, err
			case line.Kind == "slots":
				return Settling{Kinds: []string{"slots"}}, nil
			case line.Level >= LevelWarn:
				return Settling{}, nil
			case line.Kind == "settled":
				return Settling{Line: d.Line}, nil
			case line.Kind == "backup":
				return Settling{Kinds: []string{"backup"}, Match: sameKey(d.Key)}, nil
			case d.OK:
				return Settling{Kinds: []string{"command"}, SameDevice: true, Match: sameKey(d.Key)}, nil
			}
			return Settling{}, nil
		},
		Timed: []string{"hold"},
		Ends: func(alert Event) (time.Time, error) {
			d, err := read(alert)
			if err != nil {
				return time.Time{}, err
			}
			return time.Parse(time.RFC3339, d.Ends)
		},
		NotByHand: []string{"backup", "hold", "slots"},
		ByAge:     []string{"login_failed"},
	}
}

// settling is a store with testSettler, its two Cubes, and no writer: a
// test writes its lines by writeEvents, a call a batch.
type settling struct {
	*Store
	t    *testing.T
	a, b int64
}

func newSettling(t *testing.T) settling {
	t.Helper()
	x := unsettling(t)
	if err := x.SetSettler(t.Context(), testSettler()); err != nil {
		t.Fatal(err)
	}
	return x
}

// unsettling is newSettling without the settler.
func unsettling(t *testing.T) settling {
	t.Helper()
	x := settling{Store: open(t, t.TempDir()), t: t}
	for i, id := range []*int64{&x.a, &x.b} {
		c, err := x.AddCube(t.Context(), Cube{Serial: fmt.Sprintf("KEQ000000%d", i), Configured: true}, 0)
		if err != nil {
			t.Fatal(err)
		}
		*id = c.ID
	}
	return x
}

// say is a line of a Cube, or the server's, that says doc.
func say(cube int64, kind string, level int, doc settledDoc) Event {
	data, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return Event{CubeID: cube, Kind: kind, Source: "system", Level: level, Data: data}
}

func (x settling) write(batch ...Event) {
	x.t.Helper()
	if err := x.writeEvents(x.t.Context(), batch); err != nil {
		x.t.Fatal(err)
	}
}

// settledBy are the log's warnings and errors, each id with the line that
// settled it, 0 where it is open.
func (x settling) settledBy() map[int64]int64 {
	x.t.Helper()
	warn := LevelWarn
	rows, err := x.Events(x.t.Context(), EventQuery{CubeIDs: []int64{x.a, x.b}, Server: true, Audit: true, MinLevel: &warn})
	if err != nil {
		x.t.Fatal(err)
	}
	out := map[int64]int64{}
	for _, e := range rows {
		out[e.ID] = e.SettledByID
	}
	return out
}

func (x settling) want(what string, want map[int64]int64) {
	x.t.Helper()
	if got := x.settledBy(); !maps.Equal(got, want) {
		x.t.Fatalf("%s: settled by %v, want %v", what, got, want)
	}
}

// next is the id the log gives out next.
func (x settling) next() int64 {
	x.t.Helper()
	id, err := x.NewestEventID(x.t.Context())
	if err != nil {
		x.t.Fatal(err)
	}
	return id + 1
}

func (x settling) backfill() {
	x.t.Helper()
	if err := x.BackfillSettled(x.t.Context()); err != nil {
		x.t.Fatal(err)
	}
	if !x.AlertsSettled() {
		x.t.Fatal("the backfill is through and the alerts are not settled")
	}
}

const failed, worked = LevelWarn, LevelInfo

// A line settles the open rows of its Cube that its rule names, in the
// batch that writes it, whatever the batch and only those before it; a
// row settled keeps its first line; a level that is the rule's own
// (slots) leaves the newest open.
func TestSettledOnWrite(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	n := x.next()
	x.write(say(x.a, "backup", failed, settledDoc{}), say(x.a, "backup", worked, settledDoc{}), say(x.a, "backup", failed, settledDoc{}))
	x.want("one batch, in both orders", map[int64]int64{n: n + 1, n + 2: 0})
	x.write(say(x.b, "backup", worked, settledDoc{}), say(0, "backup", worked, settledDoc{}))
	x.want("another Cube's line and the server's", map[int64]int64{n: n + 1, n + 2: 0})
	x.write(say(x.a, "backup", worked, settledDoc{}))
	x.want("the next batch", map[int64]int64{n: n + 1, n + 2: n + 5})
	x.write(say(0, "slots", failed, settledDoc{}), say(0, "slots", LevelError, settledDoc{}))
	x.want("a rule of any level", map[int64]int64{n: n + 1, n + 2: n + 5, n + 6: n + 7, n + 7: 0})
	open, err := x.Events(t.Context(), EventQuery{CubeIDs: []int64{x.a, x.b}, Server: true, Open: true})
	if err != nil || len(open) != 1 || open[0].ID != n+7 {
		t.Fatalf("the open rows: %v %v", open, err)
	}
}

// A line whose rule matches some of the open rows of its kind leaves the
// others open for the lines after it.
func TestSettledSome(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	n := x.next()
	x.write(say(0, "backup", failed, settledDoc{Key: "one"}), say(0, "backup", failed, settledDoc{Key: "two"}))
	x.write(say(0, "backup", worked, settledDoc{Key: "one"}))
	x.want("the one's", map[int64]int64{n: n + 2, n + 1: 0})
	x.write(say(0, "backup", worked, settledDoc{Key: "two"}))
	x.want("the other's", map[int64]int64{n: n + 2, n + 1: n + 3})
}

// A command settles those of its device and its key alone, one of no
// device those of none; the mark of a kind with a row left stays.
func TestSettledSameDevice(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	command := func(device, key string, level int) Event {
		e := say(x.a, "command", level, settledDoc{Key: key, OK: level < LevelWarn})
		e.Device = device
		return e
	}
	n := x.next()
	x.write(command("0a0101", "k", failed), command("0a0102", "k", failed), command("0a0101", "other", failed), command("", "k", failed))
	x.write(command("0a0101", "k", worked))
	x.want("the device and the key", map[int64]int64{n: n + 4, n + 1: 0, n + 2: 0, n + 3: 0})
	x.write(command("", "k", worked))
	x.want("a command of no device", map[int64]int64{n: n + 4, n + 1: 0, n + 2: 0, n + 3: n + 5})
	x.write(command("0a0102", "k", worked))
	x.want("the next device", map[int64]int64{n: n + 4, n + 1: n + 6, n + 2: 0, n + 3: n + 5})
}

// A settled line settles the row it names, of its own Cube and before it,
// where a person settles the kind.
func TestSettledByHand(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	n := x.next()
	x.write(say(x.a, "open_setup", failed, settledDoc{}), say(x.a, "backup", failed, settledDoc{}), say(0, "login_failed", failed, settledDoc{}))
	x.write(say(x.b, "settled", worked, settledDoc{Line: n}), say(x.a, "settled", worked, settledDoc{Line: n + 1}), say(x.a, "settled", worked, settledDoc{Line: n + 2}),
		say(0, "settled", worked, settledDoc{Line: n + 100}))
	x.want("another Cube's, a kind settled otherwise, none", map[int64]int64{n: 0, n + 1: 0, n + 2: 0})
	x.write(say(x.a, "settled", worked, settledDoc{Line: n}), say(0, "settled", worked, settledDoc{Line: n + 2}))
	x.want("its own", map[int64]int64{n: n + 7, n + 1: 0, n + 2: n + 8})
	if e, ok, err := x.OpenEvent(t.Context(), n+1); err != nil || !ok || e.Kind != "backup" {
		t.Errorf("the open row by its id: %+v %v %v", e, ok, err)
	}
	if e, ok, err := x.OpenEvent(t.Context(), n); err != nil || ok {
		t.Errorf("a settled row by its id: %+v %v %v", e, ok, err)
	}
}

// A batch whose settling fails in SQL is dropped whole, the settling line
// with what it settled; the next goes on, and settles.
func TestSettledWithItsBatch(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	n := x.next()
	x.write(say(x.a, "backup", failed, settledDoc{}))
	if _, err := x.db.Exec(`CREATE TRIGGER no_settle BEFORE UPDATE OF settled_by_id ON log WHEN NEW.kind = 'slots' BEGIN SELECT RAISE(ABORT, 'no'); END`); err != nil {
		t.Fatal(err)
	}
	// The backup is settled, and its kind has no open row, before the failure.
	batch := []Event{say(x.a, "backup", worked, settledDoc{}), say(x.a, "slots", failed, settledDoc{}), say(x.a, "slots", worked, settledDoc{})}
	if err := x.writeEvents(t.Context(), batch); err == nil {
		t.Fatal("the batch was written though its settling failed")
	}
	x.want("the batch failed", map[int64]int64{n: 0})
	if got := x.next(); got != n+1 {
		t.Fatalf("the failed batch left rows: the next id is %d, want %d", got, n+1)
	}
	if _, err := x.db.Exec(`DROP TRIGGER no_settle`); err != nil {
		t.Fatal(err)
	}
	x.write(batch...)
	x.want("the next batch", map[int64]int64{n: n + 1, n + 2: n + 3})
}

// A row the store refuses is dropped alone and settles nothing; a row
// whose JSON the rules cannot read is passed over, the settling line as
// the open one, warned of once, and the batch is written.
func TestSettledPastARowItCannotRead(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	logger, log := testkit.LogWatch(slog.LevelWarn)
	x.log = logger
	n := x.next()
	x.write(say(x.a, "backup", failed, settledDoc{}), say(x.a, "command", failed, settledDoc{Key: "k"}))
	refused := say(x.a, "backup", worked, settledDoc{})
	refused.Visibility = "nobody" // the schema's CHECK refuses it; its Cube stays the open row's
	if err := x.writeEvents(t.Context(), []Event{refused, say(x.a, "command", worked, settledDoc{Key: "k", OK: true})}); err == nil {
		t.Fatal("a row of no visibility was taken")
	}
	x.want("a refused row beside one that settles", map[int64]int64{n: 0, n + 1: n + 2})
	bad := func(kind string, level int) Event {
		e := say(x.a, kind, level, settledDoc{})
		e.Data = json.RawMessage(`{"key":1}`)
		return e
	}
	x.write(bad("command", failed), bad("backup", worked), say(x.a, "command", worked, settledDoc{OK: true}))
	x.want("rows it cannot read", map[int64]int64{n: 0, n + 1: n + 2, n + 3: 0})
	warned := log.Count(0, testkit.Contains("not read for what it settles"))
	if warned != 1 {
		t.Errorf("warned %d times, want once", warned)
	}
}

// Without a settler a row is open and settles nothing, and BackfillSettled
// is refused and leaves no mark; the command line writes so. A store open
// beside it, with a settler, finds the row another wrote.
func TestSettledBesideAnotherStore(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	n := x.next()
	x.write(say(x.a, "backup", worked, settledDoc{})) // the marks of what is open read
	other := settling{Store: openFresh(t, x.Dir()), t: t, a: x.a, b: x.b}
	if err := other.InsertEvent(t.Context(), say(x.a, "backup", failed, settledDoc{})); err != nil {
		t.Fatal(err)
	}
	if err := other.InsertEvent(t.Context(), say(x.a, "backup", worked, settledDoc{})); err != nil {
		t.Fatal(err)
	}
	other.want("without a settler", map[int64]int64{n + 1: 0})
	if err := other.BackfillSettled(t.Context()); err == nil || other.AlertsSettled() {
		t.Errorf("a backfill without a settler: %v, settled %v", err, other.AlertsSettled())
	}
	if _, ok, err := other.Setting(t.Context(), SettledKey); ok || err != nil {
		t.Errorf("%s is set without a settler (%v)", SettledKey, err)
	}
	x.write(say(x.a, "backup", worked, settledDoc{}))
	x.want("the other store's settle", map[int64]int64{n + 1: n + 3})
	other.want("read by the first", map[int64]int64{n + 1: n + 3})
}

// The settler is set once, also beside a writer that runs; one without
// rules is refused.
func TestSetSettlerOnce(t *testing.T) {
	t.Parallel()
	x := unsettling(t)
	startWriter(t, x.Store)
	if err := x.SetSettler(t.Context(), Settler{}); err == nil {
		t.Error("a settler without rules was taken")
	}
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Go(func() { errs[i] = x.SetSettler(context.Background(), testSettler()) })
	}
	for i := range 200 {
		x.AddEvent(say(x.a, "backup", i%2*LevelWarn, settledDoc{}))
	}
	wg.Wait()
	testkit.Eventually(t, "the lines written", func() bool { return x.FlushEvents(t.Context()) == nil })
	refused := slices.DeleteFunc(errs, func(err error) bool { return !errors.Is(err, ErrSettlerSet) })
	if len(refused) != 3 {
		t.Errorf("%d of 4 settlers refused, want 3: %v", len(refused), refused)
	}
}

// logOld writes rows as a binary before the settler did: none of them
// says anything, and lines that settle are among them.
func (x settling) logOld() (n int64) {
	x.t.Helper()
	n = x.next()
	x.write(say(x.a, "backup", failed, settledDoc{}), say(x.a, "backup", worked, settledDoc{}),
		say(0, "open_setup", failed, settledDoc{}), say(0, "settled", worked, settledDoc{Line: n + 2}),
		say(x.b, "hold", failed, settledDoc{Ends: "2026-01-01T00:00:00Z"}), say(x.b, "hold", failed, settledDoc{Ends: "9999-01-01T00:00:00Z"}),
		say(x.a, "backup", failed, settledDoc{}))
	return n
}

func oldSettled(n int64) map[int64]int64 {
	return map[int64]int64{n: n + 1, n + 2: n + 3, n + 4: n + 4, n + 5: 0, n + 6: 0}
}

// The backfill brings the rows of before to what the writer would have
// written; until it is through, AlertsSettled says no and the prune takes
// nothing, since an old line may settle a row it has not reached. Run
// again it does nothing, also after a start.
func TestBackfillSettled(t *testing.T) {
	t.Parallel()
	x := unsettling(t)
	n := x.logOld()
	if err := x.SetSettler(t.Context(), testSettler()); err != nil {
		t.Fatal(err)
	}
	if x.AlertsSettled() {
		t.Fatal("settled before the backfill")
	}
	if removed, err := x.PruneEvents(t.Context(), time.Now().AddDate(1, 0, 0)); removed != 0 || err != nil {
		t.Fatalf("a prune before the backfill removed %d (%v)", removed, err)
	}
	x.backfill()
	x.want("the backfill", oldSettled(n))
	state, _, _ := x.Setting(t.Context(), SettledKey)
	if _, err := x.db.Exec(`UPDATE log SET settled_by_id = NULL WHERE id = ?`, n); err != nil {
		t.Fatal(err)
	}
	x.backfill()
	again := settling{Store: reopen(t, x.Store, ""), t: t, a: x.a, b: x.b}
	if err := again.SetSettler(t.Context(), testSettler()); err != nil {
		t.Fatal(err)
	}
	if !again.AlertsSettled() {
		t.Error("a start after the backfill is not settled")
	}
	again.backfill()
	want := oldSettled(n)
	want[n] = 0
	again.want("a second run read the log again", want)
	if now, _, _ := again.Setting(t.Context(), SettledKey); string(now) != string(state) {
		t.Errorf("%s: %s, before %s", SettledKey, now, state)
	}
}

// Another version of the rules runs the backfill again, over the open
// rows: what a new rule settles is settled, and nothing is opened.
func TestBackfillOtherRules(t *testing.T) {
	t.Parallel()
	x := unsettling(t)
	n := x.logOld()
	if err := x.SetSettler(t.Context(), testSettler()); err != nil {
		t.Fatal(err)
	}
	x.backfill()
	x.write(say(x.a, "slots", worked, settledDoc{}))
	y := settling{Store: reopen(t, x.Store, ""), t: t, a: x.a, b: x.b}
	other := testSettler()
	other.Rules = 2
	other.Settles = func(line Event) (Settling, error) { return Settling{Kinds: []string{"backup"}}, nil }
	if err := y.SetSettler(t.Context(), other); err != nil {
		t.Fatal(err)
	}
	if y.AlertsSettled() {
		t.Fatal("settled by rules of another version")
	}
	y.backfill()
	want := oldSettled(n)
	want[n+6] = n + 7
	y.want("other rules", want)
}

// A backfill stopped between two transactions goes on where it was, with
// the writer's lines between them, and the marks of what was open below.
func TestBackfillResumes(t *testing.T) {
	testkit.Swapping(t)
	keepChunk, keepPage, keepLines := backfillChunk, settlePage, backfillPage
	backfillChunk, settlePage, backfillPage = 2, 2, 2
	t.Cleanup(func() { backfillChunk, settlePage, backfillPage, backfillStep = keepChunk, keepPage, keepLines, nil })
	x := unsettling(t)
	first := x.next()
	x.write(say(0, "command", failed, settledDoc{Key: "k"}), say(0, "state", worked, settledDoc{}))
	n := x.logOld()
	x.write(say(0, "command", worked, settledDoc{Key: "k", OK: true})) // settles the row below where the backfill stops
	if err := x.SetSettler(t.Context(), testSettler()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	steps := 0
	backfillStep = func() {
		if steps++; steps == 1 {
			cancel()
		}
	}
	if err := x.BackfillSettled(ctx); !errors.Is(err, context.Canceled) || x.AlertsSettled() {
		t.Fatalf("a backfill stopped: %v, settled %v", err, x.AlertsSettled())
	}
	x.write(say(x.a, "backup", worked, settledDoc{})) // settles the row the backfill has not reached
	x.backfill()
	want := oldSettled(n)
	want[first], want[n], want[n+6] = n+7, n+8, n+8
	x.want("the second run", want)
	if steps < 4 {
		t.Errorf("%d transactions, want one of 2 ids each", steps)
	}
}

// The rows ended by their time are marked by the daily pass and no more
// among the open ones; the prune spares an open row that a person
// settles, however old, and takes it once it is settled, as it takes a
// row whose kind something else settles; a row whose settling line is
// gone stays settled.
func TestPruneSparesWhatAPersonSettles(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	old := func(e Event) Event { e.Time = time.Now().AddDate(0, 0, -60); return e }
	n := x.next()
	recent := say(x.b, "backup", failed, settledDoc{})
	x.write(old(say(x.a, "open_setup", failed, settledDoc{})), old(say(x.a, "backup", failed, settledDoc{})),
		old(say(0, "hold", failed, settledDoc{Ends: "2026-01-01T00:00:00Z"})), recent, old(say(x.b, "backup", worked, settledDoc{})), say(x.b, "state", worked, settledDoc{}))
	if err := x.settleEnded(t.Context(), time.Now(), nil); err != nil {
		t.Fatal(err)
	}
	x.want("the daily pass", map[int64]int64{n: 0, n + 1: 0, n + 2: n + 2, n + 3: n + 4})
	if removed, err := x.PruneEvents(t.Context(), time.Now()); err != nil || removed != 3 {
		t.Fatalf("pruned %d (%v), want the backup, the hold and the settling line", removed, err)
	}
	x.want("the prune", map[int64]int64{n: 0, n + 3: n + 4})
	x.write(say(x.a, "settled", worked, settledDoc{Line: n}))
	if removed, err := x.PruneEvents(t.Context(), time.Now()); err != nil || removed != 1 {
		t.Fatalf("pruned %d (%v) once settled, want the one", removed, err)
	}
}

// The prune takes the open rows of the kinds anybody can have written
// (ByAge) by their age, beside others a person settles, which it spares
// in chunks of rows of the same few times; the marks of what is open that
// the prune leaves behind settle nothing wrong.
func TestPruneTakesByAgeWhatAnybodyWrites(t *testing.T) {
	testkit.Swapping(t)
	keep := pruneChunk
	pruneChunk = 7
	t.Cleanup(func() { pruneChunk = keep })
	x := newSettling(t)
	n := x.next()
	want := map[int64]int64{}
	var batch []Event
	for i := range int64(60) {
		kind := "login_failed"
		if i%3 == 0 {
			kind, want[n+i] = "second_factor_reset", 0
		}
		e := say(0, kind, failed, settledDoc{})
		e.Visibility, e.Time = VisibilityAudit, time.Now().AddDate(0, 0, -60).Add(time.Duration(i/20)*time.Hour)
		batch = append(batch, e)
	}
	recent := say(0, "login_failed", failed, settledDoc{})
	want[n+60] = 0
	x.write(append(batch, recent)...)
	if removed, err := x.PruneEvents(t.Context(), time.Now()); err != nil || removed != 40 {
		t.Fatalf("pruned %d (%v), want the 40 old failed sign-ins", removed, err)
	}
	x.want("the prune", want)
	x.write(say(0, "settled", worked, settledDoc{Line: n + 1}), say(0, "settled", worked, settledDoc{Line: n + 60}), say(0, "settled", worked, settledDoc{Line: n}))
	want[n+60], want[n] = n+62, n+63
	x.want("a pruned one and the others by hand", want)
}

// The groups of the open rows are every kind, visibility and level that
// has one, and a page of them is what a read of every row says, whatever
// it asks for.
func TestOpenGroupsAreTheOpenRows(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	rnd := rand.New(rand.NewPCG(1, 2))
	var batch []Event
	for range 400 {
		e := say([]int64{x.a, x.b, 0}[rnd.IntN(3)], []string{"open_setup", "login_failed", "reset", "zone"}[rnd.IntN(4)], []int{LevelInfo, LevelWarn, LevelError}[rnd.IntN(3)], settledDoc{})
		e.Visibility, e.Device = []string{VisibilityRead, VisibilityAudit}[rnd.IntN(2)], []string{"", "0a0101"}[rnd.IntN(2)]
		batch = append(batch, e)
	}
	x.write(batch...)
	if _, err := x.db.Exec(`UPDATE log SET settled_by_id = 1 WHERE id % 3 = 0 OR kind = 'reset' AND level = 8`); err != nil {
		t.Fatal(err)
	}
	all := x.events(EventQuery{CubeIDs: []int64{x.a, x.b}, Server: true, Audit: true})
	level := func(n int) *int { return &n }
	mid := all[len(all)/2].ID
	for name, q := range map[string]EventQuery{
		"all": {Audit: true}, "without the audit's": {}, "with one kind of the audit's": {AuditKinds: []string{"login_failed"}}, "a kind": {Audit: true, Kind: "zone"},
		"errors": {Audit: true, MinLevel: level(LevelError)}, "before": {Audit: true, BeforeID: mid}, "after": {AfterID: mid}, "forward": {Audit: true, AfterID: mid, Forward: true},
		"a device": {Audit: true, Device: "0a0101"}, "none": {Kind: "nothing"}, "before their time": {Audit: true, Before: time.Unix(0, 0)},
	} {
		for _, limit := range []int{5, 1000} {
			q := q
			q.CubeIDs, q.Server, q.Open, q.Limit = []int64{x.a, x.b}, true, true, limit
			var want []int64
			for _, e := range all {
				if e.Level >= LevelWarn && e.SettledByID == 0 && (q.Audit || e.Visibility == VisibilityRead || slices.Contains(q.AuditKinds, e.Kind)) && (q.Kind == "" || e.Kind == q.Kind) &&
					(q.MinLevel == nil || e.Level >= *q.MinLevel) && (q.BeforeID == 0 || e.ID < q.BeforeID) && e.ID > q.AfterID && (q.Device == "" || e.Device == q.Device) && q.Before.IsZero() {
					want = append(want, e.ID)
				}
			}
			if q.Forward {
				slices.Reverse(want)
			}
			var got []int64
			for _, e := range x.events(q) {
				got = append(got, e.ID)
			}
			if want = want[:min(limit, len(want))]; !slices.Equal(got, want) {
				t.Errorf("%s, at most %d: %v, want %v", name, limit, got, want)
			}
		}
	}
	for _, cube := range []int64{x.a, x.b, 0} {
		groups, err := readOpenGroups(t.Context(), x.db, cube, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := map[openGroup]bool{}
		for _, e := range all {
			if e.CubeID == cube && e.Level >= LevelWarn && e.SettledByID == 0 {
				want[openGroup{cube, e.Kind, e.Visibility, e.Level}] = true
			}
		}
		if len(groups) != len(want) || slices.ContainsFunc(groups, func(g openGroup) bool { return !want[g] }) || len(want) < 12 {
			t.Errorf("cube %d: the groups %v, want %v, 12 at least", cube, groups, want)
		}
	}
}

func (x settling) events(q EventQuery) []Event {
	x.t.Helper()
	page, err := x.Events(x.t.Context(), q)
	if err != nil {
		x.t.Fatal(err)
	}
	return page
}

// A settler set while the store cannot be read is there all the same: the
// lines written then settle, and the store is not settled before the
// backfill has looked, though it was through before.
func TestSetSettlerWithoutTheState(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	x.write(say(x.a, "backup", worked, settledDoc{}))
	x.backfill()
	y := settling{Store: reopen(t, x.Store, ""), t: t, a: x.a, b: x.b}
	done, cancel := context.WithCancel(t.Context())
	cancel()
	if err := y.SetSettler(done, testSettler()); err != nil {
		t.Fatal(err)
	}
	if y.AlertsSettled() {
		t.Error("settled, though the state was not read")
	}
	n := y.next()
	y.write(say(y.a, "backup", failed, settledDoc{}), say(y.a, "backup", worked, settledDoc{}))
	y.want("written before the backfill", map[int64]int64{n: n + 1})
	y.backfill()
	if !y.AlertsSettled() {
		t.Error("not settled after the backfill")
	}
}

// The worst level of the open rows, by the Cubes, the visibility and the
// kinds left out; and a page of them with one kind of the audit's alone.
func TestOpenLevel(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	audit := say(0, "login_failed", LevelError, settledDoc{})
	audit.Visibility = VisibilityAudit
	x.write(say(x.a, "backup", failed, settledDoc{}), say(x.b, "hold", LevelError, settledDoc{}), audit)
	reset := say(0, "second_factor_reset", failed, settledDoc{})
	reset.Visibility = VisibilityAudit
	x.write(reset)
	page, err := x.Events(t.Context(), EventQuery{Server: true, Open: true, AuditKinds: []string{"login_failed"}})
	if err != nil || len(page) != 1 || page[0].Kind != "login_failed" {
		t.Errorf("the open rows with one kind of the audit's: %v (%v)", page, err)
	}
	for _, c := range []struct {
		name  string
		cubes []int64
		audit bool
		but   []string
		want  int
	}{
		{"every", []int64{x.a, x.b}, true, nil, LevelError},
		{"without the audit's", []int64{x.a}, false, nil, LevelWarn},
		{"a kind left out", []int64{x.a, x.b}, false, []string{"hold"}, LevelWarn},
		{"none", nil, false, nil, 0},
	} {
		if got, err := x.OpenLevel(t.Context(), c.cubes, c.audit, c.but); err != nil || got != c.want {
			t.Errorf("%s: %d (%v), want %d", c.name, got, err, c.want)
		}
	}
}

// The reads of the settling go to their kinds' rows in log_open, in the
// order of the ids, on 100,000 open rows (3000 under -short), and list
// the groups by a seek for each; the backfill walks the table by its ids;
// a line whose kinds have no open row reads nothing.
func TestSettlingPlans(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	n := 20000
	if testing.Short() {
		n = 3000
	}
	if _, err := x.db.Exec(`WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i + 1 FROM n WHERE i < ? - 1)
		INSERT INTO log (uuid, cube_id, time, kind, source, level, data)
		SELECT 'open-' || i, ?, '2026-12-01T00:00:00.000Z', CASE WHEN i % 10 = 0 THEN 'hold' ELSE 'open_setup' END, 'system', 4, '{"ends":"2026-01-01T00:00:00Z"}' FROM n`, n, x.a); err != nil {
		t.Fatal(err)
	}
	if _, err := x.db.Exec(`ANALYZE`); err != nil {
		t.Fatal(err)
	}
	by, device := testSettler(), "0a0101"
	at := x.next()
	for _, cube := range []int64{x.a, 0} {
		groups := []openGroup{{cube, "hold", VisibilityRead, LevelWarn}, {cube, "login_failed", VisibilityAudit, LevelWarn}}
		for name, c := range map[string]struct {
			bound string // of the walk's ids
			build func() (string, []any)
		}{
			"a page of one group": {"", func() (string, []any) { return openQuery(EventQuery{}, cube, groups[:1], 1000) }},
			"a page of open rows": {"", func() (string, []any) { return openQuery(EventQuery{}, cube, groups, 1000) }},
			"its next page":       {" AND id<?", func() (string, []any) { return openQuery(EventQuery{BeforeID: at}, cube, groups, 1000) }},
			"a page after a line, by its newest row": {" AND id>? AND id<?", func() (string, []any) {
				return openQuery(pageBound(EventQuery{AfterID: 1}, at), cube, groups, 1000)
			}},
			"the settler's read":         {" AND id<?", func() (string, []any) { return settleQuery(groups[0], at, nil) }},
			"the settler's, of a device": {" AND id<?", func() (string, []any) { return settleQuery(groups[0], at, &device) }},
			"the daily pass":             {" AND id>?", func() (string, []any) { return endedQuery(cube, 0, groups) }},
		} {
			query, args := c.build()
			// the look-up of a merged device's life is by its row
			// alone, beside each row read
			plan := strings.ReplaceAll(queryPlan(t, x.Store, query, args...), "; CORRELATED SCALAR SUBQUERY 1; SEARCH p USING INTEGER PRIMARY KEY (rowid=?)", "")
			walk := "SEARCH log USING INDEX log_open (cube_id=? AND kind=? AND visibility=? AND level=?" + c.bound + ")"
			if plan == walk {
				continue // of one group
			}
			if strings.Count(plan, walk) != len(groups) || !strings.Contains(plan, "SEARCH log USING INTEGER PRIMARY KEY (rowid=?)") || strings.Contains(plan, "SCAN log") || strings.Contains(plan, walk+"; USE TEMP") {
				t.Errorf("%s of cube %d: %s", name, cube, plan)
			}
		}
		query, args := openGroupsQuery(cube)
		plan := queryPlan(t, x.Store, query, args...)
		seeks := strings.Count(plan, "SEARCH log USING INDEX log_open (cube_id=?")
		if seeks != 4 || !strings.Contains(plan, "log_open (cube_id=? AND kind=? AND visibility=? AND level>?)") || !strings.Contains(plan, "log_open (cube_id=? AND kind=? AND visibility>?)") ||
			!strings.Contains(plan, "log_open (cube_id=? AND kind>?)") || !strings.Contains(plan, "SEARCH l USING INTEGER PRIMARY KEY (rowid=?)") || strings.Contains(plan, "SCAN log") || strings.Contains(plan, "TEMP B-TREE") {
			t.Errorf("the groups of cube %d: %s", cube, plan)
		}
	}
	query, args := backfillQuery(0, 5000, by.Kinds)
	if plan := queryPlan(t, x.Store, query, args...); plan != "SEARCH log USING INTEGER PRIMARY KEY (rowid>? AND rowid<?)" {
		t.Errorf("the backfill: %s", plan)
	}
	if err := x.settleEnded(t.Context(), time.Now(), nil); err != nil {
		t.Fatal(err)
	}
	holds, err := x.Events(t.Context(), EventQuery{CubeID: x.a, Open: true, Kind: "hold"})
	if err != nil || len(holds) != 0 {
		t.Errorf("%d holds open after the daily pass (%v)", len(holds), err)
	}
	// A canceled context fails any read: a line that settles nothing of
	// what is open makes none.
	tx, err := x.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	open, err := x.openKinds(t.Context(), tx)
	if err != nil {
		t.Fatal(err)
	}
	done, cancel := context.WithCancel(t.Context())
	cancel()
	line := say(x.a, "backup", worked, settledDoc{})
	line.ID = at
	if err := x.settleLine(done, tx, &by, line, open); err != nil {
		t.Errorf("a line whose kinds have no open row read the store: %v", err)
	}
	open[openGroup{x.a, "backup", VisibilityRead, LevelWarn}] = true
	if err := x.settleLine(done, tx, &by, line, open); !errors.Is(err, context.Canceled) {
		t.Errorf("a line whose kind is marked open read nothing: %v", err)
	}
	open[openGroup{x.a, "command", VisibilityRead, LevelWarn}] = true
	for ok, want := range map[bool]error{false: nil, true: context.Canceled} {
		line := say(x.a, "command", worked, settledDoc{OK: ok})
		line.ID, line.Device = at, device
		if err := x.settleLine(done, tx, &by, line, open); !errors.Is(err, want) {
			t.Errorf("a command with ok %v beside an open one: %v, want %v", ok, err, want)
		}
	}
}

// A file at 302 gets the column, empty, with its rows kept; a binary for
// 302 is refused the file and told the way back; the down part takes it
// to 302's schema. Rows that a binary for 302 writes then have no state,
// and once up again the backfill reaches them, though it had been through.
func TestMigrationLogSettled(t *testing.T) {
	t.Parallel()
	clock := fixedClock()
	dir302 := t.TempDir()
	migrateOnly(t, dir302, migrationsUpTo(t, 302), clock)
	want := fileSchema(t, rawDB(t, dir302))
	x := unsettling(t)
	n := x.logOld()
	if err := x.SetSettler(t.Context(), testSettler()); err != nil {
		t.Fatal(err)
	}
	x.backfill()
	dir := x.Dir()
	x.Close()
	if _, err := Open(dir, Options{Logger: quiet(), migrations: migrationsUpTo(t, 302), readerVersion: 302}); err == nil || !strings.Contains(err.Error(), "store downgrade") {
		t.Fatalf("a binary for 302: %v, want a refusal that names massimo store downgrade", err)
	}
	if _, err := Downgrade(dir, 302, Options{Logger: quiet()}); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	if got := fileSchema(t, db); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("after the down part:\n%v\nwant the schema of 302:\n%v", got, want)
	}
	if _, err := db.Exec(`INSERT INTO log (uuid, cube_id, time, kind, source, level, data) VALUES ('older', ?, '2026-12-20T00:00:00.000Z', 'backup', 'system', 0, '{}')`, x.a); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	y := settling{Store: openFresh(t, dir), t: t, a: x.a, b: x.b}
	if err := y.SetSettler(t.Context(), testSettler()); err != nil {
		t.Fatal(err)
	}
	if y.AlertsSettled() {
		t.Fatal("the state of before the downgrade is kept")
	}
	y.backfill()
	up := oldSettled(n)
	up[n+6] = n + 7
	y.want("up again", up)
}

// A restore of the history moves the ids the log's rows name with the
// rows, of a backup that has the state, of one whose rows have none yet,
// and of a file of schema 302, from before the state; the settled line of
// the last two then names the moved row for the backfill; the state of
// the backfill goes, and AlertsSettled says no until it ran again. A
// heating unit's settled line names its moved row as a settled line does.
func TestRestoreSettled(t *testing.T) {
	t.Parallel()
	const settled = `{"kind":"settled","line":%d,"summary":{"line":%[1]d,"kind":"open_setup"}}`
	with := func(t *testing.T, x settling) (string, int64) {
		n := x.next()
		x.write(say(0, "open_setup", failed, settledDoc{}), say(0, "open_setup", failed, settledDoc{}),
			Event{Kind: "settled", Source: "system", Data: json.RawMessage(fmt.Sprintf(settled, n))},
			Event{Kind: "unit_settled", Source: "system", Data: json.RawMessage(fmt.Sprintf(`{"summary":{"line":%d}}`, n))})
		return backupDir(t, x.Store), n
	}
	for name, c := range map[string]struct {
		settler bool // before the backup's rows are written
		backup  func(*testing.T, settling) (from string, first int64)
	}{
		"a backup with the state":        {true, with},
		"a backup of rows without state": {false, with},
		"a backup of schema 302": {false, func(t *testing.T, x settling) (string, int64) {
			dir := t.TempDir()
			migrateOnly(t, dir, migrationsUpTo(t, 302), time.Now)
			db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
			if err != nil {
				t.Fatal(err)
			}
			for i, e := range []Event{{Kind: "open_setup", Level: failed, Data: json.RawMessage(`{}`)}, {Kind: "open_setup", Level: failed, Data: json.RawMessage(`{}`)},
				{Kind: "settled", Data: json.RawMessage(fmt.Sprintf(settled, 1))}} {
				if _, err := db.Exec(`INSERT INTO log (id, uuid, time, kind, source, level, data) VALUES (?, ?, '2026-12-20T00:00:00.000Z', ?, 'system', ?, ?)`,
					i+1, fmt.Sprintf("old-%d", i), e.Kind, e.Level, string(e.Data)); err != nil {
					t.Fatal(err)
				}
			}
			var version, columns int
			if err := db.QueryRow(`SELECT (SELECT max(version) FROM schema_version), (SELECT count(*) FROM pragma_table_info('log') WHERE name = 'settled_by_id')`).Scan(&version, &columns); err != nil || version != 302 || columns != 0 {
				t.Fatalf("the backup is of schema %d with %d columns of the state (%v)", version, columns, err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			openFresh(t, dir).Close() // brought to this schema, as internal/serverbackup brings it
			return dir, 1
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			x := unsettling(t)
			by := testSettler()
			by.Settles = func(line Event) (Settling, error) {
				if line.Kind == "unit_settled" { // names its line, settles none here
					return Settling{}, nil
				}
				var d struct{ Summary struct{ Line int64 } }
				err := json.Unmarshal(line.Data, &d)
				return Settling{Line: d.Summary.Line}, err
			}
			set := func() {
				if err := x.SetSettler(t.Context(), by); err != nil {
					t.Fatal(err)
				}
			}
			if c.settler {
				set()
			}
			from, n := c.backup(t, x)
			if !c.settler {
				set()
			}
			x.backfill()
			for range 4 {
				x.write(say(0, "server_started", worked, settledDoc{}))
			}
			base := x.next() - 1
			if _, err := x.Restore(t.Context(), RestoreSelection{Scopes: []string{ScopeHistory}, Source: from}); err != nil {
				t.Fatal(err)
			}
			if _, ok, err := x.Setting(t.Context(), SettledKey); ok || err != nil || x.AlertsSettled() {
				t.Errorf("after the restore: %s set %v (%v), settled %v", SettledKey, ok, err, x.AlertsSettled())
			}
			if c.settler {
				x.want("the ids moved", map[int64]int64{base + n: base + n + 2, base + n + 1: 0})
			}
			x.backfill()
			x.want("the backfill after it", map[int64]int64{base + n: base + n + 2, base + n + 1: 0})
			// the unit's line of the backups written here; schema 302 had none
			var named []int64
			rows, err := x.db.Query(`SELECT json_extract(data, '$.summary.line') FROM log WHERE kind = 'unit_settled' AND id > ?`, base)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			for rows.Next() {
				var line int64
				if err := rows.Scan(&line); err != nil {
					t.Fatal(err)
				}
				named = append(named, line)
			}
			if name != "a backup of schema 302" && !slices.Equal(named, []int64{base + n}) {
				t.Errorf("the unit's settled line names %v, want %d", named, base+n)
			}
		})
	}
}

// A line of a room settles as any other and keeps its room and its
// setpoint source, also the one written again without a room that a
// restore removed; and a restore of the history moves the settled ids and
// keeps the room of a row, or clears it, of the same rows.
func TestSettledWithRooms(t *testing.T) {
	t.Parallel()
	x := newSettling(t)
	rooms, err := x.SyncRooms(t.Context(), x.a, []uint8{1})
	if err != nil || len(rooms) != 1 {
		t.Fatalf("%+v %v", rooms, err)
	}
	room, gone := rooms[0].ID, rooms[0].ID+100
	n := x.next()
	of := func(room int64, level int, doc settledDoc) Event {
		e := say(x.a, "command", level, doc)
		e.RoomID, e.SetBy = room, "user"
		return e
	}
	x.write(of(room, failed, settledDoc{Key: "1"}), of(gone, failed, settledDoc{Key: "2"}),
		of(room, worked, settledDoc{Key: "1", OK: true}), of(gone, worked, settledDoc{Key: "2", OK: true}))
	check := func(what string, n int64) {
		t.Helper()
		x.want(what, map[int64]int64{n: n + 2, n + 1: n + 3})
		page, err := x.Events(t.Context(), EventQuery{CubeID: x.a, Setpoints: true})
		if err != nil || len(page) != 4 {
			t.Fatalf("%s: %+v %v", what, page, err)
		}
		for i, e := range page { // newest first: the rows of the room gone and of the room in turn
			if want := int64(i%2) * room; e.RoomID != want || e.SetBy != "user" {
				t.Errorf("%s: row %d of room %d by %q, want room %d by user", what, e.ID, e.RoomID, e.SetBy, want)
			}
		}
	}
	check("written", n)
	from := backupDir(t, x.Store)
	x.write(say(0, "server_started", worked, settledDoc{}))
	base := x.next() - 1
	if _, err := x.Restore(t.Context(), RestoreSelection{Scopes: []string{ScopeHistory}, Source: from}); err != nil {
		t.Fatal(err)
	}
	check("restored", base+n)
}
