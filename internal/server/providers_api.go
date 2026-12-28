// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The OpenID Connect providers and the users' identities at them
// (docs/api-v1.md, "Providers: /api/v1/providers" and "Identities:
// /api/v1/users/{name}/identities"; the sign-in itself is oidc.go):
//
//	GET, POST          /api/v1/providers                     capability auth
//	PUT, DELETE        /api/v1/providers/{key}               capability auth
//	GET                /api/v1/users/{name}/identities       capability users, or its own
//	POST               /api/v1/users/{name}/identities       capability users
//	PUT                /api/v1/users/{name}/identities/{id}  capability users
//	DELETE             /api/v1/users/{name}/identities/{id}  capability users, or its own
//
// A user's own link is oidc.go's (oidcStartLink).
//
// A provider's client secret is written, never answered: has_secret
// says whether it has one. An enabled provider is saved only where its
// issuer's discovery document is reached and names it (checkIssuer).

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/mail"
	"go.metaworx.ch/massimo/internal/store"
)

// providerView is a provider as the API answers it.
type providerView struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Issuer      string   `json:"issuer"`
	ClientID    string   `json:"client_id"`
	HasSecret   bool     `json:"has_secret"`
	SecretLost  bool     `json:"secret_lost"` // sealed, and the key from opaque.key does not open it
	Scopes      string   `json:"scopes"`
	AutoCreate  bool     `json:"auto_create"`
	AutoRole    string   `json:"auto_role"`
	AutoDomains []string `json:"auto_domains"`
	GroupsClaim string   `json:"groups_claim"`
	Allowed     []string `json:"allowed_groups"`
	Enabled     bool     `json:"enabled"`
	// EmailCounts says that an address the provider vouches for counts as
	// the user's verified one (AP Mail v1.0, Block 6, D6-A).
	EmailCounts bool `json:"email_counts"`
	// ConfirmedAddresses counts the users' addresses that stand on an
	// identity at the provider, in GET /api/v1/providers: what a change that
	// stops it vouching asks about.
	ConfirmedAddresses int       `json:"confirmed_addresses,omitempty"`
	Callback           string    `json:"callback"` // the redirect URI's path under the page's address
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func viewProvider(p store.AuthProvider) providerView {
	return providerView{Key: p.Key, Name: p.Name, Issuer: p.Issuer, ClientID: p.ClientID, HasSecret: p.ClientSecret != "", SecretLost: p.SecretLost, Scopes: p.Scopes,
		AutoCreate: p.AutoCreate, AutoRole: cmpOr(p.AutoRole, store.RoleViewer), AutoDomains: p.AutoDomains, GroupsClaim: p.GroupsClaim, Allowed: p.AllowedGroups, Enabled: p.Enabled,
		EmailCounts: !p.EmailNotCounted,
		Callback:    oidcCallback, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}
}

// providerSubject names a provider in the audit's row.
func providerSubject(p store.AuthProvider) map[string]any {
	return map[string]any{"uuid": p.UUID, "key": p.Key, "name": p.Name}
}

// providerFail maps the store's errors of the providers and identities
// to a status and its code (storeCodes): a bad provider with what is
// bad as its reason, a provider's role that is none a 400.
func providerFail(err error) error {
	text := strings.TrimPrefix(err.Error(), "store: ")
	switch {
	case errors.Is(err, store.ErrBadProvider):
		return refuseSaying(http.StatusBadRequest, text, codeProviderBad, strings.TrimPrefix(strings.TrimPrefix(text, "bad provider"), ": "))
	case errors.Is(err, store.ErrNoRole):
		return refuseSaying(http.StatusBadRequest, text, codeRoleNotFound)
	}
	return userFail(err) // ErrIntegrationUser among them: 403
}

// providerRequest is the body of POST /api/v1/providers and PUT
// /api/v1/providers/{key}: in a PUT a field left out stays as it is,
// client_secret too, and "" clears it.
type providerRequest struct {
	Key          *string   `json:"key"`
	Name         *string   `json:"name"`
	Issuer       *string   `json:"issuer"`
	ClientID     *string   `json:"client_id"`
	ClientSecret *string   `json:"client_secret"`
	Scopes       *string   `json:"scopes"`
	AutoCreate   *bool     `json:"auto_create"`
	AutoRole     *string   `json:"auto_role"`
	AutoDomains  *[]string `json:"auto_domains"`
	GroupsClaim  *string   `json:"groups_claim"`
	Allowed      *[]string `json:"allowed_groups"`
	Enabled      *bool     `json:"enabled"`
	EmailCounts  *bool     `json:"email_counts"`
	// RemoveAddresses says, of a change after which the provider no longer
	// vouches for addresses, whether they are removed; absent keeps them.
	RemoveAddresses *bool `json:"remove_addresses"`
}

// apply writes the fields given onto p.
func (req providerRequest) apply(p *store.AuthProvider) {
	set := func(dst *string, v *string) {
		if v != nil {
			*dst = *v
		}
	}
	set(&p.Name, req.Name)
	set(&p.Issuer, req.Issuer)
	set(&p.ClientID, req.ClientID)
	set(&p.ClientSecret, req.ClientSecret)
	set(&p.Scopes, req.Scopes)
	set(&p.AutoRole, req.AutoRole)
	set(&p.GroupsClaim, req.GroupsClaim)
	if req.Allowed != nil {
		p.AllowedGroups = *req.Allowed
	}
	if req.AutoCreate != nil {
		p.AutoCreate = *req.AutoCreate
	}
	if req.AutoDomains != nil {
		p.AutoDomains = *req.AutoDomains
	}
	if req.Enabled != nil {
		p.Enabled = *req.Enabled
	}
	if req.EmailCounts != nil {
		p.EmailNotCounted = !*req.EmailCounts
	}
}

// onlyDisables reports whether the body's one field is enabled, false:
// a provider switched off, which takes access away and is not asked
// (AP KeyLife v1.3, Block 10, D22-A).
func (req providerRequest) onlyDisables() bool {
	return req == providerRequest{Enabled: req.Enabled} && req.Enabled != nil && !*req.Enabled
}

func decodeProvider(r *http.Request) (providerRequest, error) {
	var req providerRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return req, fail(http.StatusBadRequest, "bad body: %v", err)
	}
	return req, nil
}

// listProviders handles GET /api/v1/providers: every provider, by key.
func (s *Server) listProviders(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	list, err := st.Providers(r.Context())
	if err != nil {
		return providerFail(err)
	}
	confirmed, err := st.ProviderAddresses(r.Context())
	if err != nil {
		return userFail(err)
	}
	out := []providerView{}
	for _, p := range list {
		v := viewProvider(p)
		v.ConfirmedAddresses = confirmed[p.ID]
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// checkAutoRole refuses a role for the users a provider creates that
// holds an administrative capability (autoRoleAllowed).
func (s *Server) checkAutoRole(r *http.Request, st *store.Store, p store.AuthProvider) error {
	if err := autoRoleAllowed(r.Context(), st, p.AutoRole); err != nil {
		if errors.Is(err, store.ErrNoRole) {
			return providerFail(err)
		}
		return saying("auto_role: ", err)
	}
	return nil
}

// saveIssuer checks the issuer of a provider about to be saved enabled,
// and keeps the document's form of it (checkIssuer); a disabled one is
// saved as it is.
func saveIssuer(r *http.Request, p *store.AuthProvider) error {
	if !p.Enabled {
		return nil
	}
	issuer, err := checkIssuer(r.Context(), strings.TrimSpace(p.Issuer))
	if err != nil {
		return saying("issuer: ", err)
	}
	p.Issuer = issuer
	return nil
}

// postProvider handles POST /api/v1/providers: a new provider, enabled
// unless enabled is false.
func (s *Server) postProvider(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	req, err := decodeProvider(r)
	if err != nil {
		return err
	}
	if req.Key == nil {
		return refuse(http.StatusBadRequest, codeProviderKeyNeeded)
	}
	auditTarget(r, "provider:"+strings.ToLower(strings.TrimSpace(*req.Key)))
	p := store.AuthProvider{Key: *req.Key, Enabled: true}
	req.apply(&p)
	if err := s.checkAutoRole(r, st, p); err != nil {
		return err
	}
	if err := saveIssuer(r, &p); err != nil {
		return err
	}
	// A provider is a way in: its issuer may be the caller's, and its
	// auto_create makes users (AP KeyLife v1.3, Block 10).
	if err := s.asksWayIn(r, askGive); err != nil {
		return err
	}
	p, err = st.AddProvider(r.Context(), p, principalOf(r).userID())
	if err != nil {
		return providerFail(err)
	}
	auditSubject(r, providerSubject(p))
	s.log.Info("sign-in provider added", "provider", p.Key, "issuer", p.Issuer, "remote", s.clientIP(r))
	writeJSON(w, http.StatusCreated, viewProvider(p))
	return nil
}

// putProvider handles PUT /api/v1/providers/{key}: the fields given
// changed, its key staying.
func (s *Server) putProvider(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	key := strings.ToLower(r.PathValue("key"))
	auditTarget(r, "provider:"+key)
	req, err := decodeProvider(r)
	if err != nil {
		return err
	}
	if req.Key != nil && strings.ToLower(strings.TrimSpace(*req.Key)) != key {
		return fail(http.StatusBadRequest, "a provider's key cannot be changed")
	}
	// the role checked before the store's transaction, which holds its
	// one connection
	now, ok, err := st.Provider(r.Context(), key)
	if err != nil {
		return providerFail(err)
	}
	if !ok {
		return refuse(http.StatusNotFound, codeProviderUnknown, key)
	}
	before := now
	req.apply(&now)
	if err := s.checkAutoRole(r, st, now); err != nil {
		return err
	}
	// the issuer checked where it changes or the provider is enabled,
	// outside the transaction too
	if now.Issuer != before.Issuer || now.Enabled && !before.Enabled {
		if err := saveIssuer(r, &now); err != nil {
			return err
		}
	}
	if !req.onlyDisables() {
		if err := s.asksWayIn(r, askGive); err != nil {
			return err
		}
	}
	fate := store.AddressKeep
	if req.RemoveAddresses != nil && *req.RemoveAddresses {
		fate = store.AddressRemove
	}
	dropped := s.watchProviderAddresses(r.Context())
	p, err := st.UpdateProvider(r.Context(), key, func(p *store.AuthProvider) error {
		req.apply(p)
		p.Issuer = now.Issuer
		return nil
	}, principalOf(r).userID(), fate)
	if err != nil {
		return providerFail(err)
	}
	s.wakeMail()
	dropped(s.requestBy(r))
	// who signs in by it is another's word now: each user linked is told
	if p.Issuer != before.Issuer || p.ClientID != before.ClientID {
		linked, err := st.ProviderUsers(context.WithoutCancel(r.Context()), p.Key)
		if err != nil {
			s.log.Warn("mail: security notices not queued: the accounts at a provider not read", "provider", p.Key, "error", err)
		}
		s.tellUsers(linked, noticeProviderChanged, s.requestBy(r), map[string]string{"provider": p.Key}, 0)
	}
	auditSubject(r, providerSubject(p))
	s.log.Info("sign-in provider changed", "provider", p.Key, "remote", s.clientIP(r))
	writeJSON(w, http.StatusOK, viewProvider(p))
	return nil
}

// deleteProvider handles DELETE /api/v1/providers/{key}: the provider
// removed with every identity at it.
func (s *Server) deleteProvider(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	key := strings.ToLower(r.PathValue("key"))
	auditTarget(r, "provider:"+key)
	p, ok, err := st.Provider(r.Context(), key)
	if err != nil {
		return providerFail(err)
	}
	if !ok {
		return refuse(http.StatusNotFound, codeProviderUnknown, key)
	}
	fate, err := addressFate(r, "remove_addresses", store.AddressKeep)
	if err != nil {
		return err
	}
	dropped := s.watchProviderAddresses(r.Context())
	_, linked, err := st.RemoveProvider(r.Context(), key, principalOf(r).userID(), fate)
	if err != nil {
		return providerFail(err)
	}
	s.wakeMail() // for an address that went with it
	dropped(s.requestBy(r))
	// the accounts at it went with it: each user is told
	by := toldBy{cause: causeSession, from: s.clientIP(r), actor: actorName(principalOf(r)), viaKey: keyActs(principalOf(r))}
	for _, id := range linked {
		s.tellAccount(id, noticeAccountRemoved, by, map[string]string{"provider": key})
	}
	auditSubject(r, providerSubject(p))
	s.log.Info("sign-in provider removed", "provider", p.Key, "remote", s.clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "key": p.Key})
	return nil
}

// identityView is an identity as the API answers it: the provider's
// subject, the user id there, which is no secret, and whether it is
// bound.
type identityView struct {
	ID         int64      `json:"id"`
	Provider   string     `json:"provider"`
	Email      string     `json:"email"`
	Subject    string     `json:"subject"`
	Bound      bool       `json:"bound"`
	CreatedAt  time.Time  `json:"created_at"`
	Name       string     `json:"name"`
	Username   string     `json:"username"`
	Groups     []string   `json:"groups"`
	BoundAt    *time.Time `json:"bound_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// Addresses are the user's addresses that stand on this identity, shown
	// to the user and to who may set them: what its removal asks about.
	Addresses []string `json:"addresses,omitempty"`
}

func viewIdentity(i store.Identity) identityView {
	return identityView{ID: i.ID, Provider: i.Provider, Email: i.Email, Subject: i.Subject, Bound: i.Bound(), Name: i.Name, Username: i.Username, Groups: i.Groups, CreatedAt: i.CreatedAt, BoundAt: optTime(i.BoundAt), LastUsedAt: optTime(i.LastUsedAt)}
}

func identitySubject(i store.Identity, u store.User) map[string]any {
	// the address masked: no change line holds one (AP Mail v1.0, Block 6)
	email := i.Email
	if email != "" {
		email = mail.Mask(email)
	}
	m := map[string]any{"id": i.ID, "uuid": i.UUID, "provider": i.Provider, "email": email, "user": u.Name}
	if i.Subject != "" {
		m["subject"] = i.Subject
	}
	return m
}

// lastWayIn reports whether removing the identity would leave the user
// no way to sign in on the card but API keys (AP Oidc v1.1, D21-A): no
// password and no other bound identity. A user is refused that; a
// manager is not, who can set a password.
func lastWayIn(r *http.Request, st *store.Store, u store.User, gone store.Identity) (bool, error) {
	if u.HasPassword || !gone.Bound() {
		return false, nil
	}
	list, err := st.Identities(r.Context(), u.ID)
	if err != nil {
		return false, err
	}
	for _, i := range list {
		if i.ID != gone.ID && i.Bound() {
			return false, nil
		}
	}
	return true, nil
}

// listIdentities handles GET /api/v1/users/{name}/identities: a user's
// own too.
func (s *Server) listIdentities(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true)
	if err != nil {
		return err
	}
	list, err := st.Identities(r.Context(), u.ID)
	if err != nil {
		return providerFail(err)
	}
	stands, err := s.standingAddresses(r.Context(), st, u, a)
	if err != nil {
		return userFail(err)
	}
	out := []identityView{}
	for _, i := range list {
		v := viewIdentity(i)
		v.Addresses = stands[i.ID]
		// a limited session is shown no address (seesEmail)
		if a.p.limited {
			v.Email = ""
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// postIdentity handles POST /api/v1/users/{name}/identities: an e-mail
// at a provider assigned to the user, bound at its first sign-in, or the
// user id there (subject), bound at once.
func (s *Server) postIdentity(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, false)
	if err != nil {
		return err
	}
	auditTarget(r, "user:"+u.Name)
	if err := noWayIn(u); err != nil {
		return err
	}
	var req struct {
		Provider string `json:"provider"`
		Email    string `json:"email"`
		Subject  string `json:"subject"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Provider == "" || (req.Email == "") == (req.Subject == "") {
		return fail(http.StatusBadRequest, "body must have \"provider\" and either \"email\" or \"subject\"")
	}
	// An identity is a way in for whoever signs in there (AP KeyLife v1.3,
	// Block 10), the server's first one unasked (D36-A).
	if err := s.asksLink(w, r, st, u, a.self, func(p store.AuthProvider) bool { return p.Key == req.Provider }); err != nil {
		return err
	}
	var i store.Identity
	if req.Subject != "" {
		i, err = st.AddSubjectIdentity(r.Context(), u.ID, req.Provider, req.Subject, principalOf(r).userID())
	} else {
		i, err = st.AddIdentity(r.Context(), u.ID, req.Provider, req.Email, principalOf(r).userID())
	}
	if err != nil {
		return providerFail(err)
	}
	s.noteWayIn(r.Context())
	auditSubject(r, identitySubject(i, u))
	s.log.Info("identity assigned", "user", u.Name, "provider", i.Provider, "remote", s.clientIP(r))
	s.tellIdentity(r, u, noticeAccountLinked, i.Provider)
	s.tellOwnersOfOwner(r, u.ID)
	writeJSON(w, http.StatusCreated, viewIdentity(i))
	return nil
}

// putIdentity handles PUT /api/v1/users/{name}/identities/{id}: the
// e-mail or the user id of an identity no sign-in has used yet.
func (s *Server) putIdentity(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, false)
	if err != nil {
		return err
	}
	auditTarget(r, "user:"+u.Name)
	if err := noWayIn(u); err != nil {
		return err
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return fail(http.StatusBadRequest, "bad identity id %q", r.PathValue("id"))
	}
	var req struct {
		Email   string `json:"email"`
		Subject string `json:"subject"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || (req.Email == "") == (req.Subject == "") {
		return fail(http.StatusBadRequest, "body must have either \"email\" or \"subject\"")
	}
	list, err := st.Identities(r.Context(), u.ID)
	if err != nil {
		return providerFail(err)
	}
	if err := s.asksLink(w, r, st, u, a.self, func(p store.AuthProvider) bool {
		return slices.ContainsFunc(list, func(i store.Identity) bool { return i.ID == id && i.ProviderID == p.ID })
	}); err != nil {
		return err
	}
	i, err := st.UpdateIdentity(r.Context(), u.ID, id, req.Email, req.Subject)
	if err != nil {
		return providerFail(err) // ErrIdentityUsed a 409
	}
	s.noteWayIn(r.Context())
	auditSubject(r, identitySubject(i, u))
	s.log.Info("identity changed", "user", u.Name, "provider", i.Provider, "remote", s.clientIP(r))
	s.tellIdentity(r, u, noticeAccountLinked, i.Provider)
	s.tellOwnersOfOwner(r, u.ID)
	writeJSON(w, http.StatusOK, viewIdentity(i))
	return nil
}

// deleteIdentity handles DELETE /api/v1/users/{name}/identities/{id}: a
// user's own too, but not the last way it signs in (lastWayIn).
func (s *Server) deleteIdentity(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true)
	if err != nil {
		return err
	}
	auditTarget(r, "user:"+u.Name)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return fail(http.StatusBadRequest, "bad identity id %q", r.PathValue("id"))
	}
	gone, err := st.Identity(r.Context(), u.ID, id)
	if err != nil {
		return providerFail(err)
	}
	if a.self {
		if last, err := lastWayIn(r, st, u, gone); err != nil {
			return providerFail(err)
		} else if last {
			return refuse(http.StatusConflict, codeIdentityLastWayIn)
		}
	}
	// the address the identity's provider verified goes with it, so that the
	// unlink asks what a removal of the address asks
	if drops, err := s.vouchesFor(r.Context(), st, u.ID, id); err != nil {
		return userFail(err)
	} else if drops {
		if err := s.asksAddressDrop(w, r, st, u, a); err != nil {
			return err
		}
	}
	fate, err := addressFate(r, "remove_address", store.AddressRemove)
	if err != nil {
		return err
	}
	dropped := s.watchProviderAddresses(r.Context())
	if err := st.DeleteIdentity(r.Context(), u.ID, id, fate); err != nil {
		return providerFail(err)
	}
	dropped(s.requestBy(r))
	s.wakeMail() // for an address that went with it
	auditSubject(r, identitySubject(gone, u))
	s.log.Info("identity removed", "user", u.Name, "provider", gone.Provider, "remote", s.clientIP(r))
	s.tellIdentity(r, u, noticeAccountRemoved, gone.Provider)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
	return nil
}

// addressFate reads the choice name of an action that unties addresses from
// an identity: "true" removes them, "false" keeps them as the users' own,
// none is absent.
func addressFate(r *http.Request, name string, absent store.AddressFate) (store.AddressFate, error) {
	switch v := r.URL.Query().Get(name); v {
	case "":
		return absent, nil
	case "true":
		return store.AddressRemove, nil
	case "false":
		return store.AddressKeep, nil
	default:
		return absent, fail(http.StatusBadRequest, "%s is \"true\" or \"false\"", name)
	}
}

// standingAddresses are u's addresses that an action on an identity can
// remove, by the identity's id, for a caller that is shown them: the
// account's alone, the one before keeping its time whatever is asked.
func (s *Server) standingAddresses(ctx context.Context, st *store.Store, u store.User, a access) (map[int64][]string, error) {
	if a.p != nil && a.p.limited || !a.self && !a.mayEmail(u, false) {
		return nil, nil
	}
	e, _, err := st.UserEmail(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	out := map[int64][]string{}
	if e.Identity != 0 && e.Email != "" {
		out[e.Identity] = append(out[e.Identity], e.Email)
	}
	return out, nil
}

// asksLink asks of a link of an account at a provider to u, one that
// drops no address. It is a way in, asked as one (asksWayIn). One of the
// caller's own that could come to give the account its first address, at a
// provider whose address counts, asks what setting one asks: the password
// itself, never a session's mark, since the next sign-in there makes that
// address the account's. A user without a password is asked as for a way
// in: it has no mark, and sets no address.
func (s *Server) asksLink(w http.ResponseWriter, r *http.Request, st *store.Store, u store.User, self bool, provider func(store.AuthProvider) bool) error {
	if self && u.HasPassword && !s.opts.asksOff {
		fills, err := s.fillsAddress(r.Context(), st, u, provider)
		if err != nil {
			return userFail(err)
		}
		if fills {
			_, err := s.provesOwn(w, r, st, u, userRequest{})
			return err
		}
	}
	return s.asksWayIn(r, askGive)
}

// fillsAddress reports whether a sign-in through the provider could give u
// its first address: the provider's address counts, and u has no address,
// waits for none and has removed none.
func (s *Server) fillsAddress(ctx context.Context, st *store.Store, u store.User, provider func(store.AuthProvider) bool) (bool, error) {
	e, _, err := st.UserEmail(ctx, u.ID)
	if err != nil || e.Email != "" || e.Pending != "" || e.Removed {
		return false, err
	}
	list, err := st.Providers(ctx)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(list, func(p store.AuthProvider) bool { return !p.EmailNotCounted && provider(p) }), nil
}

// vouchesFor reports whether an address of the user stands on one of the
// identities ids, and so goes with it.
func (s *Server) vouchesFor(ctx context.Context, st *store.Store, userID int64, ids ...int64) (bool, error) {
	e, _, err := st.UserEmail(ctx, userID)
	if err != nil {
		return false, err
	}
	return e.Identity != 0 && slices.Contains(ids, e.Identity) ||
		e.OldAt(s.mailClock().Now()) != "" && e.OldIdentity != 0 && slices.Contains(ids, e.OldIdentity), nil
}

// asksAddressDrop asks, of a change that takes a verified address of u with
// an identity, what a removal of the address asks (putUserEmail): one's own
// with the password, never on a session's mark; another's by one who may set
// it, asked as any change that gives. A limited session makes neither.
func (s *Server) asksAddressDrop(w http.ResponseWriter, r *http.Request, st *store.Store, u store.User, a access) error {
	if principalOf(r).limited {
		return refuse(http.StatusForbidden, code2FAFullSession)
	}
	if a.self {
		_, err := s.provesOwn(w, r, st, u, userRequest{})
		return err
	}
	if !a.mayEmail(u, false) {
		return a.manageFail(u, "passwords")
	}
	return s.asks(r, askGive)
}
