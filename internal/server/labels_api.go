// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The label routes (AP Apartments v1.4, Block 5; docs/api-v1.md, "Labels"):
// for a room, a device, an apartment and a role, GET …/labels lists its
// labels by language, PUT …/labels/{lang} sets one and DELETE …/labels/{lang}
// removes one. {lang} is one of the six UI languages or default, the label
// that stands where no language is asked for or none has a label. The
// routes need the capability of the target's own rename: rename for a room
// and a device, apartments, roles. Nothing goes to the Cube: a label is a
// name the server keeps.

import (
	"errors"
	"net/http"
	"strings"

	"go.metaworx.ch/massimo/internal/store"
)

// defaultLabel is how the API spells the empty language.
const defaultLabel = "default"

// labelTarget is what a label route names: the kind and the row of its
// target, and how its audit row names it.
type labelTarget struct {
	kind    store.LabelKind
	id      int64
	target  string
	subject map[string]any
	// gone is the refusal where the target has gone since it was found.
	gone error
}

// labelLanguage is the language {lang} of a path, "" for default.
func labelLanguage(r *http.Request) (string, error) {
	lang := strings.ToLower(r.PathValue("lang"))
	if lang == defaultLabel {
		return "", nil
	}
	if lang == "" || !store.ValidLabelLanguage(lang) {
		return "", refuse(http.StatusBadRequest, codeLabelLanguageBad, r.PathValue("lang"))
	}
	return lang, nil
}

// languageName is a label's language in the API: default for none.
func languageName(lang string) string {
	if lang == "" {
		return defaultLabel
	}
	return lang
}

// labelStore is the store a label route reads and writes.
func (s *Server) labelStore() (*store.Store, error) {
	if s.opts.Store == nil {
		return nil, refuse(http.StatusServiceUnavailable, codeLabelsNoStore)
	}
	return s.opts.Store, nil
}

// roomLabelTarget is the room a path names, by its Cube's number.
func (s *Server) roomLabelTarget(r *http.Request) (labelTarget, error) {
	rt, err := s.cube(r)
	if err != nil {
		return labelTarget{}, err
	}
	room, _, err := s.visibleRoom(rt, r)
	if err != nil {
		return labelTarget{}, err
	}
	id := rt.roomRowID(room.ID)
	if id == 0 {
		return labelTarget{}, refuse(http.StatusNotFound, codeRoomUnknown, int(room.ID))
	}
	return labelTarget{kind: store.LabelRoom, id: id, target: "room:" + r.PathValue("id"),
		subject: map[string]any{"cube": rt.cubeSerial(), "room": int(room.ID), "name": room.Name},
		gone:    refuse(http.StatusNotFound, codeRoomUnknown, int(room.ID))}, nil
}

// deviceLabelTarget is the device a path names, by the life it has now.
// A room's virtual wall thermostat has no row and no labels of its own:
// its name is its room's, as a rename of it is refused.
func (s *Server) deviceLabelTarget(r *http.Request) (labelTarget, error) {
	rt, err := s.cube(r)
	if err != nil {
		return labelTarget{}, err
	}
	if _, ok := virtualOf(rt, r.PathValue("rf")); ok {
		return labelTarget{}, refuse(http.StatusNotFound, codeDeviceUnknown, r.PathValue("rf"))
	}
	rf, _, err := s.visibleDevice(rt, r)
	if err != nil {
		return labelTarget{}, err
	}
	life, ok := rt.deviceOf(rf.String())
	if !ok {
		return labelTarget{}, refuse(http.StatusNotFound, codeDeviceUnknown, rf.String())
	}
	return labelTarget{kind: store.LabelDevice, id: life.ID, target: s.deviceTarget(r.PathValue("sn"), r.PathValue("rf")),
		subject: map[string]any{"cube": rt.cubeSerial(), "device": rf.String(), "life": life.UUID, "serial": life.Serial},
		gone:    refuse(http.StatusNotFound, codeDeviceUnknown, rf.String())}, nil
}

// apartmentLabelTarget is the apartment a path names, by its key or uid.
func (s *Server) apartmentLabelTarget(r *http.Request) (labelTarget, error) {
	st, err := s.userStore()
	if err != nil {
		return labelTarget{}, err
	}
	ref := r.PathValue("id")
	a, ok, err := st.Apartment(r.Context(), ref)
	if err != nil {
		return labelTarget{}, userFail(err)
	}
	if !ok {
		return labelTarget{}, refuse(http.StatusNotFound, codeApartmentUnknown, ref)
	}
	return labelTarget{kind: store.LabelApartment, id: a.ID, target: "apartment:" + a.Key, subject: apartmentSubject(a),
		gone: refuse(http.StatusNotFound, codeApartmentUnknown, ref)}, nil
}

// roleLabelTarget is the role a path names, by its key; every role has
// labels, the owner's and the integration's too (D19-A).
func (s *Server) roleLabelTarget(r *http.Request) (labelTarget, error) {
	st, err := s.userStore()
	if err != nil {
		return labelTarget{}, err
	}
	ro, ok, err := st.Role(r.Context(), strings.ToLower(r.PathValue("key")))
	if err != nil {
		return labelTarget{}, userFail(err)
	}
	if !ok {
		return labelTarget{}, refuse(http.StatusNotFound, codeRoleNotFound)
	}
	return labelTarget{kind: store.LabelRole, id: ro.ID, target: "role:" + ro.Key, subject: map[string]any{"key": ro.Key, "uuid": ro.UUID},
		gone: refuse(http.StatusNotFound, codeRoleNotFound)}, nil
}

// getLabels handles GET …/labels: {"labels": {"default": "…", "de": "…"}},
// only the languages that have one.
func (s *Server) getLabels(target func(*http.Request) (labelTarget, error)) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		st, err := s.labelStore()
		if err != nil {
			return err
		}
		t, err := target(r)
		if err != nil {
			return err
		}
		labels, err := st.Labels(r.Context(), t.kind, t.id)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		writeJSON(w, http.StatusOK, map[string]any{"labels": labelsAnswer(labels)})
		return nil
	}
}

// labelsAnswer is a target's labels by their API language.
func labelsAnswer(labels map[string]string) map[string]string {
	out := make(map[string]string, len(labels))
	for lang, label := range labels {
		out[languageName(lang)] = label
	}
	return out
}

// putLabel handles PUT …/labels/{lang} with {"label": "…"}: the label set
// in the language, trimmed, 1 to store.MaxLabel bytes of text without
// control characters; one there is changed.
func (s *Server) putLabel(target func(*http.Request) (labelTarget, error)) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		st, err := s.labelStore()
		if err != nil {
			return err
		}
		lang, err := labelLanguage(r)
		if err != nil {
			return err
		}
		var req struct {
			Label *string `json:"label"`
		}
		if err := decodeBody(r, &req); err != nil {
			return err
		}
		if req.Label == nil {
			return fail(http.StatusBadRequest, "body must be {\"label\": \"…\"}")
		}
		t, err := target(r)
		if err != nil {
			return err
		}
		stored, before, err := st.SetLabel(r.Context(), t.kind, t.id, lang, *req.Label, byOf(r))
		labelsChanged()
		if err != nil {
			return labelFail(err, r, t)
		}
		s.labelAudit(r, t, lang, before, stored)
		s.log.Info("label set", "kind", string(t.kind), "target", t.target, "language", languageName(lang), "remote", s.clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"language": languageName(lang), "label": stored})
		return nil
	}
}

// deleteLabel handles DELETE …/labels/{lang}: the label removed; one that
// was not set is no error.
func (s *Server) deleteLabel(target func(*http.Request) (labelTarget, error)) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		st, err := s.labelStore()
		if err != nil {
			return err
		}
		lang, err := labelLanguage(r)
		if err != nil {
			return err
		}
		t, err := target(r)
		if err != nil {
			return err
		}
		before, err := st.DeleteLabel(r.Context(), t.kind, t.id, lang, byOf(r))
		labelsChanged()
		if err != nil {
			return labelFail(err, r, t)
		}
		s.labelAudit(r, t, lang, before, "") // the row names its target also where none was set
		if before != "" {
			s.log.Info("label removed", "kind", string(t.kind), "target", t.target, "language", languageName(lang), "remote", s.clientIP(r))
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return nil
	}
}

// labelAudit tells the request's audit row what was labelled and the
// change: label.<language>, from and to, "" for none.
func (s *Server) labelAudit(r *http.Request, t labelTarget, lang, from, to string) {
	auditTarget(r, t.target)
	auditSubject(r, t.subject)
	if from != to {
		auditChange(r, "label."+languageName(lang), from, to)
	}
}

// labelFail maps the store's errors of the labels to a refusal.
func labelFail(err error, r *http.Request, t labelTarget) error {
	switch {
	case errors.Is(err, store.ErrBadLabel):
		return refuse(http.StatusBadRequest, codeLabelBad, store.MaxLabel)
	case errors.Is(err, store.ErrBadLabelLanguage):
		return refuse(http.StatusBadRequest, codeLabelLanguageBad, r.PathValue("lang"))
	case errors.Is(err, store.ErrNoLabelTarget):
		return t.gone
	}
	return fail(http.StatusInternalServerError, "%v", err)
}
