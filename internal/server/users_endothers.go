// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A user's own new password can end the user's other sessions and API keys,
// as the second factor's setup can (AP ServerTrust v1.6, Block 18, D70-A):
// PUT /api/v1/users/{name} with "end_others": true, on one's own password or
// record alone. The words of session_moved (Block 17) send a user whose
// session was taken over at the home address here.

import (
	"context"
	"net/http"

	"go.metaworx.ch/massimo/internal/store"
)

// endOthersAlone is the refusal of end_others on a request that is not a
// user's own new password: a POST, another user's password, one's own
// password removed, or no password at all.
const endOthersAlone = `end_others goes with the user's own new password ("password" or "record", for oneself) alone`

// setsNewPassword says whether the request sets a password: a password that
// is not empty, or a record. An empty password removes it, which is no new one.
func (req userRequest) setsNewPassword() bool {
	return req.Password != nil && *req.Password != "" || req.Record != nil
}

// userEnded is the answer of a change of one's own password that asked
// end_others: the user's view with the ids ended ([] for none), or
// end_failed where the others could not be ended and the password stands.
type userEnded struct {
	userView
	Ended     *[]int64 `json:"ended,omitempty"`
	EndFailed bool     `json:"end_failed,omitempty"`
}

// endedWith is the answer v of a change with what ending the others left
// (endOthers), the keys of the second factor's answer: ended, or end_failed.
func endedWith(v userView, ending map[string]any) userEnded {
	out := userEnded{userView: v}
	if ended, ok := ending["ended"].([]int64); ok {
		out.Ended = &ended
	}
	_, out.EndFailed = ending["end_failed"]
	return out
}

// endOthers ends every other session and API key of the user u but the
// token keep, the calling one (a key used directly keeps itself), and forgets
// what the ended ones had entered (asks.go). It answers "ended", the ids, or
// "end_failed" where the store could not; what the caller already stored is
// not undone by that.
func (s *Server) endOthers(ctx context.Context, u store.User, keep int64, by toldBy) map[string]any {
	answer := map[string]any{}
	ended, err := s.opts.Store.RevokeOtherTokens(ctx, u.ID, keep)
	if err != nil {
		s.log.Error("api: the other sessions and keys not ended", "user", u.Name, "error", err)
		answer["end_failed"] = true
		return answer
	}
	for _, id := range ended {
		s.forgetMarks(id)
	}
	// the open event streams of the ended sessions look again at once
	s.streamNudge.nudge()
	if len(ended) > 0 {
		s.tellAccount(u.ID, noticeSessionsEnded, by, nil)
	}
	answer["ended"] = append([]int64{}, ended...)
	return answer
}

// endOthersOfOwnPassword is the end of a user's own password change that
// asked it, after the password is stored: the calling token stays, whether a
// session or an API key (as the second factor's setup keeps it, and a session
// made from a key keeps the key too). The caller has refused end_others
// where it does not belong, before writing anything.
func (s *Server) endOthersOfOwnPassword(r *http.Request, u store.User) map[string]any {
	// The password is stored: what follows is done whether or not the client still waits.
	ctx := context.WithoutCancel(r.Context())
	if h := s.opts.ownPasswordStored; h != nil {
		h(u.Name)
	}
	ending := s.endOthers(ctx, u, principalOf(r).token.ID, s.requestBy(r))
	if ended, ok := ending["ended"].([]int64); ok {
		s.log.Info("own password set, other sessions and keys ended", "user", u.Name, "ended", len(ended), "remote", s.clientIP(r))
	}
	return ending
}
