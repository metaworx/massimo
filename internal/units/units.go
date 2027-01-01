// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package units is the model of a heating unit that an integration
// provides (AP HeatSource v1.3, "Design"): the description its source
// sends, with fields, options, actions and the source's labels per
// language, the validation and bounds of that description, and the check
// of a state's values against it. It knows nothing of HTTP or of the
// store.
package units

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The types of a field and of an action's parameter.
const (
	TypeEnum   = "enum"
	TypeNumber = "number"
	TypeBool   = "bool"
	TypeText   = "text"
	TypeDate   = "date"
)

var types = []string{TypeEnum, TypeNumber, TypeBool, TypeText, TypeDate}

// The roles a field may have, each at most once in a description.
const (
	RoleMode        = "mode"
	RoleActivity    = "activity"
	RoleState       = "state"
	RoleFault       = "fault"
	RoleFaultText   = "fault_text"
	RoleConnection  = "connection"
	RoleOutsideTemp = "outside_temp"
	RoleRoomTemp    = "room_temp"
	RoleRoomTarget  = "room_target"
	RoleDHWTemp     = "dhw_temp"
)

var roles = []string{RoleMode, RoleActivity, RoleState, RoleFault, RoleFaultText, RoleConnection, RoleOutsideTemp, RoleRoomTemp, RoleRoomTarget, RoleDHWTemp}

// The bounds of a description and of a state.
const (
	MaxDescription = 64 << 10 // bytes of a description as sent
	MaxKey         = 128      // bytes of a source key and of every key inside a description
	MaxFields      = 200
	MaxOptions     = 50 // of a field or a parameter
	MaxActions     = 20
	MaxParams      = 10  // of an action
	MaxText        = 256 // bytes of a source label, a unit of measure, an option's value and a text value
	MaxEcho        = 64  // bytes of a refused text that a refusal repeats
	MaxUnits       = 32  // units of one integration
	// MaxDeletedUnits is how many deleted units of one integration are kept
	// for their log lines alone, those no command names (D33-A).
	MaxDeletedUnits = 32
)

// langTag is the shape of the description's own language tag.
var langTag = regexp.MustCompile(`^[A-Za-z0-9-]{1,35}$`)

// dateLayout is the form of a date value.
const dateLayout = "2006-01-02"

// ErrInvalid is a description, a key or a state value that the model
// refuses; the error that wraps it says why.
var ErrInvalid = errors.New("units: invalid")

// Labels are a source's labels of one item by language.
type Labels map[string]string

// Option is one value of an enum.
type Option struct {
	Value  string `json:"value"`
	Labels Labels `json:"labels,omitempty"`
}

// Value is what a field and an action's parameter share: a key, a type and
// what bounds its values.
type Value struct {
	Key     string   `json:"key"`
	Type    string   `json:"type"`
	Unit    string   `json:"unit,omitempty"` // a unit of measure, such as °C
	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
	Step    *float64 `json:"step,omitempty"`
	Options []Option `json:"options,omitempty"`
	Labels  Labels   `json:"labels,omitempty"`
}

// Field is a value of a unit that its state reports.
type Field struct {
	Value
	Role     string `json:"role,omitempty"`
	Group    string `json:"group,omitempty"`
	Writable bool   `json:"writable,omitempty"`
}

// Group gathers fields under one heading.
type Group struct {
	Key    string `json:"key"`
	Labels Labels `json:"labels,omitempty"`
}

// Action is a call a unit takes, with its parameters.
type Action struct {
	Key     string  `json:"key"`
	Labels  Labels  `json:"labels,omitempty"`
	Confirm bool    `json:"confirm,omitempty"` // ask the user before it runs
	Params  []Value `json:"params,omitempty"`
}

// Description is what a source says of its unit.
type Description struct {
	Kind    string   `json:"kind"`
	Lang    string   `json:"lang"` // the description's own language
	Labels  Labels   `json:"labels,omitempty"`
	Groups  []Group  `json:"groups,omitempty"`
	Fields  []Field  `json:"fields,omitempty"`
	Actions []Action `json:"actions,omitempty"`
}

// invalid is ErrInvalid with why.
func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

// Cut is s where it has at most n bytes, else its first whole characters
// within n bytes and "…": what a refusal repeats of a text it refuses.
func Cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}

// ValidKey reports whether s is a key: 1 to MaxKey bytes of a to z, 0 to 9,
// "_", ".", ":" and "-", but not "." or "..", which a path cannot name.
func ValidKey(s string) bool {
	if s == "" || s == "." || s == ".." || len(s) > MaxKey {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' && c != '.' && c != ':' && c != '-' {
			return false
		}
	}
	return true
}

// Parse reads and checks a description. Labels in a language that is not
// one of languages are dropped, and so are members the model does not know.
func Parse(data []byte, languages []string) (Description, error) {
	if len(data) > MaxDescription {
		return Description{}, invalid("a description of %d bytes, at most %d", len(data), MaxDescription)
	}
	var d Description
	if err := json.Unmarshal(data, &d); err != nil {
		return Description{}, invalid("not a description: %s", Cut(err.Error(), 4*MaxEcho))
	}
	d.keepLanguages(languages)
	if err := d.check(); err != nil {
		return Description{}, err
	}
	return d, nil
}

// keepLanguages drops the labels in any other language.
func (d *Description) keepLanguages(languages []string) {
	keep := func(l Labels) {
		for lang := range l {
			if !slices.Contains(languages, lang) {
				delete(l, lang)
			}
		}
	}
	options := func(os []Option) {
		for _, o := range os {
			keep(o.Labels)
		}
	}
	keep(d.Labels)
	for _, g := range d.Groups {
		keep(g.Labels)
	}
	for _, f := range d.Fields {
		keep(f.Labels)
		options(f.Options)
	}
	for _, a := range d.Actions {
		keep(a.Labels)
		for _, p := range a.Params {
			keep(p.Labels)
			options(p.Options)
		}
	}
}

func (d Description) check() error {
	if !ValidKey(d.Kind) {
		return invalid("kind %q is no key", Cut(d.Kind, MaxEcho))
	}
	if !langTag.MatchString(d.Lang) {
		return invalid("lang: a language tag of 1 to 35 letters, digits and \"-\"")
	}
	if err := checkLabels("the unit", d.Labels); err != nil {
		return err
	}
	groups := map[string]bool{}
	for _, g := range d.Groups {
		if err := checkKey("group", g.Key, groups); err != nil {
			return err
		}
		if err := checkLabels("group "+g.Key, g.Labels); err != nil {
			return err
		}
	}
	if len(d.Fields) > MaxFields {
		return invalid("%d fields, at most %d", len(d.Fields), MaxFields)
	}
	fields, roled := map[string]bool{}, map[string]bool{}
	for _, f := range d.Fields {
		if err := checkKey("field", f.Key, fields); err != nil {
			return err
		}
		if err := f.Value.check("field " + f.Key); err != nil {
			return err
		}
		if f.Group != "" && !groups[f.Group] {
			return invalid("field %s: no group %q", f.Key, Cut(f.Group, MaxEcho))
		}
		if f.Role == "" {
			continue
		}
		if !slices.Contains(roles, f.Role) {
			return invalid("field %s: no role %q", f.Key, Cut(f.Role, MaxEcho))
		}
		if roled[f.Role] {
			return invalid("the role %s twice", f.Role)
		}
		roled[f.Role] = true
	}
	if len(d.Actions) > MaxActions {
		return invalid("%d actions, at most %d", len(d.Actions), MaxActions)
	}
	actions := map[string]bool{}
	for _, a := range d.Actions {
		if err := checkKey("action", a.Key, actions); err != nil {
			return err
		}
		if err := checkLabels("action "+a.Key, a.Labels); err != nil {
			return err
		}
		if len(a.Params) > MaxParams {
			return invalid("action %s: %d parameters, at most %d", a.Key, len(a.Params), MaxParams)
		}
		params := map[string]bool{}
		for _, p := range a.Params {
			if err := checkKey("parameter of "+a.Key, p.Key, params); err != nil {
				return err
			}
			if err := p.check("parameter " + a.Key + "/" + p.Key); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkKey checks a key of one kind of item and that it is the only one.
func checkKey(what, key string, seen map[string]bool) error {
	if !ValidKey(key) {
		return invalid("%s %q is no key", what, Cut(key, MaxEcho))
	}
	if seen[key] {
		return invalid("%s %s twice", what, Cut(key, MaxEcho))
	}
	seen[key] = true
	return nil
}

func checkLabels(what string, l Labels) error {
	for lang, label := range l {
		if len(label) > MaxText {
			return invalid("%s: the %s label has %d bytes, at most %d", what, lang, len(label), MaxText)
		}
		if !plain(label) {
			return invalid("%s: the %s label holds a control or format character", what, lang)
		}
	}
	return nil
}

// zeroWidthJoiner, U+200D, joins emoji into one (a woman and a laptop):
// the one format character a label keeps. A variation selector (U+FE0F)
// is a mark, not a format character, and passes as well.
const zeroWidthJoiner rune = 0x200d

// RefusedInLabel reports whether a label may not hold r: a control
// character (an escape, NUL, U+009B), or a format character but the
// zero-width joiner (a bidirectional override, a zero-width space), which
// would show the reader another text than the label is. A source's labels
// here and a server backup's labels are both held to it.
func RefusedInLabel(r rune) bool {
	return r != zeroWidthJoiner && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r))
}

// plain reports whether s holds no character that a label may not hold.
func plain(s string) bool { return strings.IndexFunc(s, RefusedInLabel) < 0 }

func (v Value) check(what string) error {
	if !slices.Contains(types, v.Type) {
		return invalid("%s: no type %q", what, Cut(v.Type, MaxEcho))
	}
	if err := checkLabels(what, v.Labels); err != nil {
		return err
	}
	if len(v.Unit) > MaxText {
		return invalid("%s: a unit of measure of %d bytes, at most %d", what, len(v.Unit), MaxText)
	}
	if !plain(v.Unit) {
		return invalid("%s: a unit of measure with a control or format character", what)
	}
	if v.Type != TypeNumber && (v.Min != nil || v.Max != nil || v.Step != nil) {
		return invalid("%s: min, max and step are a number's", what)
	}
	if v.Min != nil && v.Max != nil && *v.Min > *v.Max {
		return invalid("%s: min above max", what)
	}
	if v.Step != nil && *v.Step <= 0 {
		return invalid("%s: a step above 0", what)
	}
	switch {
	case v.Type != TypeEnum && len(v.Options) > 0:
		return invalid("%s: options are an enum's", what)
	case v.Type == TypeEnum && len(v.Options) == 0:
		return invalid("%s: an enum without options", what)
	case len(v.Options) > MaxOptions:
		return invalid("%s: %d options, at most %d", what, len(v.Options), MaxOptions)
	}
	seen := map[string]bool{}
	for _, o := range v.Options {
		if o.Value == "" || len(o.Value) > MaxText {
			return invalid("%s: an option's value has 1 to %d bytes", what, MaxText)
		}
		if !plain(o.Value) {
			return invalid("%s: an option's value with a control or format character", what)
		}
		if seen[o.Value] {
			return invalid("%s: the option %q twice", what, Cut(o.Value, MaxEcho))
		}
		seen[o.Value] = true
		if err := checkLabels(what, o.Labels); err != nil {
			return err
		}
	}
	return nil
}

// Allows checks that x, a value as encoding/json reads it, is of v's type:
// for an enum one of its options, for a text at most MaxText bytes, for a
// date YYYY-MM-DD. It does not check min, max and step, which bound what may
// be set and not what a source may report.
func (v Value) Allows(x any) error {
	switch v.Type {
	case TypeNumber:
		if _, ok := x.(float64); ok {
			return nil
		}
	case TypeBool:
		if _, ok := x.(bool); ok {
			return nil
		}
	case TypeText:
		if s, ok := x.(string); ok && len(s) <= MaxText {
			return nil
		}
	case TypeDate:
		if s, ok := x.(string); ok {
			if _, err := time.Parse(dateLayout, s); err == nil {
				return nil
			}
		}
	case TypeEnum:
		if s, ok := x.(string); ok && slices.ContainsFunc(v.Options, func(o Option) bool { return o.Value == s }) {
			return nil
		}
	}
	return invalid("%s: a value that is no %s of it", v.Key, v.Type)
}

// Field returns the field of the key.
func (d Description) Field(key string) (Field, bool) {
	i := slices.IndexFunc(d.Fields, func(f Field) bool { return f.Key == key })
	if i < 0 {
		return Field{}, false
	}
	return d.Fields[i], true
}

// CheckValues checks the values of a state patch: every key names a field of
// the description, and its value is one the field Allows.
func (d Description) CheckValues(values map[string]any) error {
	for key, x := range values {
		f, ok := d.Field(key)
		if !ok {
			return invalid("no field %q", Cut(key, MaxEcho))
		}
		if err := f.Allows(x); err != nil {
			return err
		}
	}
	return nil
}
