// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package units

import (
	"encoding/base64"
	"strings"
	"unicode/utf8"
)

// The items of a unit that an owner may name (AP HeatSource v1.3,
// Block 7): the unit itself, "", and "group:<key>", "field:<key>",
// "option:<field>:<value>" and "action:<key>".

// The items' forms.
const (
	ItemGroup  = "group:"
	ItemField  = "field:"
	ItemOption = "option:"
	ItemAction = "action:"
)

// OptionItem is the item of an option of a field.
func OptionItem(field, value string) string { return ItemOption + field + ":" + value }

// In a path an option's value, the source's text, is base64url (RFC 4648,
// section 5, without padding) of its UTF-8 bytes (AP HeatSource v1.3,
// D28-A), so that nothing on the way, a reverse proxy among them, finds a
// "/" or ".." to decode or resolve. The other items are their keys
// (ValidKey), which need no encoding. The store keeps the items plain.

// WireOptionItem is OptionItem as a path holds it.
func WireOptionItem(field, value string) string {
	return OptionItem(field, base64.RawURLEncoding.EncodeToString([]byte(value)))
}

// ItemOfWire is the item a path's segment names. false for an option's item
// with no value after its field, or one that is not the one base64url form
// of UTF-8; any other text is returned as it is. A field's key may hold ":",
// the encoded value none, so the value follows the last.
func ItemOfWire(wire string) (string, bool) {
	rest, ok := strings.CutPrefix(wire, ItemOption)
	if !ok {
		return wire, true
	}
	i := strings.LastIndexByte(rest, ':')
	if i < 0 {
		return "", false
	}
	value, err := base64.RawURLEncoding.DecodeString(rest[i+1:])
	// encoding back refuses what the decoder passes over: line breaks and
	// bits left in the last character
	if err != nil || base64.RawURLEncoding.EncodeToString(value) != rest[i+1:] || !utf8.Valid(value) {
		return "", false
	}
	return OptionItem(rest[:i], string(value)), true
}

// HasWireOption reports whether wire is WireOptionItem of a field of d and
// one of its options. One stored item may be read from two wire forms (the
// field "a" with "b:c", the field "a:b" with "c"); this holds for that of
// an option there is.
func (d Description) HasWireOption(wire string) bool {
	for _, f := range d.Fields {
		for _, o := range f.Options {
			if WireOptionItem(f.Key, o.Value) == wire {
				return true
			}
		}
	}
	return false
}

// Items are the items of d, each with how many parts of d have it. A key may
// hold ":", so two options can have one item (field "a:b" with the value
// "c", field "a" with "b:c"): such an item names neither, and a count above
// 1 says so.
func (d Description) Items() map[string]int {
	out := map[string]int{"": 1}
	for _, g := range d.Groups {
		out[ItemGroup+g.Key]++
	}
	for _, f := range d.Fields {
		out[ItemField+f.Key]++
		for _, o := range f.Options {
			out[OptionItem(f.Key, o.Value)]++
		}
	}
	for _, a := range d.Actions {
		out[ItemAction+a.Key]++
	}
	return out
}
