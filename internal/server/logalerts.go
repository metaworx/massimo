// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's unsettled problems (AP LogAlerts v1.0): GET /api/v1/log/alerts
// answers the warnings and errors of every Cube's log and the server's
// that nothing has settled yet, so that the web UI's log button can show
// the worst one its person has not marked seen. A warning or an error is
// settled by its counterpart, a later event that says the condition is
// over, of the same Cube, or of the server for the server's own lines: a
// disconnect by the next connect, also one the link held. settleRules
// lists them, and a hold and a lockout settle by themselves once they
// end. A kind without a counterpart or an end is settled by a person
// (AP OpenAlerts, D10-B): POST /api/v1/log/alerts/{id}/settle writes a
// settled line into the alert's log, naming the line and the person,
// which settles it for everyone; so are a failed command and an
// unconfirmed write (D15-A) and a wall thermostat's mode reset
// (D16-A), whose counterpart may never come, by whichever comes first;
// any other kind something else settles is not settled by hand
// (D12-A). A failed sign-in is settled by a person alone, and no later
// sign-in settles it, since whoever signs in need not be who failed (AP
// FailedSignIns v1.0, D1-C): by a holder of users any name's, by a
// holder of guests that of a guest it reaches, and by the person of the
// name, since the account was made (D11-A). Who may settle it by users
// or guests has it among the alerts also without audit (D9-A); a
// person's own are in GET /api/v1/me (D5-B). Its settled line is the
// audit's, as its own line is, and the alerts read the settled lines
// whatever their reader may see, so that a settle holds for everyone
// (D10-A). A reset of a user's second factor (second_factor_reset) is the
// audit's line too, but a person with audit alone settles it, and neither
// the user's own new factor nor users nor guests do; whoever made the reset
// does not, an owner excepted, unless the setting says otherwise (AP
// SecondFactor v1.20, Block 32; D59-A of AP Dropdowns). A person's mark of an alert seen hides it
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

// How far back the alerts look.
const (
	alertScan  = 1000 // the newest warnings and errors read
	settleScan = 1000 // the newest events of a settling kind read
	flagScan   = 200  // a device's newest states searched for the line that set a flag
)

// settleRule says how a warning or an error of a kind is settled.
type settleRule struct {
	// by are the kinds that settle it: a later event of one of them, of
	// the same Cube (or the server's, for the server's own), below warn
	// but with any.
	by []string
	// match, where set, says whether such a later event settles this
	// one: the same command, the same user.
	match func(alert, later *event) bool
	// ends, where set, is when it settles by itself.
	ends func(alert *event) time.Time
	// any lets a later event of by settle it whatever its level, so that
	// the newest of them is the alert.
	any bool
	// hand lets a person settle it as well (bySettle), where its
	// counterpart may never come: whichever comes first settles it.
	hand bool
}

// settleRules are the kinds the server writes at warn or error, with
// what settles each; one with neither by nor ends, or missing, is
// settled by a person (bySettle), as proxy_discarded and
// proxy_delete_refused and proxy_reset_refused are, which say what was
// refused once, and those
// of namedKinds, by who may (signInRights), and one with hand by a
// person too, beside its counterpart. TestSettleRulesKnowTheirKinds
// holds them to eventKinds.
var settleRules = map[string]settleRule{
	// the Cube's connection lost, or held while the link was down
	"disconnected": {by: []string{"connected"}},
	// a command retried, failed or dropped: the same command key
	// acknowledged for the same device later, or a person, since a
	// command may never be sent again (D15-A)
	"command": {by: []string{"command"}, match: sameCommand, hand: true},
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
	"clock": {by: []string{"clock"}, match: sameClock, any: true},
	// a C line and the metadata, or the members of a room, that differ:
	// the check that finds them agree again (congruence.go)
	"mismatch": {by: []string{"mismatch"}, match: sameMismatch},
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
	"server_backup": {by: []string{"server_backup"}, match: serverBackupSettles},
	// mail failing or the outbox paused: mail going out again, or a person,
	// since mail switched off never does (mail_outbox.go)
	"mail": {by: []string{"mail"}, match: sameMailAlert, hand: true},
	// the proxy refused a client while the Cube was not yet connected
	"proxy_refused": {by: []string{"connected", "proxy_connected"}},
	// the proxy saw the original software's pairing go wrong
	"proxy_warning":        {by: []string{"pairing_ended", "pairing_started", "proxy_pairing"}, match: pairingSettles},
	"proxy_discarded":      {},
	"proxy_delete_refused": {},
	// a client's factory reset not passed on: until a person settles it
	"proxy_reset_refused": {},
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
	"disagree": {by: []string{"disagree"}, match: roomCheckSettles},
	"drift":    {by: []string{"drift"}, match: roomCheckSettles},
	// a failed sign-in: a person's settle alone, of who may settle it
	// (signInRights), and no later sign-in of the name (AP FailedSignIns
	// v1.0, D1-C)
	"login_failed": {},
	// a reset of a user's second factor: a person's settle, of a holder of
	// audit (factorResetSettles; AP SecondFactor v1.20, Block 32); the
	// user's setting a factor up settles nothing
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
	"error_watch": {by: []string{"error_watch"}, match: sameFlagCleared},
	// a room setpoint its members did not show in time, its re-send not
	// shown either or failed: a later re-send to the same room that every
	// member shows (resend.go); every write's warning by a person too,
	// since only a room setpoint is sent again and its re-send may never
	// come (D15-A)
	"unconfirmed": {by: []string{"unconfirmed"}, match: resendSettles, hand: true},
	// a device's battery level low (battery.go): the same device's level
	// ok again, by new batteries marked or by the server's rules
	"battery": {by: []string{"battery"}, match: batteryOK},
	// a wall thermostat back on another mode after a silence, as after
	// new batteries (wallreset.go): its room's members agreeing again,
	// as the room check finds once it found them differ (drift.go), or a
	// person, since a room put right before that check, or a line
	// without a room, has no agreement that settles it (D16-A)
	"wall_reset": {by: []string{"disagree"}, match: wallAgreed, hand: true},
	// a replaced device back with a new life (devices.go, AP Apartments
	// v1.2, D24.5): the same device put into a room other than the
	// alert's, or removed from the Cube, by the room and device list's
	// change or its forget; or a person, where neither comes
	"device_returned": {by: []string{"metadata", "device_forgotten"}, match: returnSettles, any: true, hand: true},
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

// sameClock: a later clock event of the same device.
func sameClock(alert, later *event) bool {
	return later.Device == alert.Device
}

// batteryOK: a later battery event of the same device whose level is ok.
func batteryOK(alert, later *event) bool {
	return later.Device == alert.Device && summaryText(later, "level") == string(battery.OK)
}

// resendSettles: a later re-send of a setpoint to the same room that
// every member shows.
func resendSettles(alert, later *event) bool {
	return summaryText(later, "outcome") == outcomeResendOK && summaryText(later, "target") == summaryText(alert, "target") &&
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
	return later.Kind == "settled" && later.ID > alert.ID && later.CubeSerial == alert.CubeSerial && summaryID(later, "line") == alert.ID
}

// sameCommand: a later command acknowledged for the same device and key.
func sameCommand(alert, later *event) bool {
	return later.Device == alert.Device && summaryText(later, "key") == summaryText(alert, "key") && summaryText(later, "state") == "acknowledged"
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

// sameFlagCleared: a later error_watch clear of the same device's same
// flag.
func sameFlagCleared(alert, later *event) bool {
	return later.Device == alert.Device && summaryText(later, "what") == watchClear && summaryText(later, "flag") == summaryText(alert, "flag")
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
	// Level is the worst of the alerts: error, warn, or "" for none.
	Level  string     `json:"level"`
	Alerts []logAlert `json:"alerts"` // newest first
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

// unsettled are the warnings and errors of lines (oldest first) that no
// later event of settling, later by its id, settles, or that have not
// ended by now; of a kind a person settles, no later settled line names
// (settledBy), nor, where it has one, its counterpart.
func unsettled(lines, settling []event, now time.Time) []logAlert {
	var out []logAlert
	for i := range lines {
		a := &lines[i]
		rule := settleRules[a.Kind]
		if rule.ends != nil && !rule.ends(a).After(now) {
			continue
		}
		byPerson := bySettle(a.Kind)
		settled := false
		for j := range settling {
			l := &settling[j]
			if byPerson && settledBy(a, l) ||
				l.ID > a.ID && l.CubeSerial == a.CubeSerial && (belowWarn(l) || rule.any) && slices.Contains(rule.by, l.Kind) && (rule.match == nil || rule.match(a, l)) {
				settled = true
				break
			}
		}
		if !settled {
			out = append(out, alertOf(a, a.Level, ""))
		}
	}
	return out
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
// a user's second factor, the line: a holder of audit alone, never the user
// the line names (whoever made the reset could else sign in as them and settle
// it); and, with byOther (the setting auth.reset_settle_by_other, on by
// default), not the user who made the reset, who is the line's user, unless p
// is an owner, who settles their own, and not a user whose role the maker's
// outranks (reaches), whom the maker could sign in as: a non-owner's finding
// is settled by an owner or by a holder of audit the maker cannot reach, and
// an owner's by another owner. A reset from the command line has no user, and
// any holder of audit settles it. With byOther off the one who made it settles
// it too, with audit all the same (D122-A). reaches says whether the maker's
// role outranks p's; it reads the store, and is asked only where it decides.
func factorResetSettles(p *principal, line *event, byOther bool, reaches func() bool) bool {
	switch {
	case !p.has("audit"):
		return false
	case p.named() && signInName(line) == store.NormalName(p.user.Name):
		return false
	case !byOther || line.userID == 0 || !p.named():
		return true
	case p.user.ID == line.userID || p.realUserID() == line.userID:
		return isOwner(p)
	case isOwner(p):
		return true
	}
	return !reaches()
}

// makerReaches is the function of factorResetSettles for the reset line: whether
// the role of the user who made it outranks p's role. A maker no longer there
// reaches nobody; one whose rank cannot be read reaches everybody.
func (s *Server) makerReaches(ctx context.Context, st *store.Store, p *principal, line *event) func() bool {
	return func() bool {
		maker, ok, err := st.UserByID(ctx, line.userID)
		if err != nil {
			return true
		}
		if !ok {
			return false
		}
		caps, off, _, err := st.Effective(ctx, maker.Role, capabilities)
		if err != nil {
			return true
		}
		mp := &principal{mode: modeUsers, user: maker, caps: setOf(caps), off: setOf(off)}
		return s.accessOf(ctx, mp, "").ranks(p.user.Role)
	}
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

// logAlerts are the log's unsettled warnings and errors as p reads them,
// of every Cube with a row in the store and of the server, audit's lines
// for a holder of audit only, but for those of namedKinds, which a
// holder of users or guests without audit sees where it may settle them
// by that right (AP FailedSignIns v1.0, D9-A), and the devices' flags
// set now, newest first. One of namedKinds has settle where p may settle
// it (signInRights). A Cube without a row keeps its lines in its ring,
// which the alerts leave out: a mark is kept in the store, by the
// store's ids; a Cube removed takes its row and so its alerts (D13).
func (s *Server) logAlerts(ctx context.Context, st *store.Store, p *principal) ([]logAlert, error) {
	cubes, rts := s.storeCubes()
	rights, err := s.signInRightsOf(ctx, st, p)
	if err != nil {
		return nil, err
	}
	audit := p.has("audit")
	lines, err := s.storedLog(ctx, st, cubes, logQuery{minLevel: store.LevelWarn, audit: audit, limit: alertScan})
	if err != nil {
		return nil, err
	}
	if !audit && (p.has("users") || p.has("guests")) {
		// Read apart from the audit's other lines, which p does not see,
		// so that those take no place among the lines read; a reset of a
		// second factor is not among them (D128-A).
		named, err := s.namedLines(ctx, st, time.Time{}, signInKinds...)
		if err != nil {
			return nil, err
		}
		for i := range named {
			if rights.manages(&named[i]) {
				lines = append(lines, named[i])
			}
		}
		slices.SortFunc(lines, func(a, b event) int { return cmp.Compare(a.ID, b.ID) })
	}
	settling, err := s.settlingLines(ctx, st, cubes, lines, audit)
	if err != nil {
		return nil, err
	}
	out := unsettled(lines, settling, time.Now())
	byOther := st.ResetSettleByOther(ctx)
	for i := range out {
		switch {
		case out[i].Kind == kindFactorReset:
			out[i].Settle = factorResetSettles(p, out[i].line, byOther, s.makerReaches(ctx, st, p, out[i].line))
		case out[i].Kind == "login_failed":
			out[i].Settle = rights.may(out[i].line)
		case out[i].Kind == "password_reset":
			out[i].Settle = isOwner(p)
		case out[i].Kind == "mail" && summaryText(out[i].line, "state") == mailStateRestored:
			out[i].Settle = isOwner(p) && p.has(capMail) // to settle it is to dismiss it
		case out[i].Kind == "mail" && summaryText(out[i].line, "state") == mailStateUntold:
			out[i].Settle = isOwner(p) && p.has(capMail) // the owner's to look at
		case out[i].Kind == "mail" && slices.Contains([]string{mailStateNoticesOff, mailStateWaiting}, summaryText(out[i].line, "state")):
			out[i].Settle = false // the switch ends it
		case out[i].Kind == kindTimeZone, out[i].Kind == kindProxyApartments:
			out[i].Settle = p.has("settings") // the time zone and the proxy are the settings' to put right
		}
	}
	for _, id := range slices.Sorted(maps.Keys(rts)) {
		flags, err := s.flagAlerts(ctx, st, id, rts[id])
		if err != nil {
			return nil, err
		}
		out = append(out, flags...)
	}
	slices.SortFunc(out, func(a, b logAlert) int { return int(b.ID - a.ID) })
	return out, nil
}

// settlingLines are the later lines that may settle lines (oldest
// first), of the Cubes of cubes and the server's, logged after the
// first of lines: after by the log's ids, as unsettled tells a later
// line, not by the lines' times, which a clock set back between them
// turns round (AP ClockWakeup v1.1, Block 5). They are the newest
// settleScan of each kind that settles one of lines, audit's for an
// auditor only; and, where one is of a kind a person settles, the
// settled lines whatever the reader may see, those of namedKinds being
// the audit's, so that a settle holds for everyone (AP FailedSignIns
// v1.0, D10-A).
func (s *Server) settlingLines(ctx context.Context, st *store.Store, cubes map[int64]string, lines []event, audit bool) ([]event, error) {
	if len(lines) == 0 {
		return nil, nil
	}
	first := lines[0].ID
	kinds := map[string]bool{}
	for _, ev := range lines {
		first = min(first, ev.ID)
		for _, k := range settleRules[ev.Kind].by {
			kinds[k] = true
		}
		if bySettle(ev.Kind) {
			kinds["settled"] = true
		}
	}
	var out []event
	for _, k := range slices.Sorted(maps.Keys(kinds)) {
		later, err := s.storedLog(ctx, st, cubes, logQuery{kind: k, after: first, minLevel: store.LevelDebug, audit: audit || k == "settled", limit: settleScan})
		if err != nil {
			return nil, err
		}
		out = append(out, later...)
	}
	return out, nil
}

// namedLines are the newest lines of the kinds, each of namedKinds, at or
// after since (the zero time for any), alertScan of each at most, oldest
// first: lines of the server's and of the audit, read apart from its
// other lines.
func (s *Server) namedLines(ctx context.Context, st *store.Store, since time.Time, kinds ...string) ([]event, error) {
	var out []event
	for _, kind := range kinds {
		lines, err := s.storedLog(ctx, st, nil, logQuery{kind: kind, since: since, minLevel: store.LevelWarn, audit: true, limit: alertScan})
		if err != nil {
			return nil, err
		}
		out = append(out, lines...)
	}
	slices.SortFunc(out, func(a, b event) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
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

// ownAlerts are the open alerts of namedKinds on p's own name (ownLine),
// newest first, each p's to settle, whether p holds audit or not: for GET
// /api/v1/me (AP FailedSignIns v1.0, D5-B), and for the settle of one
// that is not among p's alerts. None for anyone but a regular user signed
// in, not through an integration.
func (s *Server) ownAlerts(ctx context.Context, st *store.Store, p *principal) ([]logAlert, error) {
	if !p.named() || !selfOf(p, p.user.Name) {
		return nil, nil
	}
	lines, err := s.namedLines(ctx, st, p.user.CreatedAt, signInKinds...)
	if err != nil {
		return nil, err
	}
	lines = slices.DeleteFunc(lines, func(ev event) bool { return !ownLine(p, &ev) })
	return s.openAmong(ctx, st, lines)
}

// scopedAlerts are the alerts a scoped principal gets (AP Apartments v1.5,
// Block 10, D62-A): its own (ownAlerts) and, where it holds guests, the
// failed sign-ins on the names of the users it made, each to settle, as
// logAlerts gives them to a holder of guests (signInRights: the made users
// alone for a scoped principal). Never the house's alerts or flags, a user
// it did not make, or a reset of a second factor, which is the audit's line
// and a scoped principal never holds audit. A limited session whose guests
// waits for its second factor holds none, as in logAlerts (p.has). A call
// through an integration, and an integration's user, gets none of the made
// users' either: the narrower of logAlerts' rules and 10d's. Newest first.
func (s *Server) scopedAlerts(ctx context.Context, st *store.Store, p *principal) ([]logAlert, error) {
	out, err := s.ownAlerts(ctx, st, p)
	if err != nil {
		return nil, err
	}
	if !p.named() || !p.has("guests") || p.integration != nil || p.user.IntegrationID != 0 {
		return out, nil
	}
	rights, err := s.signInRightsOf(ctx, st, p)
	if err != nil {
		return nil, err
	}
	named, err := s.namedLines(ctx, st, time.Time{}, signInKinds...)
	if err != nil {
		return nil, err
	}
	// the made users' lines, as ownLine holds the reader's own: not before the
	// account was made, so that a name taken again by a user it made inherits
	// nothing of a removed user's (AP Apartments v1.5, Block 12, the
	// re-review's item 2). "Made" is the sign-in rights' (D62-A), not the log
	// names' (nameRule).
	users, err := st.Users(ctx)
	if err != nil {
		return nil, fail(http.StatusInternalServerError, "%v", err)
	}
	madeAt := map[string]time.Time{}
	for _, u := range users {
		if rights.guests[u.Name] {
			madeAt[u.Name] = u.CreatedAt
		}
	}
	made := named[:0]
	for _, line := range named {
		if rights.manages(&line) && !line.Time.Before(madeAt[signInName(&line)]) {
			made = append(made, line)
		}
	}
	more, err := s.openAmong(ctx, st, made)
	if err != nil {
		return nil, err
	}
	for i := range more {
		more[i].Settle = rights.may(more[i].line)
		if !slices.ContainsFunc(out, func(a logAlert) bool { return a.ID == more[i].ID }) {
			out = append(out, more[i])
		}
	}
	slices.SortFunc(out, func(a, b logAlert) int { return cmp.Compare(b.ID, a.ID) })
	return out, nil
}

// scopedAllAlerts are the alerts a scoped principal gets from the log
// (AP Apartments v1.5, Block 12): scopedAlerts, its own account's and
// the made users' failed sign-ins, and the warnings and errors of the rows
// of its rooms inside its stays' windows. These are read from the windows
// directly (the newest alertScan of them, storedLog over the windows), then
// settled by the rules as the house's are, so that the house's own alerts
// never crowd out a guest's; the flags set on the devices of those rooms
// come with them. The server's own, a Cube's, and the rows of no room are
// never among them. Newest first. Only scopedAlerts' are the principal's to
// settle; the house's are listed without Settle, as they are the house's to
// settle (D66-A).
func (s *Server) scopedAllAlerts(ctx context.Context, st *store.Store, p *principal) ([]logAlert, error) {
	out, err := s.scopedAlerts(ctx, st, p)
	if err != nil {
		return nil, err
	}
	ws, err := s.scopedWindows(ctx, st, p)
	if err != nil {
		return nil, err
	}
	if len(ws) == 0 {
		return out, nil
	}
	serials, rts := s.storeCubes()
	cubes := map[int64]string{}
	for _, id := range store.LogWindowsCubes(ws) {
		cubes[id] = serials[id]
	}
	lines, err := s.storedLog(ctx, st, cubes, logQuery{minLevel: store.LevelWarn, limit: alertScan, windows: ws})
	if err != nil {
		return nil, err
	}
	settling, err := s.settlingLines(ctx, st, cubes, lines, false)
	if err != nil {
		return nil, err
	}
	house := unsettled(lines, settling, time.Now())
	for _, id := range slices.Sorted(maps.Keys(cubes)) {
		if rt := rts[id]; rt != nil {
			flags, err := s.flagAlerts(ctx, st, id, rt)
			if err != nil {
				return nil, err
			}
			ids := make([]int64, 0, len(flags))
			for _, f := range flags {
				ids = append(ids, f.ID)
			}
			in, err := st.EventsInWindows(ctx, ids, ws)
			if err != nil {
				return nil, fail(http.StatusInternalServerError, "%v", err)
			}
			for _, f := range flags {
				if in[f.ID] {
					house = append(house, f)
				}
			}
		}
	}
	for _, a := range house {
		if !slices.ContainsFunc(out, func(o logAlert) bool { return o.ID == a.ID }) {
			a.Settle = false // listed, not the guest's to settle (AP Apartments v1.5, Block 12, D66-A)
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b logAlert) int { return cmp.Compare(b.ID, a.ID) })
	return out, nil
}

// alert is an alert as a scoped reader is told it: the line of a room by the
// rule of its stream and its names (row) and the alert's own serial and Cube
// from it; the failed sign-ins of its own account and of the users it made
// are told as they are but for the Cube and the names not allowed (own), as
// the lines of its own account are in the log.
func (r nameRule) alert(a logAlert) logAlert {
	a.CubeSerial = ""
	if a.line == nil {
		a.Serial = ""
		return a
	}
	var l event
	if ofName(a.line.Kind) {
		l = r.own(*a.line)
	} else {
		l = r.row(*a.line)
		a.Serial = l.Serial
	}
	a.line = &l
	return a
}

// openAmong are the lines of namedKinds (oldest first) that nobody has
// settled, as alerts, newest first.
func (s *Server) openAmong(ctx context.Context, st *store.Store, lines []event) ([]logAlert, error) {
	settling, err := s.settlingLines(ctx, st, nil, lines, false)
	if err != nil {
		return nil, err
	}
	out := unsettled(lines, settling, time.Now())
	slices.Reverse(out)
	return out, nil
}

// factorResetsOf are the resets of u's second factor since u last set one
// up, settled or not, newest first (GET /api/v1/me, the sign-in's step that
// sets a factor up; AP SecondFactor v1.20, Block 32, D126-A, D127-A): the
// lines of the log with u's name from when the account was made, and, where
// u has a factor, after it was made. A log that cannot be read says none.
func (s *Server) factorResetsOf(ctx context.Context, u store.User) []factorResetNotice {
	st := s.opts.Store
	lines, err := s.namedLines(ctx, st, u.CreatedAt, kindFactorReset)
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
	for i := len(lines) - 1; i >= 0; i-- {
		ev := lines[i]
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
// for none, and where the log cannot be read; a settled finding goes from it,
// as the line is read from the log (D127-A).
func (s *Server) lastFactorResetOf(ctx context.Context, u store.User) *factorResetNotice {
	st := s.opts.Store
	lines, err := s.namedLines(ctx, st, u.CreatedAt, kindFactorReset)
	var open []logAlert
	if err == nil {
		lines = slices.DeleteFunc(lines, func(ev event) bool { return signInName(&ev) != u.Name || ev.Time.Before(u.CreatedAt) })
		open, err = s.openAmong(ctx, st, lines)
	}
	if err != nil {
		s.log.Warn("api: the last reset of a second factor not read", "user", u.Name, "error", err)
		return nil
	}
	if len(open) == 0 {
		return nil
	}
	return &factorResetNotice{ID: open[0].ID, Time: open[0].Time, By: summaryText(open[0].line, "by")}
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

// getLogAlerts handles GET /api/v1/log/alerts: the log's unsettled
// warnings and errors after an event's id (after) that the signed-in
// person has not marked seen (logseen.go), newest first, and the worst
// level of those listed; none without a store. With seen=true the
// marked ones too, each saying whether it is; with lines=true each with
// its line (AP OpenAlerts, D2-B, D4-A).
func (s *Server) getLogAlerts(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	var after int64
	if v := q.Get("after"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return fail(http.StatusBadRequest, "bad after %q: an event's id", v)
		}
		after = n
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
	if st := s.opts.Store; st != nil {
		p := principalOf(r)
		var list []logAlert
		var err error
		if p.scoped() {
			// AP Apartments v1.5, Blocks 10d and 12: its own account's, the made
			// users', and those of its rooms inside its windows
			list, err = s.scopedAllAlerts(r.Context(), st, p)
		} else {
			list, err = s.logAlerts(r.Context(), st, p)
		}
		if err != nil {
			return err
		}
		marks := s.seenOf(r)
		var names nameRule
		if p.scoped() {
			if names, err = s.scopedNames(r.Context(), st, p); err != nil {
				return err
			}
		}
		for _, a := range list {
			if p.scoped() {
				a = names.alert(a)
			}
			seen := marks.seen(a.ID)
			if a.ID <= after || seen && !withSeen {
				continue
			}
			if withSeen {
				a.Seen = &seen
			}
			if withLines {
				a.Line = a.line
			}
			out.Alerts = append(out.Alerts, a)
		}
	}
	for _, a := range out.Alerts {
		if a.Level == "error" || out.Level == "" {
			out.Level = a.Level
		}
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// settleLogAlert handles POST /api/v1/log/alerts/{id}/settle (AP
// OpenAlerts, D10-B, D12-A, D14-A): the open alert of that id among the
// signed-in person's alerts, or among those on their own name
// (ownAlerts), which need not be among them (AP FailedSignIns v1.0), of a
// kind a person settles, is settled for everyone by a settled line at
// info in its log, the Cube's or the server's, with the line and its
// kind, the person named; the settled line of one of namedKinds is the
// audit's (D10-A).
// One of namedKinds among the alerts that the person may not settle
// (signInRights) is 403, as is, for a scoped principal, an alert of its
// rooms listed to it that a person settles: the house's to settle (D66-A). An id that is no open alert of the person's is
// 404, also one already settled and an audit line that the person does
// not see; one of a kind that only something else settles, a device's
// flag among them, 409. One settle at a time, so that a second finds
// the first's line.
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
	var list []logAlert
	if p.scoped() {
		// a scoped principal sees those of scopedAllAlerts, and settles its
		// own failed sign-ins and the made users' alone (10d, D62-A, D66-A,
		// Block 12): an alert of the house outside its rooms and its windows
		// is as unknown to it as an id no alert has, one inside is listed
		// but the house's to settle (403 where a person settles it, else 409)
		if list, err = s.scopedAllAlerts(r.Context(), st, p); err != nil {
			return err
		}
	} else if list, err = s.logAlerts(r.Context(), st, p); err != nil {
		return err
	}
	asked := func(a logAlert) bool { return a.ID == id }
	i := slices.IndexFunc(list, asked)
	if i < 0 {
		// An alert on a person's own name is theirs to settle also where it
		// is not among their alerts.
		if list, err = s.ownAlerts(r.Context(), st, p); err != nil {
			return err
		}
		if i = slices.IndexFunc(list, asked); i < 0 {
			return refuse(http.StatusNotFound, codeAlertUnknown, id)
		}
	}
	a := list[i]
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
