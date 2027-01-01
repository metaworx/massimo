// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// The registration of integrations (docs/api-v1.md, "Integrations";
// store/integrations.go): an integration asks without a key, the owner
// approves it after comparing the short code both sides show, and the
// integration collects its key with that code. The routes that ask and
// collect take no key; they are bounded per address and by the number of
// requests waiting.

// requestLimit bounds the requests of one address that are taken without a
// sign-in: at most burst within window, zero for the registration's
// requestBurst and requestWindow. It keeps at most maxTracked addresses:
// beyond that the ones whose requests are past are dropped, then any one.
type requestLimit struct {
	burst  int
	window time.Duration
	mu     sync.Mutex
	seen   map[string][]time.Time
}

const (
	requestBurst  = 10
	requestWindow = 10 * time.Minute
)

// allow reports whether one more request from addr is taken now.
func (l *requestLimit) allow(addr string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	burst, window := l.burst, l.window
	if burst == 0 {
		burst, window = requestBurst, requestWindow
	}
	if l.seen == nil {
		l.seen = map[string][]time.Time{}
	}
	if _, known := l.seen[addr]; !known && len(l.seen) >= maxTracked {
		l.drop(now, window)
	}
	var kept []time.Time
	for _, t := range l.seen[addr] {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= burst {
		l.seen[addr] = kept
		return false
	}
	l.seen[addr] = append(kept, now)
	return true
}

// wait is how long until allow takes a request of addr at now again, 0
// where it takes one now. It counts nothing.
func (l *requestLimit) wait(addr string, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	burst, window := l.burst, l.window
	if burst == 0 {
		burst, window = requestBurst, requestWindow
	}
	var kept []time.Time
	for _, t := range l.seen[addr] {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	if len(kept) < burst {
		return 0
	}
	return kept[len(kept)-burst].Add(window).Sub(now)
}

// drop makes room for one more address: every address whose last request
// is past the window goes, and where none is, any one of them.
func (l *requestLimit) drop(now time.Time, window time.Duration) {
	for a, list := range l.seen {
		if len(list) == 0 || now.Sub(list[len(list)-1]) >= window {
			delete(l.seen, a)
		}
	}
	for a := range l.seen {
		if len(l.seen) < maxTracked {
			return
		}
		delete(l.seen, a)
	}
}

// codeAlphabet makes the short codes: no 0/O, 1/I/L to confuse.
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// newRequestCode is a short code of six characters.
func newRequestCode() (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(b[:]), nil
}

// integrationView is an integration as the API shows it.
type integrationView struct {
	UUID string `json:"uuid"`
	Kind string `json:"kind"`
	Key  string `json:"key,omitempty"` // undocumented, for older clients: its uuid since migration 0024 dropped the key
	// Name is the integration's name as the owner gives it, its own
	// user's display name (PUT …/integrations/{uuid}); ReportedName the
	// one the integration reports, which Name follows while it is the
	// one reported before (store.copyReportedName).
	Name            string    `json:"name"`
	ReportedName    string    `json:"reported_name"`
	State           string    `json:"state"`
	InstanceID      string    `json:"instance_id"`
	PendingInstance string    `json:"pending_instance,omitempty"`
	URL             string    `json:"url,omitempty"`
	Version         string    `json:"version,omitempty"`
	MaxCaps         []string  `json:"max_caps"`
	User            string    `json:"user,omitempty"` // undocumented, for older clients: its own user's login name, <uuid>:
	RequestCode     string    `json:"request_code,omitempty"`
	RequestExpires  time.Time `json:"request_expires,omitzero"`
	RequestRemote   string    `json:"request_remote,omitempty"`
	KeyIssuedAt     time.Time `json:"key_issued_at,omitzero"`
	// KeyFrom is the list of addresses its approval held its key to (AP
	// KeyLife v1.3, D25-A, D44-A), absent for anywhere.
	KeyFrom   []string  `json:"key_from,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	// Seen says the last look at the LAN saw its installation id: the
	// confirmation of a request's.
	Seen bool `json:"seen,omitempty"`
	// UnitsToIntegrations says whether other integrations see the units
	// this one provides (AP HeatSource, D3-A).
	UnitsToIntegrations bool `json:"units_to_integrations"`
	// Users are its users, in GET /api/v1/integrations/{uuid} alone.
	Users []integrationUserView `json:"users,omitempty"`
}

// viewIntegration is i as the API shows it; a request shows its code and
// where it came from.
func (s *Server) viewIntegration(r *http.Request, i store.Integration) integrationView {
	v := integrationView{UUID: i.UUID, Kind: i.Kind, Name: store.IntegrationName(i), ReportedName: i.Name, State: i.State, InstanceID: i.InstanceID, PendingInstance: i.PendingInstance,
		URL: i.URL, Version: i.AppVersion, MaxCaps: i.MaxCaps, UnitsToIntegrations: i.UnitsToIntegrations, KeyIssuedAt: i.KeyIssuedAt, KeyFrom: prefixStrings(i.KeyFrom), CreatedAt: i.CreatedAt, Seen: s.instanceSeen(i.InstanceID)}
	if i.State == store.IntegrationPending {
		v.RequestCode, v.RequestExpires, v.RequestRemote = i.RequestCode, i.RequestExpires, i.RequestRemote
	} else {
		v.Key = i.UUID
		if i.State == store.IntegrationActive && i.KeyIssuedAt.IsZero() {
			// approved, its key not collected yet: until when it may be
			v.RequestExpires = i.RequestExpires
		}
		if u, ok, err := s.opts.Store.UserByID(r.Context(), i.UserID); err == nil && ok {
			v.User = u.Name
		}
	}
	return v
}

// integrationFail maps the store's errors of integrations to statuses
// and their codes (storeCodes), the English text the store's: too many
// requests waiting with its Retry-After; a bad installation id, which
// the integration sends and no page, without a code.
func integrationFail(err error) error {
	var he *httpError
	if errors.As(err, &he) {
		return err // a refusal of the handler's own change, the password's ask say
	}
	switch {
	case errors.Is(err, store.ErrTooManyRequests):
		return withRetryAfter(refuseSaying(http.StatusTooManyRequests, err.Error(), codeIntegrationsWaiting), 60)
	case errors.Is(err, store.ErrBadInstance):
		return fail(http.StatusBadRequest, "%v", err)
	}
	if refused := storeRefusal(err, err.Error()); refused != nil {
		return refused
	}
	return fail(http.StatusInternalServerError, "%v", err)
}

// postIntegrationRequest handles POST /api/v1/integrations/requests: an
// integration asks to be registered, without a key.
func (s *Server) postIntegrationRequest(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	if !st.IntegrationRequests(r.Context()) {
		return refuse(http.StatusForbidden, codeIntegrationRequestsOff, store.IntegrationRequestsKey)
	}
	if !s.integrationRequests.allow(s.clientIP(r), time.Now()) {
		return withRetryAfter(refuse(http.StatusTooManyRequests, codeIntegrationRequestsTooMany), 60)
	}
	var req struct {
		Kind       string `json:"kind"`
		Name       string `json:"name"`
		InstanceID string `json:"instance_id"`
		URL        string `json:"url"`
		Version    string `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	if req.Kind != store.KindHomeAssistant {
		return fail(http.StatusBadRequest, "kind must be %q", store.KindHomeAssistant)
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 64 || len(req.URL) > 256 || len(req.Version) > 32 {
		return fail(http.StatusBadRequest, "name is 1 to 64 characters, url at most 256, version at most 32")
	}
	code, err := newRequestCode()
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	i, err := st.AddIntegrationRequest(r.Context(), store.IntegrationRequest{Kind: req.Kind, Name: name, InstanceID: strings.ToLower(req.InstanceID),
		URL: req.URL, AppVersion: req.Version, Remote: s.clientIP(r)}, code)
	if err != nil {
		return integrationFail(err)
	}
	auditTarget(r, "integration:"+i.UUID)
	writeJSON(w, http.StatusCreated, map[string]any{"id": i.UUID, "code": i.RequestCode, "expires_at": i.RequestExpires})
	return nil
}

// getIntegrationRequest handles GET /api/v1/integrations/requests/{id}:
// the integration collects its key with its code, once the owner approved
// it.
func (s *Server) getIntegrationRequest(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	key, i, err := st.CollectIntegrationKey(r.Context(), r.PathValue("id"), strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("code"))))
	switch {
	case errors.Is(err, store.ErrRequestPending):
		writeJSON(w, http.StatusAccepted, map[string]any{"state": store.IntegrationPending})
		return nil
	case err != nil:
		return integrationFail(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"key": key, "integration": s.viewIntegration(r, i)})
	return nil
}

// getIntegrations handles GET /api/v1/integrations: the integrations and
// the requests waiting.
func (s *Server) getIntegrations(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	list, err := st.Integrations(r.Context())
	if err != nil {
		return integrationFail(err)
	}
	out := []integrationView{}
	for _, i := range list {
		out = append(out, s.viewIntegration(r, i))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// checkMaxCaps refuses a maximum beyond the role integration.
func checkMaxCaps(caps []string) error {
	for _, c := range caps {
		if !slices.Contains(integrationCeiling, c) {
			return refuse(http.StatusBadRequest, codeIntegrationCapabilityBeyond, c)
		}
	}
	return nil
}

// approveIntegration handles POST /api/v1/integrations/{uuid}/approve:
// {"max_caps": [...], "attach": "<uuid>", "key_from_request": true}, each
// optional; the maximum is the whole role integration by default, and
// key_from_request holds the key the integration collects to the address
// its request came from (AP KeyLife v1.3, D25-A, D44-A), 400 where that
// is not known; without it the key is let in from anywhere.
func (s *Server) approveIntegration(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	var req struct {
		MaxCaps        *[]string `json:"max_caps"`
		Attach         string    `json:"attach"`
		KeyFromRequest bool      `json:"key_from_request"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return fail(http.StatusBadRequest, "bad body: %v", err)
		}
	}
	var caps []string
	if req.MaxCaps != nil {
		if err := checkMaxCaps(*req.MaxCaps); err != nil {
			return err
		}
		caps = *req.MaxCaps
	} else if req.Attach == "" {
		caps = slices.Clone(integrationCeiling)
	}
	// Only what the caller has is given (D108-C): the maximum named, or
	// else that of the integration attached to.
	give := caps
	if req.MaxCaps == nil && req.Attach != "" {
		target, _, err := st.IntegrationByUUID(r.Context(), req.Attach)
		if err != nil {
			return integrationFail(err)
		}
		give = target.MaxCaps
	}
	if err := mayAdd(principalOf(r), addedCaps(nil, give)); err != nil {
		return err
	}
	// An integration approved gets a key and its rights (AP KeyLife v1.3,
	// Block 10).
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	// key_from_request: the store reads the request's address in the
	// approval's transaction (AP KeyLife v1.3, D25-A, D44-A).
	p := principalOf(r)
	if h := s.opts.writeJudged; h != nil {
		h()
	}
	i, revoked, err := st.ApproveIntegrationAs(r.Context(), p.token, r.PathValue("uuid"), caps, req.Attach, p.userID(), req.KeyFromRequest)
	// The keys an attach revoked, each a row of the audit (AP
	// IntegrationLeftovers, D29-A), also where the read after the commit
	// failed: attach names the integration, which i then does not.
	s.auditRevokedKeys(r, req.Attach, revoked)
	// An attach gives the integration another installation id, which decides
	// who sees units on both sides.
	if req.Attach != "" {
		s.unitStreamReset()
	}
	if errors.Is(err, store.ErrRequestFromUnknown) {
		return fail(http.StatusBadRequest, "%v", err)
	}
	if errors.Is(err, store.ErrNoToken) {
		return bearerEnded()
	}
	if err != nil {
		return integrationFail(err)
	}
	writeJSON(w, http.StatusOK, s.viewIntegration(r, i))
	return nil
}

// refuseIntegration handles POST /api/v1/integrations/{uuid}/refuse.
func (s *Server) refuseIntegration(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	if err := st.RefuseIntegration(r.Context(), r.PathValue("uuid"), principalOf(r).userID()); err != nil {
		return integrationFail(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// acceptInstance handles POST /api/v1/integrations/{uuid}/accept-instance:
// the installation id last seen becomes the accepted one.
func (s *Server) acceptInstance(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	// Another installation takes the integration's rights (AP KeyLife v1.3,
	// Block 10), all of which the caller has (D108-C).
	was, _, err := st.IntegrationByUUID(r.Context(), r.PathValue("uuid"))
	if err != nil {
		return integrationFail(err)
	}
	if err := mayAdd(principalOf(r), addedCaps(nil, was.MaxCaps)); err != nil {
		return err
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	i, err := st.AcceptInstance(r.Context(), r.PathValue("uuid"), principalOf(r).userID())
	// Another installation id: who sees units, on both sides. Also where
	// only the read after the commit failed.
	s.unitStreamReset()
	if err != nil {
		return integrationFail(err)
	}
	writeJSON(w, http.StatusOK, s.viewIntegration(r, i))
	return nil
}

// putIntegration handles PUT /api/v1/integrations/{uuid}: {"name",
// "max_caps", "state", "units_to_integrations"}, each optional; name is its
// own user's display name, the integration's name as the owner gives it.
func (s *Server) putIntegration(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	var req struct {
		Name    *string   `json:"name"`
		MaxCaps *[]string `json:"max_caps"`
		State   *string   `json:"state"`
		Units   *bool     `json:"units_to_integrations"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	if req.MaxCaps != nil {
		if err := checkMaxCaps(*req.MaxCaps); err != nil {
			return err
		}
	}
	if req.State != nil && *req.State != store.IntegrationActive && *req.State != store.IntegrationDisabled {
		return fail(http.StatusBadRequest, "state is active or disabled")
	}
	if req.Name != nil && (strings.TrimSpace(*req.Name) == "" || len(*req.Name) > maxDisplayName) {
		return refuse(http.StatusBadRequest, codeIntegrationNameLength, maxDisplayName)
	}
	// A capability added to the maximum, the integration made active again,
	// or its heating units shown to other integrations (HeatSource.D18-A),
	// gives rights (AP KeyLife v1.3, Block 10); the name, a
	// narrower maximum and disabling take them away, unasked. One not found
	// is the write's 404. Judged on the row read, and again on the row
	// written, so that a narrower maximum or a disabling made meanwhile is
	// not undone unasked.
	shows := func(was store.Integration) bool { return req.Units != nil && *req.Units && !was.UnitsToIntegrations }
	gives := func(was store.Integration) bool {
		return shows(was) || req.MaxCaps != nil && slices.ContainsFunc(*req.MaxCaps, func(c string) bool { return !slices.Contains(was.MaxCaps, c) }) ||
			req.State != nil && *req.State == store.IntegrationActive && was.State == store.IntegrationDisabled
	}
	// What is given is what the caller has (D108-C): the capabilities added
	// to the maximum, and all of it where the integration is made active
	// again, and units.read where its units are shown to others.
	mayGive := func(was store.Integration) error {
		now, before := was.MaxCaps, was.MaxCaps
		if req.MaxCaps != nil {
			now = *req.MaxCaps
		}
		if req.State != nil && *req.State == store.IntegrationActive && was.State == store.IntegrationDisabled {
			before = nil
		}
		added := addedCaps(before, now)
		if shows(was) {
			added = append(added, "units.read")
		}
		return mayAdd(principalOf(r), added)
	}
	passed := false
	if req.MaxCaps != nil || req.State != nil || req.Units != nil {
		was, ok, err := st.IntegrationByUUID(r.Context(), r.PathValue("uuid"))
		if err != nil {
			return integrationFail(err)
		}
		if ok {
			if err := mayGive(was); err != nil {
				return err
			}
		}
		if ok && gives(was) {
			if err := s.asks(r, askGive); err != nil {
				return err
			}
			passed = true
		}
	}
	if h := s.opts.writeJudged; h != nil {
		h()
	}
	var unitsWere bool
	var capsWere []string
	i, err := st.SetIntegration(r.Context(), r.PathValue("uuid"), func(i *store.Integration) error {
		unitsWere, capsWere = i.UnitsToIntegrations, i.MaxCaps
		if err := mayGive(*i); err != nil {
			return err
		}
		if !passed && gives(*i) {
			if err := s.asks(r, askGive); err != nil {
				return err
			}
			passed = true
		}
		if req.Name != nil {
			i.DisplayName = strings.TrimSpace(*req.Name)
		}
		if req.MaxCaps != nil {
			i.MaxCaps = *req.MaxCaps
		}
		if req.State != nil {
			i.State = *req.State
		}
		if req.Units != nil {
			i.UnitsToIntegrations = *req.Units
		}
		return nil
	}, principalOf(r).userID())
	s.unitsChanged(r.Context()) // also where only the read after the commit failed
	s.endCommandsOfDisabled(r.Context(), r.PathValue("uuid"))
	if err != nil {
		return integrationFail(err)
	}
	if !slices.Equal(capsWere, i.MaxCaps) {
		s.streamNudge.nudge() // its streams look at their capabilities at once
	}
	if unitsWere != i.UnitsToIntegrations {
		auditChange(r, "units_to_integrations", unitsWere, i.UnitsToIntegrations)
	}
	writeJSON(w, http.StatusOK, s.viewIntegration(r, i))
	return nil
}

// deleteIntegration handles DELETE /api/v1/integrations/{uuid}: its key
// revoked, the integration disabled; its users and links stay. Each key
// it revoked is a row of the audit (AP IntegrationLeftovers, D29-A).
func (s *Server) deleteIntegration(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	revoked, err := st.RevokeIntegration(r.Context(), r.PathValue("uuid"), principalOf(r).userID())
	// Also where only the read after the commit failed: the keys are gone.
	s.auditRevokedKeys(r, r.PathValue("uuid"), revoked)
	s.unitsChanged(r.Context()) // the units became unavailable (H1)
	s.endCommandsOfDisabled(r.Context(), r.PathValue("uuid"))
	if err != nil {
		return integrationFail(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// integrationUserView is one of an integration's users as the API shows
// it: who it acts as, and a proposal by name for a link.
type integrationUserView struct {
	ID              string    `json:"id"` // its id at the integration, or system
	Name            string    `json:"name"`
	Display         string    `json:"display"`  // its chain, with whom it acts as where linked (names.go)
	User            string    `json:"user"`     // the user its calls act as
	OwnUser         string    `json:"own_user"` // the user made at its first call
	Linked          bool      `json:"linked"`
	SystemGenerated bool      `json:"system_generated,omitempty"`
	LastLevel       string    `json:"last_level,omitempty"`
	LastUsedAt      time.Time `json:"last_used_at,omitzero"`
	// Proposal is a Massimo user of the same name, for the owner to link
	// it to (D1-C); absent where linked or none matches.
	Proposal string `json:"proposal,omitempty"`
}

// integrationOf is the integration of a request's path, a 404 for none
// or a request.
func (s *Server) integrationOf(r *http.Request, st *store.Store) (store.Integration, error) {
	i, ok, err := st.IntegrationByUUID(r.Context(), r.PathValue("uuid"))
	if err != nil {
		return store.Integration{}, integrationFail(err)
	}
	if !ok || i.State == store.IntegrationPending || i.State == store.IntegrationRefused {
		return store.Integration{}, refuse(http.StatusNotFound, codeIntegrationUnknown, r.PathValue("uuid"))
	}
	return i, nil
}

// getIntegration handles GET /api/v1/integrations/{uuid}: the
// integration with its users, each with a proposal for a link by name.
func (s *Server) getIntegration(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	i, err := s.integrationOf(r, st)
	if err != nil {
		return err
	}
	ids, err := st.IntegrationIdentities(r.Context(), i.ID)
	if err != nil {
		return integrationFail(err)
	}
	users, err := st.Users(r.Context())
	if err != nil {
		return userFail(err)
	}
	integs, err := st.Integrations(r.Context())
	if err != nil {
		return integrationFail(err)
	}
	// Proposals leave out every integration's users.
	marks, _, err := integrationMarks(r.Context(), st, users, integs)
	if err != nil {
		return integrationFail(err)
	}
	byID := map[int64]store.User{}
	for _, u := range users {
		byID[u.ID] = u
	}
	n := st.Namer()
	n.Seed(users...)
	out := []integrationUserView{}
	for _, id := range ids {
		v := integrationUserView{ID: id.Subject, Name: id.Name, Display: n.Display(r.Context(), id.RealUserID, id.EffectiveUserID),
			User: byID[id.EffectiveUserID].Name, OwnUser: byID[id.RealUserID].Name, Linked: id.Linked(),
			SystemGenerated: id.SystemGenerated, LastLevel: id.LastLevel, LastUsedAt: id.LastUsedAt}
		if !id.Linked() && id.Subject != "system" && id.Name != "" {
			for _, u := range users {
				if marks[u.ID] == nil && (strings.EqualFold(u.DisplayName, id.Name) || strings.EqualFold(u.Name, id.Name)) {
					v.Proposal = u.Name
					break
				}
			}
		}
		out = append(out, v)
	}
	v := s.viewIntegration(r, i)
	v.Users = out
	writeJSON(w, http.StatusOK, v)
	return nil
}

// putIntegrationUser handles PUT /api/v1/integrations/{uuid}/users/{id}:
// {"user": "<name>"} links the integration's user to a Massimo user,
// {"user": null} unlinks it. The caller must outrank the user linked to,
// as for changing that user.
func (s *Server) putIntegrationUser(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	i, err := s.integrationOf(r, st)
	if err != nil {
		return err
	}
	var req struct {
		User *string `json:"user"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	var to int64
	if req.User != nil {
		u, ok, err := st.User(r.Context(), *req.User)
		if err != nil {
			return userFail(err)
		}
		if !ok {
			return refuseSaying(http.StatusNotFound, "no user "+*req.User, codeUserUnknown, *req.User)
		}
		if a := s.accessOf(r.Context(), principalOf(r), ""); !a.ranks(u.Role) {
			return a.rankFail(u.Role, "integrations")
		}
		to = u.ID
		// The integration's user then acts with the user's role (AP KeyLife
		// v1.3, Block 10); an unlink takes that away, unasked.
		if err := s.asks(r, askGive); err != nil {
			return err
		}
	}
	id, err := st.LinkIntegrationUser(r.Context(), i.ID, strings.ToLower(r.PathValue("id")), to, principalOf(r).userID())
	switch {
	case errors.Is(err, store.ErrNoUser):
		// Removed since it was looked up above.
		return refuseSaying(http.StatusNotFound, "no user "+*req.User, codeUserUnknown, *req.User)
	case err != nil:
		return integrationFail(err) // ErrBadLink a 400
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "linked": id.Linked()})
	return nil
}

// integrationMarks are the users list's marks: which users are an
// integration's, and which integration users are linked to a user; integs
// are the store's integrations, which the caller has read.
func integrationMarks(ctx context.Context, st *store.Store, users []store.User, integs []store.Integration) (map[int64]*userIntegration, map[int64][]userLink, error) {
	ids, err := st.AllIntegrationIdentities(ctx)
	if err != nil {
		return nil, nil, err
	}
	names := map[int64]string{}
	for _, u := range users {
		names[u.ID] = u.Name
	}
	n := st.Namer()
	n.Seed(users...)
	byID := map[int64]store.Integration{}
	marks := map[int64]*userIntegration{}
	for _, i := range integs {
		byID[i.ID] = i
		if i.UserID != 0 {
			marks[i.UserID] = &userIntegration{Key: i.UUID, UUID: i.UUID}
		}
	}
	links := map[int64][]userLink{}
	for _, id := range ids {
		i := byID[id.IntegrationID]
		m := &userIntegration{Key: i.UUID, UUID: i.UUID, ID: id.Subject, Name: id.Name}
		if id.Linked() {
			m.LinkedTo = names[id.EffectiveUserID]
			link := userLink{Integration: i.UUID, ID: id.Subject, Name: id.Name}
			if u, ok := n.User(ctx, id.RealUserID); ok {
				link.Display = n.Chain(ctx, u)
			}
			links[id.EffectiveUserID] = append(links[id.EffectiveUserID], link)
		}
		marks[id.RealUserID] = m
	}
	return marks, links, nil
}
