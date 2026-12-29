// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

// unitCommand adds an open command of the unit.
func unitCommand(t *testing.T, s *Store, u Unit) Command {
	t.Helper()
	c, err := s.AddCommand(context.Background(), Command{UnitID: u.ID, Action: "unit.set"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func commandIDs(list []Command) []int64 {
	out := []int64{}
	for _, c := range list {
		out = append(out, c.ID)
	}
	return out
}

// Of two who end a command one wins and the other writes nothing; a sent
// row is still open; a state that is not final is refused.
func TestFinishCommand(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _, u := unitBox(t)
	c := unitCommand(t, s, u)
	if err := s.SetCommandState(ctx, c.ID, StateSent, 202, json.RawMessage(`{"id":"x"}`)); err != nil {
		t.Fatal(err)
	}
	won := make(chan bool)
	for _, state := range []string{StateAcknowledged, StateFailed} {
		go func() {
			ok, err := s.FinishCommand(ctx, c.ID, state, -1, json.RawMessage(`{"by":"`+state+`"}`))
			if err != nil {
				t.Error(err)
			}
			won <- ok
		}()
	}
	if a, b := <-won, <-won; a == b {
		t.Fatalf("won: %v %v", a, b)
	}
	got, _, err := s.Command(ctx, c.ID)
	if err != nil || !Final(got.State) || got.Status != 202 || string(got.Result) != `{"by":"`+got.State+`"}` || got.FinishedAt.IsZero() {
		t.Fatalf("%+v %v", got, err)
	}
	if ok, err := s.FinishCommand(ctx, c.ID, StateDropped, 500, nil); err != nil || ok {
		t.Errorf("a final row: %v %v", ok, err)
	}
	if after, _, _ := s.Command(ctx, c.ID); after.Version != got.Version || after.State != got.State {
		t.Errorf("a final row was written: %+v", after)
	}
	other := unitCommand(t, s, u)
	if ok, err := s.FinishCommand(ctx, other.ID, StateSent, 0, nil); err == nil || ok {
		t.Error("sent is no final state")
	}
	if ok, err := s.FinishCommand(ctx, other.ID, StateFailed, 409, nil); err != nil || !ok {
		t.Fatalf("finish: %v %v", ok, err)
	}
	if after, _, _ := s.Command(ctx, other.ID); after.Status != 409 {
		t.Errorf("status %d", after.Status)
	}
	if _, err := s.FinishCommand(ctx, other.ID+100, StateFailed, 0, nil); !errors.Is(err, ErrNoCommand) {
		t.Errorf("no such command: %v", err)
	}
}

// The open commands of a unit are listed and counted oldest first, without
// the finished ones, another unit's and the commands of no unit; ending
// them returns those ended, of a unit or of an integration's units.
func TestOpenAndEndUnitCommands(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	v, _, err := s.PutUnit(ctx, i.ID, "second", []byte(boilerDescription), 0)
	if err != nil {
		t.Fatal(err)
	}
	a, b, done, c := unitCommand(t, s, u), unitCommand(t, s, u), unitCommand(t, s, u), unitCommand(t, s, v)
	if err := s.SetCommandState(ctx, b.ID, StateSent, 202, nil); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.FinishCommand(ctx, done.ID, StateAcknowledged, 200, nil); err != nil || !ok {
		t.Fatal(ok, err)
	}
	cube, err := s.AddCommand(ctx, Command{Action: "setpoint"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct {
		unit int64
		ids  []int64
	}{{u.ID, []int64{a.ID, b.ID}}, {v.ID, []int64{c.ID}}, {0, []int64{a.ID, b.ID, c.ID}}} {
		got, err := s.OpenUnitCommands(ctx, want.unit)
		if err != nil || !slices.Equal(commandIDs(got), want.ids) {
			t.Errorf("unit %d: %v %v, want %v", want.unit, commandIDs(got), err, want.ids)
		}
	}
	if n, err := s.CountOpenUnitCommands(ctx, u.ID); err != nil || n != 2 {
		t.Errorf("count %d %v", n, err)
	}
	for _, q := range []string{openOfUnit, openOfEveryUnit, openOfIntegration, countOpenOfUnit} {
		args := []any{int64(1)}
		if q == openOfEveryUnit {
			args = nil
		}
		if plan := queryPlan(t, s, q, args...); !strings.Contains(plan, "commands_pending") {
			t.Errorf("not by commands_pending: %s", plan)
		}
	}
	ended, err := s.EndUnitCommands(ctx, u.ID, StateDropped, 409, json.RawMessage(`{"code":"gone"}`))
	if err != nil || !slices.Equal(commandIDs(ended), []int64{a.ID, b.ID}) || ended[0].State != StateDropped || ended[0].Status != 409 || string(ended[1].Result) != `{"code":"gone"}` {
		t.Fatalf("ended %+v %v", ended, err)
	}
	if ended, err = s.EndUnitCommands(ctx, u.ID, StateDropped, 409, nil); err != nil || len(ended) != 0 {
		t.Errorf("again: %v %v", ended, err)
	}
	if ended, err = s.EndIntegrationUnitCommands(ctx, i.ID+1, StateDropped, 409, nil); err != nil || len(ended) != 0 {
		t.Errorf("another integration's: %v %v", ended, err)
	}
	// a deleted unit's command too
	if _, err := s.DeleteUnit(ctx, i.ID, "second", 0, nil); err != nil {
		t.Fatal(err)
	}
	if ended, err = s.EndIntegrationUnitCommands(ctx, i.ID, StateFailed, 409, nil); err != nil || !slices.Equal(commandIDs(ended), []int64{c.ID}) {
		t.Errorf("the integration's: %v %v", commandIDs(ended), err)
	}
	if got, _, _ := s.Command(ctx, cube.ID); got.State != StateQueued {
		t.Errorf("a command of no unit ended: %s", got.State)
	}
	if _, err := s.EndUnitCommands(ctx, u.ID, StateQueued, 0, nil); err == nil {
		t.Error("queued is no final state")
	}
}
