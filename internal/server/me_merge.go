// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The merge of PATCH /api/v1/me/preferences/{key}: a browser
// sends what it changed, so that it does not put back what another one
// stored meanwhile (docs/api-v1.md, "Preferences"). It is a JSON merge
// patch (RFC 7396). The list of the key schemes has no names a merge
// patch could reach, so there a patch may give schemes as an object by
// name.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
)

// schemesPrefKey is the preference of the user's colour schemes,
// {"format": "massimo-schemes/1", "schemes": [{"name": …}, …]}.
const schemesPrefKey = "schemes"

// mergePreference lays patch over old, nil where the key is not set.
func mergePreference(key string, old, patch []byte) ([]byte, error) {
	p, err := decodeJSON(patch)
	if err != nil {
		return nil, fmt.Errorf("bad body: %v", err)
	}
	var doc any
	if old != nil {
		if doc, err = decodeJSON(old); err != nil {
			doc = nil // not a document: replaced
		}
	}
	var out any
	po, _ := p.(map[string]any)
	if byName, ok := po["schemes"].(map[string]any); ok && key == schemesPrefKey {
		was, _ := doc.(map[string]any)
		list, _ := was["schemes"].([]any)
		if list, err = mergeByName(list, byName); err != nil {
			return nil, err
		}
		delete(po, "schemes")
		merged := mergePatch(doc, po).(map[string]any)
		merged["schemes"] = list
		out = merged
	} else {
		out = mergePatch(doc, p)
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(b.Bytes()), nil
}

// decodeJSON reads one JSON document, its numbers kept as written.
func decodeJSON(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("one JSON document only")
	}
	return v, nil
}

// mergePatch is RFC 7396's: a patch that is an object is laid over the
// target field by field, null removing one; any other replaces it.
func mergePatch(target, patch any) any {
	p, ok := patch.(map[string]any)
	if !ok {
		return patch
	}
	out, ok := target.(map[string]any)
	if !ok {
		out = map[string]any{}
	}
	for k, v := range p {
		if v == nil {
			delete(out, k)
		} else {
			out[k] = mergePatch(out[k], v)
		}
	}
	return out
}

// mergeByName changes a list of named objects: each name of byName is
// removed where its value is null, else its object takes the place of
// the one of that name, whole, or is added at the end.
func mergeByName(list []any, byName map[string]any) ([]any, error) {
	out := append([]any{}, list...)
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		entry := byName[name]
		named := func(e any) bool {
			o, _ := e.(map[string]any)
			return o != nil && o["name"] == name
		}
		if entry == nil {
			out = slices.DeleteFunc(out, named)
			continue
		}
		if !named(entry) {
			return nil, fmt.Errorf("schemes: %q is to be an object of that name, or null", name)
		}
		if i := slices.IndexFunc(out, named); i >= 0 {
			out[i] = entry
		} else {
			out = append(out, entry)
		}
	}
	return out, nil
}
