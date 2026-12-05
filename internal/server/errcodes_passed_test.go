// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"testing"

	"go.metaworx.ch/massimo/internal/cubelan"
)

// faultyConn is a Cube client's connection whose writes fail with the
// error fault holds, while it holds one. Its reads go on, so that the
// client keeps the connection and counts as connected.
type faultyConn struct {
	net.Conn
	fault *atomic.Pointer[error]
}

func (c faultyConn) Write(b []byte) (int, error) {
	if err := c.fault.Load(); err != nil {
		return 0, *err
	}
	return c.Conn.Write(b)
}

// The metadata write, here a room's new name, and pairing's start and
// stop answer a send that meets no connection with 502, the send's text
// and cube_not_connected; a send that fails otherwise keeps no code (AP
// ChangeRaces v1.3, Block 6, D11-B). To the Cube client a write that
// fails meets no connection, but for one that runs into its own
// deadline. The connection stays up while its writes fail, so that
// pairing's start, which refuses with 503 before it sends where there is
// no connection, gets to its send.
func TestCodesOfAFailedSend(t *testing.T) {
	t.Parallel()
	var fault atomic.Pointer[error]
	rg := startServer(t, quiet(), withOptions(Options{cubeOptions: func(o *cubelan.Options) {
		o.Dialer = func(ctx context.Context, addr string) (net.Conn, error) {
			var d net.Dialer
			conn, err := d.DialContext(ctx, "tcp", addr)
			if err != nil {
				return nil, err
			}
			return faultyConn{conn, &fault}, nil
		}
	}}))
	const base = "/api/v1/cubes/KEQ0000100"
	for _, tc := range []struct {
		err  error
		want string
	}{
		{errors.New("the line is cut"), "{\n  \"code\": \"cube_not_connected\",\n  \"error\": \"cubelan: not connected: the line is cut\"\n}\n"},
		{os.ErrDeadlineExceeded, "{\n  \"error\": \"i/o timeout\"\n}\n"},
	} {
		fault.Store(&tc.err)
		for _, r := range []struct{ method, path, body string }{
			{"PUT", base + "/rooms/1", `{"name": "Renamed"}`},
			{"POST", base + "/pairing", `{"seconds": 30}`},
			{"DELETE", base + "/pairing", ""},
		} {
			if code, body := rawRequest(t, rg.ts, r.method, r.path, r.body); code != http.StatusBadGateway || body != tc.want {
				t.Errorf("%s %s, the write failing with %q: %d\n%s\nwant 502\n%s", r.method, r.path, tc.err, code, body, tc.want)
			}
		}
	}
}
