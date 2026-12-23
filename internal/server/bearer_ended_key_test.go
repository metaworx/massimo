// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A new secret for a key and a change of its life ask the request's own
// bearer again as they write, as the making of a key does.

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// keyWrites are the two writes of a key that is there: each with its
// request on bert's key, and what says that it wrote nothing.
var keyWrites = []struct {
	what, method, after, body string
	done                      int
	untouched                 func(t *testing.T, g bearerRig, key store.Token, secret string)
}{
	{"a new secret", "POST", "/rekey", "", 200, func(t *testing.T, g bearerRig, key store.Token, secret string) {
		t.Helper()
		if tok, ok, err := g.st.TokenByHash(t.Context(), store.HashToken(secret)); err != nil || !ok || tok.ID != key.ID {
			t.Errorf("the key's secret no longer stands: %v %v", ok, err)
		}
	}},
	{"its life", "PUT", "", `{"idle_exempt":true,"allowed_from":["192.0.2.0/24"]}`, 200, func(t *testing.T, g bearerRig, key store.Token, _ string) {
		t.Helper()
		if tok, _, err := g.st.Token(t.Context(), key.ID); err != nil || tok.IdleExempt || len(tok.AllowedFrom) != 0 {
			t.Errorf("the key's life after it: exempt %v, from %v, %v", tok.IdleExempt, tok.AllowedFrom, err)
		}
	}},
}

// A request for either, let in before its token ended, writes nothing and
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
				key, secret, err := g.st.AddToken(t.Context(), g.bert.ID, store.TokenAPI, "bert's", time.Time{})
				if err != nil {
					t.Fatal(err)
				}
				b := w.make(t, g)
				if b.end != nil {
					end = func() {
						if err := b.end(); err != nil {
							t.Error(err)
						}
					}
				}
				status, body := callAPI(t, g.ts, q.method, "/api/v1/users/bert/tokens/"+strconv.FormatInt(key.ID, 10)+q.after, b.secret, q.body)
				if b.end == nil {
					if status != q.done {
						t.Errorf("with a token that lives: %d %s", status, body)
					}
					return
				}
				if status != 401 || !strings.Contains(body, errBadToken.Error()) {
					t.Errorf("the request: %d %s", status, body)
				}
				q.untouched(t, g, key, secret)
			})
		}
	}
}
