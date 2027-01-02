// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// An event's line in the process log (AP OneLog v1.1, Block 5): every
// event the log keeps is also one line of serve's log, written from the
// event itself, so that the two say the same and no separate slog call
// repeats it. The line carries the event's level, its source and kind,
// the Cube, the device and its serial, the command and who started it,
// then what the event says in short. The process log is then the log's
// rows and the lines the store cannot hold: the proxy's, the
// connection's retries, the listeners, the store's own faults.

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// eventMessages are the lines' messages where a kind's words do not say
// it, kept as the separate lines said them before; failedMessages those
// of a server's job that did not happen, which says why in its error.
var (
	eventMessages = map[string]string{
		"state":                 "device state",
		"config_run":            "settings run",
		"config_run_room":       "settings run of a room",
		"battery":               "device battery level",
		"wall_reset":            "wall thermostat came back on another mode",
		"error_reset":           "communication error reset at the device's report",
		"connected":             "cube connected",
		"disconnected":          "cube connection lost",
		"cube_found":            "cube found on the LAN",
		"cube_gone":             "cube gone from the LAN",
		"address_changed":       "cube address from discovery",
		"paired":                "device paired",
		"proxy_connected":       "proxy: client connected",
		"proxy_disconnected":    "proxy: client disconnected",
		"proxy_refused":         "proxy: cube not connected, refusing client",
		"proxy_discarded":       "proxy: duty cycle exhausted, answering client with a discard",
		"proxy_deleted":         "proxy: devices deleted by a client",
		"proxy_delete_refused":  "proxy: delete refused",
		"proxy_pairing":         "proxy: pairing for a client",
		"proxy_warning":         "proxy: warning",
		"proxy_reset_refused":   "proxy: factory reset refused, no window open",
		"proxy_command_refused": "proxy: a command to radio address 000000 refused",
		"device_forgotten":      "device forgotten",
		"device_revived":        "device life revived",
		"device_replaces":       "device replaces another",
		"device_returned":       "replaced device returned",
		"backup":                "backup taken",
		"reboot":                "reboot requested",
		"reboot_cancelled":      "reboot taken back",
		"restart":               "restart requested",
		"update":                "update requested",
		"update_postponed":      "automatic update postponed: held back until the window closed",
		"open_setup":            openSetupMessage,
		"settled":               "alert settled by a person",
		"unit_acknowledged":     "heating unit: command done",
		"unit_refused":          "heating unit: command refused by the source",
		"unit_unanswered":       "heating unit: command not answered",
		"unit_late":             "heating unit: command confirmed late",
		"unit_cancelled":        "heating unit: command ended by the server",
		"unit_mode":             "heating unit: mode changed",
		"unit_label":            "heating unit: label set",
		"unit_label_remove":     "heating unit: label removed",
		"unit_describe":         "heating unit: described",
		"unit_delete":           "heating unit: removed",
		"unit_change":           "heating unit: changed",
		"unit_settled":          "alert of a heating unit settled by a person",
		"key_file":              keyFileMessage,
		"key_file_ok":           keyFileOKMessage,
		"time_zone":             timeZoneMessage,
		"time_zone_ok":          timeZoneOKMessage,
		"proxy_apartments":      proxyApartmentsMessage,
		"clock_set":             "the cube accepted the server's time, which it sends on to its devices by radio",
	}
	failedMessages = map[string]string{
		"backup":       "backup failed",
		"reboot":       "reboot not started",
		"restart":      "restart not started",
		"update":       "update helper not started",
		"restore_done": "restore failed",
		"restore_step": "restore step failed",
	}
)

// eventMessage is an event's line's message: its kind's own, else the
// kind's words.
func eventMessage(ev event) string {
	if more, ok := ev.Summary["more"].(int); ok && ev.Source == "proxy" {
		text := fmt.Sprintf("proxy: %d more events", more)
		if more == 1 {
			text = "proxy: 1 more event"
		}
		if like, ok := ev.Summary["like"].(int64); ok {
			text += fmt.Sprintf(" like #%d", like)
		}
		return text
	}
	if more, ok := ev.Summary["more"].(int); ok && ev.Kind == "command" {
		text := fmt.Sprintf("%d more failed commands of proxy clients", more)
		if more == 1 {
			text = "1 more failed command of proxy clients"
		}
		if ev.Summary["rest"] == true {
			return text + ", for other devices or rooms"
		}
		if like, ok := ev.Summary["like"].(int64); ok {
			text += fmt.Sprintf(" like #%d", like)
		}
		return text
	}
	switch ev.Kind {
	case "mail":
		switch ev.Summary["state"] {
		case "paused":
			return "mail paused: the mail settings or the smarthost's set-up are wrong"
		case "failing":
			return "mail not sent, tried again later"
		case "refusing":
			return "mail refused for one recipient after another: the smarthost's set-up may be wrong"
		case mailStateRestored:
			return "mail is off: the users were restored from a backup; switch it on or dismiss this"
		case mailStateSwitchedOn:
			return "mail switched on again after the restore"
		case mailStateDismissed:
			return "the restore's warning dismissed: mail stays off"
		case mailStateNoticesOff:
			return "security notices are switched off"
		case mailStateNoticesOn:
			return "security notices are switched on again"
		}
		return "mail goes out again"
	case "proxy_refused":
		if ev.Summary["why"] == "connections" {
			return "proxy: too many connections from the address, refusing client"
		}
	case "proxy_reset_refused":
		switch ev.Summary["why"] {
		case proxy.ResetWaiting:
			return "proxy: factory reset refused, another one waits for the cube"
		case proxy.ResetBusy:
			return "proxy: factory reset refused, a restore, a settings run or a change of the cube is going"
		case proxy.ResetWrongCube:
			return "proxy: factory reset refused, the cube connected is not the listener's"
		case proxy.ResetOffline:
			return "proxy: factory reset refused, the cube is not connected"
		case proxy.ResetDropped:
			return "proxy: factory reset not sent, the window closed, the client left or the cube changed before its turn"
		}
	case "proxy_discarded":
		if ev.Summary["why"] == "rate" {
			return "proxy: too many radio commands a minute, answering client with a discard"
		}
	case "key_file":
		if ev.Summary["occasion"] == store.OccasionNewKey {
			return keyFileNewKeyMessage
		}
	case "command":
		if state, ok := ev.Summary["state"].(string); ok {
			return "command " + state
		}
	case "structure":
		switch {
		case ev.Summary["outcome"] == "done":
			return "structure change done, the cube's free memory slots back"
		case ev.Summary["no_reading"] == true:
			return "structure change not confirmed, no budget read from the cube since"
		default:
			return "structure change not confirmed, memory slots still held"
		}
	case "unconfirmed":
		switch ev.Summary["outcome"] {
		case "confirmed_late":
			return "write shown by the device after its deadline"
		case outcomeResent:
			return "room setpoint not shown by every thermostat in time, sent once more"
		case outcomeNotResent:
			return "room setpoint not shown by every thermostat in time, not sent once more"
		case outcomeResendFail:
			return "room setpoint not sent once more"
		case outcomeResendOK:
			return "room setpoint sent once more, shown by every thermostat"
		case outcomeResendNot:
			return "room setpoint sent once more, still not shown by every thermostat in time"
		}
		return "write not shown by its devices in time"
	case "slots":
		switch ev.Summary["state"] {
		case slotsStateFull:
			return "the cube's memory slots stay full with nothing of the server's in flight: radiograms held for devices that do not answer, a reboot of the cube drops them"
		case slotsStateLow:
			return "few of the cube's memory slots are free with nothing of the server's in flight: radiograms held for devices that do not answer, a reboot of the cube drops them"
		}
		return "the cube's memory slots are free again"
	case "mismatch":
		finding := summaryText(&ev, "finding")
		if why := summaryText(&ev, "why"); why != "" {
			finding += " (" + why + ")"
		}
		if ev.Summary["state"] == "found" {
			return "the cube's device configurations and its room list differ: " + finding
		}
		return "the cube's device configurations and its room list agree again: " + finding
	case "error_watch":
		flag := "communication error"
		if ev.Summary["flag"] == flagLink {
			flag = "link error"
		}
		switch ev.Summary["what"] {
		case watchBack:
			return "communication error back after its automatic reset, no automatic reset until it stays clear a day"
		case watchLasting:
			return flag + " set for 24 hours"
		case watchClear:
			return flag + " clear again"
		}
	case "disagree":
		switch ev.Summary["outcome"] {
		case "differ":
			return "the room's members disagree"
		case "resent":
			return "the room's state sent again to its members"
		case "resend_failed":
			return "the room's state not sent again"
		case "not_resent":
			return "the room's members still disagree, the room's state not sent again"
		case "agree":
			return "the room's members agree again"
		}
	case "drift":
		switch ev.Summary["outcome"] {
		case "not_following":
			return "device does not follow its week programme, its clock or programme suspect"
		case "follows":
			return "device follows its week programme again"
		case "left_auto":
			return "device no longer in auto mode"
		}
	case "cube_clock":
		if ev.Summary["state"] == clockStateOff {
			return "the cube's clock is more than 5 minutes off the server's: set the clocks"
		}
		return "the cube's clock agrees with the server's again"
	case "clock":
		switch ev.Summary["level"] {
		case clockWarn:
			return "the device's clock is off the server's by the warning's limit or more: set the clocks"
		case clockError:
			return "the device's clock is off the server's by the error's limit or more: set the clocks"
		}
		return "the device's clock agrees with the server's again"
	case "hold":
		switch ev.Summary["reason"] {
		case engine.HoldDutyCycle:
			return "radio duty cycle exhausted, holding radio commands until the budget is read again"
		case engine.HoldMemorySlots:
			return "few free memory slots on the cube, holding radio commands"
		}
	}
	if ev.Error != "" {
		if m, ok := failedMessages[ev.Kind]; ok {
			return m
		}
	}
	if m, ok := eventMessages[ev.Kind]; ok {
		return m
	}
	return strings.ReplaceAll(ev.Kind, "_", " ")
}

// eventLine writes a settled event's line to log, a logger without a
// source of its own, for the Cube of serial ("" for the server's).
func eventLine(log *slog.Logger, serial string, ev event) {
	// Every live event passes here before it is stored or kept in the
	// ring, so a level nobody knows is said here, once.
	level, ok := store.ParseLevel(ev.Level)
	if !ok && log != nil {
		log.Error("log: an event of an unknown level, kept as info", "level", ev.Level, "kind", ev.Kind)
	}
	ctx := context.Background()
	if log == nil || !log.Enabled(ctx, slog.Level(level)) {
		return
	}
	attrs := []slog.Attr{slog.String("source", ev.Source), slog.String("kind", ev.Kind)}
	add := func(key string, v any) { attrs = append(attrs, slog.Any(key, v)) }
	if serial != "" {
		add("cube", serial)
	}
	if ev.Device != "" {
		add("device", ev.Device)
	}
	if ev.Serial != "" && ev.Serial != serial {
		add("serial", ev.Serial)
	}
	if ev.Command != 0 {
		add("command", ev.Command)
	}
	switch {
	case ev.By != nil || ev.RealUser != nil:
		add("by", chainName(ev)) // an integration's user by its chain
	case ev.userID != 0:
		add("user_id", ev.userID)
	}
	if ev.Error != "" {
		add("error", ev.Error)
	}
	if dv, ok := ev.State.(view.Device); ok && ev.Kind == "state" {
		// The device's values, as the state line said them before.
		kv := stateAttrs(serial, dv)
		for i := 4; i+1 < len(kv); i += 2 { // after its cube and device
			add(kv[i].(string), kv[i+1])
		}
	}
	if len(ev.Changes) > 0 {
		add("changed", changedNames(ev.Changes))
	}
	if ev.Cube != nil {
		add("ip", ev.Cube.Address)
		if ev.Cube.MAC != "" {
			add("mac", ev.Cube.MAC)
		}
	}
	if ev.Paired != nil {
		add("type", ev.Paired.Type.String())
		if ev.Serial == "" {
			add("serial", ev.Paired.Serial)
		}
	}
	if r := ev.Restore; r != nil {
		add("id", r.ID)
		if r.Step != 0 {
			add("step", r.Step)
		}
		add("steps", r.Steps)
		if r.What != "" {
			add("what", r.What)
		}
		if r.Discarded {
			add("discarded", true)
		}
		if ev.Kind == "restore_done" {
			add("sent", r.Sent)
		}
	}
	keys := make([]string, 0, len(ev.Summary))
	for k := range ev.Summary {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		add(k, summaryValue(ev.Summary[k]))
	}
	log.LogAttrs(ctx, slog.Level(level), eventMessage(ev), attrs...)
}

// summaryValue is a summary's value as a line prints it: a list or a
// map in short rather than as Go writes it.
func summaryValue(v any) any {
	switch x := v.(type) {
	case []string:
		return strings.Join(x, ",")
	case map[string]any, []any:
		return fmt.Sprint(x)
	}
	return v
}

// line writes the event's line for the Cube.
func (rt *runtime) line(ev event) { eventLine(rt.evlog, rt.cubeSerial(), ev) }
