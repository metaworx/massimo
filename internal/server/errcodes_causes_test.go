// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"go.metaworx.ch/massimo/internal/cause"
)

// TestCauseCodes holds the causes internal/cause gives (cause.Codes) to
// the codes of errcodes_causes.go: each declared with the same params in
// the same order, detail last, with which its English format ends, and
// no code declared there that cause does not give. TestErrorCodes holds
// the declarations to the page's tables and the documents.
func TestCauseCodes(t *testing.T) {
	t.Parallel()
	declared := map[string]*errCode{}
	for _, c := range errorCodes {
		declared[c.name] = c
	}
	given := map[string]bool{}
	for _, c := range cause.Codes {
		given[c.Name] = true
		d := declared[c.Name]
		if d == nil {
			t.Errorf("cause %s is declared as no error code", c.Name)
			continue
		}
		if !slices.Equal(d.params, c.Params) {
			t.Errorf("code %s: the parameters %v, its cause's %v", c.Name, d.params, c.Params)
		}
		if len(d.params) == 0 || d.params[len(d.params)-1] != "detail" || !strings.HasSuffix(d.format, " (%s)") {
			t.Errorf("code %s: %q %v does not end with the detail", c.Name, d.format, d.params)
		}
	}
	file, err := parser.ParseFile(token.NewFileSet(), "errcodes_causes.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isCall(call, "errorCode") || len(call.Args) == 0 {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok {
			return true // TestErrorCodes refuses it
		}
		found++
		if name, _ := strconv.Unquote(lit.Value); !given[name] {
			t.Errorf("errcodes_causes.go declares %s, which internal/cause does not give", name)
		}
		return true
	})
	if found != len(cause.Codes) {
		t.Errorf("errcodes_causes.go declares %d codes, internal/cause gives %d", found, len(cause.Codes))
	}
}

// causeFailure keeps an error's text with the code and params of its
// cause, or of a refusal of the server's own, and its text alone where
// it has neither; a deadline passed is timed_out, no command's.
func TestCauseFailure(t *testing.T) {
	t.Parallel()
	refused := fmt.Errorf("GET http://192.0.2.1/index.json: %w", &net.OpError{Op: "dial", Net: "tcp",
		Addr: &net.TCPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 80}, Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)})
	running := refuse(http.StatusConflict, codeUpdateRunning)
	unknown := errors.New("something else")
	for _, tc := range []struct {
		err  error
		want failure
	}{
		{nil, failure{}},
		{refused, failure{Error: refused.Error(), Code: "connection_refused",
			Params: map[string]any{"address": "192.0.2.1:80", "detail": refused.Error()}}},
		{context.DeadlineExceeded, failure{Error: "context deadline exceeded", Code: "timed_out",
			Params: map[string]any{"detail": "context deadline exceeded"}}},
		{running, failure{Error: "an update is running", Code: "update_running"}},
		{unknown, failure{Error: "something else"}},
	} {
		if got := causeFailure(tc.err); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("causeFailure(%v) = %+v, want %+v", tc.err, got, tc.want)
		}
	}
}

// causeReason makes an error the nested reason of a refusal it stopped:
// its text, with its cause's code and params, or its text alone.
func TestCauseReason(t *testing.T) {
	t.Parallel()
	if got := causeReason(nil); got != nil {
		t.Errorf("causeReason(nil) = %v", got)
	}
	if got, want := causeReason(errors.New("something else")), map[string]any{"error": "something else"}; !reflect.DeepEqual(got, want) {
		t.Errorf("no cause: %v, want %v", got, want)
	}
	err := &cause.HTTPStatus{Code: http.StatusNotFound, Where: "GET https://example.org/index.json"}
	status, body := refusalBody(t, refuseSaying(http.StatusBadGateway, "the target failed: "+err.Error(), codeBackupTargetFailed, causeReason(err)))
	want := `{
  "code": "backup_target_failed",
  "error": "the target failed: GET https://example.org/index.json: 404 Not Found",
  "params": {
    "reason": {
      "code": "http_status",
      "error": "GET https://example.org/index.json: 404 Not Found",
      "params": {
        "detail": "GET https://example.org/index.json: 404 Not Found",
        "status": 404
      }
    }
  }
}
`
	if status != http.StatusBadGateway || body != want {
		t.Errorf("%d\n%s\nwant %d\n%s", status, body, http.StatusBadGateway, want)
	}
}
