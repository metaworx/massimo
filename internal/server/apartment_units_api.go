// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The heating units of an apartment in the API (AP HeatSource v1.3, Block 9;
// docs/api-v1.md, "Apartments"): a unit is put into an apartment and taken
// out by a caller that holds apartments and sees the unit (unitVisible), and
// a lost one, which no one sees, is taken out without sight. The apartment's
// answer lists the units its caller sees, and the lost ones. The audit row
// and the log line of both are the unit's (target unit:<uuid>), so that only
// who may see the unit reads them.

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/units"
)

// apartmentUnitView is a unit an apartment holds, by the unit's id. A lost
// one is a unit that no read shows any more: taking it out is all that is
// left to do.
type apartmentUnitView struct {
	UnitUID   string    `json:"unit_uid"`
	Lost      bool      `json:"lost"`
	CreatedAt time.Time `json:"created_at"`
}

// apartmentUnitViews are the units of a that viewer's caller is told: those
// it sees, and the lost ones. A unit it does not see is left out, and is not
// called lost.
func (s *Server) apartmentUnitViews(r *http.Request, viewer *unitViewer, a store.Apartment) ([]apartmentUnitView, error) {
	st := s.opts.Store
	rows, err := st.ApartmentUnits(r.Context(), a.UUID)
	if errors.Is(err, store.ErrNoApartment) {
		return []apartmentUnitView{}, nil // removed meanwhile
	}
	if err != nil {
		return nil, err
	}
	out := []apartmentUnitView{}
	for _, row := range rows {
		if !row.Lost {
			u, ok, err := st.UnitByUUID(r.Context(), row.UnitUUID)
			if err != nil {
				return nil, err
			}
			if ok {
				ok, err = s.unitVisible(r.Context(), viewer, u)
				if err != nil {
					return nil, err
				}
			}
			if !ok {
				continue
			}
		}
		out = append(out, apartmentUnitView{UnitUID: row.UnitUUID, Lost: row.Lost, CreatedAt: row.CreatedAt})
	}
	return out, nil
}

// seenUnit reads the unit of the id, one the caller does not see as one that
// is not there (404 unit_unknown).
func (s *Server) seenUnit(r *http.Request, st *store.Store, id string) (store.Unit, error) {
	u, ok, err := st.UnitByUUID(r.Context(), id)
	if err == nil && ok {
		ok, err = s.unitVisible(r.Context(), s.newUnitViewer(principalOf(r)), u)
	}
	if err != nil {
		return u, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return u, refuse(http.StatusNotFound, codeUnitUnknown, units.Cut(id, units.MaxEcho))
	}
	return u, nil
}

// apartmentUnitChanged records an assignment made or ended: the audit row
// and the log line, which are the unit's, and ends the streams that have the
// scope of before.
func (s *Server) apartmentUnitChanged(r *http.Request, a store.Apartment, u store.Unit, uid string, added bool) {
	subject := map[string]any{"unit": uid}
	if u.ID != 0 {
		subject = unitSummary(u, "")
		auditUnit(r, u.ID)
	}
	subject["apartment"] = a.Key
	auditSubject(r, subject)
	s.log.Info("apartment units changed", "apartment", a.Key, "unit", uid, "added", added, "remote", s.clientIP(r))
	s.streamNudge.nudge()
}

// putApartmentUnit handles PUT /api/v1/apartments/{id}/units/{unit_uid}: the
// unit put into the apartment; one in it is no change. The caller sees the
// unit: nobody hands out what it may not see.
func (s *Server) putApartmentUnit(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ref, uid := r.PathValue("id"), strings.ToLower(r.PathValue("unit_uid"))
	auditTarget(r, "unit:"+units.Cut(uid, units.MaxKey))
	u, err := s.seenUnit(r, st, uid)
	if err != nil {
		return err
	}
	a, changed, err := st.AddApartmentUnit(r.Context(), ref, uid, principalOf(r).userID())
	switch {
	case errors.Is(err, store.ErrNoUnit):
		return refuse(http.StatusNotFound, codeUnitUnknown, units.Cut(uid, units.MaxEcho))
	case err != nil:
		return apartmentFail(err, ref, "")
	}
	if changed {
		s.apartmentUnitChanged(r, a, u, uid, true)
	} else {
		auditUnchanged(r)
	}
	return s.writeApartment(w, r, http.StatusOK, a, st.Now())
}

// deleteApartmentUnit handles DELETE
// /api/v1/apartments/{id}/units/{unit_uid}: the unit taken out. A lost one
// needs no sight, since nobody sees it; any other does.
func (s *Server) deleteApartmentUnit(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ref, uid := r.PathValue("id"), strings.ToLower(r.PathValue("unit_uid"))
	auditTarget(r, "unit:"+units.Cut(uid, units.MaxKey))
	rows, err := st.ApartmentUnits(r.Context(), ref)
	if err != nil {
		return apartmentFail(err, ref, "")
	}
	i := slices.IndexFunc(rows, func(row store.ApartmentUnit) bool { return row.UnitUUID == uid })
	var u store.Unit
	if i >= 0 && rows[i].Lost {
		// the row of a deleted unit, where it is kept, gives the line its unit
		list, err := st.HistoryUnits(r.Context(), 0)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		if n := slices.IndexFunc(list, func(k store.Unit) bool { return k.UUID == uid }); n >= 0 {
			if u, _, err = st.HistoryUnit(r.Context(), list[n].ID); err != nil {
				return fail(http.StatusInternalServerError, "%v", err)
			}
		}
	} else if u, err = s.seenUnit(r, st, uid); err != nil {
		return err
	}
	a, err := st.RemoveApartmentUnit(r.Context(), ref, uid, principalOf(r).userID())
	switch {
	case errors.Is(err, store.ErrApartmentUnitMissing):
		return refuse(http.StatusNotFound, codeApartmentUnitAbsent, units.Cut(uid, units.MaxEcho))
	case err != nil:
		return apartmentFail(err, ref, "")
	}
	s.apartmentUnitChanged(r, a, u, uid, false)
	return s.writeApartment(w, r, http.StatusOK, a, st.Now())
}
