// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of the refusals of a settings run and its plan (AP
// HouseSettings v1.13, Blocks 2 and 4), declared as errcodes.go declares its
// own.
var (
	codeConfigMinAboveMax       = errorCode("config_min_above_max", "device %s: the minimum temperature would be above the maximum", "device")
	codeConfigNothingToSend     = errorCode("config_nothing_to_send", "nothing differs: there is nothing to send")
	codeConfigPlanChanged       = errorCode("config_plan_changed", "the plan has changed since it was made; plan again")
	codeConfigRunRunning        = errorCode("config_run_running", "a settings run of this cube is going already")
	codeConfigRunNone           = errorCode("config_run_none", "no settings run of this cube is going")
	codeConfigRunUnknown        = errorCode("config_run_unknown", "this cube has no settings run %s to retry or undo", "run")
	codeConfigLocked            = errorCode("config_locked", "the settings cannot be changed while the settings run or restore %s is going", "run")
	codeConfigBackupNotStored   = errorCode("config_backup_not_stored", "the backup before the settings run was not stored: %s", "reason")
	codeConfigFieldNotForDevice = errorCode("config_field_not_for_device", "%s does not apply to device %s", "field", "device")
	codeConfigFieldNotForRoom   = errorCode("config_field_not_for_room", "%s does not apply to room %d", "field", "room")
)
