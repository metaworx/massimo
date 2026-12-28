// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// Another's password and the end of their sessions are one write: where the
// sessions cannot be ended, the password stays as it was.
func TestPasswordNotSetWhereSessionsStay(t *testing.T) {
	t.Parallel()
	for _, w := range passwordWriters {
		if w.what != "another's, a record" && w.what != "another's, a plain password" {
			continue
		}
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			c := newChangeRig(t)
			session := c.session(t)
			if _, err := storekit.Raw(t, c.st).ExecContext(t.Context(), `CREATE TRIGGER sessions_stay BEFORE UPDATE OF deleted_at ON tokens WHEN old.kind = 'session' BEGIN SELECT RAISE(ABORT, 'refused'); END`); err != nil {
				t.Fatal(err)
			}
			body := `{"password":"` + changeNew + `"}`
			if w.what == "another's, a record" {
				body = `{"record":"` + opaqueRecord(t, c.ts, "secret", "anna", changeNew) + `","ksf":"` + store.OpaqueKSF + `"}`
			}
			if code, answer := callAPI(t, c.ts, "PUT", "/api/v1/users/anna", "secret", body); code != 500 {
				t.Errorf("the change: %d %s", code, answer)
			}
			if _, code, answer := opaqueSignIn(t, c.ts, "anna", changeOld, purposeProof); code != 200 {
				t.Errorf("the old password does not hold: %d %s", code, answer)
			}
			if code, answer := callAPI(t, c.ts, "GET", "/api/v1/users/anna", session, ""); code != 200 {
				t.Errorf("the session: %d %s", code, answer)
			}
		})
	}
}
