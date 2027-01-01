// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Login in the web UI (docs/store.md section 6): POST /api/v1/login
// takes a name and a password and answers a session token, which the
// page keeps in localStorage and sends as the bearer header; POST
// /api/v1/login/key makes one from an API key, for the apps' login by
// fingerprint; POST /api/v1/logout revokes it; DELETE /api/v1/me/token
// revokes the token that calls, a session or a key; GET /api/v1/me says
// who the caller is and what the caller may do, so that the page can hide
// what the role may not.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"go.metaworx.ch/massimo/internal/store"
)

// maxLabel is the longest token label kept.
const maxLabel = 64

// userView is a user as the API shows it.
type userView struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name,omitempty"`
	// Display is how the user is shown: its chain, "<the integration's
	// name> › <its display name>" for an integration's user, with ",
	// as <login name>" where it acts as a Massimo user (names.go).
	Display string `json:"display,omitempty"`
	Role    string `json:"role"`
	// GuestRole says that the role carries the guest flag (AP Apartments
	// v1.6, Block 13): the users whose holders of guests reach them.
	GuestRole   bool       `json:"guest_role"`
	Disabled    bool       `json:"disabled"`
	HasPassword bool       `json:"has_password"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	InvitedBy   string     `json:"invited_by,omitempty"`
	AuthVersion int        `json:"auth_version"`
	// PasswordChangedAt is when the password was last set, absent for a
	// user without one and for one set before the server kept the date.
	PasswordChangedAt *time.Time `json:"password_changed_at,omitempty"`
	// SecondFactor says that the user has a second factor,
	// SecondFactorRequired that the user needs one: its role holds a
	// capability that does.
	SecondFactor         bool `json:"second_factor"`
	SecondFactorRequired bool `json:"second_factor_required"`
	// Provider2FA says that the user chose to have the second factor asked
	// at a sign-in through a provider (second_provider.go).
	Provider2FA bool `json:"provider_2fa"`
	// HasProvider says that the user has an account at a sign-in provider.
	// In the users routes' answers.
	HasProvider bool `json:"has_provider,omitempty"`
	// SetupCodeExpiresAt is when the user's one-time code ends, absent
	// where it has none that is still good; SetupCodeAtSignIn says that
	// the password signs in only with a code, as after a reset, good or
	// not. In the users routes' answers.
	SetupCodeExpiresAt *time.Time `json:"setup_code_expires_at,omitempty"`
	SetupCodeAtSignIn  bool       `json:"setup_code_at_sign_in,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	LastLoginAt        *time.Time `json:"last_login_at,omitempty"`
	// May is what the caller may do with the user, in the users routes'
	// answers (users_api.go); absent elsewhere.
	May *userMay `json:"may,omitempty"`
	// Integration marks an integration's user, with the integration's
	// uuid, and in GET /api/v1/users with its id and name there and the
	// user it is linked to; Links lists there the integrations' users
	// linked to this one.
	Integration *userIntegration `json:"integration,omitempty"`
	Links       []userLink       `json:"links,omitempty"`
	// BoundByMaker says that the user was made by a scoped user, whose scope
	// bounds its own (P4); Scoped that the user held a stay, and stays scoped
	// where none remains (D56-A). An unscoped holder of users clears either
	// with false (PUT /api/v1/users/{name}); AP Apartments v1.4, Block 9.
	BoundByMaker bool `json:"bound_by_maker"`
	Scoped       bool `json:"scoped"`
	// Email is the user's e-mail address in effect, EmailVerified whether
	// it is verified, EmailPending the one that waits for its verification
	// (AP Mail v1.0, Block 6). In the users routes' answers, for the user
	// itself and for who may set the address, absent for everybody else.
	Email         string `json:"email,omitempty"`
	EmailVerified bool   `json:"email_verified,omitempty"`
	EmailPending  string `json:"email_pending,omitempty"`
	// EmailKept is an earlier address, removed or replaced, that still gets
	// the account's security notices, EmailKeptUntil until when.
	EmailKept      string `json:"email_kept,omitempty"`
	EmailKeptUntil string `json:"email_kept_until,omitempty"`
	// EmailBlocked says why no verification mail can go to the address that
	// waits, as things stand: off, no_public_address or user_off.
	EmailBlocked string `json:"email_blocked,omitempty"`
	// NameRefused says that the setting auth.user_names would refuse the
	// user's name were it made now: its form alone. In the users routes'
	// answers, for who may not read the settings (AP Apartments v1.6,
	// Block 14).
	NameRefused bool `json:"name_refused,omitempty"`
}

// userIntegration is what makes a user an integration's: the integration,
// and for one of its users the id and name there and the Massimo user it
// is linked to. The integration's own user has no id.
type userIntegration struct {
	Key      string `json:"key"` // undocumented, for older clients: its uuid since migration 0024 dropped the key
	UUID     string `json:"uuid"`
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	LinkedTo string `json:"linked_to,omitempty"`
}

// userLink is an integration's user linked to a Massimo user.
type userLink struct {
	Integration string `json:"integration"` // the integration's uuid
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	Display     string `json:"display,omitempty"` // its chain, "<the integration's name> › <its display name>"
}

// roleRef is the role of a user as GET /api/v1/me shows it.
type roleRef struct {
	Key      string `json:"key"`
	Name     string `json:"name,omitempty"`
	Disabled bool   `json:"disabled"`
	// SecondFactor says that the role needs a second factor: it holds a
	// capability that does.
	SecondFactor bool `json:"second_factor"`
}

// tokenView is a token as the API shows it, without its secret.
type tokenView struct {
	ID           int64      `json:"id"`
	Kind         string     `json:"kind"`
	Label        string     `json:"label,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty"`
	LastUsedFrom string     `json:"last_used_from,omitempty"`
	// KeyID is the key a session was made from (POST /api/v1/login/key),
	// absent for a session of a sign-in and for a key.
	KeyID int64 `json:"key_id,omitempty"`
	// FromSettings marks, in a user's token list, the key that is the
	// settings file's MASSIMO_API_TOKEN: it is changed or removed in the
	// file, and the API does not revoke it (settingsKey).
	FromSettings bool `json:"from_settings,omitempty"`
	// MadeBy is the API key that made a key, as the bearer of its
	// POST /api/v1/users/{name}/tokens (AP KeyLife, D5-A), absent for a
	// key made by a session, the command line, the bootstrap or an
	// integration's approval, and for a session.
	MadeBy int64 `json:"made_by,omitempty"`
	// IdleExempt says an API key is kept from the idle limit (AP KeyLife,
	// D7-A), the settings file's always (D3-A); absent for one held to it
	// and for a session.
	IdleExempt bool `json:"idle_exempt,omitempty"`
	// IdleEndsAt is when an API key ends unused, the latest of its last
	// use, its making and its last new secret (AP KeyLife, D12-A) plus the
	// setting auth.key_idle_days; absent where the limit is off, the key
	// kept from it, and for a session. Each use, and a new secret, moves it.
	IdleEndsAt *time.Time `json:"idle_ends_at,omitempty"`
	// Ended says why an API key has ended, listed to be revoked: idle,
	// unused past the limit, or expired, past its end date; absent while
	// it lives (D6-A). It lives again where the limit is raised or turned
	// off, or the key kept from it.
	Ended string `json:"ended,omitempty"`
	// AllowedFrom are the addresses and CIDR ranges an API key is let in
	// from (AP KeyLife v1.3, D25-A, D44-A), each as Go's netip.Prefix
	// writes it, an address as a range of its whole length; absent for
	// anywhere. A session made from a key shows its key's in GET
	// /api/v1/me, and none in a user's list.
	AllowedFrom []string `json:"allowed_from,omitempty"`
	// ManagesUsers is the switch of a key held to addresses by which, used
	// directly, it manages other users without the password (AP KeyLife
	// v1.3, D26-A, D45-A); absent for false.
	ManagesUsers bool `json:"manages_users,omitempty"`
	// Bound says an API key is bound to the phone that made it (AP MobileApp
	// v1.7, Block 22, D147-E): it answers, and so does its session, only
	// with the phone's signature (X-Massimo-Key-Proof); absent for false and
	// for a session, whose key says it.
	Bound bool `json:"bound,omitempty"`
	// RefusedFrom and RefusedAt are the address and the time of the last
	// request of an API key, or of a session made from it, refused for a
	// missing or wrong signature or for an address outside its list (D150-F),
	// the key's own row; absent until one was.
	RefusedFrom string     `json:"refused_from,omitempty"`
	RefusedAt   *time.Time `json:"refused_at,omitempty"`
	// SecretAt is when an API key last took a new secret (AP KeyLife,
	// Block 5), absent for a key that never did. SecretBy and SecretFrom
	// are who gave it and from which address, from the latest token.rekey
	// row of the audit (AP MobileApp, D143-A); they are shown in a user's
	// own list of tokens only, to the user and whoever may manage it, and
	// are absent where no such row is left.
	SecretAt   *time.Time `json:"secret_at,omitempty"`
	SecretBy   string     `json:"secret_by,omitempty"`
	SecretFrom string     `json:"secret_from,omitempty"`
}

// meView is the answer of GET /api/v1/me.
type meView struct {
	// Mode is how the server authenticates: users, open (a store without
	// users), token or none (no store).
	Mode string `json:"mode"`
	// User and Role are the caller's; null outside users mode.
	User *userView `json:"user"`
	Role *roleRef  `json:"role"`
	// Capabilities is what the caller may do: the role's effective set,
	// less what a limited session lacks (Withheld), or every capability
	// outside users mode.
	Capabilities []string `json:"capabilities"`
	// Withheld lists the capabilities the caller's second factor would
	// add: a limited session's (AP SecondFactor v1.12, Block 13); absent
	// where nothing is.
	Withheld []string `json:"withheld,omitempty"`
	// Setup says the first owner can be created from here: the server is
	// open and the caller is on the local network.
	Setup bool `json:"setup,omitempty"`
	// KeptOpen says the server without regular users is kept open on
	// purpose, the setting auth.keep_open: the web UI does not ask for the
	// first owner (AP FirstOwner, D11). Only on an open server.
	KeptOpen bool `json:"kept_open,omitempty"`
	// NewBox says that the server may start from a backup instead (AP
	// ServerBackup, Block 11; newbox.go): Setup, and a store that holds no
	// configured Cube, room or integration. Only on an open server.
	NewBox bool `json:"new_box,omitempty"`
	// LabelLanguages are the languages the page offers a label in, the
	// setting labels.languages (AP Apartments v1.4, Block 6, D20-A), in a
	// fixed order; absent for none, and for a caller that holds none of
	// rename, apartments and roles, the page's name fields being drawn for
	// those alone.
	LabelLanguages []string `json:"label_languages,omitempty"`
	// Token is the one the caller presented.
	Token *tokenView `json:"token,omitempty"`
	// PasswordUntil is until when a change that gives access is not asked
	// for the password on the caller's session, a password having been
	// entered on it (asks.go; AP KeyLife, D29-A); absent for none, and for
	// an API key, which is asked at every such change.
	PasswordUntil *time.Time `json:"password_until,omitempty"`
	// CodeUntil is until when the caller's session turns its second factor
	// off, or takes new recovery codes, without another code; absent for
	// none and for a key.
	CodeUntil *time.Time `json:"code_until,omitempty"`
	// FirstPassword says that the server has never had a password or a
	// provider's account: the first one is set without being asked (AP
	// KeyLife, D23-A, D36-A). Only for a user of the store.
	FirstPassword bool `json:"first_password,omitempty"`
	// SetupWithoutCode says that the caller's user, who signs in only
	// through a provider and for whom no one-time code was ever made, may
	// set a second factor up without one (AP SecondFactor, D110-C).
	SetupWithoutCode bool `json:"setup_without_code,omitempty"`
	// MaintenanceSwitch says that the caller's session may switch the
	// maintenance mode on (POST /api/v1/maintenance/on): an owner's own
	// session, on a server that has the switch, while the mode is off.
	MaintenanceSwitch bool `json:"maintenance_switch,omitempty"`
	// Integration is the registered integration whose key it is, null
	// for any other key; ActsFor the integration's user a call with
	// X-MassimoHA-On-Behalf-Of acts for (onbehalf.go). Capabilities is
	// then what the chain leaves.
	Integration *meIntegration `json:"integration"`
	ActsFor     *meActsFor     `json:"acts_for,omitempty"`
	// FailedSignIns are the failed sign-ins on the person's own name,
	// since the account was made, that nobody has settled yet, newest
	// first (AP FailedSignIns v1.0, D5-B, D11-A): a regular user's,
	// signed in and not through an integration; absent for anyone else
	// and where there are none.
	FailedSignIns []failedSignIn `json:"failed_sign_ins,omitempty"`
	// FailedSignInsMore says that they were looked for among the newest
	// open failed sign-ins of all names alone, and older ones may be there
	// (AP AlertsStored, D4-A).
	FailedSignInsMore bool `json:"failed_sign_ins_more,omitempty"`
	// FactorResets are the resets of the person's second factor since
	// they last set one up, settled or not, newest first (AP SecondFactor
	// v1.8, D94-C; v1.20, Block 32, D126-A): for whom FailedSignIns is,
	// and absent as it is. The page's notice hides one the person
	// dismissed, which settles nothing.
	FactorResets []factorResetNotice `json:"factor_resets,omitempty"`
	// LastFactorReset is the newest of them, which My profile keeps
	// saying until the person sets a factor up (D123-A, D127-A).
	LastFactorReset *factorResetNotice `json:"last_factor_reset,omitempty"`
	// Scope is what a scoped caller reaches: the apartments of its stays
	// that hold now, each with the rooms of its scope, as the apartment's
	// view shows them (AP Apartments v1.4, Block 9, part 9d; D45-A); null
	// for a caller that is not scoped, and the empty list for one with
	// nothing current. ScopeUntil is the next instant its scope may change by
	// the clock, a stay's start or end (its maker's too), null for none; HasStays says that
	// the caller holds a stay of any date (me/stays lists them).
	// TimeZone is the server's zone, the one a stay of an apartment that
	// names none is read in.
	Scope      *meScope   `json:"scope"`
	ScopeUntil *time.Time `json:"scope_until"`
	HasStays   bool       `json:"has_stays"`
	TimeZone   string     `json:"time_zone,omitempty"`
	// GuestRoles are the guest roles a holder of guests may give (AP
	// Apartments v1.6, Block 13), by name, for it cannot read the roles
	// list; absent for others, the empty list where it may give none. In
	// GET /api/v1/me alone, not in a sign-in's answer.
	GuestRoles []meGuestRole `json:"guest_roles,omitzero"`
}

// meGuestRole is a guest role as GET /api/v1/me offers it.
type meGuestRole struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// guestRoles are the guest roles p may give a new user, those a disabled one
// is not among: nil where p holds no guests.
func (s *Server) guestRoles(ctx context.Context, p *principal) ([]meGuestRole, error) {
	a := s.accessOf(ctx, p, "")
	if !a.guests {
		return nil, nil
	}
	roles, err := s.opts.Store.Roles(ctx)
	if err != nil {
		return nil, err
	}
	out, names := []meGuestRole{}, labelsOf(ctx)
	// a user of p's own integration where it comes through one, which is all
	// a holder of guests of one gives a role to
	u := store.User{IntegrationID: a.integration}
	for _, r := range roles {
		if r.Guest && !r.Disabled && a.mayAssign(r, u, nil) {
			name := names.role(r.Key, r.Name, r.Builtin)
			if name == "" {
				name = r.Key
			}
			out = append(out, meGuestRole{Key: r.Key, Name: name})
		}
	}
	return out, nil
}

// failedSignIn is a failed sign-in on one's own name as GET /api/v1/me
// lists it.
type failedSignIn struct {
	ID     int64     `json:"id"` // its line in the log, which settles it (settleLogAlert)
	Time   time.Time `json:"time"`
	Remote string    `json:"remote"` // the address it came from
}

// factorResetNotice is a reset of one's own second factor as GET
// /api/v1/me lists it.
type factorResetNotice struct {
	ID   int64     `json:"id"` // its line in the log, which the page's dismissal names
	Time time.Time `json:"time"`
	By   string    `json:"by,omitempty"` // who reset it; absent for the server's command line
}

func optTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// viewUser is u as the API shows it. The date of the password goes out
// only with a password: a server for schema 202, run after a rollback,
// removes one and leaves the date (docs/store.md, migration 0203).
func viewUser(u store.User, invitedBy string, needsFactor bool) userView {
	var changedAt *time.Time
	if u.HasPassword {
		changedAt = optTime(u.PasswordChangedAt)
	}
	return userView{Name: u.Name, DisplayName: u.DisplayName, Role: u.Role, GuestRole: u.GuestRole, Disabled: u.Disabled, HasPassword: u.HasPassword, ExpiresAt: optTime(u.ExpiresAt),
		InvitedBy: invitedBy, AuthVersion: u.AuthVersion, PasswordChangedAt: changedAt, SecondFactor: u.HasFactor, SecondFactorRequired: needsFactor, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt, LastLoginAt: optTime(u.LastLoginAt), BoundByMaker: u.BoundByMaker, Scoped: u.Scoped}
}

// viewToken is t as the API shows it, its life as the store gave it
// (store.Token.EndsAt): from Tokens, TokenByHash or SetTokenLife.
func viewToken(t store.Token) tokenView {
	v := tokenView{ID: t.ID, Kind: t.Kind, Label: t.Label, CreatedAt: t.CreatedAt, ExpiresAt: optTime(t.ExpiresAt), LastUsedAt: optTime(t.LastUsedAt), LastUsedFrom: t.LastUsedFrom, KeyID: t.ParentID, MadeBy: t.MadeBy,
		IdleExempt: t.Kind == store.TokenAPI && (t.IdleExempt || t.SettingsKey), IdleEndsAt: optTime(t.IdleEndsAt), AllowedFrom: prefixStrings(t.AllowedFrom),
		ManagesUsers: t.Kind == store.TokenAPI && t.ManagesUsers}
	if t.Kind == store.TokenAPI {
		v.SecretAt = optTime(t.SecretAt)
		v.Bound = t.BindKey != ""
		v.RefusedFrom, v.RefusedAt = t.RefusedFrom, optTime(t.RefusedAt)
	}
	if t.Ended == store.EndedIdle || t.Ended == store.EndedExpired {
		v.Ended = t.Ended
	}
	return v
}

// signIns holds the addresses with a login running, so that an address
// checks one password at a time and the lockout counts each of its
// attempts before the next one starts. A sign-in by OPAQUE holds its
// address from its start to its finish, at most until the start ends
// (hold).
type signIns struct {
	mu sync.Mutex
	// keys are the addresses signing in: the zero time while a request
	// runs, else the end of a sign-in started.
	keys map[string]time.Time
}

// claim marks a key as signing in: false when it already is, and full
// when maxTracked keys are.
func (s *signIns) claim(key string) (ok, full bool) {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if until, held := s.keys[key]; held && (until.IsZero() || now.Before(until)) {
		return false, false
	}
	if len(s.keys) >= maxTracked {
		for k, until := range s.keys {
			if !until.IsZero() && !now.Before(until) {
				delete(s.keys, k)
			}
		}
		if len(s.keys) >= maxTracked {
			return false, true
		}
	}
	if s.keys == nil {
		s.keys = map[string]time.Time{}
	}
	s.keys[key] = time.Time{}
	return true, false
}

// hold keeps a claimed key signing in past its request, until a time.
func (s *signIns) hold(key string, until time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys[key] = until
}

// release ends a key's sign-in.
func (s *signIns) release(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.keys, key)
}

// loginRequest is the body of POST /api/v1/login.
type loginRequest struct {
	User     string `json:"user"`
	Password string `json:"password"`
	// Label names the session under the user's tokens ("Firefox on the
	// laptop"); the User-Agent, shortened, when absent.
	Label string `json:"label,omitempty"`
	// Login is a sign-in by OPAQUE for the name that the browser could
	// not finish (opaque_api.go): the password sign-in takes it over, so
	// that the attempt, counted at the start, counts once, and a user
	// still of version 1 gets a proof to upgrade with.
	Login string `json:"login,omitempty"`
	// Purpose "proof" answers a proof of the password in place of a
	// session, as the sign-in by OPAQUE does with it: for the password
	// asked again (asks.go; AP KeyLife, D31-A), with or without Login.
	Purpose string `json:"purpose,omitempty"`
}

// loginMode refuses a sign-in where there are no users to sign in as.
func (s *Server) loginMode(ctx context.Context) error {
	switch s.authMode(ctx) {
	case modeLegacy:
		return refuse(http.StatusConflict, codeLoginNoStore)
	case modeOpen:
		return refuse(http.StatusConflict, codeLoginNoUsers)
	}
	return nil
}

// login handles POST /api/v1/login: a session for a name and a
// password. A wrong pair counts against the address and the name; an
// address signs in once at a time. With login, the sign-in by OPAQUE it
// follows has counted the attempt and holds the address; a user still of
// version 1 is answered a proof, upgrade, for its record. With the
// purpose proof it answers {"proof", "expires_at"}, a proof of the
// password for the asks (asks.go; AP KeyLife, D31-A), and makes no
// session, its failures counted and cleared as a sign-in's. For a user
// with a second factor either is answered by the pending step
// (second_api.go).
func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.loginMode(ctx); err != nil {
		return err
	}
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.User == "" || req.Password == "" {
		return fail(http.StatusBadRequest, "body must have \"user\" and \"password\"")
	}
	if req.Purpose != "" && req.Purpose != purposeProof {
		return fail(http.StatusBadRequest, "purpose: want %q or none", purposeProof)
	}
	st := s.opts.Store
	name := store.NormalName(req.User)
	ip := s.clientIP(r)
	auditTarget(r, "user:"+name)
	if !st.PasswordLogin(ctx) {
		return refuse(http.StatusForbidden, codeLoginPasswordOff)
	}
	addrKey, userKey := store.LockoutAddr(ip), store.LockoutUser(name)
	var started *pendingLogin
	if req.Login != "" {
		p, ok := s.logins.take(req.Login, time.Now())
		switch {
		case ok && (p.name != name || p.addrKey != addrKey):
			s.signIns.release(p.addrKey)
			return fail(http.StatusBadRequest, "login was started for another name or from another address")
		case ok:
			// The start's claim of the address, now this request's.
			started = p
			s.signIns.hold(addrKey, time.Time{})
		}
	}
	if started == nil {
		if err := s.lockedOut(w, ctx, addrKey, userKey); err != nil {
			return err
		}
		switch ok, full := s.signIns.claim(addrKey); {
		case full:
			return passwordBusy(store.ErrBusy)
		case !ok:
			return withRetryAfter(refuse(http.StatusTooManyRequests, codeLoginRunning), 1)
		}
	}
	defer s.signIns.release(addrKey)
	state, err := st.CheckPasswordState(ctx, name, req.Password)
	if err != nil {
		if busy := passwordBusy(err); busy != nil {
			return busy
		}
		if !errors.Is(err, store.ErrBadPassword) {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		if started == nil {
			s.limiter.fail(ctx, userKey)
			if s.limiter.fail(ctx, addrKey) {
				s.logLockout(ip, "logins")
			}
		}
		return s.wrongPassword(r, name, ip)
	}
	u, ok, err := st.User(ctx, name)
	if err != nil || !ok {
		return fail(http.StatusInternalServerError, "user %s: %v", name, err)
	}
	in := signIn{by: byPassword, label: req.Label, attempt: started, counted: true, password: &state}
	if started == nil {
		in.attempt, in.counted = &pendingLogin{name: name, ip: ip, addrKey: addrKey, userKey: userKey}, false
	}
	// What this request asks for, whatever a start it takes over asked: a
	// second step gives it.
	in.attempt.purpose = req.Purpose
	if req.Purpose == purposeProof {
		return s.givePasswordProof(w, r, u, in)
	}
	in.upgrade = started != nil && u.AuthVersion == 1
	return s.openSessionFrom(w, r, u, in)
}

// signInBy is how the user of a new session signed in (AP SecondFactor,
// D60-A).
type signInBy int

const (
	// byPassword is a password that matched, by OPAQUE or of version 1:
	// the one that asks a user's second factor, and the zero value, so
	// that a sign-in that says nothing asks for it.
	byPassword signInBy = iota
	// bySecondFactor is the password and then the second factor.
	bySecondFactor
	// byProvider is a sign-in provider's, whose own factor stands (D23-A)
	// unless the user chose to have Massimo's asked too (D104-C).
	byProvider
	// byKey is an API key's (POST /api/v1/login/key).
	byKey
)

// signIn is a sign-in that has matched, on its way to a session or a
// proof of the password.
type signIn struct {
	by signInBy
	// password is the state of the password the sign-in matched, or none
	// for one by a code in its place: the session and a proof are of it,
	// and are refused once it is another. nil for a sign-in with no
	// password, a provider's or a key's.
	password *store.PasswordState
	// key is the API key of byKey, the request's bearer as it was let in.
	key   store.Token
	label string
	// extra are further fields of the session's answer.
	extra map[string]any
	// attempt is a password's: its lockout keys, whose failures the
	// success clears; nil for any other sign-in.
	attempt *pendingLogin
	// counted says the attempt is counted as a failure already, as a
	// start by OPAQUE is.
	counted bool
	// upgrade has the session come with a proof to upgrade the password of
	// a user of version 1 with.
	upgrade bool
	// then, where not nil, is run once the session is made, and adds its
	// fields to the answer.
	then func(ctx context.Context, session store.Token) map[string]any
	// made, where not nil, is the session, made already by the store with
	// the end of a step that sets a factor up.
	made *store.CodeSignedIn
	// factorCode says that a code of the user's factor was entered in the
	// sign-in.
	factorCode bool
	// vouched is the address a provider's sign-in vouched for, taken once the
	// session is made (takeVouched); nil for none.
	vouched *vouchedAddress
	// scope is the scope of the user as the request's principal read it,
	// for a sign-in made by a request that has one (byKey): the answer then
	// reads none again, as scoped says.
	scope  *store.Scope
	scoped bool
	// second is how the factor passed after a second step (code, recovery,
	// setup or skip), for the line of the log; "" for none.
	second string
}

// wrongPassword answers a password sign-in of name that did not match,
// with its audit and its line in the log. Counting it against the lockout
// is the caller's.
func (s *Server) wrongPassword(r *http.Request, name, ip string) error {
	auditAction(r, "login.failed")
	s.logSignIn("login_failed", name, 0, ip)
	return refuse(http.StatusUnauthorized, codeLoginWrong)
}

// state is the state of the password of in, for a proof of it; a sign-in
// without one gives the zero state, which no user's password is.
func (in signIn) state() store.PasswordState {
	if in.password == nil {
		return store.PasswordState{}
	}
	return *in.password
}

// markSignIn marks the new session of the sign-in in with the password it
// is of: the one a step that stored one left, else the one the sign-in
// matched, else, for a sign-in with none, a provider's, the user's as it
// is now.
func (s *Server) markSignIn(ctx context.Context, session, user int64, in signIn) {
	var state store.PasswordState
	switch {
	case in.made != nil:
		state = in.made.Password
	case in.password != nil:
		state = *in.password
	default:
		now, ok, err := s.opts.Store.CurrentPasswordState(ctx, user)
		if err != nil || !ok {
			s.log.Warn("api: session not marked: the password not read", "error", err)
			return
		}
		state = now
	}
	s.marks.mark(session, s.askNow(), state)
}

// needsSecond reports whether the sign-in of u gives nothing until the
// second step (second_api.go).
func (in signIn) needsSecond(u store.User) bool { return in.by == byPassword && u.HasFactor }

// mayOpen refuses a session to a user who may not sign in at now: an
// integration's, a disabled or an expired one.
func mayOpen(u store.User, now time.Time) error {
	switch {
	case u.IntegrationID != 0:
		return noWayIn(u)
	case u.Disabled:
		return refuse(http.StatusForbidden, codeUserAccountDisabled, u.Name)
	case u.Expired(now):
		return refuse(http.StatusForbidden, codeUserAccountExpired, u.Name)
	}
	return nil
}

// sessionLabel names a new session: the label asked for, else the
// User-Agent, cut to maxLabel by cutLabel.
func sessionLabel(r *http.Request, asked string) string {
	label := strings.TrimSpace(asked)
	if label == "" {
		label = strings.TrimSpace(r.UserAgent())
	}
	return cutLabel(label)
}

// ellipsis ends a label that was cut.
const ellipsis = "…"

// cutLabel shortens a label to maxLabel bytes, the ellipsis included: at
// the last space that leaves it within the limit, so that no word is cut;
// a first word longer than that, or a head under half the room, is cut at
// a character boundary. A label within the limit is returned as it is
// (AP MobileApp v1.7, D190-B).
func cutLabel(label string) string {
	if len(label) <= maxLabel {
		return label
	}
	room := maxLabel - len(ellipsis)
	// A space at room or before it ends a head that fits, unless the head
	// is under half the room: a short first word then gives no name worth
	// the cut, and the label is cut between characters.
	if i := strings.LastIndexByte(label[:room+1], ' '); i > 0 {
		if head := strings.TrimRight(label[:i], " "); len(head) >= room/2 {
			return head + ellipsis
		}
	}
	for room > 0 && !utf8.RuneStart(label[room]) {
		room--
	}
	return label[:room] + ellipsis
}

// openSessionFrom answers a sign-in that matched: a user that may sign in
// gets a session, and the failures of a password's attempt are cleared.
// A password sign-in by a user with a second factor gets the pending step
// instead, no session and nothing cleared (D22-A); so does one after a
// reset of the factor, which asks the one-time code, and a first sign-in
// that sets a factor up (freeFirstSetup). Any other gets the session,
// limited where the user needs a factor (AP SecondFactor v1.12, D101-C,
// D105-C). An integration's user gets none, by whatever it signed in
// (noWayIn). A session of a key names
// the key and ends the key's earlier session; it is made only while the
// key still holds the secret the request was let in with
// (store.AddKeySessionAs; AP KeyLife, Block 5). A session is marked as
// having passed a second factor after the second step alone, a provider's
// not (D100-C), and a key's takes its key's mark (D61-A).
func (s *Server) openSessionFrom(w http.ResponseWriter, r *http.Request, u store.User, in signIn) error {
	ctx := r.Context()
	st := s.opts.Store
	ip := s.clientIP(r)
	now := time.Now()
	// Its session would not be the mode's, and would outlive it.
	if s.fromMaintenance(r) {
		return refuse(http.StatusForbidden, codeMaintenanceSession)
	}
	if err := mayOpen(u, now); err != nil {
		return err
	}
	if h := s.opts.signInChecked; h != nil && in.password != nil && in.made == nil {
		h(u.Name)
	}
	label := sessionLabel(r, in.label)
	if in.needsSecond(u) {
		in.label = label
		return s.askSecond(w, r, u, in)
	}
	if in.by == byPassword {
		if free, err := s.freeFirstSetup(ctx, u); err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		} else if free {
			in.label = label
			return s.askSetup(w, r, u, in)
		}
	}
	var tok store.Token
	var secret, upgrade string
	var err error
	add := func() {
		switch {
		case in.made != nil:
			tok, secret = in.made.Session, in.made.Secret
		case in.by == byKey:
			tok, secret, err = st.AddKeySessionAs(ctx, in.key, label, now.Add(SessionLifetime))
		case in.password != nil:
			// While the user still has the password the sign-in matched.
			tok, secret, err = st.AddPasswordSession(ctx, u.ID, *in.password, label, now.Add(SessionLifetime), in.by == bySecondFactor)
		default:
			tok, secret, err = st.AddSession(ctx, u.ID, label, now.Add(SessionLifetime), in.by == bySecondFactor)
		}
		if err != nil {
			return
		}
		if in.by != byKey {
			// A sign-in by a password, after its second factor where it has
			// one, or by a provider is a password entered on the session; a
			// key's session starts unmarked (asks.go; AP KeyLife, D29-A).
			s.markSignIn(ctx, tok.ID, u.ID, in)
		}
		if in.factorCode {
			s.codeMarks.mark(tok.ID, s.askNow(), store.PasswordState{})
		}
		if in.upgrade && u.AuthVersion == 1 {
			upgrade, _ = s.logins.issueUpgradeProof(u.ID, in.state(), s.askNow())
		}
	}
	if in.by == byPassword {
		// Not while an enrolment or a reset ends: the password alone gives
		// nothing to a user that has a factor, or a code to give, by now.
		held, herr := s.unlessHeld(ctx, u.ID, add)
		switch {
		case herr != nil:
			return fail(http.StatusInternalServerError, "%v", herr)
		case held == heldByFactor:
			in.label = label
			return s.askSecond(w, r, u, in)
		case held == heldByCode:
			in.label = label
			return s.askOneTimeCode(w, r, u, in)
		case held == heldWithoutPassword:
			return refuse(http.StatusUnauthorized, codeLoginWrong)
		}
	} else if in.by == byProvider {
		// The user may have chosen to have the factor asked here too.
		held, herr := s.unlessProviderHeld(ctx, u.ID, add)
		switch {
		case herr != nil:
			return fail(http.StatusInternalServerError, "%v", herr)
		case held != heldByNothing:
			return s.askAtProvider(w, r, u, in, label, held)
		}
	} else {
		add()
	}
	if errors.Is(err, store.ErrPasswordChanged) {
		return s.wrongPassword(r, u.Name, ip)
	}
	if errors.Is(err, store.ErrNoToken) {
		return refuse(http.StatusUnauthorized, codeTokenWrong) // the key was revoked, or given a new secret, meanwhile: errBadToken's words
	}
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if err := st.TouchToken(ctx, tok.ID, ip, time.Time{}, ""); err != nil {
		logFailed(ctx, s.log, slog.LevelWarn, "api: session not touched", err)
	}
	if in.vouched != nil {
		s.takeVouched(r, u, secret, in.vouched)
	}
	extra := maps.Clone(in.extra)
	if extra == nil {
		extra = map[string]any{}
	}
	if upgrade != "" {
		extra["upgrade"] = upgrade
	}
	if in.then != nil {
		maps.Copy(extra, in.then(context.WithoutCancel(ctx), tok))
	}
	if err := st.NoteLogin(ctx, u.ID); err != nil {
		logFailed(ctx, s.log, slog.LevelWarn, "api: login not noted", err)
	} else if again, ok, err := st.User(ctx, u.Name); err == nil && ok {
		u = again
	}
	// the language of this user's mails where its preference names none
	// (mail_texts.go): a sign-in that ends in a session alone records it
	if lang := acceptedLanguage(r.Header.Get("Accept-Language")); lang != "" {
		if err := st.NoteLanguage(ctx, u.ID, lang); err != nil {
			logFailed(ctx, s.log, slog.LevelWarn, "api: language not noted", err)
		}
	}
	if in.attempt != nil {
		s.cleared(ctx, in.attempt)
	}
	s.logSignInWith("login", u.Name, u.ID, ip, "", in.second)
	labelsOf(ctx).refreshLanguage(u.ID) // the role is named in the signed-in user's language
	answer, err := s.sessionAnswer(r, u, tok, secret, in.scope, in.scoped)
	if err != nil {
		return err
	}
	maps.Copy(answer, extra)
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// sessionAnswer is the answer of a new session of u, tok, with its secret,
// as a sign-in answers it. The scope is the one the request's principal
// would carry, read once for the answer (meBase takes it from the
// principal): scope where the session takes it from a key (keyScope), else
// read from the user's stays and bindings. The answer carries no scope
// fields, so none are built.
func (s *Server) sessionAnswer(r *http.Request, u store.User, tok store.Token, secret string, scope *store.Scope, keyScope bool) (map[string]any, error) {
	sp := &principal{mode: modeUsers, user: u, token: tok}
	if keyScope {
		sp.scope = scope
	} else if u.IntegrationID == 0 {
		var err error
		if sp.scope, err = s.scopeOf(r.Context(), u, s.now()); err != nil {
			return nil, scopeFailure(err)
		}
	}
	me, err := s.meBase(r, sp, false)
	if err != nil {
		return nil, err
	}
	answer := map[string]any{"token": secret, "expires_at": tok.ExpiresAt, "user": me.User, "role": me.Role, "capabilities": me.Capabilities}
	if len(me.FailedSignIns) > 0 {
		answer["failed_sign_ins"] = me.FailedSignIns
	}
	if me.FailedSignInsMore {
		answer["failed_sign_ins_more"] = true
	}
	if len(me.FactorResets) > 0 {
		answer["factor_resets"] = me.FactorResets
	}
	return answer, nil
}

// loginKeyRequest is the optional body of POST /api/v1/login/key.
type loginKeyRequest struct {
	// Label names the session as Label of loginRequest does.
	Label string `json:"label,omitempty"`
}

// loginKey handles POST /api/v1/login/key: a session from the API key
// that makes the call, for the apps' login by fingerprint (docs/app.md),
// answered as POST /api/v1/login answers. The session names the key, and
// the key's earlier session ends, so that a phone holds one per key.
// The wrapper has refused a wrong key, 401 and counted against the
// address as every failed token check is, a revoked one, 401 and not
// counted, as no token that ended is (D64-A), and a user or role that
// may not use the API, 403. A session as the bearer is 400, a
// registered integration's key 403. It sends no password, so it works
// where the password sign-in is off.
func (s *Server) loginKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.loginMode(r.Context()); err != nil {
		return err
	}
	p := principalOf(r)
	if !p.named() {
		return refuse(http.StatusConflict, codeLoginNoUsers)
	}
	auditTarget(r, "user:"+p.user.Name)
	if p.token.Kind != store.TokenAPI {
		return fail(http.StatusBadRequest, "the bearer is a session, not an API key: a session is made from a key")
	}
	if p.integration != nil {
		return refuse(http.StatusForbidden, codeLoginIntegrationKey)
	}
	var req loginKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	return s.openSessionFrom(w, r, p.user, signIn{by: byKey, key: p.token, label: req.Label, scope: p.scope, scoped: true})
}

// logout handles POST /api/v1/logout: the session that made the call
// is revoked. An API key is not a session; it is revoked under the
// user's tokens.
func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	p := principalOf(r)
	if !p.named() {
		return fail(http.StatusBadRequest, "no session to end")
	}
	if p.token.Kind != store.TokenSession {
		return fail(http.StatusBadRequest, "the token is an API key, not a session: revoke it under the user's tokens")
	}
	auditTarget(r, "user:"+p.user.Name)
	if _, err := s.opts.Store.RevokeToken(r.Context(), p.token.ID); err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	s.forgetMarks(p.token.ID)
	s.log.Info("api: logout", "user", p.user.Name, "remote", s.clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// settingsKey is the API key that is the settings file's
// MASSIMO_API_TOKEN, not revoked, whatever else of its life, with its
// user's id, ok false where the file has none or the store holds no such
// key of it. The store keeps each token's hash, unique, so the hash of
// the token the server holds from the file (legacyToken, which SetToken
// follows) finds that one row (store.KeyByHash); its label is no mark,
// any key may carry it. The API ends that key neither by a revoke (AP
// MobileApp v1.4, D86-A) nor with its user's removal (D89-A), nor
// changes its life (AP KeyLife, D3-A), in any state of it: the next
// start would not add it back, its hash being taken (store.Bootstrap),
// so it is changed or removed in the file.
func (s *Server) settingsKey(ctx context.Context) (store.Token, bool, error) {
	file := s.legacyToken()
	if file == "" || s.opts.Store == nil {
		return store.Token{}, false, nil
	}
	return s.opts.Store.KeyByHash(ctx, store.HashToken(file))
}

// deleteMyToken handles DELETE /api/v1/me/token: the token that makes the
// call is revoked, a session or an API key, a key's sessions with it (AP
// MobileApp, D80-B) and its heirs, which the answer names as
// deleteToken's does (AP KeyLife, D5-A), so that a client revokes what
// it holds without its user's name or the token's id, as the apps' login
// by fingerprint does with the key alone. A caller without a token of a
// user (an open server, the one token of a server without users) is 400,
// and so is a call an integration's key makes on a user's behalf, which
// would revoke the integration's own key in that user's name. The settings file's
// token (MASSIMO_API_TOKEN) is 409: the next start would not bring the
// owner's key back, its hash being taken, so it is changed or removed in
// the settings file.
func (s *Server) deleteMyToken(w http.ResponseWriter, r *http.Request) error {
	p := principalOf(r)
	if !p.named() || p.token.ID == 0 {
		return fail(http.StatusBadRequest, "no token of a user to revoke")
	}
	if p.actsFor != nil {
		return fail(http.StatusBadRequest, "a call on a user's behalf revokes nothing: revoke the integration's key without the %s header", OnBehalfHeader)
	}
	if file := s.legacyToken(); file != "" && tokenMatches(file, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")) {
		return refuse(http.StatusConflict, codeTokenSettingsKey)
	}
	auditTarget(r, "token:"+strconv.FormatInt(p.token.ID, 10))
	auditSubject(r, tokenSubject(p.token, p.user))
	heirs, err := s.opts.Store.RevokeToken(r.Context(), p.token.ID)
	if err != nil {
		return userFail(err)
	}
	s.forgetMarks(p.token.ID)
	s.revoked(w, r, p.token, p.user, heirs, "user", s.logUserName(r.Context(), p.user), "token", p.token.ID, "kind", p.token.Kind, "by", "itself", "remote", s.clientIP(r))
	return nil
}

// revokeCodeRequest is the body of POST /api/v1/tokens/revoke.
type revokeCodeRequest struct {
	Code string `json:"code"`
}

// revokeCodeForm is a revoke code as store.RevokeCode makes it: 64
// lower-case hex digits.
var revokeCodeForm = regexp.MustCompile(`^[0-9a-f]{64}$`)

// revokeByCode handles POST /api/v1/tokens/revoke, without a token: the
// live token whose revoke code the body names is revoked, a key's
// sessions and heirs with it (AP KeyLife, D5-A), for a client that forgot
// the token without its server answering (AP MobileApp v1.6, D112-A;
// docs/app.md). It answers 204 whether the code matched or not, so that
// it tells nobody which codes are live; a malformed body is 400 with
// revoke_code_malformed; a locked-out address 429. The settings file's
// key is left live, as no revoke ends it (settingsKey): the store knows
// it by the hash its bootstrap last applied, which SetToken follows
// (store.RevokeByCode). A code never counts toward the lockout,
// matched or not: one that matches nothing is a code taken already, a
// token that ended by itself or one the server has not seen since its
// update, and an app's codes would lock its own address out. A match is
// a row of the audit, a change line and an Info line, which name the
// heirs where it took any, as a revoke's do (revoked); anything else is
// counted per address and minute as a refused request is (quietAudit),
// since anyone may call it. No row nor line carries the code. A server
// without a store keeps no token to revoke: 204 at once.
func (s *Server) revokeByCode(w http.ResponseWriter, r *http.Request) error {
	st := s.opts.Store
	if st == nil {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	ctx := r.Context()
	ip := s.clientIP(r)
	if err := s.lockedOut(w, ctx, store.LockoutAddr(ip), ""); err != nil {
		s.quietAudit(r, ip, http.StatusTooManyRequests)
		return err
	}
	var req revokeCodeRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || !revokeCodeForm.MatchString(req.Code) {
		s.quietAudit(r, ip, http.StatusBadRequest)
		return refuse(http.StatusBadRequest, codeRevokeCodeMalformed)
	}
	tok, heirs, ok, err := st.RevokeByCode(ctx, req.Code)
	if err != nil {
		return userFail(err)
	}
	if !ok {
		s.quietAudit(r, ip, http.StatusNoContent)
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	// The token is revoked: its user is read for the row and the line
	// even where the client went away meanwhile.
	u, _, err := st.UserByID(context.WithoutCancel(ctx), tok.UserID)
	if err != nil {
		s.log.Warn("api: user of a token revoked by code not read", "token", tok.ID, "error", err)
	}
	auditTarget(r, "token:"+strconv.FormatInt(tok.ID, 10))
	subject := tokenSubject(tok, u)
	line := []any{"user", s.logUserName(ctx, u), "token", tok.ID, "kind", tok.Kind, "by", "code", "remote", ip}
	if len(heirs) > 0 {
		line = append(line, "heirs", heirs)
		subject["heirs"] = heirs
	}
	auditSubject(r, subject)
	s.log.Info("token revoked", line...)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// quietAudit takes a request out of the audit's rows of their own and
// counts it per address and minute as a refused request is
// (refusalAudit), in rows apart from the other refused requests, with no
// change line: a revoke by code that matched no token that may be
// revoked, or was refused.
func (s *Server) quietAudit(r *http.Request, ip string, status int) {
	quietAuditIn(s.codeRefusals, r, ip, status)
}

// quietAuditIn is quietAudit counted in the rows of refusals.
func quietAuditIn(refusals *refusalAudit, r *http.Request, ip string, status int) {
	a := auditOf(r)
	if a == nil {
		return
	}
	a.skip = true
	refusals.note(r, a.pattern, a.action, ip, status)
}

// me handles GET /api/v1/me.
func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	me, err := s.meOf(r, principalOf(r))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, me)
	return nil
}

// meOf builds the answer of GET /api/v1/me for a principal.
func (s *Server) meOf(r *http.Request, p *principal) (meView, error) {
	me, err := s.meBase(r, p, true)
	// the label languages go to a caller that may write a label, the page's
	// name fields being drawn for it alone (AP Apartments v1.4, Block 6)
	if err == nil && slices.ContainsFunc(me.Capabilities, func(c string) bool { return c == "rename" || c == "apartments" || c == "roles" }) {
		me.LabelLanguages = s.labelLanguages(r.Context())
	}
	return me, err
}

// meBase is meOf without the label languages.
// withScope adds the fields of the scope (fillScope), which a sign-in's
// answer does not carry.
func (s *Server) meBase(r *http.Request, p *principal, withScope bool) (meView, error) {
	me := meView{Mode: s.AuthMode(), Capabilities: append([]string(nil), capabilities...)}
	if !p.named() {
		me.Setup = p != nil && p.mode == modeOpen && localPeer(s.clientIP(r))
		// An open server has a store (authMode).
		me.KeptOpen = p != nil && p.mode == modeOpen && s.opts.Store.KeepOpen(r.Context())
		me.NewBox = me.Setup && s.newBoxNew(r.Context(), p.mode)
		return me, nil
	}
	st := s.opts.Store
	ctx := r.Context()
	role, ok, err := st.Role(ctx, p.user.Role)
	if err != nil {
		return me, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return me, fail(http.StatusInternalServerError, "role %s of user %s is gone", p.user.Role, p.user.Name)
	}
	caps, off, _, err := st.Effective(ctx, p.user.Role, capabilities)
	if err != nil {
		return me, fail(http.StatusInternalServerError, "%v", err)
	}
	needs, err := s.userNeedsFactor(ctx, p.user)
	if err != nil {
		return me, fail(http.StatusInternalServerError, "%v", err)
	}
	invitedBy := ""
	if p.user.InvitedBy != 0 {
		if by, ok, _ := st.UserByID(ctx, p.user.InvitedBy); ok {
			invitedBy = by.Name
		}
	}
	u := viewUser(p.user, invitedBy, needs)
	if u.Provider2FA, err = st.ProviderFactor(ctx, p.user.ID); err != nil {
		return me, fail(http.StatusInternalServerError, "%v", err)
	}
	u.Display, u.Integration = userDisplay(ctx, st.Namer(), p.user)
	// The token as this request leaves it: the row it was let in with is
	// the one before its use was written (touch), so a key's idle end
	// would count from its use before, days old maybe (AP KeyLife, Block
	// 3). It is read again only while it holds the secret the request was
	// let in with (TokenAliveAs, Block 5), so that a request carrying a
	// key's old secret never shows the row of its new one; one ended or
	// given a new secret in between is shown as it was let in.
	cur, ok, err := st.TokenAliveAs(ctx, p.token)
	if err != nil {
		return me, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		cur = p.token
	}
	tok := viewToken(cur)
	// The role's set with what it includes, as every check takes it
	// (principal.has), less what a limited session lacks (limit).
	held := &principal{mode: modeUsers, user: p.user, token: cur, caps: setOf(caps), off: setOf(off)}
	// A scoped user holds less of it (D4-A; AP Apartments v1.4, Block 9),
	// before the limit as in principalFor. The principal carries the scope
	// of its request, a sign-in's the one the sign-in read, so that none is
	// read again here. A call through an integration, whose capabilities
	// are the chain's (below), has had it dropped already.
	held.scope = p.scope
	if p.integration == nil && p.user.IntegrationID == 0 && p.scope != nil {
		if held.caps, err = s.keepScopedFor(ctx, held.caps, p.user); err != nil {
			return me, fail(http.StatusInternalServerError, "%v", err)
		}
	}
	if err := s.limit(ctx, held); err != nil {
		return me, fail(http.StatusInternalServerError, "%v", err)
	}
	roleNeeds, err := s.needsFactor(ctx, role.Key)
	if err != nil {
		return me, fail(http.StatusInternalServerError, "%v", err)
	}
	me.User, me.Role, me.Capabilities, me.Token = &u, &roleRef{Key: role.Key, Name: labelsOf(ctx).role(role.Key, role.Name, role.Builtin), Disabled: role.Disabled, SecondFactor: roleNeeds}, heldCaps(held.caps, held.off), &tok
	if len(held.withheld) > 0 {
		me.Withheld = slices.Sorted(maps.Keys(held.withheld))
	}
	if p.token.Kind == store.TokenSession {
		me.MaintenanceSwitch = !s.opts.NoMaintenanceSwitch && p.user.Role == store.RoleOwner && p.user.IntegrationID == 0 &&
			p.integration == nil && !held.limited && !s.maintenance(r).On
		until, _, ok, err := s.marked(ctx, p.token.ID, p.user.ID, s.askNow())
		if err != nil {
			return me, fail(http.StatusInternalServerError, "%v", err)
		}
		if ok {
			me.PasswordUntil = &until
		}
		if until, _, ok := s.codeMarks.until(p.token.ID, s.askNow()); ok {
			me.CodeUntil = &until
		}
	}
	if ever, err := st.WayInEver(ctx); err == nil {
		me.FirstPassword = !ever
	}
	if me.SetupWithoutCode, err = s.setupWithoutCode(ctx, p.user); err != nil {
		return me, fail(http.StatusInternalServerError, "%v", err)
	}
	if p.integration != nil || p.user.IntegrationID != 0 {
		// What the chain leaves, or for an integration's user's own key
		// the role integration and the maximum (principalFor), with what
		// that includes.
		me.Capabilities = heldCaps(p.caps, p.off)
	}
	if i := p.integration; i != nil {
		me.Integration = &meIntegration{UUID: i.UUID, Key: i.UUID, Name: store.IntegrationName(*i), ReportedName: i.Name, State: i.State, InstanceID: i.InstanceID}
		if f := p.actsFor; f != nil {
			me.ActsFor = &meActsFor{ID: f.Subject, Name: f.Name, Level: f.LastLevel, Linked: f.Linked(), SystemGenerated: f.SystemGenerated}
		}
	}
	// A sign-in answers with them too, and does not fail over the log:
	// where it cannot be read, the answer goes without them.
	own, more, err := s.ownAlerts(ctx, st, p)
	if err != nil {
		s.log.Warn("api: the alerts on a user's name not read", "user", p.user.Name, "error", err)
	}
	me.FailedSignInsMore = more
	for _, a := range own {
		me.FailedSignIns = append(me.FailedSignIns, failedSignIn{ID: a.ID, Time: a.Time, Remote: summaryText(a.line, "remote")})
	}
	if withScope {
		if err := s.fillScope(ctx, p, &me); err != nil {
			return me, err
		}
		if me.GuestRoles, err = s.guestRoles(ctx, p); err != nil {
			return me, fail(http.StatusInternalServerError, "%v", err)
		}
	}
	if selfOf(p, p.user.Name) {
		me.FactorResets = s.factorResetsOf(ctx, p.user)
		me.LastFactorReset = s.lastFactorResetOf(ctx, p.user)
	}
	return me, nil
}

// meIntegration is a key's integration in GET /api/v1/me.
type meIntegration struct {
	UUID string `json:"uuid"`
	Key  string `json:"key"` // undocumented, for older clients: its uuid since migration 0024 dropped the key
	// Name is the integration's name as the owner gives it, its own
	// user's display name; ReportedName the one it reports.
	Name         string `json:"name"`
	ReportedName string `json:"reported_name"`
	State        string `json:"state"`
	InstanceID   string `json:"instance_id"`
}

// meActsFor is the integration's user a call acts for in GET /api/v1/me.
type meActsFor struct {
	ID              string `json:"id"`
	Name            string `json:"name,omitempty"`
	Level           string `json:"level"`
	Linked          bool   `json:"linked"`
	SystemGenerated bool   `json:"system_generated,omitempty"`
}
