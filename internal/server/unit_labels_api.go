// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The routes of the owner's labels of a heating unit (AP HeatSource v1.3,
// Block 7; docs/api-v1.md, "The owner's labels of a unit"): for the unit
// itself and for each of its items, GET …/labels lists the labels by
// language, PUT …/labels/{lang} sets one and DELETE …/labels/{lang} removes
// one. They need rename and a unit the caller sees (D10-A), not
// units.control. Nothing goes to the source: a label is a name the server
// keeps. Their audit rows keep no body, as a description's, and they write
// no command row (D34-A); a label that changed is a line of the unit's log,
// read by who sees the unit (unit_log.go).

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/units"
)

// unitLabelRoutes registers the label routes of the units. {item} is one
// path segment; an option's value in it is base64url (units.ItemOfWire).
func (s *Server) unitLabelRoutes(api func(string, string, func(http.ResponseWriter, *http.Request) error)) {
	for _, base := range []string{"/api/v1/units/{id}", "/api/v1/units/{id}/items/{item}"} {
		api("GET "+base+"/labels", "rename", s.getUnitLabels)
		api("PUT "+base+"/labels/{lang}", "rename", s.putUnitLabel)
		api("DELETE "+base+"/labels/{lang}", "rename", s.deleteUnitLabel)
	}
}

// noDotItems answers 404 where the item of a unit's path is "." or "..",
// which is no item: the mux would answer a redirect to the path cleaned of
// it, which for ".." is a route of the unit itself.
func noDotItems(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// /api/v1/units/{id}/items/{item}/…
		if p := strings.Split(r.URL.EscapedPath(), "/"); len(p) > 6 && p[3] == "units" && p[5] == "items" && isDots(p[6]) {
			notFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isDots reports whether an escaped path segment is "." or "..", written
// with "%2e" or not.
func isDots(segment string) bool {
	s, err := url.PathUnescape(segment)
	return err == nil && (s == "." || s == "..")
}

// labelledUnit is the store, and the unit and the item a label route names,
// where the caller sees the unit; any other answers as one that is not
// there.
func (s *Server) labelledUnit(r *http.Request) (*store.Store, store.Unit, string, error) {
	st, err := s.labelStore()
	if err != nil {
		return nil, store.Unit{}, "", err
	}
	id := r.PathValue("id")
	u, ok, err := st.UnitByUUID(r.Context(), id)
	if err != nil {
		return nil, store.Unit{}, "", fail(http.StatusInternalServerError, "%v", err)
	}
	if ok {
		if ok, err = s.unitVisible(r.Context(), s.newUnitViewer(principalOf(r)), u); err != nil {
			return nil, store.Unit{}, "", fail(http.StatusInternalServerError, "%v", err)
		}
	}
	if !ok {
		return nil, store.Unit{}, "", refuse(http.StatusNotFound, codeUnitUnknown, units.Cut(id, units.MaxEcho))
	}
	auditTarget(r, "unit:"+u.UUID)
	item, ok := units.ItemOfWire(r.PathValue("item"))
	if !ok {
		return nil, store.Unit{}, "", refuse(http.StatusBadRequest, codeUnitItemEncoding, units.Cut(r.PathValue("item"), units.MaxEcho))
	}
	return st, u, item, nil
}

// unitLabelFail maps the store's errors of a unit's label to a refusal.
func unitLabelFail(err error, r *http.Request) error {
	switch {
	case errors.Is(err, store.ErrBadLabel):
		return refuse(http.StatusBadRequest, codeLabelBad, store.MaxLabel)
	case errors.Is(err, store.ErrNoUnitItem):
		return refuse(http.StatusBadRequest, codeUnitItemUnknown, units.Cut(r.PathValue("item"), units.MaxEcho))
	case errors.Is(err, store.ErrNoUnit):
		return refuse(http.StatusNotFound, codeUnitUnknown, units.Cut(r.PathValue("id"), units.MaxEcho))
	}
	return fail(http.StatusInternalServerError, "%v", err)
}

// unitLabelChanged is what follows a label of the unit u that changed: the
// label sets read the labels again, and then the units' stream sends u to
// each subscriber who sees it, named in that one's language.
func (s *Server) unitLabelChanged(ctx context.Context, u store.Unit) {
	labelsChanged() // first: the streams name u as they are told of it
	s.unitChanged(ctx, u.UUID)
}

// auditUnitLabel tells the request's change line the label of an item of
// the unit u that changed, from and to, "" for none; a label that stays
// writes no line.
func auditUnitLabel(r *http.Request, u store.Unit, item, lang, from, to string) {
	auditUnit(r, u.ID)
	if from == to {
		auditUnchanged(r)
		return
	}
	subject := unitSummary(u, item)
	subject["lang"] = languageName(lang)
	auditSubject(r, subject)
	auditChange(r, "label", from, to)
}

// getUnitLabels handles GET …/labels of a unit and of an item of it:
// {"labels": {"default": "…", "de": "…"}}, only the languages that have one.
func (s *Server) getUnitLabels(w http.ResponseWriter, r *http.Request) error {
	st, u, item, err := s.labelledUnit(r)
	if err != nil {
		return err
	}
	labels, err := st.UnitLabels(r.Context(), u.ID, item)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"labels": labelsAnswer(labels)})
	return nil
}

// putUnitLabel handles PUT …/labels/{lang} with {"label": "…"}: the label of
// the unit, or of the item of its description, set in the language.
func (s *Server) putUnitLabel(w http.ResponseWriter, r *http.Request) error {
	st, u, item, err := s.labelledUnit(r)
	if err != nil {
		return err
	}
	lang, err := labelLanguage(r)
	if err != nil {
		return err
	}
	body, err := unitBody(w, r)
	if err != nil {
		return err
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	var req struct {
		Label *string `json:"label"`
	}
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if req.Label == nil {
		return fail(http.StatusBadRequest, "body must be {\"label\": \"…\"}")
	}
	// an option's item in the one wire form of the option it names: a field's
	// key may hold ":", so that another split could store the same text
	if wire := r.PathValue("item"); strings.HasPrefix(wire, units.ItemOption) && !u.Description.HasWireOption(wire) {
		return refuse(http.StatusBadRequest, codeUnitItemUnknown, units.Cut(wire, units.MaxEcho))
	}
	stored, before, err := st.SetUnitLabel(r.Context(), u.ID, item, lang, *req.Label, byOf(r))
	if err != nil {
		return unitLabelFail(err, r)
	}
	auditUnitLabel(r, u, item, lang, before, stored)
	if stored != before {
		s.unitLabelChanged(r.Context(), u)
	}
	writeJSON(w, http.StatusOK, map[string]any{"language": languageName(lang), "label": stored})
	return nil
}

// deleteUnitLabel handles DELETE …/labels/{lang}: the label removed, also
// one of an item that has left the description; one that was not set is no
// error.
func (s *Server) deleteUnitLabel(w http.ResponseWriter, r *http.Request) error {
	st, u, item, err := s.labelledUnit(r)
	if err != nil {
		return err
	}
	lang, err := labelLanguage(r)
	if err != nil {
		return err
	}
	before, err := st.DeleteUnitLabel(r.Context(), u.ID, item, lang, byOf(r))
	if err != nil {
		return unitLabelFail(err, r)
	}
	auditUnitLabel(r, u, item, lang, before, "")
	if before != "" {
		s.unitLabelChanged(r.Context(), u)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
