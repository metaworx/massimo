// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The signed-in user's preferences (docs/store.md section 9 (c)): the
// web UI's settings and colour schemes as a JSON document per key, so
// that they follow the user across browsers. The page uses ui, schemes,
// notify, log.seen (logseen.go), signins.hidden, what the user hid of
// the failed sign-ins on their name (AP FailedSignIns v1.0, D8-A), and
// factor_resets.hidden, the resets of the second factor they dismissed (AP
// SecondFactor v1.20, Block 32), which the server keeps and does not read. Reading one's own needs a signed-in
// user only; writing needs the capability preferences, which a guest has
// not, so that its settings stay in the browser, and for notify, the
// rules of what notifies, notifications (AP IntegrationLeftovers, D14-A).
// Without a signed-in user (an open server, the API token without a
// store) there is no one to keep them for, and the page keeps them in the
// browser.

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
)

// preferenceView is how a preference was stored, the answer of PUT.
type preferenceView struct {
	Key       string          `json:"key"`
	Value     json.RawMessage `json:"value"`
	UpdatedAt time.Time       `json:"updated_at"`
	Version   int64           `json:"version"`
}

// prefUser is the signed-in user of a preferences route, or the error
// of a request that has none.
func (s *Server) prefUser(r *http.Request) (*store.Store, *principal, error) {
	st, err := s.userStore()
	if err != nil {
		return nil, nil, err
	}
	p := principalOf(r)
	if !p.named() {
		return nil, nil, refuse(http.StatusConflict, codePreferenceNoUser)
	}
	return st, p, nil
}

// notifyPreference is h, a handler of …/me/preferences/{key}, for the
// routes of the key notify, whose path names it where {key} would (AP
// IntegrationLeftovers, D14-A).
func notifyPreference(h func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		r.SetPathValue("key", notify.PrefKey)
		return h(w, r)
	}
}

// prefKey reads and checks the path's key.
func prefKey(r *http.Request) (string, error) {
	key := r.PathValue("key")
	if !store.ValidPreferenceKey(key) {
		return "", fail(http.StatusBadRequest, "bad preference key %q: 1 to 32 of lower-case letters, digits, _ . -", key)
	}
	return key, nil
}

// getPreferences handles GET /api/v1/me/preferences: every preference
// of the signed-in user, by key.
func (s *Server) getPreferences(w http.ResponseWriter, r *http.Request) error {
	st, p, err := s.prefUser(r)
	if err != nil {
		return err
	}
	list, err := st.Preferences(r.Context(), p.user.ID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	out := map[string]json.RawMessage{}
	for _, pr := range list {
		out[pr.Key] = pr.Value
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// getPreference handles GET /api/v1/me/preferences/{key}: the value.
func (s *Server) getPreference(w http.ResponseWriter, r *http.Request) error {
	st, p, err := s.prefUser(r)
	if err != nil {
		return err
	}
	key, err := prefKey(r)
	if err != nil {
		return err
	}
	pr, ok, err := st.Preference(r.Context(), p.user.ID, key)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return refuse(http.StatusNotFound, codePreferenceUnknown, key)
	}
	writeJSON(w, http.StatusOK, pr.Value)
	return nil
}

// putPreference handles PUT /api/v1/me/preferences/{key}: the body is
// the value, a JSON document of at most store.MaxPreferenceBytes.
func (s *Server) putPreference(w http.ResponseWriter, r *http.Request) error {
	st, p, key, body, err := s.prefWrite(r)
	if err != nil {
		return err
	}
	if len(body) <= store.MaxPreferenceBytes {
		if err := checkPreference(key, body); err != nil {
			return err
		}
	}
	pr, err := st.SetPreference(r.Context(), p.user.ID, key, json.RawMessage(body))
	return s.prefWritten(w, key, pr, err)
}

// patchPreference handles PATCH /api/v1/me/preferences/{key}: the body is
// laid over the stored document (mergePreference), and the checks and the
// limit apply to what that makes.
func (s *Server) patchPreference(w http.ResponseWriter, r *http.Request) error {
	st, p, key, body, err := s.prefWrite(r)
	if err != nil {
		return err
	}
	if len(body) > store.MaxPreferenceBytes {
		return s.prefWritten(w, key, store.Preference{}, store.ErrValueTooLarge)
	}
	pr, err := st.ChangePreference(r.Context(), p.user.ID, key, func(old json.RawMessage) (json.RawMessage, error) {
		merged, err := mergePreference(key, old, body)
		if err != nil {
			return nil, passed(http.StatusBadRequest, err, codePreferenceValueBad, key)
		}
		if len(merged) > store.MaxPreferenceBytes {
			return nil, store.ErrValueTooLarge
		}
		return merged, checkPreference(key, merged)
	})
	return s.prefWritten(w, key, pr, err)
}

// prefWrite is what a write of a preference starts from: the store, the
// user, the key and the body, read up to one byte over the limit.
func (s *Server) prefWrite(r *http.Request) (*store.Store, *principal, string, []byte, error) {
	st, p, err := s.prefUser(r)
	if err != nil {
		return nil, nil, "", nil, err
	}
	key, err := prefKey(r)
	if err != nil {
		return nil, nil, "", nil, err
	}
	auditTarget(r, "preference:"+key)
	body, err := io.ReadAll(io.LimitReader(r.Body, store.MaxPreferenceBytes+1))
	if err != nil {
		return nil, nil, "", nil, fail(http.StatusBadRequest, "bad body: %v", err)
	}
	return st, p, key, body, nil
}

// prefWritten answers a write of a preference: how it was stored, or why
// not. The notification rules are read anew where they were written.
func (s *Server) prefWritten(w http.ResponseWriter, key string, pr store.Preference, err error) error {
	var refused *httpError
	switch {
	case errors.As(err, &refused):
		return err
	case errors.Is(err, store.ErrValueTooLarge):
		return refuseSaying(http.StatusRequestEntityTooLarge, err.Error(), codePreferenceTooLarge, store.MaxPreferenceBytes)
	case errors.Is(err, store.ErrBadValue):
		return passed(http.StatusBadRequest, err, codePreferenceValueBad, key)
	case errors.Is(err, store.ErrBadKey):
		return refuseSaying(http.StatusBadRequest, err.Error(), codePreferenceUnknown, key)
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if pr.Key == notify.PrefKey {
		s.refreshNotify()
	}
	writeJSON(w, http.StatusOK, preferenceView{Key: pr.Key, Value: pr.Value, UpdatedAt: pr.UpdatedAt, Version: pr.Version})
	return nil
}

// checkPreference refuses a document of a key that the server reads and
// could not: notify's, which the notification rules read
// (docs/api-v1.md, "Notifications"), and log.seen's, which GET
// /api/v1/log/alerts reads (logseen.go).
func checkPreference(key string, value []byte) error {
	var err error
	switch key {
	case notify.PrefKey:
		_, err = notify.ParsePrefs(json.RawMessage(value))
	case seenPrefKey:
		_, err = parseSeen(value)
	}
	if err != nil {
		return passed(http.StatusBadRequest, err, codePreferenceValueBad, key)
	}
	return nil
}

// deletePreference handles DELETE /api/v1/me/preferences/{key}: the
// preference is removed, also when it was not set.
func (s *Server) deletePreference(w http.ResponseWriter, r *http.Request) error {
	st, p, err := s.prefUser(r)
	if err != nil {
		return err
	}
	key, err := prefKey(r)
	if err != nil {
		return err
	}
	auditTarget(r, "preference:"+key)
	if key == notify.PrefKey {
		defer s.refreshNotify()
	}
	if err := st.DeletePreference(r.Context(), p.user.ID, key); err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "key": key})
	return nil
}
