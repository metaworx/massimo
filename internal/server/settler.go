// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What settles an alert, as the store applies it (AP AlertsStored v1.3,
// Block 2): settleRules and bySettle as a store.Settler, asked in the
// transaction that writes a line, and by the backfill of the rows from
// before (docs/store.md section 9 (d), "The open alerts"). It decides
// from the lines alone and never reads the store.

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// settleVersion is the version of what settles what: raise it with every
// change of settleRules or of a function it names, so that the backfill
// runs again over the alerts still open (TestSettleVersion). 5: main and
// the heating units' line had each taken 4 for other rules, main for the
// room in a line's summary (sameCommand), the line for the units' lines,
// and mail brought its rule for its own warnings; a store from either is
// to run all of these once.
const settleVersion = 5

// alertBackfillRetry is how long the server waits after a backfill that
// failed before it tries again.
const alertBackfillRetry = time.Minute

// settles reports whether a later line settles an alert: a person's
// settled line naming it, where a person settles its kind, or its
// counterpart, of the same Cube.
func settles(alert, later *event) bool {
	if bySettle(alert.Kind) && settledBy(alert, later) {
		return true
	}
	rule := settleRules[alert.Kind]
	return later.ID > alert.ID && later.CubeSerial == alert.CubeSerial && canSettle(rule, later) && (rule.match == nil || rule.match(alert, later))
}

// ended reports whether an alert has settled by itself by now.
func ended(alert *event, now time.Time) bool {
	rule := settleRules[alert.Kind]
	return rule.ends != nil && !rule.ends(alert).After(now)
}

// timedKinds are the kinds that settle by themselves, by name.
func timedKinds() []string {
	var out []string
	for kind, rule := range settleRules {
		if rule.ends != nil {
			out = append(out, kind)
		}
	}
	slices.Sort(out)
	return out
}

// alertSettler is the store's Settler of settleRules. Of a line that can
// settle no alert, as most of a settling kind, it says so by itself, and
// the store reads none for it.
func alertSettler() store.Settler {
	by := store.Settler{Rules: settleVersion, Kinds: []string{"settled", "unit_settled"}, Timed: timedKinds()}
	settled := map[string][]string{} // the kinds a kind of line may settle
	for kind, rule := range settleRules {
		for _, k := range rule.by {
			settled[k] = append(settled[k], kind)
			by.Kinds = append(by.Kinds, k)
		}
		if !bySettle(kind) {
			by.NotByHand = append(by.NotByHand, kind)
		} else if rule.byAge {
			by.ByAge = append(by.ByAge, kind)
		}
	}
	slices.Sort(by.Kinds)
	by.Kinds = slices.Compact(by.Kinds)
	slices.Sort(by.NotByHand)
	slices.Sort(by.ByAge)
	by.Ends = func(alert store.Event) (time.Time, error) {
		a, err := rowEvent(alert)
		if err != nil {
			return time.Time{}, err
		}
		return settleRules[a.Kind].ends(&a), nil
	}
	by.Settles = func(line store.Event) (store.Settling, error) {
		l, err := rowEvent(line)
		if err != nil {
			return store.Settling{}, err
		}
		if l.Kind == "settled" || l.Kind == "unit_settled" {
			return store.Settling{Line: summaryID(&l, "line")}, nil
		}
		what := store.Settling{SameDevice: true, Match: func(alert store.Event) (bool, error) {
			a, err := rowEvent(alert)
			return err == nil && settles(&a, &l), err
		}}
		for _, kind := range settled[l.Kind] {
			if rule := settleRules[kind]; canSettle(rule, &l) {
				what.Kinds = append(what.Kinds, kind)
				what.SameDevice = what.SameDevice && rule.device
			}
		}
		return what, nil
	}
	return by
}

// SettleAlertsIn has a store without a server settle as a line of it is
// written, for the lines that settle an alert from outside the server: the
// maintenance mode's, of the command line (CommandLineMaintenanceOff) and
// of a phone's app (AppMaintenance).
func SettleAlertsIn(ctx context.Context, st *store.Store) error {
	return st.SetSettler(ctx, alertSettler())
}

// rowEvent is the event of a row, for settleRules: its id, its kind, its
// level and its room the row's, its Cube told by the row's id.
func rowEvent(row store.Event) (event, error) {
	var ev event
	if err := json.Unmarshal(row.Data, &ev); err != nil {
		return ev, err
	}
	ev.ID, ev.Kind, ev.Level, ev.CubeSerial = row.ID, row.Kind, store.LevelName(row.Level), ""
	ev.roomRow = row.RoomID
	if row.CubeID != 0 {
		ev.CubeSerial = strconv.FormatInt(row.CubeID, 10)
	}
	return ev, nil
}

// setAlertSettler gives the store what settles an alert, at New: before
// any line is written. A store that has one, of an earlier server on it,
// has the same.
func (s *Server) setAlertSettler(st *store.Store) {
	if err := st.SetSettler(context.Background(), alertSettler()); err != nil && !errors.Is(err, store.ErrSettlerSet) {
		s.log.Error("the log's alerts are not settled as their lines are written", "error", err)
	}
}

// backfillAlerts brings the rows from before the store had the rules to
// their state, at the start and after each restore of the history
// (backfillAlertsSoon), until ctx ends. Until it is through the alerts
// are pending.
func (s *Server) backfillAlerts(ctx context.Context, st *store.Store) {
	if st.ReadOnly() {
		return
	}
	for {
		if s.beforeBackfill != nil {
			s.beforeBackfill()
		}
		var again <-chan time.Time
		if err := st.BackfillSettled(ctx); err != nil && ctx.Err() == nil {
			s.log.Warn("the log's alerts are not brought to their stored state; tried again", "in", alertBackfillRetry, "error", err)
			again = time.After(alertBackfillRetry)
		}
		select {
		case <-ctx.Done():
			return
		case <-s.backfillWake:
		case <-again:
		}
	}
}

// backfillAlertsSoon asks for backfillAlerts after a restore, which may
// have replaced the log.
func (s *Server) backfillAlertsSoon() {
	select {
	case s.backfillWake <- struct{}{}:
	default: // asked already
	}
}
