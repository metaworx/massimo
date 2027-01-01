// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's unsettled problems (AP LogAlerts v1.0): GET
// /api/v1/log/alerts answers the warnings and errors of every Cube's log
// and the server's that nothing has settled yet, so that the web UI's log
// button can show the worst of them. Whether one is settled is on its row
// in the store, set as the line that settles it is written, by the rules
// below (settler.go; AP AlertsStored; docs/store.md section 9 (d), "The
// open alerts"): the list reads the open rows, a page at a time, however
// old they are, until the log's prune takes them: by their age all but
// those of the kinds a person settles without byAge. A warning or an
// error is settled by its counterpart, a later event that says the
// condition is over, of the same Cube, or of the server for the server's
// own lines: a disconnect by the next connect, also one the link held.
// settleRules lists them, and a hold, a lockout and a settings run settle
// by themselves once they end. A kind without a counterpart or an end is
// settled by a person (AP OpenAlerts, D10-B): POST
// /api/v1/log/alerts/{id}/settle writes a settled line into the alert's
// log, naming the line and the person, which settles it for everyone; so
// are a failed command and an unconfirmed write (D15-A) and a wall
// thermostat's mode reset (D16-A), whose counterpart may never come, by
// whichever comes first; any other kind something else settles is not
// settled by hand (D12-A). A failed sign-in is settled by a person alone,
// and no later sign-in settles it, since whoever signs in need not be who
// failed (AP FailedSignIns v1.0, D1-C): by a holder of users any name's,
// by a holder of guests that of a guest it reaches, and by the person of
// the name, since the account was made (D11-A). Who may settle it by
// users or guests has it among the alerts also without audit (D9-A); a
// person's own are in GET /api/v1/me (D5-B). Its settled line is the
// audit's, as its own line is, and settles the row whoever reads it, so
// that a settle holds for everyone (D10-A). A reset of a user's second
// factor (second_factor_reset) is the audit's line too, but a person with
// audit alone settles it, and neither the user's own new factor nor users
// nor guests do. A call through an integration settles no reset, the user
// the line names never their own, and while auth.reset_settle_by_other is
// on a reset that a user made is settled by an owner alone, or by a caller
// that is no user of the store (factorResetSettles; AP SecondFactor v1.20,
// Block 32; D59-A of AP Dropdowns). A person's mark of an alert seen hides it
// from that person alone, unless the alerts are asked for with the
// marked ones (seen=true), every open alert and whether it is seen
// (D2-B), each with its line on request (lines=true, D4-A). A device's
// communication error and link error are in the log at info, in its
// state's changes: each is an alert at warn while the device has the
// flag, at the line that set it, a communication error with the type of
// the most severe radiogram that failed while it stayed set. A battery is
// an alert by the server's level, not by the Cube's flag, which flickers
// under the valve motor's load (internal/battery): its battery event at
// warn once the level is low, settled by the next that has it ok; a weak
// level's event is at info, no alert.

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/http"
	"slices"
	"strconv"
	"time"

	"go.metaworx.ch/massimo/internal/battery"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

const (
	// maxAlertPage is the most alerts of the log's an answer lists, its
	// page where none is asked for, and the rows read at a time.
	maxAlertPage = store.MaxEventsPage
	// alertPageReads is how many times an answer reads so many rows for
	// its page: where the reader sees few of them, such as a holder of
	// guests in a flood of failed sign-ins, the page ends there, and the
	// next goes on (next_before), so that no question reads the whole log.
	alertPageReads = 10
	// flagScan is how many of a device's newest states are searched for
	// the line that set a flag.
	flagScan = 200
	// alertsPendingRetry is the Retry-After, in seconds, of a settle while
	// the alerts are pending.
	alertsPendingRetry = 5
)

// settleRule says how a warning or an error of a kind is settled.
type settleRule struct {
	// by are the kinds that settle it: a later event of one of them, of
	// the same Cube (or the server's, for the server's own), below warn
	// but with any.
	by []string
	// when, where set, says of such a later event alone whether it can
	// settle any: its state, its outcome. It is asked first, so that the
	// store reads no alert for a line that settles none (alertSettler).
	when func(later *event) bool
	// match, where set, says whether an event that can settles this one:
	// the same command, the same user.
	match func(alert, later *event) bool
	// ends, where set, is when it settles by itself.
	ends func(alert *event) time.Time
	// any lets a later event of by settle it whatever its level, so that
	// the newest of them is the alert.
	any bool
	// hand lets a person settle it as well (bySettle), where its
	// counterpart may never come: whichever comes first settles it.
	hand bool
	// device says that match asks for the alert's own device, whose rows
	// alone the store then reads.
	device bool
	// byAge has the log's prune take it by its age though it is open: of a
	// kind that a person settles and that whoever reaches the server or its
	// proxy can have written, any number of times (D9-A), a proxy client's
	// commands among them (D13-A). The prune spares the others a person
	// settles.
	byAge bool
}

// settleRules are the kinds the server writes at warn or error, with
// what settles each; one with neither by nor ends, or missing, is
// settled by a person (bySettle), as proxy_discarded,
// proxy_delete_refused, proxy_reset_refused and proxy_command_refused
// are, which say what was refused once, and those of namedKinds, by who may (signInRights), and one with hand by a
// person too, beside its counterpart. TestSettleRulesKnowTheirKinds
// holds them to eventKinds.
var settleRules = map[string]settleRule{
	// the Cube's connection lost, or held while the link was down
	"disconnected": {by: []string{"connected"}},
	// a command retried, failed or dropped: the same command key
	// acknowledged for the same device later, or a person, since a
	// command may never be sent again (D15-A); of a proxy client's, which
	// are counted, also the next one written or counted, so that the newest
	// line and its count are the alert (AP AlertsStored, D15-B)
	"command": {by: []string{"command"}, when: commandSettles, match: commandSettled, device: true, hand: true, byAge: true, any: true},
	// a heating unit's command without an answer (unit_log.go; AP
	// HeatSource v1.3, D36-C): a later success of the same unit and item,
	// its own late confirmation among them, or a person
	"unit_unanswered": {by: []string{"unit_acknowledged", "unit_late"}, when: says("result", "ok"), match: sameUnitItem, hand: true, byAge: true},
	// the radio held for the duty cycle or the memory slots, till then
	"hold": {ends: holdEnds},
	// the Cube's memory slots short or full for an hour: the next slots
	// event, a step to full or back to short, or the reading that has
	// them free again (slots.go)
	"slots": {by: []string{"slots"}, any: true},
	// the Cube's clock more than 5 minutes off the server's at a
	// greeting: the next cube_clock event, the greeting that has it within
	// (cube_clock.go)
	"cube_clock": {by: []string{"cube_clock"}, any: true},
	// a device's clock off by clock_warn or clock_error at its switch
	// points: the same device's next clock event, at ok, or at the other
	// level, which is the alert then (device_clock.go)
	"clock": {by: []string{"clock"}, match: ofSameDevice, device: true, any: true},
	// a C line and the metadata, or the members of a room, that differ:
	// the check that finds them agree again (congruence.go)
	"mismatch": {by: []string{"mismatch"}, when: says("state", "cleared"), match: sameMismatch},
	// an automatic backup failed: the next one taken
	"backup": {by: []string{"backup"}},
	// a settings run that ended with failures: said once in the log, no
	// alert (AP HouseSettings v1.5)
	"config_run": {ends: func(line *event) time.Time { return line.Time }},
	// a restore failed: the next one done
	"restore_done": {by: []string{"restore_done"}},
	// a server backup, or its copy to a target, that failed and is not
	// retried: a later success of its step on the same target
	// (serverbackups.go)
	"server_backup": {by: []string{"server_backup"}, when: says("outcome", "ok"), match: serverBackupSettles},
	// mail failing or the outbox paused: mail going out again, or a person,
	// since mail switched off never does (mail_outbox.go)
	"mail": {by: []string{"mail"}, match: sameMailAlert, hand: true},
	// the proxy refused a client while the Cube was not yet connected
	"proxy_refused": {by: []string{"connected", "proxy_connected"}},
	// the proxy saw the original software's pairing go wrong
	"proxy_warning":        {by: []string{"pairing_ended", "pairing_started", "proxy_pairing"}, match: pairingSettles},
	"proxy_discarded":      {byAge: true},
	"proxy_delete_refused": {byAge: true},
	// a client's factory reset not passed on: until a person settles it,
	// or its age
	"proxy_reset_refused": {byAge: true},
	// a client's command to radio address 000000, not passed on (AP
	// AlertsStored, D16-B): the same
	"proxy_command_refused": {byAge: true},
	// what an open server left to its first regular user, said once
	// (opensetup.go): until a person settles it
	"open_setup": {},
	// the key file not in the server's backups (keyfile.go): the line
	// that says the warning settled, by a start with the option or by a
	// holder of backup.server; a person's settle of the alert alone does
	// not settle it
	"key_file": {by: []string{"key_file_ok"}},
	// the server's time zone, UTC or a fixed offset or any name that names
	// no place: a change to a named zone, or a holder of settings by hand
	// (timezone.go; AP Apartments v1.4, D51-E)
	"time_zone": {by: []string{"time_zone_ok"}, hand: true},
	// a proxy that listens while an apartment has a user (proxy_alert.go;
	// AP Apartments v1.4, Block 8): the settled line the server writes once
	// either ends, or a holder of settings by hand
	"proxy_apartments": {},
	// a room's members that disagree, or a re-send of its state that
	// failed: its members agreeing again; a member that does not follow
	// its week programme: the member following it again, or out of auto
	// (drift.go)
	"disagree": {by: []string{"disagree"}, when: says("outcome", "agree"), match: sameRoom},
	"drift":    {by: []string{"drift"}, when: says("outcome", "follows", "left_auto"), match: ofSameDevice, device: true},
	// a failed sign-in: a person's settle alone, of who may settle it
	// (signInRights), and no later sign-in of the name (AP FailedSignIns
	// v1.0, D1-C)
	"login_failed": {byAge: true},
	// a reset of a user's second factor: a person's settle, of a holder of
	// audit (factorResetSettles; AP SecondFactor v1.20, Block 32); the
	// user's setting a factor up settles nothing; however old, it stays
	// till then
	"second_factor_reset": {},
	// a password set by a mailed link: an owner's settle (AP Mail v1.0,
	// Block 10, D26-A)
	"password_reset": {},
	// everybody's sessions, passwords or keys ended on the command line
	// (invalidate.go of cmd/massimo) or by an owner's button
	// (invalidate_api.go): a person's settle
	"invalidated": {},
	// the maintenance mode on at a start: the line that says it went off,
	// or the next start's, which is the alert then
	"maintenance": {by: []string{"maintenance"}, any: true},
	// the server's own: an update failed or rolled back, the log's file
	// not rotated, an address locked out, a restart, a reboot or an
	// update not started; a settings file read again whose
	// value the next start refuses, or that does not parse or is there
	// but cannot be read, or with a note on its lines: the file read
	// again, a change or none, a warning too, whose line holds all that
	// its read found, so that the newest is the alert (AP
	// StartConfiguration, D11-A), or a start, which took the values, and
	// writes its own notes after it (systemlog.go)
	"update_result": {by: []string{"update_result"}},
	"log_rotated":   {by: []string{"log_rotated"}},
	"settings_read": {by: []string{"settings_read", "server_started"}, any: true},
	"locked_out":    {ends: lockoutEnds},
	"restart":       {by: []string{"server_started"}},
	"reboot":        {by: []string{"server_started"}},
	"update":        {by: []string{"update", "server_started"}},
	// a device's communication error back after its automatic reset, or
	// a flag set for a day (errorwatch.go): the same flag of the same
	// device clear again
	"error_watch": {by: []string{"error_watch"}, when: says("what", watchClear), match: sameFlag, device: true},
	// a room setpoint its members did not show in time, its re-send not
	// shown either or failed: a later re-send to the same room that every
	// member shows (resend.go); every write's warning by a person too,
	// since only a room setpoint is sent again and its re-send may never
	// come (D15-A)
	"unconfirmed": {by: []string{"unconfirmed"}, when: says("outcome", outcomeResendOK), match: resendSettles, hand: true, byAge: true},
	// a device's battery level low (battery.go): the same device's level
	// ok again, by new batteries marked or by the server's rules
	"battery": {by: []string{"battery"}, when: says("level", string(battery.OK)), match: ofSameDevice, device: true},
	// a wall thermostat back on another mode after a silence, as after
	// new batteries (wallreset.go): its room's members agreeing again,
	// as the room check finds once it found them differ (drift.go), or a
	// person, since a room put right before that check, or a line
	// without a room, has no agreement that settles it (D16-A)
	"wall_reset": {by: []string{"disagree"}, when: says("outcome", "agree"), match: wallAgreed, hand: true},
	// a replaced device back with a new life (devices.go, AP Apartments
	// v1.2, D24.5): the same device put into a room other than the
	// alert's, or removed from the Cube, by the room and device list's
	// change or its forget; or a person, where neither comes
	// Its line of a change names its devices in list_changes and none of its
	// own, so the rule is not of a device.
	"device_returned": {by: []string{"metadata", "device_forgotten"}, when: movesOrLeaves, match: returnSettles, any: true, hand: true},
}

// movesOrLeaves: a later line by which a device can have left the room it
// came back to: a forget, or a change of the list that takes a device out
// or puts one into a room.
func movesOrLeaves(later *event) bool {
	return later.Kind == "device_forgotten" || slices.ContainsFunc(later.ListChanges, func(c listChange) bool {
		return c.What == "device_left" || c.Room != 0 && (c.What == "device_moved" || c.What == "device_added")
	})
}

// returnSettles: a later line that puts the returned device into a room
// other than the alert's room (a move or a placement, the room and
// device list's device_moved or device_added), takes it out of the list
// (device_left), or forgets it (device_forgotten). A change into the
// alert's own room does not settle it.
func returnSettles(alert, later *event) bool {
	if later.Kind == "device_forgotten" {
		return later.Device == alert.Device
	}
	room := summaryText(alert, "room")
	for _, c := range later.ListChanges {
		if c.Device != alert.Device {
			continue
		}
		switch c.What {
		case "device_left":
			return true
		case "device_moved", "device_added":
			if c.Room != 0 && fmt.Sprint(c.Room) != room {
				return true
			}
		}
	}
	return false
}

// says is a rule's when: a later event whose summary has one of the
// values at key.
func says(key string, values ...string) func(later *event) bool {
	return func(later *event) bool { return slices.Contains(values, summaryText(later, key)) }
}

// canSettle reports whether a later event can settle an alert of the
// rule's kind at all, by the event alone.
func canSettle(rule settleRule, later *event) bool {
	return (belowWarn(later) || rule.any) && slices.Contains(rule.by, later.Kind) && (rule.when == nil || rule.when(later))
}

// ofSameDevice: a later event of the same device.
func ofSameDevice(alert, later *event) bool {
	return later.Device == alert.Device
}

// resendSettles: a later re-send of a setpoint to the same room, which
// every member shows.
func resendSettles(alert, later *event) bool {
	return summaryText(later, "target") == summaryText(alert, "target") &&
		summaryText(alert, "write") == writeSetpoint && summaryText(alert, "room") != ""
}

// deviceFlags are a device's state's flags that are alerts while set;
// the battery's flag is none, its level's events are (battery.go).
var deviceFlags = []string{"error", "link_error"}

// summaryText is a summary's value as text, "" for none.
func summaryText(ev *event, key string) string {
	v, ok := ev.Summary[key]
	if !ok || v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// summaryID is a summary's value as an event's id, 0 for none: a
// number, as the event was written or as the store gives it back, which
// summaryText would print in exponent form from a million up.
func summaryID(ev *event, key string) int64 {
	switch v := ev.Summary[key].(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		if v == math.Trunc(v) && v > 0 && v < 1<<53 {
			return int64(v)
		}
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
	}
	return 0
}

// bySettle reports whether a person settles a kind (D10-B, D12-A,
// D15-A, D16-A): its rule has hand, or neither by nor ends, or it has
// none.
func bySettle(kind string) bool {
	rule := settleRules[kind]
	return rule.hand || len(rule.by) == 0 && rule.ends == nil
}

// settledBy reports whether a later settled line settles an alert: one
// of the same Cube, or the server's for the server's own, whose line is
// the alert's id.
func settledBy(alert, later *event) bool {
	return (later.Kind == "settled" || later.Kind == "unit_settled") && later.ID > alert.ID && later.CubeSerial == alert.CubeSerial && summaryID(later, "line") == alert.ID
}

// commandSettles: a command acknowledged, or a proxy client's failed one,
// or a count of these.
func commandSettles(later *event) bool {
	return acknowledged(later) || countedCommand(later)
}

// commandSettled: a later command, acknowledged, settles the failed ones
// of its device and key, of no device those of its room (sameCommand); a
// proxy client's failed one, or a count of them, the proxy clients'
// alone, but for the line it counts more of. The line that counts further
// devices' and rooms' (rest) stands for none of them: only the next such
// line, or a person, settles it.
func commandSettled(alert, later *event) bool {
	if !sameCommand(alert, later) || (alert.Summary["rest"] == true) != (later.Summary["rest"] == true) {
		return false
	}
	return acknowledged(later) || countedCommand(alert) && summaryID(later, "like") != alert.ID
}

// acknowledged reports whether a command's line says the Cube took it.
func acknowledged(ev *event) bool {
	return belowWarn(ev) && summaryText(ev, "state") == "acknowledged"
}

// countedCommand reports whether a command's line at warn is a proxy
// client's, written or counting more (markProxyCommand).
func countedCommand(ev *event) bool {
	return !belowWarn(ev) && summaryText(ev, "asked") == setByProxy
}

// sameCommand: a command for the same device and key; without a device,
// as a room's command that was passed on, for the same room too. A
// device that has moved is still the same device. A proxy client's line
// names its room by the Cube's number (room in the summary), which holds
// where a row is missing; two rows that differ are two rooms. Where one of the two lines has no such number,
// as a person's command or a line from before it, they are of one room by
// the row (roomRow) or, of the ring, by the line's room, and only where
// that says which: no row and no number is no room.
func sameCommand(alert, later *event) bool {
	if later.Device != alert.Device || summaryText(later, "key") != summaryText(alert, "key") {
		return false
	}
	if later.Device != "" {
		return true
	}
	of, by := summaryText(alert, "room"), summaryText(later, "room")
	if of != "" && by != "" {
		// A new room may take a deleted one's number, not its row.
		return of == by && (alert.roomRow == 0 || later.roomRow == 0 || alert.roomRow == later.roomRow)
	}
	known := later.roomRow != 0 || later.room != 0
	return later.roomRow == alert.roomRow && later.room == alert.room && (known || of == by)
}

// pairingSettles: a pairing not stopped settles at its end, one not
// started at the next start.
func pairingSettles(alert, later *event) bool {
	switch summaryText(alert, "what") {
	case "pairing_not_stopped":
		return later.Kind == "pairing_ended"
	case "pairing_not_started":
		return later.Kind == "pairing_started" || later.Kind == "proxy_pairing"
	}
	return false
}

// sameFlag: a later error_watch, a clear, of the same device's same flag.
func sameFlag(alert, later *event) bool {
	return later.Device == alert.Device && summaryText(later, "flag") == summaryText(alert, "flag")
}

// holdEnds is when a hold ends: the duty cycle's reset, or the wait for
// the memory slots.
func holdEnds(ev *event) time.Time {
	if t, err := time.Parse(time.RFC3339, summaryText(ev, "until")); err == nil {
		return t
	}
	if w, err := strconv.ParseFloat(summaryText(ev, "wait_s"), 64); err == nil {
		return ev.Time.Add(time.Duration(w * float64(time.Second)))
	}
	return ev.Time
}

// lockoutEnds is when an address's lockout ends.
func lockoutEnds(ev *event) time.Time {
	if d, err := time.ParseDuration(summaryText(ev, "for")); err == nil {
		return ev.Time.Add(d)
	}
	return ev.Time
}

// logAlert is an unsettled warning or error of the log: its line, and
// for a device's flag, which; for its communication error, the type of
// the most severe radiogram that failed while the flag stayed set, of
// two as severe the oldest (flagRadiogram).
type logAlert struct {
	ID              int64               `json:"id"`
	Kind            string              `json:"kind"`
	Level           string              `json:"level"`
	CubeSerial      string              `json:"cube_serial,omitempty"`
	Device          string              `json:"device,omitempty"`
	Serial          string              `json:"serial,omitempty"`
	Flag            string              `json:"flag,omitempty"`
	FailedRadiogram *cube.RadiogramType `json:"failed_radiogram,omitempty"`
	Time            time.Time           `json:"time"`
	// Seen, with seen=true, says whether the signed-in person marked it
	// seen; absent without.
	Seen *bool `json:"seen,omitempty"`
	// Settle says that a person settles it (settleLogAlert), and of a
	// failed sign-in that the reader may (signInRights); true or absent.
	// Never on the house's alerts and flags a scoped reader is listed
	// (D66-A).
	Settle bool `json:"settle,omitempty"`
	// Line, with lines=true, is its line as GET /api/v1/log lists it;
	// absent without.
	Line *event `json:"line,omitempty"`
	// line is its line, which Line shows on request.
	line *event
}

// logAlertsView is GET /api/v1/log/alerts' answer.
type logAlertsView struct {
	// Level is the worst of all the reader's open alerts, whatever the
	// page and the marks: error, warn, or "" for none; warn also where
	// older ones may be the reader's that no read reached (alertLevel).
	Level  string     `json:"level"`
	Alerts []logAlert `json:"alerts"` // newest first
	// More says that older ones follow, which before=NextBefore asks for.
	More       bool  `json:"more,omitempty"`
	NextBefore int64 `json:"next_before,omitempty"`
	// Pending says that the log's rows are being brought to the state the
	// alerts are read from, after an update or a restore: there are no
	// alerts to tell yet, not none (AP AlertsStored, D7-A).
	Pending bool `json:"pending,omitempty"`
}

// alertOf is the alert of a line; a line's own, not a device's flag,
// says whether a person settles it, which of a failed sign-in is then
// the reader's to say (logAlerts).
func alertOf(ev *event, level, flag string) logAlert {
	line := *ev
	return logAlert{ID: ev.ID, Kind: ev.Kind, Level: level, CubeSerial: ev.CubeSerial, Device: ev.Device, Serial: ev.Serial, Flag: flag, Time: ev.Time,
		Settle: flag == "" && bySettle(ev.Kind), line: &line}
}

// belowWarn reports whether an event is below warn, as a counterpart is.
func belowWarn(ev *event) bool {
	l, _ := store.ParseLevel(ev.Level) // an unknown name was said by eventLine
	return l < store.LevelWarn
}

// namedKinds are the kinds whose line names a user, in its summary's
// user, and is the audit's: a failed sign-in, and a reset of the user's
// second factor.
var namedKinds = []string{"login_failed", kindFactorReset}

// signInKinds are those of namedKinds that the user of that name may settle,
// as whoever manages that user may (signInRights), and is told of in GET
// /api/v1/me as an alert: a failed sign-in. A reset of the second factor is
// not among them: only a holder of audit settles it, whoever the user is
// (factorResetSettles; AP SecondFactor v1.20, Block 32, Dropdowns.D59-A),
// and the user's notice of it (factorResetsOf) settles nothing.
var signInKinds = []string{"login_failed"}

// ofName reports whether a kind is one of namedKinds.
func ofName(kind string) bool { return slices.Contains(namedKinds, kind) }

// factorResetSettles reports whether p may settle the finding of a reset of
// a user's second factor, the line: a holder of audit alone, never a call
// through an integration, whoever's reset it is and whatever byOther says
// (whoever made a reset could else settle it with the key of an integration
// they approved themselves), and never the user the line names (whoever made
// the reset could else sign in as them and settle it). With byOther (the
// setting auth.reset_settle_by_other, on by default) a reset that a user made,
// who is the line's user, is settled by an owner alone, who settles their own:
// whoever else could make a user, or keep the password of one, and have either
// of the two reset and the other settle (ANALYSIS ReviewThree, M3; it narrows
// D122-A). A reset from the command line has no user, and any holder of audit
// settles it. With byOther off the one who made it settles it too, with audit
// all the same (D122-A).
func factorResetSettles(p *principal, line *event, byOther bool) bool {
	switch {
	case !p.has("audit"), p.throughIntegration():
		return false
	case p.named() && signInName(line) == store.NormalName(p.user.Name):
		return false
	case !byOther || line.userID == 0 || !p.named():
		return true
	}
	return isOwner(p)
}

// storeCubes are the Cubes with a row in the store: each row's id with the
// Cube's S/N, and with its runtime.
func (s *Server) storeCubes() (map[int64]string, map[int64]*runtime) {
	cubes := map[int64]string{}
	rts := map[int64]*runtime{}
	for _, rt := range s.runtimes() {
		if id := rt.storeID.Load(); id != 0 {
			cubes[id], rts[id] = rt.cubeSerial(), rt
		}
	}
	return cubes, rts
}

// alertQuery is a request's page of the alerts.
type alertQuery struct {
	after  int64 // the alerts after this id alone
	before int64 // and before this one, 0 for the newest
	limit  int
	// seen are the marks whose alerts are left out, nil for none.
	seen *seenMarks
}

// alertPage is a page of the alerts, newest first: the log's, before next
// where older ones follow, and the devices' flags set now with the first.
type alertPage struct {
	alerts []logAlert
	level  string
	next   int64 // 0 at the end
}

// alertReader is who reads the alerts: the Cubes with a row in the store,
// and what the reader sees and may settle.
type alertReader struct {
	p      *principal
	cubes  map[int64]string
	rts    map[int64]*runtime
	rights signInRights
	audit  bool
	// named are the audit's kinds a reader without audit sees a line of
	// where it manages the name (signInRights.manages), read among the
	// others.
	named   []string
	byOther bool // auth.reset_settle_by_other
	// units are the rows of heating units the reader sees (unitRows).
	units *store.UnitRows
}

func (s *Server) alertReaderOf(ctx context.Context, st *store.Store, p *principal) (alertReader, error) {
	rd := alertReader{p: p, cubes: map[int64]string{}, rts: map[int64]*runtime{}, audit: p.has("audit"), byOther: st.ResetSettleByOther(ctx)}
	for _, rt := range s.runtimes() {
		if id := rt.storeID.Load(); id != 0 {
			rd.cubes[id], rd.rts[id] = rt.cubeSerial(), rt
		}
	}
	var err error
	if rd.rights, err = s.signInRightsOf(ctx, st, p); err != nil {
		return rd, err
	}
	if rd.units, err = s.unitRows(ctx, st, p); err != nil {
		return rd, fail(http.StatusInternalServerError, "%v", err)
	}
	if !rd.audit && (p.has("users") || p.has("guests")) {
		// A reset of a second factor is not among them (D128-A).
		rd.named = signInKinds
	}
	return rd, nil
}

// sees reports whether a line, of a row that is the audit's or not, is
// among the reader's alerts. A heating unit's line is one the store's page
// gave by rd.units, which judges it, whatever the row's visibility.
func (rd *alertReader) sees(line *event, audit bool) bool {
	return isUnitLine(*line) || !audit || rd.audit || slices.Contains(rd.named, line.Kind) && rd.rights.manages(line)
}

// alert is a line's alert as the reader has it: one of namedKinds has
// settle where the reader may settle it (signInRights, factorResetSettles).
func (s *Server) alertFor(ctx context.Context, st *store.Store, rd *alertReader, line *event) logAlert {
	a := alertOf(line, line.Level, "")
	switch a.Kind {
	case kindFactorReset:
		a.Settle = factorResetSettles(rd.p, a.line, rd.byOther)
	case "login_failed":
		a.Settle = rd.rights.may(a.line)
	case "password_reset":
		a.Settle = isOwner(rd.p)
	case "mail":
		switch summaryText(a.line, "state") {
		case mailStateRestored: // to settle it is to dismiss it
			a.Settle = isOwner(rd.p) && rd.p.has(capMail)
		case mailStateUntold: // the owner's to look at
			a.Settle = isOwner(rd.p) && rd.p.has(capMail)
		case mailStateNoticesOff, mailStateWaiting: // the switch ends it
			a.Settle = false
		}
	case kindTimeZone, kindProxyApartments:
		a.Settle = rd.p.has("settings") // the time zone and the proxy are the settings' to put right
	}
	return a
}

// logAlerts are a page of the log's unsettled warnings and errors as p
// reads them, of every Cube with a row in the store and of the server,
// audit's lines for a holder of audit only, but for those of signInKinds,
// which a holder of users or guests without audit sees where it may
// settle them by that right (AP FailedSignIns v1.0, D9-A), and the
// devices' flags set now with the first page, newest first; and the worst
// level of all of them. The store says which rows are open (settler.go),
// so that how much else was logged leaves none out; one that ends by its
// time is asked at the read. A Cube without a row keeps its lines in its
// ring, which the alerts leave out: a mark is kept in the store, by the
// store's ids; a Cube removed takes its row and so its alerts (D13). A
// scoped principal gets its own alone (scopedPage).
func (s *Server) logAlerts(ctx context.Context, st *store.Store, p *principal, q alertQuery) (alertPage, error) {
	if p.scoped() {
		return s.scopedPage(ctx, st, p, q)
	}
	var page alertPage
	rd, err := s.alertReaderOf(ctx, st, p)
	if err != nil {
		return page, err
	}
	if page, err = s.openPage(ctx, st, &rd, q); err != nil {
		return page, err
	}
	var flags []logAlert
	for _, id := range slices.Sorted(maps.Keys(rd.rts)) {
		set, err := s.flagAlerts(ctx, st, id, rd.rts[id])
		if err != nil {
			return page, err
		}
		flags = append(flags, set...)
	}
	if q.before == 0 {
		for _, a := range flags {
			if a.ID > q.after && (q.seen == nil || !q.seen.seen(a.ID)) {
				page.alerts = append(page.alerts, a)
			}
		}
		slices.SortStableFunc(page.alerts, func(a, b logAlert) int { return cmp.Compare(b.ID, a.ID) })
	}
	page.level, err = s.alertLevel(ctx, st, &rd, page.alerts, flags)
	return page, err
}

// openPage reads the log's part of a page of the alerts: the open rows of
// every Cube and of the server that the reader sees (openRun).
func (s *Server) openPage(ctx context.Context, st *store.Store, rd *alertReader, q alertQuery) (alertPage, error) {
	base := logQuery{audit: rd.audit, auditKinds: rd.named, units: rd.units}
	return s.openRun(ctx, st, rd.cubes, base, q, func(line *event, audit bool) (logAlert, bool) {
		if !rd.sees(line, audit) {
			return logAlert{}, false
		}
		return s.alertFor(ctx, st, rd, line), true
	})
}

// openRun reads the open rows that base asks for, of the Cubes of cubes
// and, without windows, the server's, newest first, a store's page at a
// time, until one more alert than q's page holds is found, the rows end,
// or alertPageReads is reached; take says which lines are alerts.
func (s *Server) openRun(ctx context.Context, st *store.Store, cubes map[int64]string, base logQuery, q alertQuery, take func(line *event, audit bool) (logAlert, bool)) (alertPage, error) {
	var page alertPage
	now := time.Now()
	after := q.after
	if q.seen != nil {
		after = max(after, q.seen.All) // every one up to it is seen
	}
	before := q.before
	for range alertPageReads {
		lq := base
		lq.open, lq.minLevel, lq.after, lq.beforeID, lq.limit = true, store.LevelWarn, after, before, maxAlertPage
		rows, err := s.storedRows(ctx, st, cubes, lq)
		if err != nil {
			return page, err
		}
		audits := map[int64]bool{}
		for _, row := range rows {
			audits[row.ID] = row.Visibility == store.VisibilityAudit
		}
		lines := s.eventsOf(ctx, st, cubes, rows)
		for i := range lines {
			line := &lines[i]
			if ended(line, now) || q.seen != nil && q.seen.seen(line.ID) {
				continue
			}
			a, ok := take(line, audits[line.ID])
			if !ok {
				continue
			}
			if len(page.alerts) == q.limit {
				page.next = page.alerts[q.limit-1].ID
				return page, nil
			}
			page.alerts = append(page.alerts, a)
		}
		if len(rows) < maxAlertPage {
			return page, nil
		}
		before = rows[len(rows)-1].ID
	}
	page.next = before
	return page, nil
}

// alertLevel is the worst level of all the reader's open alerts, those of
// a page and the flags among them: of the rows the reader sees whole by
// the store's aggregate, the kinds that end by their time and a manager's
// failed sign-ins, which it cannot tell apart, read beside it. Those are
// all warnings, so that they are read only where nothing else is open;
// and where alertPageReads ends that read before one is found, the level
// is warn, since an older one may be the reader's.
func (s *Server) alertLevel(ctx context.Context, st *store.Store, rd *alertReader, page, flags []logAlert) (string, error) {
	// The units' rows are judged by their units, which the store's aggregate
	// cannot: they are read beside it, as the timed kinds.
	worst, err := st.OpenLevel(ctx, slices.Sorted(maps.Keys(rd.cubes)), rd.audit, slices.Concat(timedKinds(), unitLogKinds))
	if err != nil {
		return "", fail(http.StatusInternalServerError, "%v", err)
	}
	for _, a := range slices.Concat(page, flags) {
		level, _ := store.ParseLevel(a.Level)
		worst = max(worst, level)
	}
	kinds := append(timedKinds(), unitAlertKinds...)
	if worst < store.LevelWarn {
		kinds = append(kinds, rd.named...)
	}
	now, cut := time.Now(), false
	for _, kind := range kinds {
		var before int64
		for n := range alertPageReads {
			rows, err := s.storedRows(ctx, st, rd.cubes, logQuery{open: true, kind: kind, minLevel: max(worst+1, store.LevelWarn), beforeID: before, audit: rd.audit, auditKinds: rd.named, units: rd.units, limit: maxAlertPage})
			if err != nil {
				return "", err
			}
			found := false
			for i := range rows {
				line, err := rowEvent(rows[i])
				if err != nil || ended(&line, now) || !rd.sees(&line, rows[i].Visibility == store.VisibilityAudit) {
					continue
				}
				worst, found = max(worst, rows[i].Level), true
				break
			}
			if found || len(rows) < maxAlertPage {
				break
			}
			before = rows[len(rows)-1].ID
			cut = cut || n == alertPageReads-1
		}
	}
	if cut {
		worst = max(worst, store.LevelWarn)
	}
	if worst < store.LevelWarn {
		return "", nil
	}
	return store.LevelName(worst), nil
}

// namedLines are the newest lines of a kind of namedKinds at or after
// since (the zero time for any), with open those that nobody has settled
// alone, at most a page, newest first, and whether that cut them: lines of
// the server's and of the audit. since is held against the page read: the
// store would look through all of the server's lines from it on.
func (s *Server) namedLines(ctx context.Context, st *store.Store, since time.Time, kind string, open bool) (lines []event, more bool, err error) {
	rows, err := s.storedRows(ctx, st, nil, logQuery{kind: kind, open: open, minLevel: store.LevelWarn, audit: true, limit: maxAlertPage})
	if err != nil {
		return nil, false, err
	}
	n := len(rows)
	rows = slices.DeleteFunc(rows, func(row store.Event) bool { return row.Time.Before(since) })
	return s.eventsOf(ctx, st, nil, rows), n == maxAlertPage && len(rows) == n, nil
}

// signInName is the name a line of namedKinds has in its user, as the
// store keeps names: of a sign-in the one typed or a provider's.
func signInName(line *event) string { return store.NormalName(summaryText(line, "user")) }

// ownLine reports whether a line of namedKinds is p's own: of
// its name, the rights of an own name being a regular user's alone,
// never a call's through an integration (selfOf), and not before the
// account was made, so that a name taken again inherits nothing of a
// removed user's (AP FailedSignIns v1.0, D11-A).
func ownLine(p *principal, line *event) bool {
	return selfOf(p, signInName(line)) && !line.Time.Before(p.user.CreatedAt)
}

// signInRights are what a principal may settle of the lines of
// namedKinds, by the name they have (AP FailedSignIns v1.0, D1-C).
type signInRights struct {
	p      *principal
	all    bool            // users: every name's
	guests map[string]bool // guests: the names of the users it reaches
}

// signInRightsOf is p's signInRights: with users every name's, which an
// open server and the server's one token hold; with guests those of the
// guests it reaches (access.guestOf).
func (s *Server) signInRightsOf(ctx context.Context, st *store.Store, p *principal) (signInRights, error) {
	a := s.accessOf(ctx, p, "")
	rights := signInRights{p: p, all: a.all}
	if a.all || !a.guests {
		return rights, nil
	}
	users, err := st.Users(ctx)
	if err != nil {
		return rights, fail(http.StatusInternalServerError, "%v", err)
	}
	rights.guests = map[string]bool{}
	for _, u := range users {
		if a.guestOf(u) {
			rights.guests[u.Name] = true
		}
	}
	return rights, nil
}

// manages reports whether users or guests lets the principal settle the
// alert of a line of namedKinds, and so see it without audit (D9-A).
func (r signInRights) manages(line *event) bool { return r.all || r.guests[signInName(line)] }

// may reports whether the principal may settle the alert of a line of
// namedKinds: by users or guests, or as its own.
func (r signInRights) may(line *event) bool { return r.manages(line) || ownLine(r.p, line) }

// ownAlerts are the open alerts of signInKinds on p's own name (ownLine),
// newest first, each p's to settle, whether p holds audit or not: for GET
// /api/v1/me (AP FailedSignIns v1.0, D5-B). None for anyone but a regular
// user signed in, not through an integration, and none while the alerts
// are pending. They are looked for among the newest page of all names';
// more says that older ones were not.
func (s *Server) ownAlerts(ctx context.Context, st *store.Store, p *principal) (own []logAlert, more bool, err error) {
	if !p.named() || !selfOf(p, p.user.Name) || !st.AlertsSettled() {
		return nil, false, nil
	}
	for _, kind := range signInKinds {
		lines, cut, err := s.namedLines(ctx, st, p.user.CreatedAt, kind, true)
		if err != nil {
			return nil, false, err
		}
		more = more || cut
		for i := range lines {
			if ownLine(p, &lines[i]) {
				own = append(own, alertOf(&lines[i], lines[i].Level, ""))
			}
		}
	}
	if !st.AlertsSettled() { // a restore replaced the log meanwhile
		return nil, false, nil
	}
	// that older failed sign-ins of anybody's were not looked at is the
	// house's to know, not a scoped principal's
	return own, more && !p.scoped(), nil
}

// factorResetsOf are the resets of u's second factor since u last set one
// up, settled or not, newest first (GET /api/v1/me, the sign-in's step that
// sets a factor up; AP SecondFactor v1.20, Block 32, D126-A, D127-A): the
// lines of the log with u's name from when the account was made, and, where
// u has a factor, after it was made. A log that cannot be read says none.
func (s *Server) factorResetsOf(ctx context.Context, u store.User) []factorResetNotice {
	st := s.opts.Store
	lines, _, err := s.namedLines(ctx, st, u.CreatedAt, kindFactorReset, false)
	var since time.Time
	if err == nil {
		var f store.Factor
		var has bool
		if f, has, err = st.Factor(ctx, u.ID); has {
			since = f.CreatedAt
		}
	}
	if err != nil {
		s.log.Warn("api: the resets of a second factor not read", "user", u.Name, "error", err)
		return nil
	}
	var out []factorResetNotice
	for _, ev := range lines {
		if signInName(&ev) != u.Name || ev.Time.Before(u.CreatedAt) || !since.IsZero() && !ev.Time.After(since) {
			continue
		}
		out = append(out, factorResetNotice{ID: ev.ID, Time: ev.Time, By: summaryText(&ev, "by")})
	}
	return out
}

// lastFactorResetOf is the newest reset of u's second factor that no holder
// of audit has settled, whether or not u set a factor up since: what My
// profile keeps saying, so that the real user sees it also where someone else
// enrolled a new factor after the reset (AP SecondFactor v1.21, D129-A). nil
// for none, where the log cannot be read, and while the alerts are pending; a
// settled finding goes from it, as the line is read from the log (D127-A).
func (s *Server) lastFactorResetOf(ctx context.Context, u store.User) *factorResetNotice {
	st := s.opts.Store
	if !st.AlertsSettled() {
		return nil
	}
	lines, _, err := s.namedLines(ctx, st, u.CreatedAt, kindFactorReset, true)
	if err != nil {
		s.log.Warn("api: the last reset of a second factor not read", "user", u.Name, "error", err)
		return nil
	}
	i := slices.IndexFunc(lines, func(ev event) bool { return signInName(&ev) == u.Name && !ev.Time.Before(u.CreatedAt) })
	if i < 0 || !st.AlertsSettled() {
		return nil
	}
	return &factorResetNotice{ID: lines[i].ID, Time: lines[i].Time, By: summaryText(&lines[i], "by")}
}

// flagAlerts are a Cube's devices' flags set now, each at the line that
// set it: the newest state that turned it on, else the oldest state of
// the device's last ones that has it, where it was set before them.
func (s *Server) flagAlerts(ctx context.Context, st *store.Store, id int64, rt *runtime) ([]logAlert, error) {
	var out []logAlert
	for _, p := range s.problemsOf(rt) {
		set := map[string]bool{"error": p.State.Error, "link_error": p.State.LinkError}
		var states []event
		for _, flag := range deviceFlags {
			if !set[flag] {
				continue
			}
			if states == nil {
				var err error
				states, err = s.storedLog(ctx, st, map[int64]string{id: rt.cubeSerial()}, logQuery{kind: "state", device: p.RFAddress, minLevel: store.LevelDebug, limit: flagScan})
				if err != nil {
					return nil, err
				}
			}
			if line := flagLine(states, flag); line != nil {
				a := alertOf(line, "warn", flag)
				if flag == "error" {
					a.FailedRadiogram = flagRadiogram(states, line, p.State.FailedRadiogram)
				}
				out = append(out, a)
			}
		}
	}
	return out, nil
}

// flagLine is the state line (states oldest first) that set a flag, nil
// where none says it.
func flagLine(states []event, flag string) *event {
	var oldest *event
	for i := len(states) - 1; i >= 0; i-- {
		ev := &states[i]
		if ch, ok := ev.Changes[flag]; ok && ch.To == true {
			return ev
		}
		if st, _ := ev.State.(map[string]any); st != nil {
			if fl, _ := st["state"].(map[string]any); fl != nil && fl[flag] == true {
				oldest = ev
			}
		}
	}
	return oldest
}

// flagRadiogram is the radiogram a communication error's alert names
// (D181): of the radiograms that failed while the flag stayed set, those
// of the state lines (oldest first) from the line that set it on, and
// the device's now, the most severe (RadiogramType.Severity), of two as
// severe the oldest; nil where none names one.
func flagRadiogram(states []event, line *event, now *cube.RadiogramType) *cube.RadiogramType {
	var best *cube.RadiogramType
	take := func(r *cube.RadiogramType) {
		if r != nil && (best == nil || r.Severity() > best.Severity()) {
			best = r
		}
	}
	for i := range states {
		if states[i].ID >= line.ID {
			take(lineRadiogram(&states[i]))
		}
	}
	take(now)
	return best
}

// lineRadiogram is the failed radiogram a state line's state gives, nil
// for none.
func lineRadiogram(ev *event) *cube.RadiogramType {
	d, _ := ev.State.(map[string]any)
	st, _ := d["state"].(map[string]any)
	v, ok := st["failed_radiogram"]
	if !ok || v == nil {
		return nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var r cube.RadiogramType
	if json.Unmarshal(raw, &r) != nil {
		return nil
	}
	return &r
}

// getLogAlerts handles GET /api/v1/log/alerts: a page of the log's
// unsettled warnings and errors, newest first, at most limit of the
// log's, before an event's id (before) and after one (after), that the
// signed-in person has not marked seen (logseen.go), and the worst level
// of all of them, listed or not; none without a store. With seen=true the
// marked ones too, each saying whether it is; with lines=true each with
// its line (AP OpenAlerts, D2-B, D4-A). While the log's rows are brought
// to their state it says pending in place of alerts (AP AlertsStored,
// D4-A, D7-A).
func (s *Server) getLogAlerts(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	aq := alertQuery{limit: maxAlertPage}
	if v := q.Get("after"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return fail(http.StatusBadRequest, "bad after %q: an event's id", v)
		}
		aq.after = n
	}
	if v := q.Get("before"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			return fail(http.StatusBadRequest, "bad before %q: an event's id", v)
		}
		aq.before = n
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxAlertPage {
			return fail(http.StatusBadRequest, "bad limit %q: 1 to %d", v, maxAlertPage)
		}
		aq.limit = n
	}
	withSeen, err := queryFlag(q, "seen")
	if err != nil {
		return err
	}
	withLines, err := queryFlag(q, "lines")
	if err != nil {
		return err
	}
	out := logAlertsView{Alerts: []logAlert{}}
	st := s.opts.Store
	if st == nil {
		writeJSON(w, http.StatusOK, out)
		return nil
	}
	marks := s.seenOf(r)
	if !withSeen {
		aq.seen = &marks
	}
	// Asked again after the read: a restore may have replaced the log
	// between, whose rows say nothing yet.
	var page alertPage
	var names nameRule
	p := principalOf(r)
	pending := !st.AlertsSettled()
	if !pending {
		if page, err = s.logAlerts(r.Context(), st, p, aq); err != nil {
			return err
		}
		if p.scoped() {
			if names, err = s.scopedNames(r.Context(), st, p); err != nil {
				return err
			}
		}
		pending = !st.AlertsSettled()
	}
	if pending {
		out.Pending = true
		writeJSON(w, http.StatusOK, out)
		return nil
	}
	out.Level, out.NextBefore, out.More = page.level, page.next, page.next != 0
	for _, a := range page.alerts {
		if p.scoped() {
			a = names.alert(a)
		}
		if withSeen {
			seen := marks.seen(a.ID)
			a.Seen = &seen
		}
		if withLines {
			a.Line = a.line
		}
		out.Alerts = append(out.Alerts, a)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// alertByID is the open alert of a line's id, read by itself, so that it
// is found however many are newer: among p's alerts, or on p's own name,
// where it need not be among them (AP FailedSignIns v1.0); a device's
// flag at the line that set it. ok is false for none that p sees.
func (s *Server) alertByID(ctx context.Context, st *store.Store, p *principal, id int64) (a logAlert, ok bool, err error) {
	if err := st.FlushEvents(ctx); err != nil {
		s.log.Warn("api: the log's pending events not written", "error", err)
	}
	if p.scoped() {
		return s.scopedByID(ctx, st, p, id)
	}
	rd, err := s.alertReaderOf(ctx, st, p)
	if err != nil {
		return a, false, err
	}
	row, found, err := st.OpenEvent(ctx, id)
	if err != nil {
		return a, false, fail(http.StatusInternalServerError, "%v", err)
	}
	// A unit's row is judged by the store's own rule: the page of that one
	// row, which is empty for a reader that does not see its unit.
	if found && isUnitLine(event{Kind: row.Kind, unitID: row.UnitID}) {
		rows, err := s.storedRows(ctx, st, rd.cubes, logQuery{open: true, minLevel: store.LevelWarn, after: id - 1, beforeID: id + 1,
			audit: rd.audit, units: rd.units, limit: 1})
		if err != nil {
			return a, false, err
		}
		if found = len(rows) == 1; !found {
			return a, false, nil
		}
	}
	if _, served := rd.cubes[row.CubeID]; found && (served || row.CubeID == 0) {
		lines := s.eventsOf(ctx, st, rd.cubes, []store.Event{row})
		if len(lines) == 0 || ended(&lines[0], time.Now()) {
			return a, false, nil
		}
		line := &lines[0]
		own := slices.Contains(signInKinds, line.Kind) && ownLine(p, line)
		if !own && !rd.sees(line, row.Visibility == store.VisibilityAudit) {
			return a, false, nil
		}
		return s.alertFor(ctx, st, &rd, line), true, nil
	}
	for _, cube := range slices.Sorted(maps.Keys(rd.rts)) {
		flags, err := s.flagAlerts(ctx, st, cube, rd.rts[cube])
		if err != nil {
			return a, false, err
		}
		if i := slices.IndexFunc(flags, func(f logAlert) bool { return f.ID == id }); i >= 0 {
			return flags[i], true, nil
		}
	}
	return a, false, nil
}

// settleLogAlert handles POST /api/v1/log/alerts/{id}/settle (AP
// OpenAlerts, D10-B, D12-A, D14-A): the open alert of that id among the
// signed-in person's alerts, or on their own name, which need not be
// among them (alertByID; AP FailedSignIns v1.0), of a kind a person settles, is settled for everyone by a settled line at
// info in its log, the Cube's or the server's, with the line and its
// kind, the person named; the settled line of one of namedKinds is the
// audit's (D10-A).
// One of namedKinds among the alerts that the person may not settle
// (signInRights) is 403, as is, for a scoped principal, an alert of its
// rooms listed to it that a person settles: the house's to settle (D66-A). An id that is no open alert of the person's is
// 404, also one already settled and an audit line that the person does
// not see; one of a kind that only something else settles, a device's
// flag among them, 409. While the log's alerts are being worked out it is
// 503 with Retry-After. One settle at a time, so that a second finds the
// first's line.
func (s *Server) settleLogAlert(w http.ResponseWriter, r *http.Request) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return fail(http.StatusBadRequest, "bad id %q: an event's id", r.PathValue("id"))
	}
	st := s.opts.Store
	if st == nil {
		return refuse(http.StatusNotFound, codeAlertUnknown, id)
	}
	s.settleMu.Lock()
	defer s.settleMu.Unlock()
	p := principalOf(r)
	if !st.AlertsSettled() {
		return withRetryAfter(refuse(http.StatusServiceUnavailable, codeAlertsPending), alertsPendingRetry)
	}
	a, ok, err := s.alertByID(r.Context(), st, p, id)
	if err != nil {
		return err
	}
	if !ok {
		return refuse(http.StatusNotFound, codeAlertUnknown, id)
	}
	restored := a.Kind == "mail" && a.line != nil && summaryText(a.line, "state") == mailStateRestored
	switch {
	case a.Settle:
	case restored, a.Kind == "mail" && a.line != nil && summaryText(a.line, "state") == mailStateUntold, ofName(a.Kind), a.Kind == kindTimeZone, a.Kind == kindProxyApartments, a.Kind == "password_reset",
		p.scoped() && a.Flag == "" && bySettle(a.Kind): // a house alert listed to a guest (D66-A)
		return refuse(http.StatusForbidden, codeAlertSettleForbidden, id)
	default:
		return refuse(http.StatusConflict, codeAlertSettledOtherwise, id, a.Kind)
	}
	if a.Kind == kindProxyApartments {
		// the record first: where it cannot be written the alert stays open
		if err := st.SetSetting(r.Context(), store.ProxyApartmentsToldKey, toldSettled); err != nil {
			return fail(http.StatusInternalServerError, "the shared-LAN alert's record not written: %v", err)
		}
	}
	if a.Kind == kindTimeZone {
		if err := s.zoneSettledByHand(r.Context()); err != nil {
			return fail(http.StatusInternalServerError, "the time zone alert's record not written: %v", err)
		}
	}
	if restored {
		// by hand is Dismiss of the Mail card, and asks as it does
		if err := s.asksItself(w, r, st); err != nil {
			return err
		}
		if err := s.dismissRestore(r); err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
	}
	if a.line != nil && isUnitLine(*a.line) {
		var userID, realUserID int64
		if p.named() {
			userID, realUserID = p.user.ID, p.realUserID()
		}
		ev := unitSettledLine(a.line, userID, realUserID)
		if au := auditOf(r); au != nil {
			ev.Command = au.commandID
		}
		s.logUnitLine(ev)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return nil
	}
	ev := systemEvent("settled", 0, map[string]any{"line": a.ID, "kind": a.Kind})
	// An alert of namedKinds is the audit's line, and so is its settle
	// (D10-A).
	ev.audit = ofName(a.Kind)
	if p.named() {
		ev.userID, ev.realUserID = p.user.ID, p.realUserID()
	}
	if au := auditOf(r); au != nil {
		ev.Command = au.commandID
	}
	if a.CubeSerial == "" {
		s.logServer(ev)
	} else {
		rts := s.runtimes()
		i := slices.IndexFunc(rts, func(rt *runtime) bool { return rt.storeID.Load() != 0 && rt.cubeSerial() == a.CubeSerial })
		if i < 0 {
			// removed since: its alerts went with it
			return refuse(http.StatusNotFound, codeAlertUnknown, id)
		}
		s.emitBy(rts[i], ev)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
