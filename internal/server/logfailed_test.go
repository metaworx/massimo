// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// TestLogFailed: a failure that is the request's own cancellation is
// logged at debug, any other at its level (AP MobileApp, D189-A).
func TestLogFailed(t *testing.T) {
	t.Parallel()
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	live := context.Background()
	late, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stop()
	other := errors.New("store: disk full")
	for _, c := range []struct {
		name  string
		ctx   context.Context
		err   error
		level string
	}{
		{"cancelled request", gone, errors.Join(errors.New("store: users"), context.Canceled), "DEBUG"},
		{"cancelled request, another failure", gone, other, "ERROR"},
		{"live request, a cancellation from elsewhere", live, context.Canceled, "ERROR"},
		{"live request, a failure", live, other, "ERROR"},
		{"a request that ran out of time", late, context.DeadlineExceeded, "ERROR"},
	} {
		var buf bytes.Buffer
		log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		logFailed(c.ctx, log, slog.LevelError, "api: users not counted", c.err, "k", 1)
		if out := buf.String(); !strings.Contains(out, "level="+c.level) || !strings.Contains(out, "k=1") || !strings.Contains(out, "error=") {
			t.Errorf("%s: %s", c.name, out)
		}
	}
	// A warn site keeps its level for a real failure.
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	logFailed(context.Background(), log, slog.LevelWarn, "m", other)
	if !strings.Contains(buf.String(), "level=WARN") {
		t.Errorf("warn site: %s", buf.String())
	}
	// A cancelled request's failure is quiet at the default level.
	buf.Reset()
	logFailed(gone, log, slog.LevelError, "m", context.Canceled)
	if buf.Len() != 0 {
		t.Errorf("default level logged: %s", buf.String())
	}
}

// TestCancelledRequestLogsNoError: a request whose client has gone, through
// the authentication, logs nothing at error (AP MobileApp v1.7, D189-A).
func TestCancelledRequestLogsNoError(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")), withLog(slog.LevelDebug))
	if _, err := r.st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "pw", 0); err != nil {
		t.Fatal(err)
	}
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil).WithContext(gone)
	req.Header.Set("Authorization", "Bearer not-a-token")
	mark := r.log.Mark()
	r.s.authorize(httptest.NewRecorder(), req, capAny, routeSelf)
	r.log.HasNot(t, mark, "an error line for a request nobody waits for", func(rec testkit.Record) bool { return rec.Level >= slog.LevelError })
}
