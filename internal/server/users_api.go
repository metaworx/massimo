// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The users routes (docs/store.md section 6): list, create, change and
// remove users, and the sessions and API keys of each. The route is
// registered with users; a guests holder reaches it for users whose
// role is guest, regular ones or, for a call through an integration,
// that integration's own; an integrations holder for an integration's
// users; and a user reaches its own name for its display name, its
// password and its tokens (auth.go, allowed). On an open server, POST
// /api/v1/users from the local network creates the first owner.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/password"
	"go.metaworx.ch/massimo/internal/store"
)

// maxDisplayName is the longest display name accepted, in bytes.
const maxDisplayName = 64

// userRequest is the body of POST /api/v1/users and PUT
// /api/v1/users/{name}; absent fields stay as they are.
type userRequest struct {
	Name            string  `json:"name,omitempty"` // POST only
	DisplayName     *string `json:"display_name"`
	Role            *string `json:"role"`
	Disabled        *bool   `json:"disabled"`
	Password        *string `json:"password"`
	CurrentPassword string  `json:"current_password,omitempty"` // a user's own change
	// Code is the second factor's code beside CurrentPassword, for a user
	// who has one.
	Code string `json:"code,omitempty"`
	// Record and KSF are a password of version 2 in place of Password:
	// the registration record of opaque_api.go and its key stretching.
	Record *string `json:"record"`
	KSF    string  `json:"ksf,omitempty"`
	// Proof is a proof of the current password from a sign-in by OPAQUE,
	// for one's own change, in place of current_password.
	Proof string `json:"proof,omitempty"`
	// OneTimeCode gives a new user a one-time code in place of a password
	// (POST only).
	OneTimeCode bool `json:"one_time_code,omitempty"`
	// Life is how long that code is good for, in seconds (POST only, with
	// one_time_code; codeLife).
	Life *int64 `json:"life,omitempty"`
	// ExpiresAt is a guest's end date; null clears it. Decoded apart,
	// since a null must be told from an absent field.
	ExpiresAt json.RawMessage `json:"expires_at"`
	// BoundByMaker and Scoped are cleared by false, and by an unscoped
	// holder of users alone (PUT only; AP Apartments v1.4, Block 9, P4,
	// D56-A); true is refused.
	BoundByMaker *bool `json:"bound_by_maker"`
	Scoped       *bool `json:"scoped"`
	// EndOthers ends the user's other sessions and API keys once the
	// user's own new password is stored (PUT only; AP ServerTrust, D70-A).
	EndOthers bool `json:"end_others,omitempty"`
	// Email sets the user's e-mail address, which then waits for its
	// verification, or with "" removes it (PUT only, in a request of its
	// own; users_email.go; AP Mail v1.0, Block 6).
	Email *string `json:"email"`
	// DropPending names the address that waits and gives it up, the one in
	// effect staying (PUT only, in place of email).
	DropPending *string `json:"drop_pending"`
}

func decodeUser(r *http.Request) (userRequest, error) {
	var req userRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return req, fail(http.StatusBadRequest, "bad body: %v", err)
	}
	if req.DisplayName != nil && len(*req.DisplayName) > maxDisplayName {
		return req, refuse(http.StatusBadRequest, codeUserDisplayNameLong, maxDisplayName)
	}
	if req.Record != nil && req.Password != nil {
		return req, fail(http.StatusBadRequest, "password or record, not both")
	}
	return req, nil
}

// record reads the registration record of a request.
func (req userRequest) record() ([]byte, error) {
	b, err := opaqueB64.DecodeString(*req.Record)
	if err != nil {
		return nil, fail(http.StatusBadRequest, "record: not base64url: %v", err)
	}
	return b, nil
}

// expiresAt reads the end date of a request: set, cleared (null), or
// absent.
func (req userRequest) expiresAt() (t time.Time, set bool, err error) {
	return expiresOf(req.ExpiresAt)
}

// expiresOf reads an end date, expires_at of a user's or an API key's
// body, decoded apart so that a null is told from an absent field: an
// RFC 3339 time (set), null (set, the zero time: no end), or absent (not
// set); anything else is 400, and so is a time that reads as the zero
// time (0001-01-01T00:00:00Z), which would else be taken for null
// (end_date_year_one).
func expiresOf(raw json.RawMessage) (t time.Time, set bool, err error) {
	if len(raw) == 0 {
		return time.Time{}, false, nil
	}
	if string(raw) == "null" {
		return time.Time{}, true, nil
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return time.Time{}, false, refuse(http.StatusBadRequest, codeUserExpiresAtBad)
	}
	t, err = time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false, refuseSaying(http.StatusBadRequest, "expires_at: "+err.Error(), codeUserExpiresAtBad)
	}
	if t.IsZero() {
		return time.Time{}, false, refuse(http.StatusBadRequest, codeEndDateYearOne, s)
	}
	return t, true, nil
}

// endFail is the refusal of end, an API key's end date, that has passed
// (store.ErrEndPassed, AP KeyLife, Block 4): 400 key_end_passed, as for
// any bad field; any other error goes on as it is.
func endFail(err error, end time.Time) error {
	if errors.Is(err, store.ErrEndPassed) {
		return refuse(http.StatusBadRequest, codeKeyEndPassed, end.UTC().Format(time.RFC3339))
	}
	return err
}

// userFail maps a store error of the users and roles to a status and
// its code (storeCodes), its English text the store's without "store: ".
// A request whose client went away before the store answered says so
// (clientGone): only a route that checks or hashes a password says
// that it waited for its turn, through passwordFail (AP MobileApp v1.5,
// D106-A).
func userFail(err error) error {
	var he *httpError
	if errors.As(err, &he) {
		return err
	}
	if errors.Is(err, store.ErrBusy) {
		return passwordBusy(err)
	}
	if gone := clientGone(err); gone != nil {
		return gone
	}
	// The store's "store: " says where the error came from, not what is
	// wrong; a client shows the rest as it is.
	text := strings.TrimPrefix(err.Error(), "store: ")
	if errors.Is(err, store.ErrOwnerCapability) {
		return refuse(http.StatusBadRequest, codeOwnerCapability, store.CapabilityMail)
	}
	var guestCap *store.GuestCapabilityError
	if errors.As(err, &guestCap) {
		return refuseSaying(http.StatusBadRequest, fmt.Sprintf("a guest role cannot hold the capability %q", guestCap.Capability), codeGuestCapability, guestCap.Capability)
	}
	switch {
	case errors.Is(err, store.ErrBadName):
		// the name's rule, which the page's check of a new name words alike
		return refuseSaying(http.StatusBadRequest, text, codeUserNameBad)
	case errors.Is(err, store.ErrNameNotEmail):
		return refuse(http.StatusBadRequest, codeUserNameNotEmail)
	case errors.Is(err, store.ErrBadMessage):
		// a message no page's OPAQUE client sends
		return fail(http.StatusBadRequest, "%s", text)
	}
	if refused := storeRefusal(err, text); refused != nil {
		return refused // with the code of its sentinel (storeCodes)
	}
	return fail(http.StatusInternalServerError, "%s", text)
}

// noWayIn refuses a key, a password or a provider's identity for an
// integration's user: it acts through its integration alone, whose own
// key is the one way in, so that nobody, on an open server anybody on
// the local network, gives such a user a sign-in of its own.
func noWayIn(u store.User) error {
	if u.IntegrationID != 0 {
		return refuse(http.StatusForbidden, codeUserIntegrationNoWayIn, u.Name)
	}
	return nil
}

// newPassword holds a plain password that a request sets to the rule of
// internal/password, with the user's names and the server's as its
// context: 400 with the rule's words where it fails, which name no word
// of the context, and the rule's code (passwordRefusal). A record
// registered by OPAQUE is never seen and so never checked, and the
// callers leave out an empty password, which means none (AP
// PasswordRules, D11-A, D50-A).
func (s *Server) newPassword(r *http.Request, pw string, names ...string) error {
	if err := password.Check(pw, append(names[:len(names):len(names)], s.serverNames(r)...)...); err != nil {
		return passwordRefusal(err)
	}
	return nil
}

// hostName is the host's name, the server's name by default; the tests
// give the server a fixed one, so that none reads the machine's.
var hostName = os.Hostname

// serverNames are the server's names a new password must not contain:
// Options.ServerName, or the first label of the host's name, and the
// first label of the request's Host. A Host a reverse proxy or a client
// sets otherwise only adds a word or takes one away from the request's
// own check of a new password: it lets nobody in.
func (s *Server) serverNames(r *http.Request) []string {
	name := s.opts.ServerName
	if name == "" {
		h, _ := hostName()
		name = password.HostWord(h)
	}
	return []string{name, password.HostWord(r.Host)}
}

// busyRetry is the Retry-After, in seconds, of a password check or
// hash refused because the store runs as many as it takes at once.
const busyRetry = 5

// passwordBusy is the answer to a password check or hash that the
// store refused for the load (store.ErrBusy), or that waited until the
// client went away; nil for any other error.
func passwordBusy(err error) error {
	if errors.Is(err, store.ErrBusy) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return withRetryAfter(refuse(http.StatusServiceUnavailable, codePasswordBusy), busyRetry)
	}
	return nil
}

// passwordFail is userFail for a route that checks or hashes a
// password through the store, a password set, a user added with one, a
// registration: a check or hash that waited until its client went away
// keeps passwordBusy's answer, since it waited for its turn.
func passwordFail(err error) error {
	var he *httpError
	if errors.As(err, &he) {
		return err
	}
	if busy := passwordBusy(err); busy != nil {
		return busy
	}
	return userFail(err)
}

// clientGoneText is the error of a request whose client went away
// before the store answered: the audit's row says it, the result
// failed; the client, gone, reads nothing.
const clientGoneText = "the client went away before the answer"

// clientGone is the answer to a store error of a request whose context
// ended, its client gone or its time up, before the store answered; nil
// for any other error.
func clientGone(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return refuse(http.StatusServiceUnavailable, codeClientGone)
	}
	return nil
}

// ownProved is what proveOwnPassword found: the password proved, whether
// the proof upgrades it, and the answer where the password is another by
// the time of the write.
type ownProved struct {
	state   store.PasswordState
	upgrade bool
	changed error
}

// proveOwnPassword is the proof a user gives of its own password before it
// changes what the password guards: proof, of a sign-in by OPAQUE, else
// current, the password as typed, the second factor's code beside it for a
// user who has one. A proof of such a user is taken only where it was given
// after its code, where proofAfterCode asks that. A wrong password counts
// as a failed sign-in does, for the address and the user, so that a bearer
// cannot guess it here past the lockout. The session is marked (provedOwn);
// a refusal is the error.
func (s *Server) proveOwnPassword(w http.ResponseWriter, r *http.Request, st *store.Store, u store.User, proof, current, code string, proofAfterCode bool) (ownProved, error) {
	ctx := r.Context()
	if proof != "" {
		out := ownProved{changed: refuse(http.StatusForbidden, codePasswordProofWrong)}
		spent, ok, err := s.redeemOwn(r, proof, u.ID, s.askNow())
		if err != nil {
			return out, userFail(err)
		}
		if !ok {
			return out, out.changed
		}
		if proofAfterCode && u.HasFactor && !spent.factor {
			return out, refuse(http.StatusForbidden, code2FACodeNeeded)
		}
		s.provedOwn(r, spent.entered(), spent.password)
		out.state, out.upgrade = spent.password, spent.upgrade
		return out, nil
	}
	out := ownProved{changed: refuse(http.StatusForbidden, codePasswordCurrentWrong)}
	ip := s.clientIP(r)
	addrKey, userKey := store.LockoutAddr(ip), store.LockoutUser(u.Name)
	if err := s.lockedOut(w, ctx, addrKey, userKey); err != nil {
		return out, err
	}
	state, err := st.CheckPasswordState(ctx, u.Name, current)
	if err != nil {
		if errors.Is(err, store.ErrBadPassword) {
			s.limiter.fail(ctx, userKey)
			if s.limiter.fail(ctx, addrKey) {
				s.logLockout(ip, "logins")
			}
			return out, out.changed
		}
		return out, passwordFail(err)
	}
	// The password alone proves nothing of a user with a second factor:
	// its code beside it (AP SecondFactor, D66-A).
	if err := s.currentCode(w, r, u, code); err != nil {
		return out, err
	}
	s.provedOwn(r, s.askNow(), state)
	out.state = state
	return out, nil
}

// userStore is the store, or the error of a server without one.
func (s *Server) userStore() (*store.Store, error) {
	if s.opts.Store == nil {
		return nil, refuse(http.StatusServiceUnavailable, codeUserNoStore)
	}
	return s.opts.Store, nil
}

// access is what a principal may do with users.
type access struct {
	all       bool // users: every user
	guests    bool // guests: users whose role is a guest role (guestOf)
	passwords bool // passwords: the password of a user it outranks
	// integrations: an integration's users, whatever their role but
	// owner (integrationsOf; AP AccessEnds, D41-A5).
	integrations bool
	// integration is the id of the integration the principal comes
	// through, 0 for none: its call's, or its user's where that is an
	// integration's and holds a key from before. Its guests holder
	// reaches that integration's guests alone (D41-A4).
	integration int64
	// self is the user's own name, for a principal that comes through no
	// integration: a call for an integration's user linked to a Massimo
	// user acts with that user's role, but has none of the rights of its
	// own name, its key, password, identities and fields, since it
	// manages its own integration's users alone, and a key one of its
	// users holds from before counts as such a call (selfOf; AP
	// AccessEnds, D41-A4).
	self bool
	// outranks is the rank rule: whether the principal's role has every
	// capability of the role named; nil where no rank applies (an open
	// server, the one token of a server without a store).
	outranks func(role string) bool
	// lacking are the capabilities of the role named that the principal's
	// side of the rank rule lacks, in the order of capabilities: what a
	// role_beyond_yours names (D29-D). It names them for a guest role, and
	// of any other role only to a principal that holds roles, which reads
	// every role's set anyway (D30-D); else none, as for a role that is not
	// there. It is asked after outranks refused the role, and reads no more
	// from the store than that did. nil where no rank applies.
	lacking func(role string) []string
	// p is the principal, for the refusals (refuseCapability).
	p *principal
	// lifts is, for a limited session, the capability for want of which it
	// does not outrank a role that its own would with the second factor;
	// "" where it would not either way. nil for any other principal.
	lifts func(role string) string
}

// accessOf is what principal p may do with the user name ("" for none
// in particular). The rank rule compares the roles' own sets, owner
// holding every capability: an owner outranks every role, nobody else
// outranks owner, and otherwise a role outranks one whose set is part
// of its own. A role the store cannot read is outranked by owner alone.
func (s *Server) accessOf(ctx context.Context, p *principal, name string) access {
	a := access{all: p.has("users"), guests: p.has("guests"), passwords: p.has("passwords"), integrations: p.has("integrations"),
		self: selfOf(p, name), p: p}
	if !p.named() || s.opts.Store == nil {
		return a
	}
	if p.integration != nil {
		a.integration = p.integration.ID
	} else {
		a.integration = p.user.IntegrationID
	}
	st, own := s.opts.Store, p.user.Role
	// A limited session's side of the rank rule is its role's set, every
	// capability for the owner, less those that need its second factor: the
	// owner's name outranks nothing (AP SecondFactor v1.12, Block 13).
	//
	// A scoped session's side is its role's set too, less what D4-A drops
	// (scopeKept; AP Apartments v1.4, Block 9): the capabilities a scoped
	// holder of guests does not hold in the scope are none it can give. The
	// two drops meet here, as they do in principalFor, the scope's first.
	var limitedTo, holds map[string]bool // holds: limitedTo with what needs the factor
	kept := scopeKept
	if p.limited || p.scoped() {
		limitedTo = map[string]bool{}
		mine := capabilities
		if own == store.RoleOwner {
			holds = map[string]bool{}
		} else {
			mine = nil
			if r, ok, err := st.Role(ctx, own); err == nil && ok {
				mine, holds = r.Capabilities, map[string]bool{}
				if r.Guest {
					kept = store.GuestCapabilities() // D59-A: a guest role's set is never wider
				}
			}
		}
		for _, c := range mine {
			if p.scoped() && !slices.Contains(kept, c) {
				continue
			}
			if holds != nil {
				holds[c] = true
			}
			if !p.marked[c] {
				limitedTo[c] = true
			}
		}
	}
	sets, guest := map[string]map[string]bool{}, map[string]bool{} // guest: the guest flags of sets' roles
	set := func(key string) map[string]bool {
		if m, ok := sets[key]; ok {
			return m
		}
		var m map[string]bool
		if r, ok, err := st.Role(ctx, key); err == nil && ok {
			m = map[string]bool{}
			for _, c := range r.Capabilities {
				m[c] = true
			}
			guest[key] = r.Guest
		}
		sets[key] = m
		return m
	}
	a.outranks = func(role string) bool {
		switch {
		case own == store.RoleOwner && limitedTo == nil:
			return true
		case role == store.RoleOwner:
			return false
		}
		mine, theirs := limitedTo, set(role)
		if mine == nil {
			mine = set(own)
		}
		if mine == nil || theirs == nil {
			return false
		}
		for c := range theirs {
			if !mine[c] {
				return false
			}
		}
		return true
	}
	a.lacking = func(role string) []string {
		// A limited session lacks what its role does not hold, not what
		// its second factor would add.
		mine, theirs := holds, set(role)
		if limitedTo == nil {
			mine = set(own)
		}
		// p.has("roles") is GET /api/v1/roles' own test, on the set as
		// every bound left it: without roles are a scoped session, a limited
		// one where roles needs the second factor, and everyone while roles
		// is switched off, whatever the role itself holds.
		if mine == nil || theirs == nil || !guest[role] && !p.has("roles") {
			return nil
		}
		var out []string
		for _, c := range capabilities {
			if theirs[c] && !mine[c] {
				out = append(out, c)
			}
		}
		return out
	}
	if p.limited {
		a.lifts = func(role string) string {
			mine, theirs := set(own), set(role)
			if p.scoped() && mine != nil {
				// what the scope leaves of the role's own set
				left := map[string]bool{}
				for c := range mine {
					if slices.Contains(kept, c) {
						left[c] = true
					}
				}
				mine = left
			}
			if own != store.RoleOwner && (role == store.RoleOwner || mine == nil || theirs == nil || !allIn(slices.Collect(maps.Keys(theirs)), mine)) {
				return ""
			}
			// The owner's role holds every capability, stored or not.
			held := func(c string) bool { return role == store.RoleOwner || theirs[c] }
			first := ""
			for _, c := range capabilities {
				if !held(c) || !p.marked[c] {
					continue
				}
				if p.withheld[c] {
					return c
				}
				if first == "" {
					first = c
				}
			}
			return first
		}
	}
	return a
}

// selfOf reports whether name is the principal's own user's, the rights
// of an own name being a regular user's alone: never a call's through
// an integration, nor a key's that an integration's user holds from
// before (access.self); auth.go's allowed admits by it too.
func selfOf(p *principal, name string) bool {
	return p.named() && p.integration == nil && p.user.IntegrationID == 0 && strings.EqualFold(name, p.user.Name)
}

// refuseSelf answers a request for the principal's own account that selfOf
// refuses (no user, or a call through an integration), as the own-name
// routes of /users/{name} answer it: the refusal of the capability users,
// which only a call that selfOf admits goes without.
func refuseSelf(w http.ResponseWriter, p *principal) {
	refuseMissing(w, p, "users", "guests", "passwords", "integrations")
}

// ranks reports whether the rank rule lets the principal act on a role.
func (a access) ranks(role string) bool {
	return a.outranks == nil || a.outranks(role)
}

// guestOf says whether guests reaches user u (AP AccessEnds, D41-A4): a
// user whose role carries the guest flag (AP Apartments v1.6, Block 13), a
// regular one where the principal comes through no
// integration, one of that integration's where it does, so that a call
// through an integration manages its own integration's guests alone and
// no holder of guests of no integration an integration's.
func (a access) guestOf(u store.User) bool {
	return a.guests && u.GuestRole && u.IntegrationID == a.integration && (!a.makerOnly() || a.made(u))
}

// makerOnly says that the principal's guests reaches the users it made alone:
// it is scoped (AP Apartments v1.4, Block 9, D36-A, D55-A). An unscoped
// holder of guests reaches every guest as before. A call through an
// integration is the acting user's.
func (a access) makerOnly() bool {
	return a.guests && a.p.scoped()
}

// made says that the principal's user made u: u was invited by it. A user
// of no maker, an integration's and a provider's among them, is made by
// nobody.
func (a access) made(u store.User) bool {
	return a.p.named() && u.InvitedBy != 0 && u.InvitedBy == a.p.user.ID
}

// hides says that u is no user for the principal: it is a scoped holder of
// guests, u is not one it made, and the name is not its own. The users
// routes then answer exactly as for a user that does not exist (404
// user_unknown, one body for both), so that no answer tells it whose account
// a name is: only that it is taken is known, as POST /users answers 409
// user_exists.
func (a access) hides(u store.User) bool {
	return a.makerOnly() && !a.made(u) && !a.self
}

// integrationsOf says whether integrations reaches user u (AP
// AccessEnds, D41-A5): an integration's user, whatever its role but
// owner, which stays an owner's alone as every owner does (D47-A).
func (a access) integrationsOf(u store.User) bool {
	return a.integrations && u.IntegrationID != 0 && u.Role != store.RoleOwner
}

// mayView says whether a principal sees a user: with users or
// passwords every user, with guests or integrations those it reaches
// (guestOf, integrationsOf; AP AccessEnds, D45-A). The own user is the
// handlers' question.
func (a access) mayView(u store.User) bool {
	return a.all || a.passwords || a.guestOf(u) || a.integrationsOf(u)
}

// mayManage says whether a principal may change a user, its name, role,
// state and keys: with users, or with guests for a guest it reaches, a
// user it outranks; with integrations an integration's user it reaches,
// whatever its rank (AP AccessEnds, D47-A), the role given held to the
// rank rule by mayAssign.
func (a access) mayManage(u store.User) bool {
	return (a.all || a.guestOf(u)) && a.ranks(u.Role) || a.integrationsOf(u)
}

// maySetPassword says whether a principal may set a user's password: with
// users, passwords, or guests for a guest it reaches, a user it
// outranks. integrations sets none: an integration's user has no
// password of its own (noWayIn).
func (a access) maySetPassword(u store.User) bool {
	return (a.all || a.passwords || a.guestOf(u)) && a.ranks(u.Role)
}

// mayAdd says whether a principal may add a user, which is a regular
// one: with users, or with guests where it comes through no integration
// (AP AccessEnds, D41-A4).
func (a access) mayAdd() bool {
	return a.all || a.guests && a.integration == 0
}

// mayAssign says whether a principal may give user u the role r, maxCaps
// the maximum of u's integration: any role it outranks with users (a
// role beyond the maximum taken, AP AccessEnds, D6-A), a guest role alone
// with guests, to a regular user or, through an integration, to one of that
// integration's (a new user is regular, so a call through an
// integration makes none), and with integrations, for an integration's
// user it reaches, a role it outranks within the role integration and
// the maximum, never owner (D47-A, D48-A). The role
// integration is an integration's and its users' alone
// (integrations.go): an integration's user is given it back by the rank
// rule where it was given another (D5), and no other user is given it.
func (a access) mayAssign(r store.Role, u store.User, maxCaps []string) bool {
	switch {
	case r.Key == store.RoleIntegration && u.IntegrationID == 0:
		return false
	case a.all || a.guests && r.Guest && u.IntegrationID == a.integration:
		return a.ranks(r.Key)
	case a.integrationsOf(u) && a.ranks(r.Key):
		return r.Key == store.RoleIntegration || r.Key != store.RoleOwner && allIn(r.Capabilities, within(maxCaps))
	}
	return false
}

// within is what an integration's user may act with, the role
// integration and maxCaps, its integration's maximum.
func within(maxCaps []string) map[string]bool {
	return intersect(setOf(maxCaps), integrationCeiling)
}

// roleOf is the role key among roles, the store's; a key it does not
// know comes back with no capabilities, for the store to refuse.
func roleOf(roles []store.Role, key string) store.Role {
	for _, r := range roles {
		if r.Key == key {
			return r
		}
	}
	return store.Role{Key: key}
}

// assignable are the keys of the roles the principal may give user u,
// in the order of roles, the store's, a disabled one among them as the
// users list shows it: none where it may not manage u; else those
// mayAssign lets it give, and for an integration's user only those
// within the role integration and maxCaps, its integration's maximum,
// and integration itself (AP AccessEnds, D3): every call of such a user
// is held there, whatever its role (principalFor), so a role beyond it
// would promise what it never gives. The owner has no set, holding every
// capability by code, and is within no maximum. It is never nil, so that
// "none" is said as an empty list.
func (a access) assignable(u store.User, roles []store.Role, maxCaps []string) []string {
	out := []string{}
	if !a.mayManage(u) {
		return out
	}
	in := within(maxCaps)
	for _, r := range roles {
		if !a.mayAssign(r, u, maxCaps) {
			continue
		}
		if u.IntegrationID != 0 && r.Key != store.RoleIntegration && (r.Key == store.RoleOwner || !allIn(r.Capabilities, in)) {
			continue
		}
		out = append(out, r.Key)
	}
	return out
}

// allIn reports whether every capability of caps is in set.
func allIn(caps []string, set map[string]bool) bool {
	for _, c := range caps {
		if !set[c] {
			return false
		}
	}
	return true
}

// rankFail is the refusal of a user or role the principal does not
// outrank, or the capability it lacks.
// A refusal that the second factor would lift says so (refuseCapability);
// instead are the capabilities that would serve in capability's place.
func (a access) rankFail(role, capability string, instead ...string) error {
	switch {
	case !a.ranks(role) && role == store.RoleOwner:
		return a.rankRefusal(role, refuse(http.StatusForbidden, codeUserOwnerOnly))
	case !a.ranks(role):
		return a.rankRefusal(role, a.beyondRefusal(role))
	}
	return refuseCapability(a.p, capability, refuse(http.StatusForbidden, codeCapabilityRequired, capability), instead...)
}

// beyondRefusal is role_beyond_yours for role, naming what the principal
// lacks of it.
func (a access) beyondRefusal(role string) error {
	var missing []string
	if a.lacking != nil {
		missing = a.lacking(role)
	}
	return beyondYours(role, missing)
}

// capabilityList is a refusal's list of capabilities: a JSON array in the
// answer, joined by commas in its English text.
type capabilityList []string

func (l capabilityList) String() string { return strings.Join(l, ", ") }

// beyondYours is the refusal of a role with capabilities the caller's
// role lacks, missing in the order of capabilities; where none is named
// (a role that is not there, one the caller may not read, or one that
// moved meanwhile) the parameter is left out.
func beyondYours(role string, missing []string) error {
	err := refuse(http.StatusForbidden, codeRoleBeyondYours, role, capabilityList(missing))
	if len(missing) == 0 {
		he := err.(*httpError)
		delete(he.params, "capability")
		// the code's sentence without its list
		he.msg = fmt.Sprintf(strings.TrimSuffix(codeRoleBeyondYours.format, ": %s"), role)
	}
	return err
}

// rankRefusal is the refusal of a role the principal does not outrank:
// otherwise, unless the session would outrank it with its second factor.
func (a access) rankRefusal(role string, otherwise error) error {
	if a.lifts != nil {
		if c := a.lifts(role); c != "" {
			return needsSecondRefusal(c)
		}
	}
	return otherwise
}

// reaching are the capabilities besides users that reach user u.
func reaching(u store.User) []string {
	var out []string
	if u.GuestRole {
		out = append(out, "guests")
	}
	if u.IntegrationID != 0 {
		out = append(out, "integrations")
	}
	return out
}

// throughIntegration is the refusal of a regular user, or another
// integration's, to a call through an integration (AP AccessEnds,
// D41-A4).
func throughIntegration() error {
	return refuse(http.StatusForbidden, codeIntegrationOwnUsersOnly)
}

// manageFail is the refusal of user u to a principal that may not change
// it. A guest that guests does not reach (guestOf) is refused with why:
// a call through an integration changes its own integration's users
// alone, and an integration's guest is changed by its integration and by
// holders of integrations or of users. Else the refusal is the rank
// rule's or the capability's (rankFail).
func (a access) manageFail(u store.User, capability string) error {
	switch {
	case a.guests && u.GuestRole && a.integration != 0 && u.IntegrationID != a.integration:
		return throughIntegration()
	case a.guests && !a.all && u.GuestRole && u.IntegrationID != a.integration:
		return refuse(http.StatusForbidden, codeUserIntegrationGuest, u.Name)
	}
	return a.rankFail(u.Role, capability, reaching(u)...)
}

// assignFail is the refusal of the role r the principal may not give
// user u.
func (a access) assignFail(r store.Role, u store.User) error {
	switch {
	case r.Key == store.RoleIntegration && u.IntegrationID == 0:
		return refuse(http.StatusForbidden, codeRoleIntegrationOnly)
	case !a.ranks(r.Key) && r.Key == store.RoleOwner:
		return a.rankRefusal(r.Key, refuse(http.StatusForbidden, codeRoleOwnerOnly))
	case !a.ranks(r.Key):
		return a.rankRefusal(r.Key, a.beyondRefusal(r.Key))
	case a.integrationsOf(u):
		return refuseCapability(a.p, "users", refuse(http.StatusForbidden, codeRoleBeyondIntegration, r.Key))
	}
	var instead []string
	if r.Guest {
		instead = []string{"guests"}
	}
	return refuseCapability(a.p, "users", refuse(http.StatusForbidden, codeCapabilityRequiredToGive, "users", r.Key), instead...)
}

// userMay is what the caller may do with a user (userView.May): change
// it, or set its password alone, and the roles it may give it.
type userMay struct {
	Manage   bool `json:"manage"`
	Password bool `json:"password"`
	// Roles are the keys of the roles the caller may give the user
	// (assignable), empty where it may give none.
	Roles []string `json:"roles"`
	// Beyond says that the user's role, as stored, lies beyond the role
	// integration and its integration's maximum, within which it acts
	// all the same (beyond; AP AccessEnds, D4): what Roles leaves out may
	// lie within and be one the caller does not outrank.
	Beyond bool `json:"beyond"`
	// Email says that the caller sees and sets the user's e-mail address
	// (seesEmail).
	Email bool `json:"email"`
}

// mayOf is what the principal may do with u, self where u is its own
// user, of the store's roles and u's integration's maximum.
func (a access) mayOf(u store.User, self bool, roles []store.Role, maxCaps []string) *userMay {
	return &userMay{Manage: a.mayManage(u), Password: a.maySetPassword(u) || self, Roles: a.assignable(u, roles, maxCaps), Beyond: beyond(u, roles, maxCaps),
		Email: a.seesEmail(u, self)}
}

// beyond reports whether u is an integration's user whose stored role
// lies beyond the role integration and maxCaps, its integration's
// maximum: owner always, integration never, another where its set does
// not lie within both.
func beyond(u store.User, roles []store.Role, maxCaps []string) bool {
	if u.IntegrationID == 0 || u.Role == store.RoleIntegration {
		return false
	}
	return u.Role == store.RoleOwner || !allIn(roleOf(roles, u.Role).Capabilities, within(maxCaps))
}

// maxOf is the maximum of user u's integration, none for a regular user
// or one whose integration is gone.
func maxOf(ctx context.Context, st *store.Store, u store.User) ([]string, error) {
	if u.IntegrationID == 0 {
		return nil, nil
	}
	i, ok, err := st.IntegrationByID(ctx, u.IntegrationID)
	if err != nil || !ok {
		return nil, err
	}
	return i.MaxCaps, nil
}

// viewUserOf is u as the users routes show it, its chain and its
// integration named by n, a Namer of st (nil for a new one).
func (s *Server) viewUserOf(r *http.Request, st *store.Store, n *store.Namer, u store.User) userView {
	return s.viewUserAt(r, st, n, s.userNamesLevel(r.Context(), st), u)
}

// userNamesLevel is auth.user_names, which marks the names it refuses;
// "any", which marks none, where it cannot be read.
func (s *Server) userNamesLevel(ctx context.Context, st *store.Store) string {
	level, err := st.UserNames(ctx)
	if err != nil {
		s.log.Warn("api: the setting auth.user_names not read", "error", err)
		return store.UserNamesAny
	}
	return level
}

// viewUserAt is viewUserOf under the setting level, which a list reads once.
func (s *Server) viewUserAt(r *http.Request, st *store.Store, n *store.Namer, level string, u store.User) userView {
	if n == nil {
		n = st.Namer()
	}
	invitedBy := ""
	if u.InvitedBy != 0 {
		if by, ok := n.User(r.Context(), u.InvitedBy); ok {
			invitedBy = by.Name
		}
	}
	needs, err := s.userNeedsFactor(r.Context(), u)
	if err != nil {
		s.log.Warn("api: whether a user needs a second factor not read", "user", u.Name, "error", err)
	}
	v := viewUser(u, invitedBy, needs)
	v.NameRefused = u.RefusedName(level)
	if v.Provider2FA, err = st.ProviderFactor(r.Context(), u.ID); err != nil {
		s.log.Warn("api: a user's choice for the provider sign-in not read", "user", u.Name, "error", err)
	}
	if v.HasProvider, err = st.HasIdentity(r.Context(), u.ID); err != nil {
		s.log.Warn("api: whether a user has an account at a provider not read", "user", u.Name, "error", err)
	}
	if c, ok, err := st.SetupCodeOf(r.Context(), u.ID); err != nil {
		s.log.Warn("api: a user's one-time code not read", "user", u.Name, "error", err)
	} else if ok {
		if c.Good(time.Now()) {
			end := c.ExpiresAt.UTC().Truncate(time.Second)
			v.SetupCodeExpiresAt = &end
		}
		v.SetupCodeAtSignIn = c.AtSignIn
	}
	v.Display, v.Integration = userDisplay(r.Context(), n, u)
	return v
}

// listUsers handles GET /api/v1/users: every user with users or
// passwords; else the own user and those the caller may manage, with
// guests the guests it reaches, with integrations an integration's users
// (mayView); each with what the caller may do with it. The roles and the
// integrations are read once.
func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	p := principalOf(r)
	a := s.accessOf(r.Context(), p, "")
	users, err := st.Users(r.Context())
	if err != nil {
		return userFail(err)
	}
	roles, err := st.Roles(r.Context())
	if err != nil {
		return userFail(err)
	}
	integs, err := st.Integrations(r.Context())
	if err != nil {
		return userFail(err)
	}
	marks, links, err := integrationMarks(r.Context(), st, users, integs)
	if err != nil {
		return userFail(err)
	}
	maxima := map[int64][]string{}
	for _, i := range integs {
		maxima[i.ID] = i.MaxCaps
	}
	out := []userView{}
	n := st.Namer()
	n.Seed(users...)
	emails, err := st.UserEmails(r.Context())
	if err != nil {
		return userFail(err)
	}
	mailServer := s.mailBlockedOnce(r.Context())
	level := s.userNamesLevel(r.Context(), st)
	for _, u := range users {
		self := selfOf(p, u.Name) && !a.makerOnly()
		if a.mayView(u) || self {
			v := s.viewUserAt(r, st, n, level, u)
			v.May = a.mayOf(u, self, roles, maxima[u.IntegrationID])
			// the address for the user itself and for who may set it alone
			if a.seesEmail(u, self) {
				s.showEmail(&v, u, emails[u.ID], mailServer)
			}
			if m := marks[u.ID]; m != nil {
				v.Integration = m
			}
			v.Links = links[u.ID]
			out = append(out, v)
		}
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// postUser handles POST /api/v1/users: a new user, or, on an open
// server, the first owner from the local network.
func (s *Server) postUser(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	req, err := decodeUser(r)
	if err != nil {
		return err
	}
	if req.EndOthers {
		return fail(http.StatusBadRequest, endOthersAlone)
	}
	// a user's address goes with a request of its own, never ignored
	if req.Email != nil || req.DropPending != nil {
		return refuse(http.StatusBadRequest, codeEmailAlone)
	}
	ctx := r.Context()
	p := principalOf(r)
	if req.BoundByMaker != nil || req.Scoped != nil {
		return refuse(http.StatusBadRequest, codeUserFlagsClearOnly)
	}
	u := store.User{Name: req.Name}
	if req.DisplayName != nil {
		u.DisplayName = strings.TrimSpace(*req.DisplayName)
	}
	if req.Role != nil {
		u.Role = *req.Role
	}
	if req.Disabled != nil {
		u.Disabled = *req.Disabled
	}
	if t, set, err := req.expiresAt(); err != nil {
		return err
	} else if set {
		u.ExpiresAt = t
	}
	password := ""
	if req.Password != nil {
		password = *req.Password
	}
	var by int64
	switch {
	case p.mode == modeOpen:
		// The first owner: the form of docs/store.md section 10, item 4.
		if !localPeer(s.clientIP(r)) {
			return refuse(http.StatusForbidden, codeFirstOwnerNotLocal)
		}
		if password == "" && req.Record == nil {
			return refuse(http.StatusBadRequest, codeFirstOwnerPasswordNeeded)
		}
		if u.Role != "" && u.Role != store.RoleOwner {
			return fail(http.StatusBadRequest, "the first user is the owner")
		}
		u.Role, u.Disabled, u.ExpiresAt = store.RoleOwner, false, time.Time{}
	case p.named():
		by = p.user.ID
		fallthrough
	default:
		if u.Role == "" {
			u.Role = store.RoleViewer
		}
		if err := s.mayNewUser(ctx, p, u); err != nil {
			return err
		}
	}
	if req.OneTimeCode {
		// A code in place of the password is a way in that its maker reads:
		// a signed-in session's to make (AP SecondFactor v1.12, Block 23).
		if password != "" || req.Record != nil {
			return fail(http.StatusBadRequest, "a password or a one-time code, not both")
		}
		if err := signedInOnly(p); err != nil {
			return err
		}
	} else if req.Life != nil {
		return fail(http.StatusBadRequest, "life is the one-time code's: it goes with one_time_code")
	}
	life, err := codeLife(req.Life)
	if err != nil {
		return err
	}
	auditTarget(r, "user:"+store.NormalName(u.Name))
	// The name's form, before any password is weighed or asked for.
	level, err := st.CheckNewName(ctx, u.Name)
	if err != nil {
		return userFail(err)
	}
	if password != "" {
		if err := s.newPassword(r, password, u.Name, u.DisplayName); err != nil {
			return err
		}
	}
	var created store.User
	var rec []byte
	if req.Record != nil {
		if rec, err = req.record(); err != nil {
			return err
		}
	}
	// A user with a password is a way in for whoever knows it, asked of
	// every bearer, the server's first way in excepted; one without, a
	// session's alone, a key used directly making it freely (AP KeyLife
	// v1.3, Block 10, D21-A, D22-A). The open server is never asked. A key
	// switched to manage users adds one with a password unasked (askManage,
	// Block 12, D26-A).
	wayIn := password != "" || req.Record != nil || req.OneTimeCode
	switch {
	case req.OneTimeCode:
		err = s.asks(r, askGive)
	case wayIn:
		err = s.asksWayIn(r, askManage)
	default:
		err = s.asks(r, askMake)
	}
	if err != nil {
		return err
	}
	if level == store.UserNamesEmailMX {
		// The last check before the write, and only for a user that can
		// be made: a lookup tells what the server's DNS knows.
		if _, taken, err := st.User(ctx, u.Name); err != nil {
			return userFail(err)
		} else if taken {
			return userFail(fmt.Errorf("%w: %s", store.ErrUserExists, store.NormalName(u.Name)))
		}
		role := cmp.Or(u.Role, store.RoleViewer)
		if _, ok, err := st.Role(ctx, role); err != nil {
			return userFail(err)
		} else if !ok {
			err := fmt.Errorf("%w: %s", store.ErrNoRole, role)
			return refuseSaying(http.StatusBadRequest, err.Error(), codeRoleNotFound)
		}
		if err := s.lookupNameDomain(ctx, level, store.NormalName(u.Name), by); err != nil {
			return err
		}
	}
	var code string
	switch {
	case req.OneTimeCode:
		created, code, _, err = st.AddCodeUser(ctx, u, by, life)
	case p.mode == modeOpen && req.Record != nil:
		// The first owner once (AP FirstOwner, D15): the mode was read
		// when the request came, so the store counts the users again as
		// it writes the owner.
		created, err = st.AddFirstOpaqueOwner(ctx, u, rec, req.KSF)
	case p.mode == modeOpen:
		created, err = st.AddFirstOwner(ctx, u, password)
	case req.Record != nil:
		created, err = st.AddOpaqueUser(ctx, u, rec, req.KSF, by)
	default:
		created, err = st.AddUser(ctx, u, password, by)
	}
	if errors.Is(err, store.ErrHasUsers) {
		return refuse(http.StatusConflict, codeFirstOwnerExists)
	}
	if errors.Is(err, store.ErrNoRole) {
		return refuseSaying(http.StatusBadRequest, err.Error(), codeRoleNotFound)
	}
	if by != 0 {
		// The maker's own chain is as long as a scope follows, or cannot be
		// followed (a cycle, a maker's row that is missing): a user made now
		// would be born with the empty set. A maker that is gone makes no one,
		// and is answered as a scope that cannot be read of a user that is gone.
		if errors.Is(err, store.ErrScopeChainTooDeep) {
			return refuse(http.StatusBadRequest, codeScopeChainTooDeep, store.MaxScopeDepth)
		}
		if errors.Is(err, store.ErrNoUser) {
			return scopeFailure(err)
		}
	}
	if err != nil {
		return passwordFail(err)
	}
	if wayIn {
		s.noteWayIn(ctx) // the server's first way in, closed for good (D36-A)
	}
	auditSubject(r, userSubject(created))
	s.tellOwnersOfOwner(r, created.ID)
	out := userCreated{userView: s.viewUserOf(r, st, nil, created)}
	if code != "" {
		out.SetupCode = code
		s.log.Info("one-time code made", "user", created.Name, "by", p.user.Name, "replaces_password", true, "remote", s.clientIP(r))
	}
	if p.mode == modeOpen {
		s.log.Info("first owner created", "user", created.Name, "remote", s.clientIP(r))
		// the owner is written: a client gone now leaves the line to be said all the same
		out.OpenSetup = s.tellOpenSetup(context.WithoutCancel(ctx), created.Name, created.Role)
		s.dropNewBox() // the window of a new box has closed: a backup handed goes (newbox.go)
	} else {
		s.log.Info("user added", "user", created.Name, "role", created.Role, "remote", s.clientIP(r))
	}
	writeJSON(w, http.StatusCreated, out)
	return nil
}

// mayNewUser refuses the new user u, its role set, to a principal that may
// not make it: POST /api/v1/users and POST /api/v1/invitations share it.
func (s *Server) mayNewUser(ctx context.Context, p *principal, u store.User) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	// A new user is regular: no maximum, and its role's set is asked of an
	// integration's user alone (mayAssign). Its role's guest flag is read for
	// that, u having none of its own yet; a key that names no role is for the
	// store to refuse.
	r, _, err := st.Role(ctx, u.Role)
	if err != nil {
		return userFail(err)
	}
	r.Key, u.GuestRole = u.Role, r.Guest
	if a := s.accessOf(ctx, p, ""); !a.mayAssign(r, u, nil) {
		switch {
		case !a.mayAdd() && a.guests:
			return throughIntegration()
		case !a.ranks(u.Role) || u.Role == store.RoleIntegration:
			return a.assignFail(r, u)
		}
		return refuseCapability(p, "users", refuse(http.StatusForbidden, codeCapabilityRequiredToCreate, "users", u.Role), reaching(u)...)
	}
	// A user made by a scoped one is scoped (P4), and an owner never is.
	// Defense in depth: the rank rule above refuses the role owner to a
	// scoped maker first (403 role_owner_only), as the owner role is none
	// it outranks.
	if u.Role == store.RoleOwner && p.scoped() {
		return refuse(http.StatusBadRequest, codeOwnerUnscoped)
	}
	return nil
}

// userCreated is the answer of POST /api/v1/users: the user, and for the
// first owner what the open server left, where it left anything
// (tellOpenSetup, AP AccessEnds, Block 3).
type userCreated struct {
	userView
	OpenSetup *openSetupView `json:"open_setup,omitempty"`
	// SetupCode is the one-time code given in place of a password, shown
	// this once; setup_code_expires_at of the user's view is its end.
	SetupCode string `json:"setup_code,omitempty"`
}

// What a route needs of the user of its path (targetUser).
const (
	needView     = iota // see it: mayView, or its own
	needManage          // change it: mayManage, or (with selfOK) its own
	needPassword        // change it or its password alone, or its own
)

// targetUser finds the user of the path and checks that the principal
// may do what need asks of it, or (selfOK) that it is its own.
func (s *Server) targetUser(r *http.Request, st *store.Store, selfOK bool, need ...int) (store.User, access, error) {
	name := r.PathValue("name")
	u, ok, err := st.User(r.Context(), name)
	if err != nil {
		return store.User{}, access{}, userFail(err)
	}
	if !ok {
		return store.User{}, access{}, refuse(http.StatusNotFound, codeUserUnknown, name)
	}
	a := s.accessOf(r.Context(), principalOf(r), u.Name)
	if a.hides(u) {
		return store.User{}, access{}, refuse(http.StatusNotFound, codeUserUnknown, name)
	}
	n := needManage
	if len(need) > 0 {
		n = need[0]
	}
	ok = map[int]bool{needView: a.mayView(u), needManage: a.mayManage(u), needPassword: a.mayManage(u) || a.maySetPassword(u)}[n]
	if !ok && !(selfOK && a.self) {
		if n == needView {
			instead := append([]string{"passwords"}, reaching(u)...)
			return store.User{}, access{}, refuseCapability(a.p, "users", refuse(http.StatusForbidden, codeCapabilityRequired, "users"), instead...)
		}
		return store.User{}, access{}, a.manageFail(u, "users")
	}
	return u, a, nil
}

// getUser handles GET /api/v1/users/{name}.
func (s *Server) getUser(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true, needView)
	if err != nil {
		return err
	}
	v := s.viewUserOf(r, st, nil, u)
	if a.seesEmail(u, a.self) {
		s.withEmail(r.Context(), st, &v, u)
	}
	writeJSON(w, http.StatusOK, v)
	return nil
}

// putUser handles PUT /api/v1/users/{name}: the display name, the
// role, disabled, the end date and the password, of version 1 or 2. A
// user changes its own display name and password, the latter with
// current_password or a proof from a sign-in by OPAQUE where it has one
// and does not hold users; a password set by someone else ends the
// user's sessions. One's own password asks for the password (asks.go; AP
// KeyLife v1.3, Block 9), whatever the caller holds, unless the body's
// proof or a right current_password proves it already (D35-A), and but
// while the server has never had a way in (D36-A), so that a user with
// keys alone, or a holder of users, no longer sets its own password
// unasked. Another's password, a role beyond the user's, the user
// enabled again and a later end ask too (Block 10); what takes access
// away does not. A password set notes the server's first way in.
// Another regular user's password removed is Key only (setKeyOnly): users
// alone, with the rank rule, and it takes the user's second factor and a
// pending one-time code with it, in one transaction (AP Dropdowns v1.6,
// Block 17, D56-D).
func (s *Server) putUser(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true, needPassword)
	if err != nil {
		return err
	}
	req, err := decodeUser(r)
	if err != nil {
		return err
	}
	if req.Name != "" {
		return fail(http.StatusBadRequest, "the name is the path's")
	}
	if req.OneTimeCode {
		return fail(http.StatusBadRequest, "one_time_code is for a new user: POST /api/v1/users/{name}/second-factor/code gives one in place of a password")
	}
	if req.Life != nil {
		return fail(http.StatusBadRequest, "life goes with a new one-time code: POST /api/v1/users/{name}/second-factor/code")
	}
	if req.Email != nil || req.DropPending != nil {
		// the address, proved and written by itself (users_email.go)
		return s.putUserEmail(w, r, st, u, a, req)
	}
	// end_others goes with one's own new password alone, and is refused
	// before anything is written, never ignored (AP ServerTrust, D70-A).
	if req.EndOthers && !(a.self && req.setsNewPassword()) {
		return fail(http.StatusBadRequest, endOthersAlone)
	}
	ctx := r.Context()
	p := principalOf(r)
	// Without mayManage a principal changes its own name and password,
	// or with passwords another's password alone.
	manage := a.mayManage(u)
	if req.BoundByMaker != nil || req.Scoped != nil {
		// Only an unscoped holder of users that outranks the user frees it of
		// its bound or its flag, and only by false: a bound or a flag is
		// never set by hand (AP Apartments v1.4, Block 9, P4, D56-A).
		if !a.all || p.scoped() || !manage {
			return a.manageFail(u, "users")
		}
		if req.BoundByMaker != nil && *req.BoundByMaker || req.Scoped != nil && *req.Scoped {
			return refuse(http.StatusBadRequest, codeUserFlagsClearOnly)
		}
	}
	// A clear of a flag the user does not have is no change: it asks nothing,
	// writes no audit line and wakes no stream.
	clears := req.BoundByMaker != nil && u.BoundByMaker || req.Scoped != nil && u.Scoped
	if !manage && (req.Role != nil || req.Disabled != nil || len(req.ExpiresAt) > 0 || req.DisplayName != nil && !a.self) {
		return a.manageFail(u, "users")
	}
	// The roles' sets and the user's maximum, which a role given by a
	// holder of integrations is held to and the answer's may names, read
	// before anything is written or a proof used up; neither changes with
	// this request.
	roles, err := st.Roles(ctx)
	if err != nil {
		return userFail(err)
	}
	maxCaps, err := maxOf(ctx, st, u)
	if err != nil {
		return userFail(err)
	}
	if req.Role != nil {
		if r := roleOf(roles, *req.Role); !a.mayAssign(r, u, maxCaps) {
			return a.assignFail(r, u)
		}
		if *req.Role == store.RoleOwner && u.Role != store.RoleOwner {
			// owners are never scoped (the plan; allowed and isOwner fail
			// closed on one a restore made)
			sc, err := s.scopeOf(ctx, u, s.now())
			if err != nil {
				return scopeFailure(err)
			}
			if sc != nil {
				return refuse(http.StatusBadRequest, codeOwnerUnscoped)
			}
		}
	}
	setsPassword := req.Password != nil || req.Record != nil
	if req.Password != nil && *req.Password != "" || req.Record != nil {
		// Before any other change of the request is written.
		if err := noWayIn(u); err != nil {
			return err
		}
	}
	if setsPassword && !a.self && !a.maySetPassword(u) {
		return a.manageFail(u, "passwords")
	}
	// Another regular user's password removed makes it a user with keys only,
	// which takes the second factor and a pending one-time code too (AP
	// Dropdowns v1.6, Block 17, D56-D): that is users', with the rank rule,
	// which neither passwords nor guests give; refused before anything is
	// written, a display name of the same request included, and asked again
	// inside the transactions that write (keyOnlyOn). One's own removal and an
	// integration's user's keep their rule and take nothing else.
	keyOnly := req.Password != nil && *req.Password == "" && req.Record == nil && !a.self && u.IntegrationID == 0
	var keyOnlyCheck func(store.User) error
	if keyOnly {
		if err := s.mayKeyOnly(r, u, a); err != nil {
			return err
		}
		// read now, outside any transaction (keyOnlyOn)
		keyOnlyCheck = s.keyOnlyOn(r, u, a)
		if h := s.opts.keyOnlyChecked; h != nil {
			h(u.Name)
		}
	}
	if req.Password != nil && *req.Password != "" {
		// Before the current password is checked or a proof used up.
		names := []string{u.Name, u.DisplayName}
		if req.DisplayName != nil {
			names = append(names, *req.DisplayName)
		}
		if err := s.newPassword(r, *req.Password, names...); err != nil {
			return err
		}
	}
	end, setEnd, err := req.expiresAt()
	if err != nil {
		return err
	}
	// What gives a user back what it had: enabled again, its end later or
	// removed.
	more := func(u store.User) bool {
		return req.Disabled != nil && !*req.Disabled && u.Disabled ||
			setEnd && laterEnd(u.ExpiresAt, end)
	}
	// An integration's user switched on again gives what the caller has
	// (D118).
	mayEnable := func(u store.User) error {
		if u.IntegrationID == 0 || !more(u) {
			return nil
		}
		role := u.Role
		if req.Role != nil {
			role = *req.Role
		}
		return mayEnableUser(p, roleOf(roles, role), maxCaps)
	}
	if err := mayEnable(u); err != nil {
		return err
	}
	// A role given may make the user need a second factor.
	target := u.ID
	own, err := s.confirmAffected(r, needChange{user: func(c *store.User) {
		if c.ID != target || req.Role == nil {
			return
		}
		c.Role = strings.ToLower(strings.TrimSpace(*req.Role))
		if req.Disabled != nil {
			c.Disabled = *req.Disabled
		}
		if setEnd {
			c.ExpiresAt = end
		}
	}})
	if err != nil {
		return err
	}
	// What gives access asks (AP KeyLife v1.3, Blocks 9 and 10, D22-A): a
	// role beyond the user's, the user enabled again, its end later or
	// removed; and a password, one's own or another's, the server's first
	// way in excepted (D36-A). A display name, a narrower role, disabling,
	// an earlier end and a password removed take access away, unasked. A
	// request asks once, a proof being good once. Another user's password
	// or record and a role beyond its own are the switch's (askManage,
	// Block 12, D26-A, D45-A), unless the request gives more as well.
	givesTo := func(u store.User) bool {
		return req.Role != nil && roleBeyond(roles, *req.Role, u.Role) || more(u) || clears
	}
	gives := givesTo(u)
	kindFor := func(u store.User) askKind {
		if !a.self && !more(u) && !clears {
			return askManage
		}
		return askGive
	}
	k := kindFor(u)
	asked := false
	// ending is what ending the others left (end_others), nil where it
	// was not asked.
	var ending map[string]any
	// upgrading says that the password set is the one the sign-in just
	// checked, moved to version 2, so that the date it was set stays.
	upgrading := false
	// checked is the password that one's own change expects the user to
	// have still when it writes: the one its proof, current_password or
	// the session's mark was checked against, or none for a first
	// password. nil where the caller may set the password whatever it is.
	var checked *store.PasswordState
	// refused is the answer where the password has changed since that check.
	var refused error
	if setsPassword && a.self {
		// One's own password: the current one proves the caller is the
		// user, not someone at an unlocked browser; a user that has one
		// and does not hold users gives it always. Given, it is the ask's
		// proof too (D35-A); else the change asks (D17-A, D36-A).
		// A proof in the body or in ProofHeader stands for the current
		// password, the header's as every asked change takes it.
		proof := req.Proof
		if proof == "" && req.CurrentPassword == "" {
			proof = r.Header.Get(ProofHeader)
		}
		switch {
		case proof != "" || req.CurrentPassword != "" || !a.all && u.HasPassword:
			proved, err := s.proveOwnPassword(w, r, st, u, proof, req.CurrentPassword, req.Code, false)
			refused = proved.changed
			if err != nil {
				return err
			}
			asked, checked = true, &proved.state
			// a record alone: a password as typed may be any, an
			// ordinary change
			upgrading = proved.upgrade && req.Record != nil
		case !a.all:
			// A first password: there is none to give, and the write
			// expects none still.
			state := store.NoPassword
			checked, refused = &state, refuse(http.StatusForbidden, codePasswordCurrentWrong)
		}
		if h := s.opts.passwordChecked; h != nil && checked != nil {
			h(u.Name)
		}
	}
	if !asked {
		var by *store.PasswordState
		switch {
		case gives:
			by, err = s.asksBy(r, k)
		case setsPassword && (req.Record != nil || *req.Password != ""):
			by, err = s.asksWayInBy(r, k)
		case setsPassword && a.self:
			// One's own password removed asks nothing; a mark it has
			// still holds the write to the password it is of.
			if p.named() && p.token.Kind == store.TokenSession {
				_, state, ok, merr := s.marked(ctx, p.token.ID, p.user.ID, s.askNow())
				if merr != nil {
					return userFail(merr)
				}
				if ok {
					by = &state
				}
			}
		}
		if err != nil {
			return err
		}
		if setsPassword && a.self && checked == nil && by != nil {
			checked, refused = by, s.passwordNeeded(ctx, u)
		}
	}
	// A switched key let through by askManage alone is judged again on the
	// row written: what gives more there still asks it.
	viaSwitch := k == askManage && switched(p)
	passed := asked || gives && !viaSwitch
	var by int64
	if p.named() {
		by = p.user.ID
	}
	// a password set for the account or the role owner given to it, told the
	// other owners once, however the request ends
	ownerWritten := false
	defer func() {
		if ownerWritten {
			s.tellOwnersOfOwner(r, u.ID)
		}
	}()
	// Another's password ends their sessions in the write's own
	// transaction: it is not stored unless they are ended with it.
	var endSessions []store.SessionsEnd
	if !a.self {
		endSessions = []store.SessionsEnd{store.EndSessions}
	}
	writePassword := func() error {
		var written store.PasswordState
		var err error
		if req.Record != nil {
			rec, rerr := req.record()
			if rerr != nil {
				return rerr
			}
			set := st.SetOpaqueRecordIf
			if upgrading {
				set = st.UpgradeOpaqueRecordIf
			}
			written, err = set(ctx, u.Name, rec, req.KSF, checked, by, endSessions...)
		} else {
			written, err = st.SetPasswordIf(ctx, u.Name, *req.Password, checked, by, endSessions...)
		}
		switch {
		case errors.Is(err, store.ErrPasswordChanged):
			// A mark this request made, the password's and that of a code
			// given beside it, was by a password that is gone.
			if asked && p.named() && p.token.Kind == store.TokenSession {
				s.forgetMarks(p.token.ID)
			}
			return refused
		case err != nil:
			return passwordFail(err)
		}
		// An upgrade is told too, as at a sign-in: the server cannot know
		// that the record is of the same password.
		by := toldBy{cause: causeSession, from: s.clientIP(r), actor: actorName(p), viaKey: keyActs(p)}
		if upgrading {
			by.cause = causeUpgrade
		}
		s.tellPassword(u.ID, u.HasPassword, req.Record != nil || *req.Password != "", by)
		ownerWritten = true
		switch {
		case upgrading:
			// The same password stored anew: what was asked with it stands.
			s.passwordUpgraded(*checked, written)
		case checked != nil && p.named() && p.token.Kind == store.TokenSession:
			// The session that wrote its own password stays marked.
			s.marks.follow(p.token.ID, *checked, written)
		}
		return nil
	}
	// A user without users writes a password that may be refused first, so
	// that a refused request changes nothing. Any other write stays after
	// the fields, whose refusals (the last owner) then leave the password as
	// it was; a holder of users' own, proved by the old password, is
	// conditional there too.
	first := checked != nil && !a.all
	if setsPassword && first {
		if err := writePassword(); err != nil {
			return err
		}
		// The password is stored: the fields, and the ending of the others
		// that was asked, follow whether or not the client still waits.
		ctx = context.WithoutCancel(ctx)
	}
	if req.DisplayName != nil || req.Role != nil || req.Disabled != nil || setEnd {
		// The write is held to the row the change was judged on: where
		// another has changed meanwhile what that judging rests on, the
		// write gives up, the change is judged again on the new row, outside
		// the store's transaction, and written once more, or not at all.
		// Nothing in the transaction may read the store: it holds the
		// store's one connection.
		rests := req.Role != nil || req.Disabled != nil || setEnd || req.DisplayName != nil && !a.self
		judged := u
		write := func() (store.User, error) {
			if h := s.opts.writeJudged; h != nil {
				h()
			}
			return st.UpdateUser(ctx, judged.Name, func(c *store.User) error {
				// Key only's rule on the user as the write reads it, before the
				// name, role or state is written: a refusal leaves them as they
				// were (a factor set up since the check above, say).
				if keyOnlyCheck != nil {
					if err := keyOnlyCheck(*c); err != nil {
						return err
					}
				}
				if rests && !judgedAlike(*c, judged) {
					judged = *c
					return errJudgeAgain
				}
				if err := mayEnable(*c); err != nil {
					return err
				}
				if req.DisplayName != nil {
					c.DisplayName = strings.TrimSpace(*req.DisplayName)
				}
				if req.Role != nil {
					c.Role = *req.Role
				}
				if req.Disabled != nil {
					c.Disabled = *req.Disabled
				}
				if setEnd {
					c.ExpiresAt = end
				}
				return nil
			}, by, own)
		}
		written, err := write()
		if errors.Is(err, errJudgeAgain) {
			// Another change since the check above, an owner's making the
			// user an owner, say, leaves what the caller may change of it
			// smaller; and a user disabled or demoted since is not undone
			// unasked.
			if !a.mayManage(judged) {
				return a.manageFail(judged, "users")
			}
			if err := mayEnable(judged); err != nil {
				return err
			}
			if !passed && givesTo(judged) {
				if err := s.asks(r, kindFor(judged)); err != nil {
					return err
				}
			}
			written, err = write()
		}
		if errors.Is(err, errJudgeAgain) {
			return fail(http.StatusConflict, "the user was changed meanwhile, more than once: try again")
		}
		if errors.Is(err, store.ErrNoRole) {
			return refuseSaying(http.StatusBadRequest, err.Error(), codeRoleNotFound)
		}
		if err != nil {
			return userFail(err)
		}
		s.tookOwnCode(r, own)
		// A role given may need a second factor: the user's running streams
		// look again at once.
		s.streamNudge.nudge()
		s.tellUserChanged(r, roles, judged, written)
		ownerWritten = ownerWritten || written.Role == store.RoleOwner && judged.Role != store.RoleOwner
		u = written
	}
	if clears {
		// A scope widens: the user's own streams, and its makers', look again
		// at once. Each is one write, and the copy a flag's end makes for the
		// users it bounds is written with it (store.ClearScoped). The write is
		// held to the row the clear was judged on (clearOn), and the audit
		// names only what it changed.
		if req.BoundByMaker != nil && u.BoundByMaker {
			u, err = s.clearFlag(r, u, a, "bound_by_maker", noticeBoundCleared, st.ClearBound, func(c store.User) bool { return c.BoundByMaker }, by)
			if err != nil {
				return err
			}
		}
		if req.Scoped != nil && u.Scoped {
			u, err = s.clearFlag(r, u, a, "scoped", noticeScopeCleared, st.ClearScoped, func(c store.User) bool { return c.Scoped }, by)
			if err != nil {
				return err
			}
		}
	}
	if setsPassword {
		switch {
		case first: // written above
		case keyOnly:
			// the rule asked again of the user as the write reads it: a role
			// changed, or a second factor set up, since the check above
			// leaves what the caller may remove smaller, as UpdateUser's
			// closure has it; u is the user as the write of the name, role or
			// state above left it, whose role the roles are read for now
			took, err := s.setKeyOnly(r, st, u, by, s.keyOnlyOn(r, u, a))
			if err != nil {
				return err
			}
			if took.Factor {
				auditChange(r, "second_factor", true, false)
			}
			if took.Code {
				auditChange(r, "setup_code", true, false)
			}
			s.log.Info("password removed, keys only", "user", u.Name, "second_factor", took.Factor, "setup_code", took.Code, "remote", s.clientIP(r))
		default:
			if err := writePassword(); err != nil {
				return err
			}
		}
		if req.Record != nil || *req.Password != "" {
			s.noteWayIn(ctx) // the server's first way in, closed for good (D36-A)
		}
		if !keyOnly {
			s.log.Info("password set", "user", u.Name, "by_self", a.self, "remote", s.clientIP(r))
		}
		// The password is stored: a sign-in begun and a proof given with the
		// old one are refused from now on, by the store (ErrPasswordChanged),
		// and a session made before is there to end. Then the others end
		// where that was asked, of one's own new password alone (checked
		// above), which cannot undo it.
		if req.EndOthers {
			ending = s.endOthersOfOwnPassword(r, u)
		}
		if u, _, err = st.User(ctx, u.Name); err != nil {
			return userFail(err)
		}
	}
	s.log.Info("user changed", "user", s.logUserName(r.Context(), u), "remote", s.clientIP(r))
	auditSubject(r, userSubject(u))
	v := s.viewUserOf(r, st, nil, u)
	v.May = a.mayOf(u, a.self, roles, maxCaps)
	if a.seesEmail(u, a.self) {
		s.withEmail(ctx, st, &v, u)
	}
	if ending != nil {
		writeJSON(w, http.StatusOK, withOwnCode(endedWith(v, ending), own))
		return nil
	}
	writeJSON(w, http.StatusOK, withOwnCode(v, own))
	return nil
}

// mayKeyOnly is who may remove the password of another regular user, Key
// only, of the user c as it is now: a holder of users who outranks it (rankFail
// says why not); and where the user has a second factor, which Key only takes
// away, only whoever holds users and may reset it, by the very rule of a reset
// (mayReset, D79-A of AP SecondFactor): a signed-in session that is not
// limited, never an API key used directly, a key switched to manage users, the settings file's
// key or a call through an integration, which could otherwise strip the factor
// and set a password of its own next (AP Dropdowns v1.6, Block 17). A user
// without a factor is the rank rule's and users' alone.
func (s *Server) mayKeyOnly(r *http.Request, c store.User, a access) error {
	if c.HasFactor {
		// users first: mayReset lets whoever may set the password through
		// (AP SecondFactor v1.20, Block 31), and Key only stays users' alone
		// (Dropdowns.D56-D)
		if principalOf(r).limited {
			return refuse(http.StatusForbidden, code2FAFullSession)
		}
		if !a.all || !a.ranks(c.Role) {
			return a.rankFail(c.Role, "users")
		}
		return s.mayReset(r, c, a)
	}
	if !a.all || !a.ranks(c.Role) {
		return a.rankFail(c.Role, "users")
	}
	return nil
}

// clearFlag clears a flag of the user u, the one field names, by clear
// (store.ClearBound or ClearScoped), holding the write to the row the caller
// was judged on; held says whether the row the write reads had the flag, so
// that the audit names only what changed. The streams look again where it did.
func (s *Server) clearFlag(r *http.Request, u store.User, a access, field, notice string,
	clear func(context.Context, string, int64, func(store.User) error) (store.User, error),
	held func(store.User) bool, by int64) (store.User, error) {
	may := s.clearOn(u, a)
	had := false
	if h := s.opts.writeJudged; h != nil {
		h()
	}
	out, err := clear(r.Context(), u.Name, by, func(c store.User) error {
		had = held(c)
		return may(c)
	})
	if err != nil {
		return u, userFail(err)
	}
	if had {
		auditChange(r, field, true, false)
		s.tellAccount(out.ID, notice, s.requestBy(r), nil)
		s.streamNudge.nudge()
	}
	return out, nil
}

// clearOn is what a clear of a flag asks of the user, for the closure that the
// clear's transaction runs on the row it reads (as keyOnlyOn is for Key only):
// its role is still the one judged, was's, and the principal may manage it
// still. The closure holds the store's one connection and reads nothing from
// the store: the roles the rank rule asks of are read before it exists.
func (s *Server) clearOn(was store.User, a access) func(store.User) error {
	a.ranks(was.Role)
	if a.lifts != nil {
		a.lifts(was.Role)
	}
	return func(c store.User) error {
		if c.Role != was.Role {
			return roleMoved(c.Role)
		}
		if !a.all || a.p.scoped() || !a.mayManage(c) {
			return a.manageFail(c, "users")
		}
		return nil
	}
}

// keyOnlyOn is mayKeyOnly for a closure that a store transaction runs on the
// user it reads, UpdateUser's change and SetKeyOnly's check, was being the
// user as the caller read it. Such a closure runs inside the transaction that
// holds the store's one connection, and so may read nothing from the store: a
// read of its own would wait for the connection for ever, with factorMu held
// and every other request of the store behind it. The rank rule reads the roles
// from the store, the first time it is asked of one; the roles it is asked of
// here are read before the closure exists (ranks, lifts), outside any
// transaction, and a user whose role is no longer was's is refused without
// asking it, as a rank that no longer holds is, since a role the rule has not
// read would be read in the transaction. Nothing else mayKeyOnly does reads
// the store (mayReset, signedInOnly and refuseCapability read the principal
// alone).
func (s *Server) keyOnlyOn(r *http.Request, was store.User, a access) func(store.User) error {
	a.ranks(was.Role)
	if a.lifts != nil {
		a.lifts(was.Role)
	}
	return func(c store.User) error {
		if c.Role != was.Role {
			return roleMoved(c.Role)
		}
		return s.mayKeyOnly(r, c, a)
	}
}

// roleMoved is the refusal of a user whose role is no longer the one the rank
// rule was asked of: the answers of rankFail for a role the caller does not
// outrank, given without asking the rule, which would read the role from the
// store, and so naming no capability. The caller may ask again: the rule then
// reads the role it is now.
func roleMoved(role string) error {
	if role == store.RoleOwner {
		return refuse(http.StatusForbidden, codeUserOwnerOnly)
	}
	return beyondYours(role, nil)
}

// setKeyOnly removes the password of the user u, another's, and with it the
// second factor, its recovery codes and a pending one-time code, and ends its
// sessions, in one store transaction (SetKeyOnly); API keys stay. It does what
// a reset of the second factor does for what it took (resetSecondFactor): the
// sessions' push subscriptions are read before they end and told after it
// where a factor was dropped, an enrolment under way ends, the proofs of the
// password that went too, the user's streams look again, and where a factor
// was dropped the second_factor_reset finding is written (logFactorReset; AP
// Dropdowns v1.7, Block 21, D64-A: whoever removed it could else set a
// password of its own next, sign in as the user and set a factor up, with
// nothing to say that the old one went) and the user is told that its factor
// was reset, by name; none where no factor was taken. may is the caller's rule
// on the user as the store's transaction reads it (SetKeyOnly's check). A
// factor is dropped only by a signed-in user (mayKeyOnly), so the finding and
// the notice name who did it.
func (s *Server) setKeyOnly(r *http.Request, st *store.Store, u store.User, by int64, may func(store.User) error) (store.Pruned, error) {
	ctx := r.Context()
	values := map[string]any{}
	if p := principalOf(r); p.named() {
		values["by"] = p.user.Name
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	// read before the removal ends the sessions, and their subscriptions with
	// them (D88-A)
	tellSessions := s.partingPush(ctx, u.ID, factorReset, values)
	took, err := st.SetKeyOnly(ctx, u.Name, by, may)
	if err != nil {
		return store.Pruned{}, passwordFail(err)
	}
	delete(s.enrolments, u.ID)
	s.logins.dropProofs(u.ID) // of the password that went
	s.streamNudge.nudge()
	s.tellPassword(u.ID, u.HasPassword, false, toldBy{cause: causePasswordRemoved, from: s.clientIP(r), actor: actorName(principalOf(r)), viaKey: keyActs(principalOf(r))})
	if took.Factor {
		s.logFactorReset(u.Name, principalOf(r).user, s.clientIP(r))
		tellSessions()
		s.tellFactor(u.ID, factorReset, toldBy{cause: causePasswordRemoved, from: s.clientIP(r), actor: actorName(principalOf(r)), viaKey: keyActs(principalOf(r))}, values)
	}
	return took, nil
}

// integrationOwn reports whether u is an integration's own user, <uuid>:,
// which holds its key, or its system user, <uuid>:system, and which
// integration's. Removed, the integration's key went with the first and
// a request attached to the integration again could not collect a key;
// the integration's own removal (DELETE /api/v1/integrations/{uuid})
// keeps both, so that it can.
func integrationOwn(ctx context.Context, st *store.Store, u store.User) (store.Integration, bool, error) {
	if u.IntegrationID == 0 {
		return store.Integration{}, false, nil
	}
	i, ok, err := st.IntegrationByID(ctx, u.IntegrationID)
	if err != nil || !ok {
		return store.Integration{}, false, err
	}
	return i, u.ID == i.UserID || u.ID == i.SystemUserID, nil
}

// userSubject is a user as a change line names them: ids, login name,
// display name and role as they are then, never a secret.
func userSubject(u store.User) map[string]any {
	return map[string]any{"id": u.ID, "uuid": u.UUID, "name": u.Name, "display_name": u.DisplayName, "role": u.Role}
}

// tokenSubject is a key as a change line names it: its ids, its label and
// its user's name; never the key.
func tokenSubject(tok store.Token, u store.User) map[string]any {
	return map[string]any{"id": tok.ID, "uuid": tok.UUID, "name": tok.Label, "user": u.Name}
}

// deleteUser handles DELETE /api/v1/users/{name}: the user is removed
// and its tokens revoked; the last enabled owner stays, and so does the
// user that holds the settings file's key, 409 (settingsKey). An
// integration's own user and its system user stay, 403, for everyone
// (integrationOwn). Where the removal of a regular user turns the server
// open, the log warns.
func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, _, err := s.targetUser(r, st, false)
	if err != nil {
		return err
	}
	if i, own, err := integrationOwn(r.Context(), st, u); err != nil {
		return userFail(err)
	} else if own {
		return refuse(http.StatusForbidden, codeUserIntegrationOwn, u.Name, i.UUID)
	}
	if file, ok, err := s.settingsKey(r.Context()); err != nil {
		return userFail(err)
	} else if ok && file.UserID == u.ID {
		return refuse(http.StatusConflict, codeUserHoldsSettingsKey, u.Name)
	}
	var by int64
	p := principalOf(r)
	if p.named() {
		by = p.user.ID
	}
	wasUsers := s.authMode(r.Context()) == modeUsers
	told := s.tellsDeleted(r, u)
	if err := st.DeleteUser(r.Context(), u.Name, by); err != nil {
		return userFail(err)
	}
	told()
	// The users it made may hold a copy of its scope now (Q1), and its own streams
	// end: every stream asks again at once, as for an apartment written.
	s.streamNudge.nudge()
	s.log.Info("user removed", "user", s.logUserName(r.Context(), u), "remote", s.clientIP(r))
	s.proxyAlert(r.Context(), proxyAlertStay) // the user's stays count for nobody now
	if wasUsers && u.IntegrationID == 0 && s.authMode(r.Context()) == modeOpen {
		// The last regular user gone, an owner with an end date removing
		// itself among the ways (AP LooseEnds, D1): the server is open.
		who := "nobody"
		if p.named() {
			who = s.logUserName(r.Context(), p.user)
		}
		s.log.Warn("the server is open: its last regular user was removed; create the owner", "user", s.logUserName(r.Context(), u), "by", who, "remote", s.clientIP(r))
	}
	auditSubject(r, userSubject(u)) // as the user was
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": u.Name})
	return nil
}

// listTokens handles GET /api/v1/users/{name}/tokens: the live sessions
// and keys of the user, the settings file's key marked from_settings.
func (s *Server) listTokens(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, _, err := s.targetUser(r, st, true)
	if err != nil {
		return err
	}
	tokens, err := st.Tokens(r.Context(), u.ID)
	if err != nil {
		return userFail(err)
	}
	file, held, err := s.settingsKey(r.Context())
	if err != nil {
		return userFail(err)
	}
	out := []tokenView{}
	for _, t := range tokens {
		v := viewToken(t)
		v.FromSettings = held && t.ID == file.ID
		v.IdleExempt = v.IdleExempt || v.FromSettings // the store passes over it by the hash Bootstrap applied (D3-A)
		if v.SecretAt != nil {
			// who gave the new secret and from where, as the audit has it (AP MobileApp, D143-A); the date alone where it has no row
			if row, ok, err := st.RekeyAudit(r.Context(), t.ID, t.SecretAt); err != nil {
				s.log.Warn("api: the audit of a new secret not read", "token", t.ID, "error", err)
			} else if ok {
				v.SecretBy, v.SecretFrom = row.User, row.Remote
			}
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// postToken handles POST /api/v1/users/{name}/tokens: a new API key,
// shown once. Where the bearer is an API key, the new key names it as
// its maker, and a revoke of that key revokes it (AP KeyLife, D5-A); a
// key made by a session of any kind, one made from a key by
// POST /api/v1/login/key among them, names none. idle_exempt true keeps
// the key from the idle limit, for who manages its user alone (AP
// KeyLife, D7-A; keptFail); expires_at, an RFC 3339 time in the future,
// gives it an end date, null or absent none (Block 4; endFail). A session
// is asked for the password, a key used directly makes a key freely
// (D21-A), and idle_exempt true asks every bearer (asks.go; D9-A, D15-A,
// D39-A), after the checks and before the key is made. allowed_from, a
// list of addresses and CIDR ranges (parseAllowedFrom), holds the key to
// them (AP KeyLife v1.3, D25-A, D44-A); a bearer held to a list, a key or
// a session made from one, gives the key its list where the body names
// none, and one within it else (403 key_from_wider), so that a key held
// to addresses makes no key that is not. manages_users true switches a
// key held to addresses to manage other users without the password,
// asked of every bearer, 400 key_switch_needs_from for a key without a
// list (AP KeyLife v1.3, Block 12, D26-A, D45-A); a key made by a
// switched key does not take its switch. bind_key, an EC P-256 public key
// as an SPKI in base64url, binds the key to the phone that holds the
// private key (AP MobileApp v1.7, Block 22, D147-E): the request carries
// the phone's proof of purpose make in the body's bind_proof, in the
// header's form (t=…, d=…, w=…, s=…), apart from X-Massimo-Key-Proof, which is
// the caller's own proof, and a key that does not read, a proof that is
// missing or fails is 400 key_bind_bad;
// beside allowed_from or manages_users, whatever their value, an empty
// list and the switch off included, as PUT …/tokens/{id} has it, or with
// the list a bearer held to addresses would give it, 400 key_bind_list
// (D156-C). Such a key answers only with the phone's signature
// (keyproof.go).
func (s *Server) postToken(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true)
	if err != nil {
		return err
	}
	var req struct {
		Label        string          `json:"label"`
		IdleExempt   bool            `json:"idle_exempt"`
		ExpiresAt    json.RawMessage `json:"expires_at"`
		AllowedFrom  []string        `json:"allowed_from"` // nil where absent or null, an empty list for []
		ManagesUsers *bool           `json:"manages_users"`
		BindKey      string          `json:"bind_key"`
		BindProof    string          `json:"bind_proof"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	req.Label = strings.TrimSpace(req.Label)
	if req.Label == "" || len(req.Label) > maxLabel {
		return refuse(http.StatusBadRequest, codeTokenLabelLength, maxLabel)
	}
	// The label of the key the settings file's token becomes: a key made
	// by hand would pass for it (and the next start would revoke it).
	if req.Label == store.BootstrapLabel {
		return refuse(http.StatusBadRequest, codeTokenLabelReserved, store.BootstrapLabel)
	}
	// A key bound to its phone holds no list and no switch: either named
	// beside bind_key is refused, whatever its value (D156-C).
	if req.BindKey != "" && (req.AllowedFrom != nil || req.ManagesUsers != nil) {
		return refuse(http.StatusBadRequest, codeKeyBindList)
	}
	manages := req.ManagesUsers != nil && *req.ManagesUsers
	end, _, err := expiresOf(req.ExpiresAt)
	if err != nil {
		return err
	}
	from, err := parseAllowedFrom(req.AllowedFrom)
	if err != nil {
		return err
	}
	if err := noWayIn(u); err != nil {
		return err
	}
	p := principalOf(r)
	// A key bound to its phone, used itself, makes no key: a copy of it
	// and one proof would make a bearer that needs no phone. The app
	// makes its keys with a session, which the ask holds to the password.
	if p.token.Kind == store.TokenAPI && p.token.BindKey != "" {
		return refuse(http.StatusConflict, codeKeyBound, p.token.ID)
	}
	if req.IdleExempt && !a.mayManage(u) {
		return keptFail(u)
	}
	// A bearer held to addresses, a key or a session made from one, makes
	// keys held to them: its list where the body names none, one within it
	// else (D44-A).
	if bearer := p.token.AllowedFrom; p.named() && len(bearer) > 0 {
		if len(from) == 0 {
			from = bearer
		} else if bad, ok := prefixesWithin(from, bearer); !ok {
			return refuse(http.StatusForbidden, codeKeyFromWider, bad.String())
		}
	}
	// The switch to manage users without the password, on a key held to
	// addresses alone, never taken from the maker (D26-A, D45-A).
	if manages && len(from) == 0 {
		return refuse(http.StatusBadRequest, codeKeySwitchNeedsFrom)
	}
	// A key bound to its phone holds no list, the one a bearer held to
	// addresses would give it included (D156-C), and is made with the
	// phone's proof, before the ask so that a password is not spent on a
	// key that fails (D32-A).
	var bind string
	if req.BindKey != "" {
		if len(from) > 0 {
			return refuse(http.StatusBadRequest, codeKeyBindList)
		}
		pub, canonical, ok := parseBindKey(req.BindKey)
		proof := parseKeyProof(req.BindProof)
		// The make proof's time is judged as a request's is: 401
		// clock_off with the signed offset, so that the app corrects
		// itself from the refusal's Date and tries again (D161-C).
		if err := proofClockOff(proof, s.proofNow()); err != nil {
			return err
		}
		if !ok || proof == nil || !keyProofWindowOK(proof.w, s.proofNow()) || !keyProofValid(pub, keyProofMake, proof, keyProofMakeID) {
			return refuse(http.StatusBadRequest, codeKeyBindBad)
		}
		bind = canonical
	}
	// Before the ask, as the checks above: no password is spent on a key
	// the second factor refuses.
	if err := s.mayGiveKey(r.Context(), p); err != nil {
		return err
	}
	ask := askMake
	if req.IdleExempt || manages {
		ask = askGive
	}
	if err := s.asks(r, ask); err != nil {
		return err
	}
	// The key passed the second factor where the token that makes it did
	// (D61-A).
	opts := store.KeyOptions{Label: req.Label, IdleExempt: req.IdleExempt, Expires: end, AllowedFrom: from, ManagesUsers: manages, BindKey: bind, Factor: p.token.Factor}
	if p.named() {
		opts.Maker = p.token // held to the secret it was let in with
	}
	var tok store.Token
	var secret string
	if h := s.opts.writeJudged; h != nil {
		h()
	}
	if refused := s.byOwnFactor(r.Context(), p, func() {
		tok, secret, err = st.AddKey(r.Context(), u.ID, opts)
	}); refused != nil {
		return refused
	}
	if opts.Maker.ID != 0 && errors.Is(err, store.ErrNoToken) {
		// The bearer, let in a moment before, was revoked, ended or given
		// a new secret since: no key is made, as none would have been made
		// after it; refused in errBadToken's words, as a key revoked
		// meanwhile makes no session (openSessionFrom).
		return refuse(http.StatusUnauthorized, codeTokenWrong)
	}
	if err != nil {
		return userFail(endFail(err, end))
	}
	auditTarget(r, "token:"+strconv.FormatInt(tok.ID, 10))
	auditSubject(r, tokenSubject(tok, u))
	line := []any{"user", s.logUserName(r.Context(), u), "label", req.Label, "remote", s.clientIP(r)}
	if tok.MadeBy != 0 {
		line = append(line, "made_by", tok.MadeBy)
	}
	if opts.IdleExempt {
		line = append(line, "idle_exempt", true)
	}
	if !tok.ExpiresAt.IsZero() {
		line = append(line, "expires_at", tok.ExpiresAt)
	}
	if len(tok.AllowedFrom) > 0 {
		line = append(line, "allowed_from", strings.Join(prefixStrings(tok.AllowedFrom), ","))
	}
	if tok.ManagesUsers {
		line = append(line, "manages_users", true)
	}
	if tok.BindKey != "" {
		line = append(line, "bound", true)
	}
	s.log.Info("api key created", line...)
	s.tellKey(r, u, noticeKeyMade, tok)
	writeJSON(w, http.StatusCreated, newKeyAnswer(secret, viewToken(tok)))
	return nil
}

// newKeyAnswer is the answer that shows a key's secret once, POST
// …/tokens' and …/rekey's: {"token", "id", "kind", "label", "created_at"},
// and the key's allowed_from where it is held to addresses (AP KeyLife
// v1.3, D44-A), so that a client sees the list a key held to addresses
// gave the key it made.
func newKeyAnswer(secret string, v tokenView) map[string]any {
	out := map[string]any{"token": secret, "id": v.ID, "kind": v.Kind, "label": v.Label, "created_at": v.CreatedAt}
	if len(v.AllowedFrom) > 0 {
		out["allowed_from"] = v.AllowedFrom
	}
	if v.ManagesUsers {
		out["manages_users"] = true
	}
	if v.Bound {
		out["bound"] = true
	}
	return out
}

// deleteToken handles DELETE /api/v1/users/{name}/tokens/{id}: the
// session or key is revoked, a key's heirs with it, which its answer, its
// log line and its change line name (revoked). The settings file's key
// is 409, as DELETE /api/v1/me/token answers it (settingsKey).
func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, _, err := s.targetUser(r, st, true)
	if err != nil {
		return err
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return fail(http.StatusBadRequest, "bad token id %q", r.PathValue("id"))
	}
	tok, ok, err := st.Token(r.Context(), id)
	if err != nil {
		return userFail(err)
	}
	if !ok || tok.UserID != u.ID || !tok.DeletedAt.IsZero() {
		return refuse(http.StatusNotFound, codeTokenUnknown, u.Name, id)
	}
	file, held, err := s.settingsKey(r.Context())
	if err != nil {
		return userFail(err)
	}
	if held && id == file.ID {
		return refuse(http.StatusConflict, codeTokenSettingsKey)
	}
	heirs, err := st.RevokeToken(r.Context(), id)
	if err != nil {
		return userFail(err)
	}
	s.forgetMarks(id) // a session's mark goes with it (asks.go)
	// ending one's own is a sign-out
	if tok.Kind == store.TokenSession && principalOf(r).userID() != u.ID {
		s.tellAccount(u.ID, noticeSessionsEnded, s.requestBy(r), nil)
	}
	s.revoked(w, r, tok, u, heirs, "user", s.logUserName(r.Context(), u), "token", id, "kind", tok.Kind, "remote", s.clientIP(r))
	return nil
}

// putToken handles PUT /api/v1/users/{name}/tokens/{id}: an API key's
// life, {"idle_exempt": true|false} (AP KeyLife, Block 3) and
// {"expires_at": "<RFC 3339>"|null} (Block 4), answered with the key's
// view; a field left out keeps what the key has, and a body of none is
// 400. A session is 400; the settings file's key 409, its life being the
// file's (D3-A); idle_exempt from a caller that does not manage the key's
// user 403 (D7-A, keptFail), true for an integration's key 400 (AP
// MobileApp, D75); expires_at from the key's user or who manages it, as
// targetUser lets in, an integration's key's from a holder of users or
// integrations, a time that has passed 400 (endFail), null removing the
// end date; an end moved later, or removed where the key has one, from
// who manages the user alone, 403, judged against the end as it stands,
// whoever set it (D10-A; laterEnd); another user's token 404. Every
// change asks for the password, a shorter end too, the key itself and a
// session made from it among the callers (asks.go; D18-C, D39-A), after
// those checks and before the write. {"allowed_from": [...]} holds the
// key to a list of addresses and CIDR ranges, [] to none, anywhere (AP
// KeyLife v1.3, D44-A), its sessions following it at once;
// {"manages_users": true|false} switches a key held to addresses to manage
// other users without the password, or off, 400 key_switch_needs_from
// for the switch on a key without a list and for a list removed while it
// is on (Block 12, D26-A, D45-A). Audited as token.update, its change line
// from and to.
func (s *Server) putToken(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true)
	if err != nil {
		return err
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return fail(http.StatusBadRequest, "bad token id %q", r.PathValue("id"))
	}
	var req struct {
		IdleExempt   *bool           `json:"idle_exempt"`
		ExpiresAt    json.RawMessage `json:"expires_at"`
		AllowedFrom  *[]string       `json:"allowed_from"`
		ManagesUsers *bool           `json:"manages_users"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %v (want {\"idle_exempt\": true} or false, {\"expires_at\": \"2026-12-24T18:00:00Z\"} or null, {\"allowed_from\": [\"192.0.2.0/24\"]} or [], {\"manages_users\": true} or false)", err)
	}
	end, setEnd, err := expiresOf(req.ExpiresAt)
	if err != nil {
		return err
	}
	var from *[]netip.Prefix
	if req.AllowedFrom != nil {
		l, err := parseAllowedFrom(*req.AllowedFrom)
		if err != nil {
			return err
		}
		from = &l
	}
	if req.IdleExempt == nil && !setEnd && from == nil && req.ManagesUsers == nil {
		return fail(http.StatusBadRequest, "nothing to change: want idle_exempt, expires_at, allowed_from or manages_users")
	}
	tok, ok, err := st.Token(r.Context(), id)
	if err != nil {
		return userFail(err)
	}
	if !ok || tok.UserID != u.ID || !tok.DeletedAt.IsZero() {
		return refuse(http.StatusNotFound, codeTokenUnknown, u.Name, id)
	}
	if tok.Kind != store.TokenAPI {
		return refuse(http.StatusBadRequest, codeKeyLifeSession, id)
	}
	file, held, err := s.settingsKey(r.Context())
	if err != nil {
		return userFail(err)
	}
	if held && id == file.ID {
		return refuse(http.StatusConflict, codeTokenSettingsKey)
	}
	// A key bound to its phone holds no list and no switch, whatever the
	// body says of either (AP MobileApp v1.7, Block 22, D156-C).
	if tok.BindKey != "" && (req.AllowedFrom != nil || req.ManagesUsers != nil) {
		return refuse(http.StatusConflict, codeKeyBound, id)
	}
	// Each field's own rule; the exclusion is who manages the user's alone.
	if req.IdleExempt != nil {
		if !a.mayManage(u) {
			return keptFail(u)
		}
		if *req.IdleExempt && u.IntegrationID != 0 {
			return refuse(http.StatusBadRequest, codeKeyLifeIntegrationKept)
		}
	}
	// The end date is the key's user's or who manages it, as targetUser let
	// in, an integration's key's a holder of users' or integrations'
	// (D4-A); a later end, or none, who manages the user's alone (D10-A),
	// judged here on the row read and again by the store on the row it
	// writes (NoLater), an end set meanwhile included.
	manages := a.mayManage(u)
	if setEnd && laterEnd(tok.ExpiresAt, end) && !manages {
		return refuse(http.StatusForbidden, codeKeyEndLater, u.Name)
	}
	// An end that has passed is refused before the ask, as the store
	// refuses it (ErrEndPassed), so that a proof is not spent on it (D32-A).
	if setEnd && st.EndPassed(end) {
		return refuse(http.StatusBadRequest, codeKeyEndPassed, end.UTC().Format(time.RFC3339))
	}
	// The switch on a key without a list, or a list removed while it is
	// on, is refused before the ask, as the store refuses it on the row it
	// writes (ErrSwitchNeedsFrom; D45-A).
	on, list := tok.ManagesUsers, tok.AllowedFrom
	if req.ManagesUsers != nil {
		on = *req.ManagesUsers
	}
	if from != nil {
		list = *from
	}
	if on && len(list) == 0 {
		return refuse(http.StatusBadRequest, codeKeySwitchNeedsFrom)
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	life := store.TokenLife{IdleExempt: req.IdleExempt, NoLater: !manages, AllowedFrom: from, ManagesUsers: req.ManagesUsers,
		By: principalOf(r).token}
	if setEnd {
		life.Expires = &end
	}
	auditTarget(r, "token:"+strconv.FormatInt(id, 10))
	auditSubject(r, tokenSubject(tok, u))
	if h := s.opts.writeJudged; h != nil {
		h()
	}
	got, err := st.SetTokenLife(r.Context(), id, life)
	if errors.Is(err, store.ErrBearerEnded) {
		return bearerEnded()
	}
	if errors.Is(err, store.ErrSettingsKey) {
		return refuse(http.StatusConflict, codeTokenSettingsKey) // the file read again since the check above
	}
	if errors.Is(err, store.ErrEndLater) {
		return refuse(http.StatusForbidden, codeKeyEndLater, u.Name) // an end set since the check above
	}
	if errors.Is(err, store.ErrSwitchNeedsFrom) {
		return refuse(http.StatusBadRequest, codeKeySwitchNeedsFrom) // the switch or the list changed since the check above
	}
	if err != nil {
		return userFail(endFail(err, end))
	}
	line := []any{"user", s.logUserName(r.Context(), u), "token", id, "remote", s.clientIP(r)}
	if req.IdleExempt != nil {
		auditChange(r, "idle_exempt", tok.IdleExempt, got.IdleExempt)
		line = append(line, "idle_exempt", got.IdleExempt)
	}
	if setEnd {
		auditChange(r, "expires_at", optTime(tok.ExpiresAt), optTime(got.ExpiresAt))
		if got.ExpiresAt.IsZero() {
			line = append(line, "expires_at", "none")
		} else {
			line = append(line, "expires_at", got.ExpiresAt)
		}
	}
	if from != nil {
		was, is := prefixStrings(tok.AllowedFrom), prefixStrings(got.AllowedFrom)
		auditChange(r, "allowed_from", was, is)
		if len(is) == 0 {
			line = append(line, "allowed_from", "anywhere")
		} else {
			line = append(line, "allowed_from", strings.Join(is, ","))
		}
	}
	if req.ManagesUsers != nil {
		auditChange(r, "manages_users", tok.ManagesUsers, got.ManagesUsers)
		line = append(line, "manages_users", got.ManagesUsers)
	}
	s.log.Info("token changed", line...)
	if widerKey(tok, got) {
		s.tellKey(r, u, noticeKeyWidened, got)
	}
	writeJSON(w, http.StatusOK, viewToken(got))
	return nil
}

// rekeyToken handles POST /api/v1/users/{name}/tokens/{id}/rekey: a live
// API key gets a new secret, shown once in the answer, as POST …/tokens
// answers, {"token", "id", "kind", "label", "created_at"} (AP KeyLife,
// Block 5; MobileApp.D76-A, D81-A); its id, label, end date, exclusion,
// maker and heirs stay (store.RekeyToken). The old secret is answered as
// an ended token, not counted toward the lockout, and every session of
// the key ends. Who may: the key's user or who manages it, as targetUser
// lets in, as for its end date; a key kept from the idle limit, who
// manages the user alone, 403 (D10-A), since its user could else hand on
// a key a manager chose to keep. A session is 400; the settings file's
// key 409, since the next start would not add the file's token back, its
// hash being taken; an integration's key 403, the integration learning
// its key by its approval's code alone; an ended key 409; another user's
// token 404. It asks for the password, the key itself and a session made
// from it among the callers (asks.go; D39-A), after those checks and
// before the new secret is made.
// The command keeps the answer without token (withoutSecrets), and a
// retry with its Idempotency-Key answers without it and gives no other.
// Audited as token.rekey, with a change line and an Info line.
func (s *Server) rekeyToken(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true)
	if err != nil {
		return err
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return fail(http.StatusBadRequest, "bad token id %q", r.PathValue("id"))
	}
	tok, ok, err := st.Token(r.Context(), id)
	if err != nil {
		return userFail(err)
	}
	if !ok || tok.UserID != u.ID || !tok.DeletedAt.IsZero() {
		return refuse(http.StatusNotFound, codeTokenUnknown, u.Name, id)
	}
	if tok.Kind != store.TokenAPI {
		return refuse(http.StatusBadRequest, codeNewSecretSession, id)
	}
	file, held, err := s.settingsKey(r.Context())
	if err != nil {
		return userFail(err)
	}
	if held && id == file.ID {
		return refuse(http.StatusConflict, codeTokenSettingsKey)
	}
	if tok.BindKey != "" {
		// A new secret would go to someone without the phone's private
		// key: the phone keeps its login anew (AP MobileApp v1.7, Block 22,
		// D156-C).
		return refuse(http.StatusConflict, codeKeyBound, id)
	}
	if u.IntegrationID != 0 {
		return refuse(http.StatusForbidden, codeNewSecretIntegration)
	}
	manages := a.mayManage(u)
	if tok.IdleExempt && !manages {
		return refuse(http.StatusForbidden, codeNewSecretKept, id, u.Name)
	}
	if _, live, err := st.TokenAlive(r.Context(), id); err != nil {
		return userFail(err)
	} else if !live {
		return refuse(http.StatusConflict, codeNewSecretEnded, id)
	}
	p := principalOf(r)
	if err := s.mayGiveKey(r.Context(), p); err != nil {
		return err
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	auditTarget(r, "token:"+strconv.FormatInt(id, 10))
	auditSubject(r, tokenSubject(tok, u))
	// The store judges the exclusion again on the row it writes: a key
	// kept since the check above is refused all the same (D10-A).
	// The key's mark of the second factor follows the token that asks
	// (AP SecondFactor, D61-A).
	var got store.Token
	var secret string
	if h := s.opts.writeJudged; h != nil {
		h()
	}
	if refused := s.byOwnFactor(r.Context(), p, func() {
		got, secret, err = st.RekeyTokenAs(r.Context(), p.token, id, manages, p.token.Factor)
	}); refused != nil {
		return refused
	}
	if errors.Is(err, store.ErrBearerEnded) {
		return bearerEnded()
	}
	if errors.Is(err, store.ErrSettingsKey) {
		return refuse(http.StatusConflict, codeTokenSettingsKey) // the file read again since the check above
	}
	if errors.Is(err, store.ErrKeyKept) {
		return refuse(http.StatusForbidden, codeNewSecretKept, id, u.Name) // kept since the check above
	}
	if errors.Is(err, store.ErrNoToken) {
		// Ended or revoked since it was read.
		return refuse(http.StatusConflict, codeNewSecretEnded, id)
	}
	if err != nil {
		return userFail(err)
	}
	s.log.Info("api key given a new secret", "user", s.logUserName(r.Context(), u), "token", id, "remote", s.clientIP(r))
	s.tellKey(r, u, noticeKeyRekeyed, tok)
	writeJSON(w, http.StatusOK, newKeyAnswer(secret, viewToken(got)))
	return nil
}

// keptFail is the refusal of idle_exempt, a key kept from the idle limit
// or held to it again, to a caller that does not manage the key's user u
// (AP KeyLife, D7-A): the limit is the policy of who sets it, and a user
// who manages nobody keeps it on its own keys.
func keptFail(u store.User) error {
	return refuse(http.StatusForbidden, codeKeyKeepForbidden, u.Name)
}

// laterEnd reports whether end, an API key's end date asked for (the zero
// time for none), loosens was, the end the key has (the zero time for
// none): a later one, or none where it has one (AP KeyLife, D10-A).
// Setting an end on a key without one, or an earlier one, loosens
// nothing.
func laterEnd(was, end time.Time) bool {
	if was.IsZero() {
		return false
	}
	return end.IsZero() || end.After(was)
}

// revoked answers a revoke of tok, a token of u, that took heirs with it
// (store.RevokeToken): {"ok", "id", "heirs"}, the heirs [] for none, and
// its Info line of line's attributes, the heirs added where it took any;
// the change line's subject names them too (AP KeyLife, D5-A).
func (s *Server) revoked(w http.ResponseWriter, r *http.Request, tok store.Token, u store.User, heirs []int64, line ...any) {
	subject := tokenSubject(tok, u)
	if len(heirs) > 0 {
		line = append(line, "heirs", heirs)
		subject["heirs"] = heirs
	}
	s.log.Info("token revoked", line...)
	auditSubject(r, subject)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": tok.ID, "heirs": heirs})
}
