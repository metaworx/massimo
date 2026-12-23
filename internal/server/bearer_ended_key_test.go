// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The writes that give a key, a new one, an approval's, another secret or
// a longer life, ask the request's own bearer again as they write, after
// the server's second admission of the request has passed it.

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// keyWrite is one such write: its request, the status where it is done,
// and what says that nothing was written.
type keyWrite struct {
	method, path, body string
	done               int
	untouched          func()
}

// keyWrites are the writes, each prepared on a rig: on bert's key, a new
// one for bert, and the approval of an integration's request.
var keyWrites = []struct {
	what    string
	prepare func(t *testing.T, g bearerRig) keyWrite
}{
	{"a new secret", func(t *testing.T, g bearerRig) keyWrite {
		t.Helper()
		key, secret, path := bertsKey(t, g)
		return keyWrite{"POST", path + "/rekey", "", 200, func() {
			if tok, ok, err := g.st.TokenByHash(t.Context(), store.HashToken(secret)); err != nil || !ok || tok.ID != key.ID {
				t.Errorf("the key's secret no longer stands: %v %v", ok, err)
			}
		}}
	}},
	{"its life", func(t *testing.T, g bearerRig) keyWrite {
		t.Helper()
		key, _, path := bertsKey(t, g)
		return keyWrite{"PUT", path, `{"idle_exempt":true,"allowed_from":["192.0.2.0/24"]}`, 200, func() {
			if tok, _, err := g.st.Token(t.Context(), key.ID); err != nil || tok.IdleExempt || len(tok.AllowedFrom) != 0 {
				t.Errorf("the key's life after it: exempt %v, from %v, %v", tok.IdleExempt, tok.AllowedFrom, err)
			}
		}}
	}},
	{"a new key", func(t *testing.T, g bearerRig) keyWrite {
		t.Helper()
		return keyWrite{"POST", "/api/v1/users/bert/tokens", `{"label":"kept"}`, 201, func() {
			if keys, err := g.st.Tokens(t.Context(), g.bert.ID); err != nil || len(keys) != 0 {
				t.Errorf("bert's keys after it: %d %v", len(keys), err)
			}
		}}
	}},
	{"an approval", func(t *testing.T, g bearerRig) keyWrite {
		t.Helper()
		req, err := g.st.AddIntegrationRequest(t.Context(), store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Casa Leone", InstanceID: haInstance}, "ABCDEF")
		if err != nil {
			t.Fatal(err)
		}
		return keyWrite{"POST", "/api/v1/integrations/" + req.UUID + "/approve", `{}`, 200, func() {
			if _, _, err := g.st.CollectIntegrationKey(t.Context(), req.UUID, "ABCDEF"); err != store.ErrRequestPending {
				t.Errorf("the key collected after it: %v", err)
			}
		}}
	}},
}

// bertsKey is an API key of bert's, its secret and its path.
func bertsKey(t *testing.T, g bearerRig) (store.Token, string, string) {
	t.Helper()
	key, secret, err := g.st.AddToken(t.Context(), g.bert.ID, store.TokenAPI, "bert's", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	return key, secret, "/api/v1/users/bert/tokens/" + strconv.FormatInt(key.ID, 10)
}

// A request for any of them, let in before its token ended, writes nothing and
// is refused as the same request would be now; with a token that lives on
// it writes.
func TestNoKeyWriteForAnEndedBearer(t *testing.T) {
	t.Parallel()
	type ends = struct {
		what, user string
		make       func(t *testing.T, g bearerRig) bearer
	}
	all := bearerEnds()
	for _, kind := range []string{store.TokenSession, store.TokenAPI} {
		all = append(all, ends{"nothing: a " + kind + " that lives", "", func(t *testing.T, g bearerRig) bearer {
			_, secret := g.token(t, kind)
			return bearer{secret, nil}
		}})
	}
	for _, q := range keyWrites {
		for _, w := range all {
			t.Run(q.what+", "+w.what, func(t *testing.T) {
				t.Parallel()
				var end func()
				g := newBearerRig(t, func(o *Options) {
					o.writeJudged = func() {
						if end != nil {
							end()
						}
					}
				})
				write := q.prepare(t, g)
				b := w.make(t, g)
				if b.end != nil {
					end = func() {
						if err := b.end(); err != nil {
							t.Error(err)
						}
					}
				}
				status, body := callAPI(t, g.ts, write.method, write.path, b.secret, write.body)
				if b.end == nil {
					if status != write.done {
						t.Errorf("with a token that lives: %d %s", status, body)
					}
					return
				}
				if status != 401 || !strings.Contains(body, errBadToken.Error()) {
					t.Errorf("the request: %d %s", status, body)
				}
				write.untouched()
			})
		}
	}
}
