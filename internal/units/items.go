// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package units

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
