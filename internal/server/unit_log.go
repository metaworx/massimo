// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's lines of heating units (AP HeatSource v1.3, Block 5): their
// kinds, the builders of each, and who reads them.
//
// Every unit line is a server line (no Cube) with the unit's row id, the
// visibility audit and a kind of its own (unitLogKinds), so that it is
// known as a unit's also once the unit's row is pruned and the id is gone.
// Who reads one is decided by the unit, not by the visibility (D31-A,
// D32-A): a caller that sees the unit (unitVisible), and, where the unit is
// unknown, a holder of audit who does not come through an integration. The
// store filters the pages (store.UnitRows); the streams judge each line as
// they write it (unitLineFor). A line holds the unit's and the item's names
// as they were written, and a reader is told them as they are now
// (nameUnitLine).

import (
	"context"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/units"
)

// unitLogKinds are the kinds of which every line is a unit's (eventKinds
// lists them too).
var unitLogKinds = []string{"unit_acknowledged", "unit_refused", "unit_unanswered", "unit_late", "unit_cancelled", "unit_mode",
	"unit_label", "unit_label_remove", "unit_describe", "unit_delete", "unit_change", "unit_settled"}

// unitAlertKinds are those of unitLogKinds that are written at warn or
// error, which the alerts read beside the store's level of the open rows
// (alertLevel).
var unitAlertKinds = []string{"unit_unanswered"}

// isUnitLine reports whether an event is a line of a heating unit.
func isUnitLine(ev event) bool { return ev.unitID != 0 || slices.Contains(unitLogKinds, ev.Kind) }

// newUnitLine is a line of the unit of the row id (0 for one whose row is
// gone), now, by the user (0 for none) and, where that is another, the real
// user.
func newUnitLine(kind string, unitID int64, source string, userID, realUserID int64, summary map[string]any) event {
	return event{Kind: kind, Source: source, Level: "info", Time: time.Now(), unitID: unitID, audit: true,
		userID: userID, realUserID: realUserID, Summary: summary}
}

// logUnitLine keeps a unit's line in the store and sends it to the
// streams, which judge it for each subscriber.
func (s *Server) logUnitLine(ev event) {
	ev.settle()
	if st := s.opts.Store; st != nil {
		st.AddEvent(storedEvent(0, ev))
	}
	s.sendUnitLine(ev)
}

// sendUnitLine sends a unit's line to the process log and to every Cube's
// streams, without keeping it. A Cube without a row in the store does not
// keep it in its ring either, where logServer's lines go: that ring is the
// log of one Cube that never connected, and the units' lines are in GET
// /api/v1/log.
func (s *Server) sendUnitLine(ev event) {
	ev.settle()
	ev.server = true
	s.nameUser(context.Background(), &ev)
	eventLine(s.opts.Logger, "", ev)
	s.publishCopies(s.runtimes(), ev, 0)
}

// unitSummary is what every line of a unit says of it: its uuid and name,
// and, where item is not "", the item and its name. The names are those of
// the source's labels as the line is written; a reader is told the ones of
// then (nameUnitLine).
func unitSummary(u store.Unit, item string) map[string]any {
	sum := map[string]any{"unit": u.UUID, "name": unitName(nil, u)}
	if item != "" {
		sum["item"], sum["item_name"] = item, unitItemName(nil, u, item)
	}
	return sum
}

// unitName is a unit's name in ls's language; with a nil ls, by the source's
// labels in the description's language.
func unitName(ls *labelSet, u store.Unit) string {
	d := u.Description
	name := ls.source(d.Labels, d.Lang, u.SourceKey)
	if d.Items()[""] == 1 {
		return ls.unit(u.ID, "", name)
	}
	return name
}

// unitItemName is the name of an item of a unit ("field:<key>",
// "action:<key>", "group:<key>" or "option:<field>:<value>"), as viewUnit
// names it; the key, or for an option the value, for one the description
// does not have.
func unitItemName(ls *labelSet, u store.Unit, item string) string {
	d := u.Description
	name := func(labels units.Labels, raw string) string {
		n := ls.source(labels, d.Lang, raw)
		if d.Items()[item] == 1 {
			return ls.unit(u.ID, item, n)
		}
		return n
	}
	if key, ok := strings.CutPrefix(item, units.ItemField); ok {
		if f, ok := d.Field(key); ok {
			return name(f.Labels, key)
		}
		return key
	}
	if key, ok := strings.CutPrefix(item, units.ItemAction); ok {
		for _, a := range d.Actions {
			if a.Key == key {
				return name(a.Labels, key)
			}
		}
		return key
	}
	if key, ok := strings.CutPrefix(item, units.ItemGroup); ok {
		for _, g := range d.Groups {
			if g.Key == key {
				return name(g.Labels, key)
			}
		}
		return key
	}
	for _, f := range d.Fields {
		for _, o := range f.Options {
			if units.OptionItem(f.Key, o.Value) == item {
				return name(o.Labels, o.Value)
			}
		}
	}
	return strings.TrimPrefix(item, units.ItemOption)
}

// nameUnitValues sets in the summary, for its value, from and to, the name
// of each that is an option of the item's field.
func nameUnitValues(ls *labelSet, u store.Unit, sum map[string]any) {
	item, _ := sum["item"].(string)
	key, ok := strings.CutPrefix(item, units.ItemField)
	if !ok {
		return
	}
	f, _ := u.Description.Field(key)
	for _, k := range []string{"value", "from", "to"} {
		value, text := sum[k].(string)
		if !text {
			continue
		}
		for _, o := range f.Options {
			if o.Value == value {
				sum[k+"_name"] = unitItemName(ls, u, units.OptionItem(key, value))
			}
		}
	}
}

// nameUnitLine names a unit's line as the reader of ls is told it now: the
// unit's, the item's and the options' names. A unit whose row is gone, or
// whose description does not read, leaves the line the names it was written
// with. known holds the units already read, nil where none are kept.
func (s *Server) nameUnitLine(ctx context.Context, ls *labelSet, ev *event, known map[int64]*store.Unit) {
	if ev.unitID == 0 || ls == nil || s.opts.Store == nil || ev.Summary == nil {
		return
	}
	u, read := known[ev.unitID]
	if !read {
		got, ok, err := s.opts.Store.HistoryUnit(ctx, ev.unitID)
		if err != nil {
			s.log.Warn("api: a unit of a log line not read", "error", err)
		}
		if ok && err == nil {
			u = &got
		}
		if known != nil {
			known[ev.unitID] = u
		}
	}
	// A description that does not read is empty, and names nothing.
	if u == nil || u.Description.Kind == "" {
		return
	}
	sum := maps.Clone(ev.Summary)
	sum["name"] = unitName(ls, *u)
	if item, _ := sum["item"].(string); item != "" {
		sum["item_name"] = unitItemName(ls, *u, item)
		nameUnitValues(ls, *u, sum)
	}
	ev.Summary = sum
}

// unitRows are the rows of heating units p reads of the log
// (store.EventQuery.Units).
func (s *Server) unitRows(ctx context.Context, st *store.Store, p *principal) (*store.UnitRows, error) {
	rows := &store.UnitRows{Kinds: unitLogKinds}
	if p == nil || p.scoped() {
		return rows, nil
	}
	list, err := st.HistoryUnits(ctx, 0)
	if err != nil {
		return nil, err
	}
	v := s.newUnitViewer(p)
	for _, u := range list {
		visible, err := s.unitVisible(ctx, v, u)
		if err != nil {
			return nil, err
		}
		if visible {
			rows.Visible = append(rows.Visible, u.ID)
		}
	}
	caller, err := v.callerIntegration(ctx)
	if err != nil {
		return nil, err
	}
	rows.Unknown = p.has("audit") && caller == nil
	return rows, nil
}

// auditUnits are the units whose audit rows p is listed
// (store.AuditListSeen, D38-A): nil, every row, for a caller that does not
// come through an integration; else those it sees, the deleted ones still
// kept among them, so that no row of an unknown unit, a pruned one, is
// listed.
func (s *Server) auditUnits(ctx context.Context, st *store.Store, p *principal) (*store.AuditUnits, error) {
	v := s.newUnitViewer(p)
	caller, err := v.callerIntegration(ctx)
	if err != nil || caller == nil {
		return nil, err
	}
	list, err := st.HistoryUnits(ctx, 0)
	if err != nil {
		return nil, err
	}
	seen := &store.AuditUnits{}
	for _, u := range list {
		visible, err := s.unitVisible(ctx, v, u)
		if err != nil {
			return nil, err
		}
		if visible {
			seen.Visible = append(seen.Visible, u.UUID)
		}
	}
	return seen, nil
}

// unitLineFor is a unit's line as a stream writes it to p's subscriber, and
// whether it does. It is asked as each line is written, outside the
// runtime's lock, and reads the caller, the unit and its source as they are
// now, so that a line of a unit just hidden from the caller (its source's
// units_to_integrations switched off, its integration removed, units.read
// taken) is not written, live or in a replay.
func (s *Server) unitLineFor(r *http.Request, p *principal, ls *labelSet, ev event) (event, bool) {
	st := s.opts.Store
	q, ok := s.streamAdmitted(r, p)
	if st == nil || !ok {
		return ev, false
	}
	rows, err := s.unitRows(r.Context(), st, q)
	visible, unknown := false, ev.unitID == 0
	if err == nil && ev.unitID != 0 {
		if visible = slices.Contains(rows.Visible, ev.unitID); !visible {
			var list []store.Unit
			list, err = st.HistoryUnits(r.Context(), 0)
			unknown = !slices.ContainsFunc(list, func(u store.Unit) bool { return u.ID == ev.unitID })
		}
	}
	if err != nil {
		logFailed(r.Context(), s.log, slog.LevelError, "event stream: a unit's line not judged, left out", err)
		return ev, false
	}
	if !visible && !(unknown && rows.Unknown) {
		return ev, false
	}
	s.nameUnitLine(r.Context(), ls, &ev, nil)
	return ev, true
}

// The results of a unit's command, a line's summary.result. "ok" is that of
// an acknowledged command and of a late confirmation, which settle the
// alert of an unanswered one.
const (
	unitResultOK        = "ok"
	unitResultRefused   = "refused"   // by the source, with its error
	unitResultTimeout   = "timeout"   // no answer in time: an alert
	unitResultLost      = "lost"      // never delivered, or its answer lost: an alert
	unitResultCancelled = "cancelled" // ended by the server, with a reason
	unitResultLate      = "late"      // confirmed after its end
)

// maxUnitError bounds a source's error text, in runes.
const maxUnitError = 200

// cleanUnitError is a source's error text as the command row, the log and
// the alert keep it: its control and format characters as spaces, at most
// maxUnitError runes.
func cleanUnitError(text string) string {
	out := []rune{}
	for _, r := range strings.ToValidUTF8(text, "") {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			r = ' '
		}
		if out = append(out, r); len(out) == maxUnitError {
			break
		}
	}
	return strings.TrimSpace(string(out))
}

// unitCommandLine is a unit's command as its line says it.
type unitCommandLine struct {
	Unit store.Unit
	Item string // units.ItemField+key or units.ItemAction+key
	// Value is what a set wrote, Params what an action was given.
	Value  any
	Params map[string]any
	// Command is the command's id; UserID and RealUserID its author's.
	Command, UserID, RealUserID int64
}

// logUnitCommand writes the line of a unit's command that ended with result
// (unitResult…): detail is the source's error for unitResultRefused and the
// reason's code (unit_deleted, integration_disabled, restart) for
// unitResultCancelled, "" otherwise. A timeout or a lost delivery is the
// alert (D36-C); unitResultLate is a successful confirmation after that,
// which settles it.
func (s *Server) logUnitCommand(c unitCommandLine, result, detail string) {
	s.logUnitLine(c.line(result, detail))
}

// line is the event of logUnitCommand.
func (c unitCommandLine) line(result, detail string) event {
	sum := unitSummary(c.Unit, c.Item)
	sum["result"] = result
	if c.Value != nil {
		sum["value"] = c.Value
		nameUnitValues(nil, c.Unit, sum)
	}
	if len(c.Params) > 0 {
		sum["params"] = c.Params
	}
	id, by, real := c.Unit.ID, c.UserID, c.RealUserID
	var ev event
	switch result {
	case unitResultOK:
		ev = newUnitLine("unit_acknowledged", id, "queue", by, real, sum)
	case unitResultRefused:
		if text := cleanUnitError(detail); text != "" {
			sum["error"] = text
		}
		ev = newUnitLine("unit_refused", id, "queue", by, real, sum)
	case unitResultTimeout, unitResultLost:
		ev = newUnitLine("unit_unanswered", id, "queue", by, real, sum)
		ev.Level = "warn"
	case unitResultLate:
		sum["result"] = unitResultOK
		ev = newUnitLine("unit_late", id, "queue", by, real, sum)
	default:
		sum["reason"] = detail
		ev = newUnitLine("unit_cancelled", id, "queue", by, real, sum)
	}
	ev.Command = c.Command
	return ev
}

// sameUnitItem: a later command of the same unit and item (the settle rule
// of unit_unanswered).
func sameUnitItem(alert, later *event) bool {
	return summaryText(alert, "unit") != "" && summaryText(later, "unit") == summaryText(alert, "unit") &&
		summaryText(later, "item") == summaryText(alert, "item")
}

// logUnitMode writes the line of a change of the unit's operating mode, by
// the user of its source, within the bound on the source's lines
// (unit_limit.go).
func (s *Server) logUnitMode(u store.Unit, mode store.ModeChange, userID int64) {
	sum := unitSummary(u, units.ItemField+mode.Key)
	if mode.From != nil {
		sum["from"] = mode.From
	}
	if mode.To != nil { // nil where the source took the value back
		sum["to"] = mode.To
	}
	nameUnitValues(nil, u, sum)
	s.boundUnitLine(unitLineKey{u.IntegrationID, u.SourceKey}, slotMode, func(leftOut int) {
		s.logUnitLine(leftOutLine(newUnitLine("unit_mode", u.ID, "system", userID, userID, sum), leftOut))
	})
}

// leftOutLine is the line saying how many of its kind were left out before
// it, none for 0.
func leftOutLine(ev event, leftOut int) event {
	if leftOut > 0 {
		ev.Summary = maps.Clone(ev.Summary)
		ev.Summary["left_out"] = leftOut
	}
	return ev
}

// logUnitChange writes the change line of a request that changed a unit
// (logChange): its labels and its description. Any other change of a unit is
// unit_change, a unit's line all the same.
func (s *Server) logUnitChange(a *auditInfo, summary map[string]any) {
	// a lost unit taken out of an apartment may have no row left: a line of no
	// unit would be read by every holder of read, so the audit alone has it
	if a.unit == 0 && strings.HasPrefix(a.action, "apartment.") {
		return
	}
	maps.Copy(summary, a.subject)
	delete(summary, "subject")
	var userID, realUserID int64
	if a.p.named() {
		userID, realUserID = a.p.user.ID, a.p.realUserID()
	}
	var ev event
	switch a.action {
	case "unit.label":
		ev = newUnitLine("unit_label", a.unit, "config", userID, realUserID, summary)
	case "unit.label_remove":
		ev = newUnitLine("unit_label_remove", a.unit, "config", userID, realUserID, summary)
	case "unit.describe":
		ev = newUnitLine("unit_describe", a.unit, "config", userID, realUserID, summary)
	default:
		ev = newUnitLine("unit_change", a.unit, "config", userID, realUserID, summary)
	}
	ev.Time, ev.Command = a.started, a.commandID
	// a description put is the source's to repeat, and bounded
	if a.action != "unit.describe" || a.unitKey == (unitLineKey{}) {
		s.logUnitLine(ev)
		return
	}
	held := false
	s.boundUnitLine(a.unitKey, slotUnit, func(leftOut int) {
		line := leftOutLine(ev, leftOut)
		if held {
			line.Time = time.Now()
		}
		s.logUnitLine(line)
	})
	held = true
}

// unitDeleteLine is the line of a unit's delete, which the store writes
// with it (Store.DeleteUnit).
func unitDeleteLine(u store.Unit, userID, realUserID int64) event {
	ev := newUnitLine("unit_delete", u.ID, "config", userID, realUserID, unitSummary(u, ""))
	ev.settle()
	return ev
}

// unitSettledLine is the line of a person's settle of a unit's alert, of the
// alert's line: its unit's, as the alert's is.
func unitSettledLine(alert *event, userID, realUserID int64) event {
	sum := map[string]any{"line": alert.ID, "kind": alert.Kind}
	for _, k := range []string{"unit", "name", "item", "item_name"} {
		if v, ok := alert.Summary[k]; ok {
			sum[k] = v
		}
	}
	return newUnitLine("unit_settled", alert.unitID, "system", userID, realUserID, sum)
}
