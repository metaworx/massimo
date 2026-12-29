// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The roles and capabilities routes (docs/store.md section 6): a role's
// set and name, created roles, disabling a role, and disabling a
// capability for every role but owner.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// maxRoleName is the longest display name of a role, in bytes.
const maxRoleName = 64

// roleView is a role as the API shows it.
type roleView struct {
	Key string `json:"key"`
	// Name is the role's name as the caller reads it: its label (labels.go),
	// else the stored name, else for a built-in role the text of its key in
	// the caller's language; empty for a custom role that has none.
	Name string `json:"name,omitempty"`
	// StoredName is the name the role holds itself, which PUT …/roles/{key}
	// writes and its form edits; empty for none.
	StoredName string `json:"stored_name,omitempty"`
	Builtin    bool   `json:"builtin"`
	Disabled   bool   `json:"disabled"`
	// Guest is the guest flag (D42-A): a guest role holds only the
	// capabilities of GuestCapabilities (D59-A, D60-B).
	Guest        bool     `json:"guest"`
	Capabilities []string `json:"capabilities"`
	Users        int      `json:"users"`
	// SecondFactor says that the role needs a second factor: it holds a
	// capability that does; WithoutSecondFactor counts its users who sign
	// in by a password or through a provider and have none.
	SecondFactor        bool      `json:"second_factor"`
	WithoutSecondFactor int       `json:"without_second_factor"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// viewRoles are the roles as the API shows them.
func (s *Server) viewRoles(ctx context.Context, st *store.Store, roles ...store.Role) ([]roleView, error) {
	without, err := st.WithoutFactor(ctx)
	if err != nil {
		return nil, userFail(err)
	}
	out := []roleView{}
	for _, r := range roles {
		caps := r.Capabilities
		if r.Key == store.RoleOwner {
			caps = append([]string(nil), capabilities...)
		}
		needs, err := s.needsFactor(ctx, r.Key)
		if err != nil {
			return nil, userFail(err)
		}
		out = append(out, roleView{Key: r.Key, Name: labelsOf(ctx).role(r.Key, r.Name, r.Builtin), StoredName: r.Name, Builtin: r.Builtin, Disabled: r.Disabled, Guest: r.Guest, Capabilities: caps, Users: r.Users,
			SecondFactor: needs, WithoutSecondFactor: without[r.Key], CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt})
	}
	return out, nil
}

// writeRole answers a role as the API shows it.
func (s *Server) writeRole(w http.ResponseWriter, r *http.Request, st *store.Store, status int, ro store.Role) error {
	return s.writeRoleWith(w, r, st, status, ro, nil)
}

// writeRoleWith is writeRole with the caller's one-time code, where the
// change made one (second_affected.go).
func (s *Server) writeRoleWith(w http.ResponseWriter, r *http.Request, st *store.Store, status int, ro store.Role, own *store.OwnCode) error {
	v, err := s.viewRoles(r.Context(), st, ro)
	if err != nil {
		return err
	}
	writeJSON(w, status, withOwnCode(v[0], own))
	return nil
}

// capabilityView is one capability as GET /api/v1/capabilities shows it:
// whether it is disabled for every role but owner, and whether it needs a
// second factor, of every role's users.
type capabilityView struct {
	Key          string `json:"key"`
	Disabled     bool   `json:"disabled"`
	SecondFactor bool   `json:"second_factor"`
}

// checkCapabilities refuses a set with an unknown key.
func checkCapabilities(list []string) error {
	for _, c := range list {
		if !validCapability(strings.TrimSpace(c)) {
			return refuse(http.StatusBadRequest, codeCapabilityUnknown, c)
		}
	}
	return nil
}

// roleRequest is the body of POST /api/v1/roles and PUT
// /api/v1/roles/{key}.
type roleRequest struct {
	Key          string    `json:"key,omitempty"` // POST only
	Name         *string   `json:"name"`
	Capabilities *[]string `json:"capabilities"`
	// Guest is the guest flag (AP Apartments v1.6, Block 13): absent
	// leaves it as it is, and makes a new role without it.
	Guest *bool `json:"guest"`
}

// guestRefusal refuses a guest role that holds a capability outside the guest
// set, naming the first: judged on the row the request leaves, before anything
// is asked, so that no password or proof is spent on a request that fails
// (D59-A, D60-B); the store checks again in the write. A fixed role is the
// store's to refuse.
func guestRefusal(ro store.Role) error {
	if !ro.Guest || store.Fixed(ro.Key) {
		return nil
	}
	for _, c := range ro.Capabilities {
		if c = strings.TrimSpace(c); c != "" && !store.GuestMay(c) {
			return userFail(&store.GuestCapabilityError{Capability: c})
		}
	}
	return nil
}

func decodeRole(r *http.Request) (roleRequest, error) {
	var req roleRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return req, fail(http.StatusBadRequest, "bad body: %v", err)
	}
	if req.Name != nil && len(*req.Name) > maxRoleName {
		return req, refuse(http.StatusBadRequest, codeRoleNameLong, maxRoleName)
	}
	if req.Capabilities != nil {
		if err := checkCapabilities(*req.Capabilities); err != nil {
			return req, err
		}
	}
	return req, nil
}

func byOf(r *http.Request) int64 {
	if p := principalOf(r); p.named() {
		return p.user.ID
	}
	return 0
}

// ownersAlone refuses a set that names a capability only the owner holds,
// before anything is asked, so that no password or proof is spent on a
// request that fails; the store checks again (AP Mail v1.0, D13-A).
func ownersAlone(caps []string) error {
	for _, c := range caps {
		if strings.TrimSpace(c) == store.CapabilityMail {
			return userFail(store.ErrOwnerCapability)
		}
	}
	return nil
}

// listRoles handles GET /api/v1/roles: every role with its set, and the
// capabilities with the disabled ones, for a roles editor.
func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	roles, err := st.Roles(r.Context())
	if err != nil {
		return userFail(err)
	}
	caps, err := s.capabilityViews(r, st)
	if err != nil {
		return err
	}
	out, err := s.viewRoles(r.Context(), st, roles...)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"roles": out, "capabilities": caps, "guest_capabilities": store.GuestCapabilities()})
	return nil
}

// postRole handles POST /api/v1/roles.
func (s *Server) postRole(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	req, err := decodeRole(r)
	if err != nil {
		return err
	}
	ro := store.Role{Key: req.Key}
	if req.Name != nil {
		ro.Name = strings.TrimSpace(*req.Name)
	}
	if req.Capabilities != nil {
		ro.Capabilities = *req.Capabilities
	}
	if req.Guest != nil {
		ro.Guest = *req.Guest
	}
	auditTarget(r, "role:"+strings.ToLower(strings.TrimSpace(ro.Key)))
	if err := ownersAlone(ro.Capabilities); err != nil {
		return err
	}
	// Only what the caller has is given (D108-C).
	if err := mayAdd(principalOf(r), addedCaps(nil, ro.Capabilities)); err != nil {
		return err
	}
	if err := guestRefusal(store.Role{Key: strings.ToLower(strings.TrimSpace(ro.Key)), Guest: ro.Guest, Capabilities: ro.Capabilities}); err != nil {
		return err
	}
	// A role is rights to give (AP KeyLife v1.3, Block 10).
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	created, err := st.AddRole(r.Context(), ro, byOf(r))
	if err != nil {
		return userFail(err)
	}
	s.log.Info("role added", "role", created.Key, "remote", s.clientIP(r))
	auditSubject(r, map[string]any{"id": created.ID, "key": created.Key, "name": created.Name})
	return s.writeRole(w, r, st, http.StatusCreated, created)
}

// putRole handles PUT /api/v1/roles/{key}: the name, the set and the guest
// flag, the flag and the set of one request judged together on the row it
// leaves.
func (s *Server) putRole(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	req, err := decodeRole(r)
	if err != nil {
		return err
	}
	if req.Key != "" {
		return fail(http.StatusBadRequest, "the key is the path's")
	}
	// leaves is was with what the request changes of the set and the flag.
	leaves := func(was store.Role) store.Role {
		if req.Capabilities != nil {
			was.Capabilities = *req.Capabilities
		}
		if req.Guest != nil {
			was.Guest = *req.Guest
		}
		return was
	}
	// The flag taken off widens its users to what the role allows: it asks as
	// enabling the role does, and takes its capabilities (AP Apartments v1.6,
	// Block 13). Turned on it only narrows.
	unflags := func(was store.Role) bool { return was.Guest && !leaves(was).Guest }
	// A capability added widens every user of the role (AP KeyLife v1.3,
	// Block 10), and is one the caller has (D108-C); a name, or
	// capabilities taken away, is not asked. A role not found, or one that
	// cannot be changed, is the update's to refuse. Judged on the row read,
	// and again on the row written, so that a capability taken away, or a
	// flag set, meanwhile is not given back unasked.
	adds := func(was store.Role) bool {
		return unflags(was) || req.Capabilities != nil && slices.ContainsFunc(*req.Capabilities, func(c string) bool { return !slices.Contains(was.Capabilities, c) })
	}
	mayGive := func(was store.Role) error {
		switch {
		case store.Fixed(was.Key):
			return nil
		case unflags(was):
			return mayEnableRole(principalOf(r))(leaves(was))
		case req.Capabilities == nil:
			return nil
		}
		return mayAdd(principalOf(r), addedCaps(was.Capabilities, *req.Capabilities))
	}
	var was store.Role
	found := false
	if req.Capabilities != nil {
		if err := ownersAlone(*req.Capabilities); err != nil {
			return err
		}
	}
	if req.Capabilities != nil || req.Guest != nil {
		if was, found, err = st.Role(r.Context(), r.PathValue("key")); err != nil {
			return userFail(err)
		}
		if found {
			if err := guestRefusal(leaves(was)); err != nil {
				return err
			}
			if err := mayGive(was); err != nil {
				return err
			}
		}
	}
	own, err := s.confirmAffected(r, needChange{world: func(w *needWorld) {
		if ro, ok := w.roles[was.Key]; ok && found && req.Capabilities != nil && !store.Fixed(ro.Key) {
			ro.Capabilities = *req.Capabilities
			w.roles[ro.Key] = ro
		}
	}})
	if err != nil {
		return err
	}
	passed := false
	// the flag of the row the write reads, what the audit's change is from
	wasGuest := false
	if found && adds(was) {
		if err := s.asks(r, askGive); err != nil {
			return err
		}
		passed = true
	}
	write := func() (store.Role, error) {
		if h := s.opts.writeJudged; h != nil {
			h()
		}
		return st.UpdateRole(r.Context(), r.PathValue("key"), func(ro *store.Role) error {
			// Nothing here may read the store, the ask among it
			// (errJudgeAgain).
			if err := mayGive(*ro); err != nil {
				return err
			}
			if !passed && adds(*ro) {
				return errJudgeAgain
			}
			if req.Name != nil {
				ro.Name = strings.TrimSpace(*req.Name)
			}
			// the store refuses a flag and a set that do not fit, on the row
			// the change leaves
			wasGuest = ro.Guest
			*ro = leaves(*ro)
			return nil
		}, byOf(r), own)
	}
	changed, err := write()
	if errors.Is(err, errJudgeAgain) {
		if err := s.asks(r, askGive); err != nil {
			return err
		}
		passed = true // once asked, the write is not given up again
		changed, err = write()
	}
	if err != nil {
		return userFail(err)
	}
	s.tookOwnCode(r, own)
	if found && req.Capabilities != nil {
		gains := slices.ContainsFunc(changed.Capabilities, func(c string) bool { return !slices.Contains(was.Capabilities, c) })
		loses := slices.ContainsFunc(was.Capabilities, func(c string) bool { return !slices.Contains(changed.Capabilities, c) })
		if gains || loses {
			s.tellRole(r, changed.Key, gains)
		}
	}
	s.log.Info("role changed", "role", changed.Key, "remote", s.clientIP(r))
	if wasGuest != changed.Guest {
		auditChange(r, "guest", wasGuest, changed.Guest)
	}
	auditSubject(r, map[string]any{"id": changed.ID, "key": changed.Key, "name": changed.Name})
	s.streamNudge.nudge()
	return s.writeRoleWith(w, r, st, http.StatusOK, changed, own)
}

// deleteRole handles DELETE /api/v1/roles/{key}: a created role no user
// has.
func (s *Server) deleteRole(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	key := r.PathValue("key")
	if err := st.DeleteRole(r.Context(), key, byOf(r)); err != nil {
		return userFail(err)
	}
	s.log.Info("role removed", "role", key, "remote", s.clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "key": key})
	return nil
}

// putRoleDisabled handles PUT /api/v1/roles/{key}/disabled with
// {"disabled": true|false}.
func (s *Server) putRoleDisabled(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	disabled, err := decodeDisabled(r)
	if err != nil {
		return err
	}
	key := r.PathValue("key")
	// A role switched on gives what it holds (D118).
	var may func(store.Role) error
	if !disabled && !store.Fixed(key) {
		may = mayEnableRole(principalOf(r))
		ro, ok, err := st.Role(r.Context(), key)
		if err != nil {
			return userFail(err)
		}
		if ok {
			if err := may(ro); err != nil {
				return err
			}
		}
	}
	own, err := s.confirmAffected(r, needChange{world: func(w *needWorld) {
		if ro, ok := w.roles[strings.ToLower(key)]; ok && !disabled && !store.Fixed(ro.Key) {
			ro.Disabled = false
			w.roles[ro.Key] = ro
		}
	}})
	if err != nil {
		return err
	}
	if !disabled {
		// A role enabled again gives its users their rights back (AP
		// KeyLife v1.3, Block 10).
		if err := s.asks(r, askGive); err != nil {
			return err
		}
	}
	was, known, err := st.Role(r.Context(), key)
	if err != nil {
		return userFail(err)
	}
	if err := st.SetRoleDisabledIf(r.Context(), key, disabled, may, byOf(r), own); err != nil {
		return userFail(err)
	}
	s.tookOwnCode(r, own)
	ro, _, err := st.Role(r.Context(), key)
	if err != nil {
		return userFail(err)
	}
	// a role that holds nothing gives and takes nothing
	if known && was.Disabled != ro.Disabled && len(ro.Capabilities) > 0 {
		s.tellRole(r, ro.Key, !ro.Disabled)
	}
	s.log.Info("role disabled set", "role", key, "disabled", disabled, "remote", s.clientIP(r))
	s.streamNudge.nudge()
	return s.writeRoleWith(w, r, st, http.StatusOK, ro, own)
}

func decodeDisabled(r *http.Request) (bool, error) {
	var req struct {
		Disabled *bool `json:"disabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Disabled == nil {
		return false, fail(http.StatusBadRequest, "body must be {\"disabled\": true|false}")
	}
	return *req.Disabled, nil
}

// capabilityViews lists every capability with whether it is disabled and
// whether it needs a second factor.
func (s *Server) capabilityViews(r *http.Request, st *store.Store) ([]capabilityView, error) {
	off, err := st.DisabledCapabilities(r.Context())
	if err != nil {
		return nil, userFail(err)
	}
	disabled := map[string]bool{}
	for _, c := range off {
		disabled[c] = true
	}
	marked, err := s.markedCapabilities(r.Context())
	if err != nil {
		return nil, userFail(err)
	}
	out := []capabilityView{}
	for _, c := range capabilities {
		out = append(out, capabilityView{Key: c, Disabled: disabled[c], SecondFactor: marked[c]})
	}
	return out, nil
}

// listCapabilities handles GET /api/v1/capabilities.
func (s *Server) listCapabilities(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	out, err := s.capabilityViews(r, st)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// putCapability handles PUT /api/v1/capabilities/{key} with
// {"disabled": true|false}: denied to every role but owner.
func (s *Server) putCapability(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	key := r.PathValue("key")
	if !validCapability(key) {
		return refuseSaying(http.StatusNotFound, fmt.Sprintf("no capability %q", key), codeCapabilityUnknown, key)
	}
	disabled, err := decodeDisabled(r)
	if err != nil {
		return err
	}
	if !disabled {
		if err := mayEnableCapability(r.Context(), st, principalOf(r), key); err != nil {
			return err
		}
	}
	marked, err := s.markedCapabilities(r.Context())
	if err != nil {
		return userFail(err)
	}
	own, err := s.confirmAffected(r, needChange{world: func(w *needWorld) {
		if !disabled {
			delete(w.off, key)
		}
	}})
	if err != nil {
		return err
	}
	if !disabled {
		// A capability enabled again gives it back to every role that holds
		// it (AP KeyLife v1.3, Block 10).
		if err := s.asks(r, askGive); err != nil {
			return err
		}
	}
	if err := st.SetCapabilityDisabled(r.Context(), key, disabled, byOf(r), own); err != nil {
		return userFail(err)
	}
	s.tookOwnCode(r, own)
	s.log.Info("capability disabled set", "capability", key, "disabled", disabled, "remote", s.clientIP(r))
	s.streamNudge.nudge()
	writeJSON(w, http.StatusOK, withOwnCode(capabilityView{Key: key, Disabled: disabled, SecondFactor: marked[key]}, own))
	return nil
}
