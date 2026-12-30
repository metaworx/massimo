// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package units

// What a user may set (AP HeatSource v1.3, Block 5): Value.Allows says
// what a source may report, and the checks here add what bounds a write,
// min, max, step and no control or format character in a text. A refusal names the
// field or parameter and why, never the value.

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"unicode"
)

// What a description does not offer to a write. Each is beside ErrInvalid,
// not beneath it: the server answers each with a status of its own.
var (
	ErrNoField     = errors.New("units: no such field")
	ErrNotWritable = errors.New("units: the field is not writable")
	ErrNoAction    = errors.New("units: no such action")
)

// Why a set value or a parameter is refused (ValueError.Reason).
const (
	ReasonType    = "type"    // not of the type, or a text or date that is no such
	ReasonOption  = "option"  // none of the enum's options
	ReasonMin     = "min"     // below the minimum
	ReasonMax     = "max"     // above the maximum
	ReasonStep    = "step"    // not on the step
	ReasonControl = "control" // a text with a control or format character
	ReasonMissing = "missing" // a parameter of the action not given
	ReasonUnknown = "unknown" // a parameter the action does not have
)

// ValueError is a set value or an action's parameter that is refused. It
// is an ErrInvalid.
type ValueError struct {
	// Key is the field's or the parameter's; "" for ReasonUnknown, whose
	// name is the caller's text.
	Key    string
	Reason string
}

func (e *ValueError) Error() string {
	if e.Key == "" {
		return fmt.Sprintf("%v: a parameter: %s", ErrInvalid, e.Reason)
	}
	return fmt.Sprintf("%v: %s: %s", ErrInvalid, e.Key, e.Reason)
}

// Unwrap makes a ValueError an ErrInvalid.
func (e *ValueError) Unwrap() error { return ErrInvalid }

// stepTolerance is how far from a step's grid a value may lie, in steps: a
// decimal step such as 0.1 is no exact binary number, so that the quotient
// of a value on the grid misses a whole number by a little.
const stepTolerance = 1e-6

// CheckSet checks that x, a value as encoding/json reads it, may be set
// for v: it Allows x; a number is finite, within min and max, both
// included, and, where v has a step, a whole number of steps from min, or
// from 0 where v has no min, to within a millionth of a step; a text holds
// no character that a label may not hold (RefusedInLabel) and no line or
// paragraph separator. The error is a *ValueError.
func (v Value) CheckSet(x any) error {
	refuse := func(reason string) error { return &ValueError{Key: v.Key, Reason: reason} }
	if v.Allows(x) != nil {
		if _, ok := x.(string); ok && v.Type == TypeEnum {
			return refuse(ReasonOption)
		}
		return refuse(ReasonType)
	}
	switch v.Type {
	case TypeText:
		if strings.IndexFunc(x.(string), refusedInText) >= 0 {
			return refuse(ReasonControl)
		}
	case TypeNumber:
		n := x.(float64)
		switch {
		case math.IsNaN(n) || math.IsInf(n, 0):
			return refuse(ReasonType)
		case v.Min != nil && n < *v.Min:
			return refuse(ReasonMin)
		case v.Max != nil && n > *v.Max:
			return refuse(ReasonMax)
		}
		if v.Step != nil {
			base := 0.0
			if v.Min != nil {
				base = *v.Min
			}
			q := (n - base) / *v.Step
			// Not ">": a quotient that overflows gives NaN, and is refused.
			if !(math.Abs(q-math.Round(q)) <= stepTolerance) {
				return refuse(ReasonStep)
			}
		}
	}
	return nil
}

// refusedInText reports whether a text to be set may not hold r: what a
// label may not (RefusedInLabel), and a line or paragraph separator.
func refusedInText(r rune) bool { return RefusedInLabel(r) || unicode.In(r, unicode.Zl, unicode.Zp) }

// Action returns the action of the key.
func (d Description) Action(key string) (Action, bool) {
	i := slices.IndexFunc(d.Actions, func(a Action) bool { return a.Key == key })
	if i < 0 {
		return Action{}, false
	}
	return d.Actions[i], true
}

// CheckSet checks a write of x to the field key: ErrNoField, ErrNotWritable,
// or a *ValueError (Value.CheckSet).
func (d Description) CheckSet(key string, x any) error {
	f, ok := d.Field(key)
	switch {
	case !ok:
		return ErrNoField
	case !f.Writable:
		return ErrNotWritable
	}
	return f.Value.CheckSet(x)
}

// CheckAction checks a call of the action key with params: ErrNoAction, or
// a *ValueError of Action.CheckParams.
func (d Description) CheckAction(key string, params map[string]any) error {
	a, ok := d.Action(key)
	if !ok {
		return ErrNoAction
	}
	return a.CheckParams(params)
}

// CheckParams checks an action's parameters: none that a does not describe,
// every one it describes given, each as Value.CheckSet says. The error is a
// *ValueError, the first of the unknown ones, then of the parameters in the
// description's order.
func (a Action) CheckParams(params map[string]any) error {
	for _, key := range slices.Sorted(maps.Keys(params)) {
		if !slices.ContainsFunc(a.Params, func(p Value) bool { return p.Key == key }) {
			return &ValueError{Reason: ReasonUnknown}
		}
	}
	for _, p := range a.Params {
		x, ok := params[p.Key]
		if !ok {
			return &ValueError{Key: p.Key, Reason: ReasonMissing}
		}
		if err := p.CheckSet(x); err != nil {
			return err
		}
	}
	return nil
}
