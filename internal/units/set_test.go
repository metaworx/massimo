// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package units

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func num(min, max, step float64) Value {
	return Value{Key: "t", Type: TypeNumber, Min: &min, Max: &max, Step: &step}
}

// A set value is held to the type, the options, the bounds, the step and
// the text's characters; the refusal names why and not the value.
func TestCheckSet(t *testing.T) {
	t.Parallel()
	enum := Value{Key: "mode", Type: TypeEnum, Options: []Option{{Value: "Off"}, {Value: "On"}}}
	text := Value{Key: "name", Type: TypeText}
	date := Value{Key: "until", Type: TypeDate}
	flag := Value{Key: "on", Type: TypeBool}
	half := 0.5
	stepOnly := Value{Key: "s", Type: TypeNumber, Step: &half}
	for name, c := range map[string]struct {
		v    Value
		x    any
		want string // the reason, "" for accepted
	}{
		"bool":                  {flag, true, ""},
		"bool as text":          {flag, "true", ReasonType},
		"nil":                   {flag, nil, ReasonType},
		"enum":                  {enum, "On", ""},
		"enum unknown":          {enum, "secret-value", ReasonOption},
		"enum number":           {enum, 1.0, ReasonType},
		"text":                  {text, "Küche 1", ""},
		"text empty":            {text, "", ""},
		"text newline":          {text, "a\nb", ReasonControl},
		"text escape":           {text, "a\x1b[1m", ReasonControl},
		"text c1":               {text, "a\u009bb", ReasonControl},
		"text override":         {text, "a\u202eb", ReasonControl},
		"text zero-width":       {text, "a\u200bb", ReasonControl},
		"text line separator":   {text, "a\u2028b", ReasonControl},
		"text paragraph end":    {text, "a\u2029b", ReasonControl},
		"text joined":           {text, "👩\u200d🔧", ""},
		"text too long":         {text, strings.Repeat("x", MaxText+1), ReasonType},
		"date":                  {date, "2026-12-29", ""},
		"date impossible":       {date, "2026-02-30", ReasonType},
		"date with time":        {date, "2026-12-29T00:00:00Z", ReasonType},
		"number as text":        {num(5, 30, 0.5), "20", ReasonType},
		"at min":                {num(5, 30, 0.5), 5.0, ""},
		"at max":                {num(5, 30, 0.5), 30.0, ""},
		"below min":             {num(5, 30, 0.5), 4.5, ReasonMin},
		"above max":             {num(5, 30, 0.5), 30.5, ReasonMax},
		"off the step":          {num(5, 30, 0.5), 20.3, ReasonStep},
		"tenths":                {num(5, 30, 0.1), 20.3, ""},
		"tenths summed":         {num(0, 30, 0.1), 0.1 + 0.2, ""},
		"tenths, off":           {num(5, 30, 0.1), 20.35, ReasonStep},
		"step from min":         {num(5.2, 30, 0.5), 6.7, ""},
		"step from min, off":    {num(5.2, 30, 0.5), 6.5, ReasonStep},
		"step from 0":           {stepOnly, -1.5, ""},
		"step from 0, off":      {stepOnly, 1.25, ReasonStep},
		"no bounds":             {Value{Key: "n", Type: TypeNumber}, -1e300, ""},
		"infinite":              {Value{Key: "n", Type: TypeNumber}, math.Inf(1), ReasonType},
		"not a number":          {Value{Key: "n", Type: TypeNumber}, math.NaN(), ReasonType},
		"a quotient overflowed": {Value{Key: "n", Type: TypeNumber, Step: ptr(1e-300)}, 1e300, ReasonStep},
	} {
		err := c.v.CheckSet(c.x)
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		var ve *ValueError
		if !errors.As(err, &ve) || !errors.Is(err, ErrInvalid) || ve.Reason != c.want || ve.Key != c.v.Key {
			t.Errorf("%s: %v, want the reason %s", name, err, c.want)
		}
		if strings.Contains(err.Error(), "secret-value") {
			t.Errorf("%s: the value is repeated: %v", name, err)
		}
	}
}

func ptr(f float64) *float64 { return &f }

// A write names a writable field of the description; an action takes every
// parameter it describes and no other.
func TestCheckSetAndActionOfADescription(t *testing.T) {
	t.Parallel()
	d := Description{
		Fields: []Field{
			{Value: Value{Key: "target", Type: TypeNumber}, Writable: true},
			{Value: Value{Key: "fault", Type: TypeBool}},
		},
		Actions: []Action{
			{Key: "boost", Params: []Value{num(1, 60, 1), {Key: "on", Type: TypeBool}}},
			{Key: "ack"},
		},
	}
	for name, c := range map[string]struct {
		err  error
		want error
	}{
		"set":          {d.CheckSet("target", 20.0), nil},
		"no field":     {d.CheckSet("other", 20.0), ErrNoField},
		"not writable": {d.CheckSet("fault", true), ErrNotWritable},
		"set type":     {d.CheckSet("target", "20"), ErrInvalid},
		"no action":    {d.CheckAction("other", nil), ErrNoAction},
		"no params":    {d.CheckAction("ack", nil), nil},
		"empty params": {d.CheckAction("ack", map[string]any{}), nil},
		"params":       {d.CheckAction("boost", map[string]any{"t": 5.0, "on": false}), nil},
	} {
		if !errors.Is(c.err, c.want) || c.want == nil && c.err != nil {
			t.Errorf("%s: %v, want %v", name, c.err, c.want)
		}
	}
	for name, c := range map[string]struct {
		params map[string]any
		key    string
		reason string
	}{
		"missing":     {map[string]any{"t": 5.0}, "on", ReasonMissing},
		"unknown":     {map[string]any{"t": 5.0, "on": true, "secret-name": 1.0}, "", ReasonUnknown},
		"bad value":   {map[string]any{"t": 99.0, "on": true}, "t", ReasonMax},
		"given null":  {map[string]any{"t": nil, "on": true}, "t", ReasonType},
		"params: nil": {nil, "t", ReasonMissing},
	} {
		err := d.CheckAction("boost", c.params)
		var ve *ValueError
		if !errors.As(err, &ve) || ve.Key != c.key || ve.Reason != c.reason || strings.Contains(err.Error(), "secret-name") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
