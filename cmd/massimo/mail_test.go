// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// massimo server mail off turns the switch off and keeps the other settings and
// the password, with an audit row; any other command is refused.
func TestMailOff(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	st := storekit.Open(t, dir)
	password := "smtp-secret-1"
	if _, _, err := st.SetMail(ctx, func(m *store.Mail) error {
		m.On, m.Host, m.From, m.User = true, "mail.example.org", "massimo@example.org", "massimo"
		return nil
	}, &password, 0); err != nil {
		t.Fatal(err)
	}
	// an owner whose first password is new, which the API's change of the
	// mail settings waits for: the command on the box asks for none
	if _, err := st.AddUser(ctx, store.User{Name: "root", Role: store.RoleOwner}, "", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.SetPassword(ctx, "root", "a placeholder 1", 0); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := mailCommand([]string{"off"}, &out); err != nil || !strings.HasPrefix(out.String(), "mail is off") {
		t.Fatalf("mail off: %q %v", out.String(), err)
	}
	m, secret, err := st.Mail(ctx)
	if err != nil || m.On || m.Host != "mail.example.org" || secret.Password != password {
		t.Errorf("after mail off: %+v %+v %v", m, secret, err)
	}
	rows, err := st.AuditList(ctx, time.Time{}, 0, "")
	if err != nil || len(rows) != 1 || rows[0].Action != "mail.update" || strings.Contains(string(rows[0].Detail), password) {
		t.Errorf("audit: %+v %v", rows, err)
	}
	// no owner is told from the box, which the log warns of, once: switched
	// off already, nothing is silenced
	untold := func() int {
		t.Helper()
		events := storekit.Events(t, st, store.EventQuery{Kind: "mail", Limit: 10})
		for _, ev := range events {
			if ev.Level != store.LevelWarn || !strings.Contains(string(ev.Data), `"untold"`) {
				t.Errorf("the log: %+v %s", ev, ev.Data)
			}
		}
		return len(events)
	}
	if k := untold(); k != 1 {
		t.Errorf("%d warnings", k)
	}
	if err := mailCommand([]string{"off"}, &out); err != nil || untold() != 1 {
		t.Errorf("off again: %v, %d warnings", err, untold())
	}
	for _, args := range [][]string{nil, {"on"}, {"off", "now"}} {
		if err := mailCommand(args, &out); err == nil {
			t.Errorf("mail %v: taken", args)
		}
	}
}
