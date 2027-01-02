// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The audit (docs/store.md section 5): every request that changes
// something is a row, the refused ones included. The api wrapper
// (server.go) records it for every non-GET route that names an action
// below: who (the principal), from where, what (the action, the Cube,
// the target), the request with its secrets removed, and how it went.
// A handler names its target where the path does not (auditTarget) and
// may rename the action (auditAction), as the login does when it fails.
// A request refused before anyone is known (no token, a wrong one, a
// locked-out address) is no row of its own: such requests are one row
// per address and minute with their count, and their bodies are never
// read, so that a loop of them neither fills the store nor reads
// megabytes (refusalAudit).

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/units"
	"go.metaworx.ch/massimo/internal/view"
)

// Limits of what an audit row keeps of a request and its answer.
const (
	// maxAuditBody is the longest request body kept in a row; a longer
	// one is kept as its size.
	maxAuditBody = 4096
	// maxAuditAnswer is how much of an error answer a row keeps.
	maxAuditAnswer = 1024
	// maxRequestBody is how much of a body the wrapper reads ahead for
	// the audit: the restore's limit, plus one byte so that the handler
	// still sees a body over it.
	maxRequestBody = maxBackupBytes + 1
)

// actions names the audit action of every route that changes something.
// A non-GET route without an entry is a test failure (audit_test.go);
// an empty action means the route is not audited.
var actions = map[string]string{
	"POST /api/v1/login":                                         "login",
	"POST /api/v1/login/start":                                   "login.start",
	"POST /api/v1/login/finish":                                  "login",
	"POST /api/v1/login/second":                                  "login",
	"POST /api/v1/login/second/ask":                              "second_factor.ask",
	"POST /api/v1/login/code":                                    "login",
	"POST /api/v1/login/oidc/{key}":                              "login.start",
	"POST /api/v1/login/oidc/finish":                             "login",
	"POST /api/v1/login/key":                                     "login.key",
	"POST /api/v1/login/handover":                                "session.handover",
	"POST /api/v1/login/handover/check":                          "session.handover_check",
	"POST /api/v1/login/handover/discard":                        "",
	"POST /api/v1/me/handover":                                   "",
	"POST /api/v1/logout":                                        "logout",
	"DELETE /api/v1/me/token":                                    "token.revoke",
	"DELETE /api/v1/me/password-mark":                            "password.forget",
	"POST /api/v1/tokens/revoke":                                 "token.revoke_code",
	"POST /api/v1/maintenance/enter":                             "maintenance.enter",
	"POST /api/v1/maintenance/on":                                "maintenance.on",
	"POST /api/v1/maintenance/off":                               "maintenance.off",
	"POST /api/v1/auth/end-sessions":                             "auth.end_sessions",
	"POST /api/v1/auth/remove-passwords":                         "auth.remove_passwords",
	"POST /api/v1/auth/confirm-addresses":                        "auth.confirm_addresses",
	"POST /api/v1/cubes":                                         "cube.add",
	"PUT /api/v1/cubes/{sn}":                                     "cube.update",
	"DELETE /api/v1/cubes/{sn}":                                  "cube.remove",
	"POST /api/v1/cubes/discover":                                "discover",
	"PUT /api/v1/settings":                                       "settings.update",
	"PUT /api/v1/mail":                                           "mail.update",
	"POST /api/v1/mail/test":                                     "mail.test",
	"POST /api/v1/mail/dismiss":                                  "mail.dismiss",
	"POST /api/v1/mail-links/open":                               "", // consumes nothing
	"POST /api/v1/mail-links/register":                           "", // nothing is kept
	"POST /api/v1/mail-links/redeem":                             "mail_link.redeem",
	"POST /api/v1/password-reset":                                "password_reset.request",
	"PUT /api/v1/units/{id}":                                     "unit.describe",
	unitSetRoute:                                                 unitSetAction,
	unitActionRoute:                                              unitRunAction,
	unitConfirmRoute:                                             "", // the source's answer: the command's end is its own line
	"DELETE /api/v1/units/{id}":                                  "unit.delete",
	"PATCH /api/v1/units/{source_key}/state":                     "", // every change at the source: no row for each
	"PUT /api/v1/units/{id}/labels/{lang}":                       "unit.label",
	"DELETE /api/v1/units/{id}/labels/{lang}":                    "unit.label_remove",
	"PUT /api/v1/units/{id}/items/{item}/labels/{lang}":          "unit.label",
	"DELETE /api/v1/units/{id}/items/{item}/labels/{lang}":       "unit.label_remove",
	"PUT /api/v1/cubes/{sn}/devices/{rf}/setpoint":               "setpoint",
	"PUT /api/v1/cubes/{sn}/rooms/{id}/setpoint":                 "setpoint",
	"PUT /api/v1/apartments/{id}/rooms/{room_uid}/setpoint":      "setpoint",
	"PUT /api/v1/apartments/{id}/devices/{device_uid}/setpoint":  "setpoint",
	"PUT /api/v1/apartments/{id}/devices/{device_uid}/lock":      "device.lock",
	"PUT /api/v1/apartments/{id}/rooms/{room_uid}/config":        "room.config",
	"PUT /api/v1/apartments/{id}/rooms/{room_uid}/program":       "room.program",
	"DELETE /api/v1/cubes/{sn}/rooms/{id}":                       "room.delete",
	"PUT /api/v1/cubes/{sn}/rooms/{id}":                          "room.rename",
	"PUT /api/v1/cubes/{sn}/devices/{rf}":                        "device.update",
	"POST /api/v1/cubes/{sn}/devices/{rf}/life":                  "device.life",
	"POST /api/v1/cubes/{sn}/devices/{rf}/life/restore":          "device.life_restore",
	"POST /api/v1/cubes/{sn}/devices/{rf}/life/replace":          "device.life_replace",
	"DELETE /api/v1/cubes/{sn}/devices/{rf}":                     "device.remove",
	"PUT /api/v1/cubes/{sn}/devices/{rf}/lock":                   "device.lock",
	"POST /api/v1/cubes/{sn}/devices/{rf}/battery":               "device.battery",
	"PUT /api/v1/cubes/{sn}/rooms/{id}/config":                   "room.config",
	"PUT /api/v1/cubes/{sn}/devices/{rf}/config":                 "device.config",
	"PUT /api/v1/cubes/{sn}/rooms/{id}/program":                  "room.program",
	"PUT /api/v1/cubes/{sn}/devices/{rf}/program":                "device.program",
	"POST /api/v1/cubes/{sn}/repair/reset":                       "repair.reset",
	"POST /api/v1/cubes/{sn}/rooms/{id}/repair/reset":            "repair.reset",
	"POST /api/v1/cubes/{sn}/rooms/{id}/repair/master":           "repair.master",
	"POST /api/v1/cubes/{sn}/rooms/{id}/repair/unlink-relink":    "repair.unlink_relink",
	"POST /api/v1/cubes/{sn}/rooms/{id}/repair/relink":           "repair.relink",
	"POST /api/v1/cubes/{sn}/devices/{rf}/repair/config":         "repair.config",
	"POST /api/v1/cubes/{sn}/devices/{rf}/repair/place":          "repair.place",
	"POST /api/v1/cubes/{sn}/devices/{rf}/repair/list":           "repair.list",
	"POST /api/v1/cubes/{sn}/rooms/{id}/wakeup":                  "room.wakeup",
	"POST /api/v1/cubes/{sn}/devices/{rf}/wakeup":                "device.wakeup",
	"POST /api/v1/cubes/{sn}/restore/plan":                       "restore.plan",
	"POST /api/v1/cubes/{sn}/restore":                            "restore.start",
	"DELETE /api/v1/cubes/{sn}/restore":                          "restore.abort",
	"POST /api/v1/cubes/{sn}/config/plan":                        "config.plan",
	"POST /api/v1/cubes/{sn}/config/run":                         "config.run",
	"DELETE /api/v1/cubes/{sn}/config/run":                       "config.abort",
	"POST /api/v1/cubes/{sn}/backups":                            "backup.take",
	"DELETE /api/v1/cubes/{sn}/backups/{id}":                     "backup.delete",
	"POST /api/v1/cubes/{sn}/events/ticket":                      "", // a read in disguise
	"POST /api/v1/apartments/{id}/events/ticket":                 "", // a read in disguise
	"POST /api/v1/units/events/ticket":                           "", // a read in disguise
	"POST /api/v1/events/ticket":                                 "", // a read in disguise
	"POST /api/v1/server-proof":                                  "", // a read in disguise
	"POST /api/v1/cubes/{sn}/factory-reset":                      "cube.factory_reset",
	"POST /api/v1/cubes/{sn}/proxy/reset-window":                 "cube.reset_window.open",
	"DELETE /api/v1/cubes/{sn}/proxy/reset-window":               actionResetClosed,
	"POST /api/v1/cubes/{sn}/pairing":                            "pairing.start",
	"DELETE /api/v1/cubes/{sn}/pairing":                          "pairing.stop",
	"POST /api/v1/update":                                        "update.start",
	"PUT /api/v1/update/answer":                                  "update.answer",
	"POST /api/v1/update/backup":                                 "update.backup",
	"POST /api/v1/restart":                                       "server.restart",
	"POST /api/v1/reload":                                        "server.reload",
	"POST /api/v1/cubes/{sn}/reboot":                             "cube.reboot",
	"POST /api/v1/cubes/{sn}/refresh":                            "cube.refresh",
	"POST /api/v1/cubes/{sn}/clock":                              "cube.clock",
	"POST /api/v1/reboot":                                        "server.reboot",
	"DELETE /api/v1/reboot":                                      "server.reboot.cancel",
	"POST /api/v1/users":                                         "user.add",
	"POST /api/v1/invitations":                                   "user.invite",
	"PUT /api/v1/users/{name}":                                   "user.update",
	"DELETE /api/v1/users/{name}":                                "user.remove",
	"POST /api/v1/users/{name}/tokens":                           "token.add",
	"POST /api/v1/users/{name}/register":                         "", // nothing is kept
	"POST /api/v1/users/{name}/email/verify":                     "user.email.verify",
	"POST /api/v1/users/{name}/second-factor":                    "second_factor.start",
	"PUT /api/v1/users/{name}/second-factor":                     "second_factor.on",
	"DELETE /api/v1/users/{name}/second-factor":                  "second_factor.off",
	"POST /api/v1/users/{name}/second-factor/recovery":           "second_factor.renew",
	"POST /api/v1/users/{name}/second-factor/code":               "second_factor.code",
	"POST /api/v1/me/second-factor":                              "second_factor.session",
	"PUT /api/v1/users/{name}/second-factor/provider":            "second_factor.provider",
	"PUT /api/v1/users/{name}/tokens/{id}":                       "token.update",
	"POST /api/v1/users/{name}/tokens/{id}/rekey":                "token.rekey",
	"DELETE /api/v1/users/{name}/tokens/{id}":                    "token.revoke",
	"POST /api/v1/users/{name}/identities":                       "identity.add",
	"PUT /api/v1/users/{name}/identities/{id}":                   "identity.update",
	"DELETE /api/v1/users/{name}/identities/{id}":                "identity.remove",
	"POST /api/v1/users/{name}/identities/link/{key}":            "identity.link.start",
	"POST /api/v1/users/{name}/identities/link/pending/{code}":   "identity.link",
	"DELETE /api/v1/users/{name}/identities/link/pending/{code}": "identity.link.cancel",
	"PUT /api/v1/me/profile":                                     "user.update",
	"POST /api/v1/me/profile/email/verify":                       "user.email.verify",
	"POST /api/v1/me/profile/tokens":                             "token.add",
	"POST /api/v1/me/profile/register":                           "", // nothing is kept
	"POST /api/v1/me/profile/second-factor":                      "second_factor.start",
	"PUT /api/v1/me/profile/second-factor":                       "second_factor.on",
	"DELETE /api/v1/me/profile/second-factor":                    "second_factor.off",
	"POST /api/v1/me/profile/second-factor/recovery":             "second_factor.renew",
	"POST /api/v1/me/profile/second-factor/code":                 "second_factor.code",
	"PUT /api/v1/me/profile/second-factor/provider":              "second_factor.provider",
	"PUT /api/v1/me/profile/tokens/{id}":                         "token.update",
	"POST /api/v1/me/profile/tokens/{id}/rekey":                  "token.rekey",
	"DELETE /api/v1/me/profile/tokens/{id}":                      "token.revoke",
	"POST /api/v1/me/profile/identities":                         "identity.add",
	"PUT /api/v1/me/profile/identities/{id}":                     "identity.update",
	"DELETE /api/v1/me/profile/identities/{id}":                  "identity.remove",
	"POST /api/v1/me/profile/identities/link/{key}":              "identity.link.start",
	"POST /api/v1/me/profile/identities/link/pending/{code}":     "identity.link",
	"DELETE /api/v1/me/profile/identities/link/pending/{code}":   "identity.link.cancel",
	"POST /api/v1/integrations/requests":                         "integration.request",
	"POST /api/v1/integrations/{uuid}/approve":                   "integration.approve",
	"POST /api/v1/integrations/{uuid}/refuse":                    "integration.refuse",
	"POST /api/v1/integrations/{uuid}/accept-instance":           "integration.accept_instance",
	"PUT /api/v1/integrations/{uuid}":                            "integration.update",
	"PUT /api/v1/integrations/{uuid}/users/{id}":                 "integration.link",
	"DELETE /api/v1/integrations/{uuid}":                         "integration.revoke",
	"POST /api/v1/apartments":                                    "apartment.add",
	"PUT /api/v1/apartments/{id}":                                "apartment.update",
	"DELETE /api/v1/apartments/{id}":                             "apartment.remove",
	"PUT /api/v1/apartments/{id}/rooms/{room_uid}":               "apartment.room_add",
	"DELETE /api/v1/apartments/{id}/rooms/{room_uid}":            "apartment.room_remove",
	"POST /api/v1/apartments/{id}/users/{name}/stays":            "apartment.stay_add",
	"PUT /api/v1/apartments/{id}/users/{name}/stays/{stay}":      "apartment.stay_update",
	"DELETE /api/v1/apartments/{id}/users/{name}/stays/{stay}":   "apartment.stay_end",
	"POST /api/v1/providers":                                     "provider.add",
	"PUT /api/v1/providers/{key}":                                "provider.update",
	"DELETE /api/v1/providers/{key}":                             "provider.remove",
	"POST /api/v1/roles":                                         "role.add",
	"PUT /api/v1/roles/{key}":                                    "role.update",
	"PUT /api/v1/cubes/{sn}/rooms/{id}/labels/{lang}":            "room.label",
	"DELETE /api/v1/cubes/{sn}/rooms/{id}/labels/{lang}":         "room.label_remove",
	"PUT /api/v1/cubes/{sn}/devices/{rf}/labels/{lang}":          "device.label",
	"DELETE /api/v1/cubes/{sn}/devices/{rf}/labels/{lang}":       "device.label_remove",
	"PUT /api/v1/apartments/{id}/labels/{lang}":                  "apartment.label",
	"DELETE /api/v1/apartments/{id}/labels/{lang}":               "apartment.label_remove",
	"PUT /api/v1/roles/{key}/labels/{lang}":                      "role.label",
	"DELETE /api/v1/roles/{key}/labels/{lang}":                   "role.label_remove",
	"DELETE /api/v1/roles/{key}":                                 "role.remove",
	"PUT /api/v1/roles/{key}/disabled":                           "role.disable",
	"PUT /api/v1/capabilities/{key}":                             "capability.disable",
	"PUT /api/v1/capabilities/{key}/second-factor":               "capability.second_factor",
	"PUT /api/v1/me/preferences/{key}":                           "preference.set",
	"PATCH /api/v1/me/preferences/{key}":                         "preference.change",
	"DELETE /api/v1/me/preferences/{key}":                        "preference.delete",
	"PUT /api/v1/me/preferences/notify":                          "preference.set",
	"PATCH /api/v1/me/preferences/notify":                        "preference.change",
	"DELETE /api/v1/me/preferences/notify":                       "preference.delete",
	"POST /api/v1/me/push":                                       "push.subscribe",
	"DELETE /api/v1/me/push/{id}":                                "push.unsubscribe",
	"POST /api/v1/log/alerts/{id}/settle":                        "log.settle",
	"POST /api/v1/server-backups":                                "serverbackup.make",
	"POST /api/v1/server-backups/upload":                         "serverbackup.upload",
	"POST /api/v1/server-backups/key-file/settle":                "serverbackup.key_file_settle",
	"PUT /api/v1/server-backups/{id}/pin":                        "serverbackup.pin",
	"POST /api/v1/server-backups/{id}/check":                     "serverbackup.check",
	"POST /api/v1/server-backups/{id}/retry":                     "serverbackup.retry",
	"PUT /api/v1/server-backups/{id}/copies/{target}":            "serverbackup.push",
	"DELETE /api/v1/server-backups/{id}/copies/{target}":         "serverbackup.copy_delete",
	"DELETE /api/v1/server-backups/{id}":                         "serverbackup.delete",
	"POST /api/v1/server-backups/{id}/copies/{target}/pull":      "serverbackup.pull",
	"POST /api/v1/server-backup-targets":                         "serverbackup.target_add",
	"PUT /api/v1/server-backup-targets/{uuid}":                   "serverbackup.target_update",
	"DELETE /api/v1/server-backup-targets/{uuid}":                "serverbackup.target_remove",
	"POST /api/v1/server-backup-targets/{uuid}/test":             "serverbackup.target_test",
	"POST /api/v1/server-backup-keys":                            "serverbackup.key_add",
	"POST /api/v1/server-backup-keys/{uuid}/confirm":             "serverbackup.key_confirm",
	"PUT /api/v1/server-backup-keys/{uuid}":                      "serverbackup.key_update",
	"DELETE /api/v1/server-backup-keys/{uuid}":                   "serverbackup.key_remove",
	"POST /api/v1/server-backups/{id}/restore/plan":              "serverbackup.restore_plan",
	"POST /api/v1/server-backups/{id}/restore":                   "serverbackup.restore",
	"POST /api/v1/server-backups/{id}/check-key":                 "serverbackup.check_key",
	"POST /api/v1/setup/backup":                                  "serverbackup.newbox_upload",
	"POST /api/v1/setup/backup/list":                             "serverbackup.newbox_list",
	"POST /api/v1/setup/backup/fetch":                            "serverbackup.newbox_fetch",
	"POST /api/v1/setup/backup/plan":                             "serverbackup.newbox_plan",
	"POST /api/v1/setup/backup/restore":                          "serverbackup.newbox_restore",
}

// actionFactorReset is the name a handler gives its row (auditAction):
// DELETE …/second-factor is a reset where the factor is another user's.
const actionFactorReset = "second_factor.reset"

// actionPasswordResetRedeem is the name a redeemed reset link gives its
// row, which is registered as any mailed link's.
const actionPasswordResetRedeem = "password_reset.redeem"

// renamedActions are the actions no route is registered with, a handler
// renaming its row to one; each says its line in changeLines too.
var renamedActions = []string{actionFactorReset, actionPasswordResetRedeem}

// streamedBodies are the routes whose body the audit does not read
// ahead: a server backup uploaded, of up to gigabytes, which the handler
// streams to a file; its row keeps the body's absence.
var streamedBodies = map[string]bool{"POST /api/v1/server-backups/upload": true, "POST /api/v1/setup/backup": true}

// changeLines says which line of the log each audited action writes once
// it succeeded (AP Logging v1.1, Block 6): "change", a line under
// Configuration with who made it, the setpoints included; "system", none
// here, its handler writing its own line (systemlog.go); "" none: a
// sign-in, a preference or a push subscription, a search, a restore's
// plan. TestEveryActionHasALine holds it to actions.
var changeLines = map[string]string{
	"login": "", "login.start": "", "login.key": "", "session.handover": "", "session.handover_check": "", "logout": "", "password.forget": "", "preference.set": "", "preference.change": "", "preference.delete": "", "discover": "", "restore.plan": "", "config.plan": "",
	"push.subscribe": "", "push.unsubscribe": "", "identity.link.start": "", "identity.link.cancel": "",
	// the sign-in's line, and the mode's own (maintenance.go)
	"maintenance.enter": "", "maintenance.on": "system", "maintenance.off": "system",
	// the step's own lines, written in its transaction (invalidate_api.go)
	"auth.end_sessions": "system", "auth.remove_passwords": "system", "auth.confirm_addresses": "system",
	"update.start": "system", "update.answer": "change", "update.backup": "system", "server.restart": "system", "server.reload": "system", "server.reboot": "system",
	"server.reboot.cancel": "system", "unit.set": "system", "unit.action": "system", "backup.take": "system", "backup.delete": "system", "restore.start": "system", "restore.abort": "system", "config.run": "system", "config.abort": "system", "log.settle": "system",
	"cube.add": "change", "cube.update": "change", "cube.remove": "change", "cube.reboot": "change", "cube.refresh": "change", "cube.clock": "change", "settings.update": "change",
	// a test mail changes nothing
	"mail.update": "change", "mail.test": "", "mail.dismiss": "change",
	// what a link does is its own change's to say (Blocks 6, 9 and 10)
	"mail_link.redeem": "",
	// a request for a reset changes nothing, and a reset's password is the
	// log's own line (mail_reset.go)
	"password_reset.request": "", "password_reset.redeem": "",
	// it changes nothing: the audit row says that it was asked
	"second_factor.ask":  "",
	"cube.factory_reset": "change", "cube.reset_window.open": "change", "cube.reset_window.close": "change",
	"setpoint": "change", "room.delete": "change", "room.rename": "change", "device.update": "change", "device.remove": "change",
	"device.lock": "change", "device.battery": "change", "room.config": "change", "device.config": "change", "room.program": "change", "device.program": "change",
	"pairing.start": "change", "pairing.stop": "change", "device.life": "change", "device.life_restore": "change", "device.life_replace": "change",
	"repair.reset": "change", "repair.master": "change", "repair.relink": "change", "repair.unlink_relink": "change",
	"repair.config": "change", "repair.place": "change", "repair.list": "change", "room.wakeup": "change", "device.wakeup": "change",
	// the verification mail sent again changes nothing: the outbox's own lines say what became of it
	"user.email.verify": "",
	"user.add":          "change", "user.invite": "change", "user.update": "change", "user.remove": "change", "token.add": "change", "token.update": "change", "token.rekey": "change", "token.revoke": "change", "token.revoke_code": "change",
	"identity.add": "change", "identity.update": "change", "identity.link": "change", "identity.remove": "change", "provider.add": "change", "provider.update": "change", "provider.remove": "change",
	"apartment.add": "change", "apartment.update": "change", "apartment.remove": "change", "apartment.room_add": "change", "apartment.room_remove": "change",
	"apartment.stay_add": "change", "apartment.stay_update": "change", "apartment.stay_end": "change",
	"room.label": "change", "room.label_remove": "change", "device.label": "change", "device.label_remove": "change",
	"apartment.label": "change", "apartment.label_remove": "change", "role.label": "change", "role.label_remove": "change",
	"integration.request": "change", "integration.approve": "change", "integration.refuse": "change", "integration.accept_instance": "change",
	"integration.update": "change", "integration.revoke": "change", "integration.link": "change",
	"role.add": "change", "role.update": "change", "role.remove": "change", "role.disable": "change", "capability.disable": "change", "capability.second_factor": "change",
	// a secret asked for changes nothing until its first code
	"second_factor.start": "", "second_factor.on": "change", "second_factor.off": "change", "second_factor.renew": "change", actionFactorReset: "change", "second_factor.code": "change", "second_factor.session": "change", "second_factor.provider": "change",
	// the server's backups: a job writes its own server_backup lines
	// (serverbackups.go), a test of a target none
	"serverbackup.make": "system", "serverbackup.upload": "system", "serverbackup.check": "system", "serverbackup.retry": "system",
	"serverbackup.push": "system", "serverbackup.pull": "system", "serverbackup.target_test": "", "serverbackup.key_file_settle": "",
	"serverbackup.pin": "change", "serverbackup.copy_delete": "change", "serverbackup.delete": "change", "serverbackup.target_add": "change", "serverbackup.target_update": "change",
	"serverbackup.target_remove": "change", "serverbackup.key_add": "change", "serverbackup.key_confirm": "change", "serverbackup.key_remove": "change",
	"serverbackup.key_update": "change",
	// a restore: the backup it takes first writes its line, and the
	// server restarts; its plan and a check with the key change nothing
	"serverbackup.restore": "system", "serverbackup.restore_plan": "", "serverbackup.check_key": "",
	// a new box started from a backup (newbox.go): the restart after the
	// restore writes its line; the backup handed, a target's list and
	// the plan change nothing of the store
	"serverbackup.newbox_restore": "system", "serverbackup.newbox_upload": "", "serverbackup.newbox_list": "", "serverbackup.newbox_fetch": "",
	"serverbackup.newbox_plan": "",
	// a heating unit's lines, read by who sees the unit (unit_log.go): a
	// delete's is written with it (Store.DeleteUnit)
	"unit.describe": "change", "unit.delete": "system", "unit.label": "change", "unit.label_remove": "change",
}

// noCommand are the actions that are audited but are no command: they
// send nothing to a Cube and a retry of them is harmless (commands.go).
// A revoke by code is among them: anyone may post one, and its retry
// is the same 204.
var noCommand = map[string]bool{"unit.describe": true, "unit.delete": true, "unit.label": true, "unit.label_remove": true, "login": true, "login.start": true, "login.key": true, "session.handover": true, "session.handover_check": true, "logout": true, "password.forget": true, "integration.request": true, "preference.set": true, "preference.change": true, "preference.delete": true,
	"push.subscribe": true, "push.unsubscribe": true, "server.reload": true, "identity.link.start": true,
	"identity.link.cancel": true, "maintenance.enter": true, "maintenance.on": true, "maintenance.off": true, "serverbackup.upload": true, "serverbackup.target_test": true, "token.revoke_code": true,
	// a restore replaces the commands themselves, and its plan and a
	// check with the key send nothing
	"serverbackup.restore": true, "serverbackup.restore_plan": true, "serverbackup.check_key": true,
	// a new box's: its restore as a restore, the rest send nothing
	"serverbackup.newbox_upload": true, "serverbackup.newbox_list": true, "serverbackup.newbox_fetch": true, "serverbackup.newbox_plan": true,
	"serverbackup.newbox_restore": true,
	// a second factor's answers hold its secret, its recovery codes or a
	// one-time code, shown once: no command row keeps them
	"second_factor.start": true, "second_factor.on": true, "second_factor.off": true, "second_factor.renew": true, "second_factor.code": true, "second_factor.session": true, "second_factor.provider": true,
	// mail's bodies hold a password or an address, whose hash no row keeps
	"mail.update": true, "mail.test": true,
	// a link's redeem holds its token, and its second try is refused
	"mail_link.redeem": true,
	// they hold what was asked for, a token or a password
	"password_reset.request": true, "password_reset.redeem": true,
	// its body is a pending step, whose hash no row keeps
	"second_factor.ask": true,
	// their bodies hold a password, and an answer the owners' one-time
	// codes, shown once
	"auth.end_sessions": true, "auth.remove_passwords": true, "auth.confirm_addresses": true,
	// an invitation's answer holds its code, in its links and QR code too
	"user.invite": true}

// unkeptBodies are the routes whose body no audit row and no log line
// keeps, its size alone: a unit's description holds the source's labels,
// which the holders of audit, another integration among them, are not to
// read unless they see the unit. A refusal's message may repeat them, so
// the row of a refused one keeps the error's code alone, and no error where it
// has none. An owner's label of a unit is kept the same way: it is read with
// the unit alone. So are a command's value and parameters, and its source's
// answer.
var unkeptBodies = map[string]bool{unitSetRoute: true, unitActionRoute: true, unitConfirmRoute: true, "PUT /api/v1/units/{id}": true, "DELETE /api/v1/units/{id}": true,
	"PUT /api/v1/units/{id}/labels/{lang}": true, "DELETE /api/v1/units/{id}/labels/{lang}": true,
	"PUT /api/v1/units/{id}/items/{item}/labels/{lang}": true, "DELETE /api/v1/units/{id}/items/{item}/labels/{lang}": true}

// bodyBounds are the routes that take less than maxRequestBody: no more
// than one byte past their bound is read ahead, by which their handler
// knows a longer body.
var bodyBounds = map[string]int64{
	unitSetRoute:                             units.MaxDescription,
	unitActionRoute:                          units.MaxDescription,
	unitConfirmRoute:                         units.MaxDescription,
	"PUT /api/v1/units/{id}":                 units.MaxDescription,
	"PATCH /api/v1/units/{source_key}/state": units.MaxDescription,
	"DELETE /api/v1/units/{id}":              units.MaxDescription,

	"PUT /api/v1/units/{id}/labels/{lang}":                 units.MaxDescription,
	"DELETE /api/v1/units/{id}/labels/{lang}":              units.MaxDescription,
	"PUT /api/v1/units/{id}/items/{item}/labels/{lang}":    units.MaxDescription,
	"DELETE /api/v1/units/{id}/items/{item}/labels/{lang}": units.MaxDescription,
}

// keptBody is the body of a's request as its row and its log line keep it.
func keptBody(a *auditInfo) json.RawMessage {
	if unkeptBodies[a.pattern] {
		return nil
	}
	return redacted(a.body, routeSecrets[a.pattern]...)
}

// secretFields are the body fields an audit row never keeps, and the
// answer's a command row never keeps: a server backup target's secret, a
// key made, shown once, and its last six characters typed back; a
// recipient pasted, which may be a secret key pasted by mistake; the
// key file of a restore, identity_key. A body's field is matched against
// them as isSecret says, in any letter case.
var secretFields = []string{"password", "current_password", "token", "record", "proof", "login", "ke1", "ke3", "client_secret", "code",
	"secret", "identity", "key_file", "identity_key", "last_six", "recipient", "recovery", "setup_code", "factor_code"}

// routeSecrets are the body fields that are secret on one route alone,
// beside secretFields: pending is elsewhere a list or a count. Of a push
// subscription, endpoint and keys.auth let their holder reach the device,
// and keys.p256dh, though public, is kept out too, as a recipient is: a
// client may put the one in the other's place. The names are too general
// to be secret on every route (a backup target's config has an endpoint).
var routeSecrets = map[string][]string{
	"POST /api/v1/login/second":      {"pending", "request", "confirm"},
	"POST /api/v1/maintenance/enter": {"key"},
	"POST /api/v1/me/push":           {"endpoint", "auth", "p256dh"},
	"POST /api/v1/login/second/ask":  {"pending"},
	// the login name or address a reset was asked for is in no row
	"POST /api/v1/password-reset": {"name"},
	// the test mail's recipient is in no row (AP Mail v1.0); the CA text
	// is not kept as sent, which may be a pasted private key: the row has
	// the stored certificates' fingerprint
	"PUT /api/v1/mail":       {"ca"},
	"POST /api/v1/mail/test": {"to"},
	// a user's address is in no row (AP Mail v1.0, Block 6): the change
	// line says only whether one waits and whether one is in effect. The
	// address a provider account is assigned by is one too
	"POST /api/v1/users":                       {"email", "drop_pending"},
	"PUT /api/v1/users/{name}":                 {"email", "drop_pending"},
	"PUT /api/v1/me/profile":                   {"email", "drop_pending"},
	"POST /api/v1/users/{name}/identities":     {"email"},
	"PUT /api/v1/users/{name}/identities/{id}": {"email"},
	"POST /api/v1/me/profile/identities":       {"email"},
	"PUT /api/v1/me/profile/identities/{id}":   {"email"},
}

// userAddressFields are the fields of a user's answer that hold an address,
// or say something of one: none is kept by a command row.
var userAddressFields = []string{"email", "email_pending", "email_kept", "email_kept_until", "email_blocked"}

// identityAddressFields are the fields of an identity's answer that hold an
// address.
var identityAddressFields = []string{"email", "addresses"}

// answerSecrets are the fields of one route's answer that its command row
// never keeps, beside secretFields: a user's address (AP Mail v1.0, Block
// 6), which a replay of the request then answers without.
var answerSecrets = map[string][]string{
	"PUT /api/v1/users/{name}":                                 userAddressFields,
	"PUT /api/v1/me/profile":                                   userAddressFields,
	"POST /api/v1/users/{name}/email/verify":                   userAddressFields,
	"POST /api/v1/me/profile/email/verify":                     userAddressFields,
	"POST /api/v1/users/{name}/identities":                     identityAddressFields,
	"PUT /api/v1/users/{name}/identities/{id}":                 identityAddressFields,
	"POST /api/v1/users/{name}/identities/link/pending/{code}": identityAddressFields,
	"POST /api/v1/me/profile/identities":                       identityAddressFields,
	"PUT /api/v1/me/profile/identities/{id}":                   identityAddressFields,
	"POST /api/v1/me/profile/identities/link/pending/{code}":   identityAddressFields}

// addressWrite reports whether a request sets or removes an address, which
// leaves no command row: the row keeps an unsalted hash of the body, from
// which the address can be guessed, as mail's routes keep none (noCommand).
// The routes that take one are those of routeSecrets naming "email".
func addressWrite(a *auditInfo) bool {
	also := routeSecrets[a.pattern]
	if !slices.Contains(also, "email") {
		return false
	}
	var body map[string]any
	// the first value alone, as the handler reads it: what follows it keeps
	// no request from setting the address
	if json.NewDecoder(bytes.NewReader(a.body)).Decode(&body) != nil {
		return false
	}
	for k := range body {
		// in any case of its letters, as encoding/json takes it
		if isSecret(k, []string{"email", "drop_pending"}) {
			return true
		}
	}
	return false
}

// auditInfo is one audited request on its way through the wrapper.
type auditInfo struct {
	action  string
	target  string
	cubeID  int64
	pattern string
	path    string
	method  string
	body    []byte
	bodyLen int
	started time.Time
	p       *principal
	w       *statusWriter
	// authorized is whether the request was let through to its handler: a
	// 404 on one that was not is its route's scope mode's, a refusal
	// (route_modes.go), not a failure.
	authorized bool
	// commandID and commandUUID are the command the request is
	// (commands.go), 0 for none; skip says the request was answered
	// from an earlier command and leaves no row.
	commandID   int64
	commandUUID string
	skip        bool
	// room is the room of the device the path names, as the request
	// found it, for the log's room_id of one removed by it.
	room uint8
	// sn is the Cube the path names; changes and subject what a handler
	// tells the log's change line (auditChange, auditSubject).
	sn      string
	changes map[string]view.Change
	subject map[string]any
	// affected counts the users the change made need a second factor
	// (auditAffected).
	affected int
	// keyed is what of the path a.path does not keep and an Idempotency-Key
	// is still bound to: the action a unit is run with.
	keyed string
	// unit is the row (units.id) of the heating unit the request changed
	// (auditUnit); unchanged says that it changed nothing (auditUnchanged).
	unit      int64
	unchanged bool
	// unitKey is the source's unit of a description put, by which its line
	// is bounded (auditUnitKey).
	unitKey unitLineKey
	// detail is what a handler adds to the row's detail (auditHandover).
	detail map[string]any
}

// auditHandover tells the row of an exchange of a handover token whose it
// is and the two sessions, the one that ended and the one made.
func auditHandover(r *http.Request, got store.HandedOver) {
	if a := auditOf(r); a != nil {
		a.target = "user:" + got.User.Name
		a.p = &principal{mode: modeUsers, user: got.User, token: got.From}
		a.detail = map[string]any{"from_token": got.From.ID, "to_token": got.To.ID}
	}
}

// auditHandoverCheck tells the row of a check of a handover token that would
// be exchanged whose it is, and the session the exchange would end.
func auditHandoverCheck(r *http.Request, u store.User, from store.Token) {
	if a := auditOf(r); a != nil {
		a.target = "user:" + u.Name
		a.p = &principal{mode: modeUsers, user: u, token: from}
		a.detail = map[string]any{"from_token": from.ID}
	}
}

// auditAffected tells the request's change line how many users the change
// makes need a second factor.
func auditAffected(r *http.Request, n int) {
	if a := auditOf(r); a != nil {
		a.affected = n
	}
}

// auditChange tells the request's change line a value that changed, from
// and to: a Cube's name, a setting.
func auditChange(r *http.Request, name string, from, to any) {
	if a := auditOf(r); a != nil {
		if a.changes == nil {
			a.changes = map[string]view.Change{}
		}
		a.changes[name] = view.Change{From: from, To: to}
	}
}

// auditUnit tells the request's change line the row (units.id) of the unit
// it is of.
func auditUnit(r *http.Request, id int64) {
	if a := auditOf(r); a != nil {
		a.unit = id
	}
}

// auditUnitKey tells the request's change line the source's unit it is of,
// for a line its source can repeat.
func auditUnitKey(r *http.Request, integration int64, source string) {
	if a := auditOf(r); a != nil {
		a.unitKey = unitLineKey{integration, source}
	}
}

// auditUnchanged tells the request that it changed nothing, so that it
// writes no change line.
func auditUnchanged(r *http.Request) {
	if a := auditOf(r); a != nil {
		a.unchanged = true
	}
}

// auditSubject tells the request's change line the user, role or key it
// concerns, as they are then: their ids and names, never a secret.
func auditSubject(r *http.Request, subject map[string]any) {
	if a := auditOf(r); a != nil {
		a.subject = subject
	}
}

const auditKey ctxKey = iota + 1

func auditOf(r *http.Request) *auditInfo {
	a, _ := r.Context().Value(auditKey).(*auditInfo)
	return a
}

// auditDetail adds d to the row's detail.
func auditDetail(r *http.Request, d map[string]any) {
	if a := auditOf(r); a != nil {
		if a.detail == nil {
			a.detail = map[string]any{}
		}
		maps.Copy(a.detail, d)
	}
}

// auditTarget names the target of the request's audit row, where the
// path does not: the user a login names, the user or role created.
func auditTarget(r *http.Request, target string) {
	if a := auditOf(r); a != nil {
		a.target = target
	}
}

// auditAction renames the request's action: login.failed for a login
// that failed.
func auditAction(r *http.Request, action string) {
	if a := auditOf(r); a != nil {
		a.action = action
	}
}

// statusWriter records the status answered and the start of an error
// answer.
type statusWriter struct {
	http.ResponseWriter
	status int
	answer bytes.Buffer
	// keep records the whole answer (up to maxAnswerKept) rather than
	// the start of an error, for a command row.
	keep bool
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	limit := maxAuditAnswer
	if w.keep {
		limit = maxAnswerKept
	}
	if (w.keep || w.status >= 400) && w.answer.Len() < limit {
		w.answer.Write(b[:min(len(b), limit-w.answer.Len())])
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// pathTarget derives the target from the path's values: the device,
// the room, the token, the push subscription, the user, the role or
// capability, or the Cube.
func pathTarget(r *http.Request, pattern string) string {
	switch {
	case r.PathValue("id") != "" && strings.Contains(pattern, "/units/{id}"):
		return "unit:" + units.Cut(r.PathValue("id"), units.MaxKey)
	case r.PathValue("rf") != "":
		return "device:" + strings.ToLower(r.PathValue("rf"))
	case r.PathValue("id") != "" && strings.Contains(pattern, "/apartments/{id}"):
		// The key or uid the path names, as a successful row names the key.
		return "apartment:" + strings.ToLower(r.PathValue("id"))
	case strings.Contains(pattern, "/server-backups/{id}"):
		return "serverbackup:" + r.PathValue("id")
	case strings.Contains(pattern, "/server-backup-targets/{uuid}"):
		return "serverbackup-target:" + r.PathValue("uuid")
	case strings.Contains(pattern, "/server-backup-keys/{uuid}"):
		return "serverbackup-key:" + r.PathValue("uuid")
	case r.PathValue("uuid") != "" && strings.Contains(pattern, "/integrations/"):
		return "integration:" + r.PathValue("uuid")
	case r.PathValue("id") != "" && strings.Contains(pattern, "/tokens/"):
		return "token:" + r.PathValue("id")
	case r.PathValue("id") != "" && strings.Contains(pattern, "/me/push/"):
		return "push:" + r.PathValue("id")
	case r.PathValue("id") != "" && strings.Contains(pattern, "/log/alerts/"):
		return "line:" + r.PathValue("id")
	case r.PathValue("id") != "":
		return "room:" + r.PathValue("id")
	case r.PathValue("name") != "":
		return "user:" + store.NormalName(r.PathValue("name"))
	case r.PathValue("key") != "" && strings.Contains(pattern, "/preferences/"):
		return "preference:" + r.PathValue("key")
	case strings.HasSuffix(pattern, "/me/preferences/notify"):
		// The rules' own routes name their key in the path, not in {key}.
		return "preference:notify"
	case r.PathValue("key") != "" && strings.Contains(pattern, "/capabilities/"):
		return "capability:" + r.PathValue("key")
	case r.PathValue("key") != "":
		return "role:" + r.PathValue("key")
	case r.PathValue("sn") != "":
		return "cube:" + store.NormalSerial(r.PathValue("sn"))
	}
	return ""
}

// recordedPath is the path of r as an audit row keeps it, of a request of
// the route pattern. The path is cleaned first, as the mux cleans it: a
// refusal before the mux's redirect (crossOriginRefused) has the pattern of
// the cleaned path. A unit's action is recorded without its key. A route of a unit's labels ("…/units/{id}/labels/…",
// "…/units/{id}/items/…") holds text of the source and of the caller in its
// path: its row is made from the pattern, the unit's id cut, the language
// where it is one a label has, the item as recordedItem keeps it, and any
// other part of the path "…". It reads the path itself: a refusal noted
// before the mux ran has no path values.
func recordedPath(r *http.Request, pattern string) string {
	escaped := r.URL.EscapedPath()
	clean := path.Clean("/" + escaped)
	if strings.HasSuffix(escaped, "/") && clean != "/" {
		clean += "/"
	}
	if !strings.Contains(pattern, "/units/{id}/items/") && !strings.Contains(pattern, "/units/{id}/labels/") && !strings.Contains(pattern, "/units/{id}/actions/") {
		if clean == escaped {
			return r.URL.Path
		}
		if p, err := url.PathUnescape(clean); err == nil {
			return p
		}
		return "…"
	}
	_, route, _ := strings.Cut(pattern, " ")
	parts, sent := strings.Split(route, "/"), strings.Split(clean, "/")
	for i, part := range parts {
		if !strings.HasPrefix(part, "{") || i >= len(sent) {
			continue
		}
		value, err := url.PathUnescape(sent[i])
		lang := strings.ToLower(value) // as labelLanguage reads it
		switch {
		case err != nil:
		case part == "{item}":
			parts[i] = recordedItem(value)
		case part == "{id}":
			parts[i] = units.Cut(value, units.MaxKey)
		case part == "{lang}" && (lang == defaultLabel || lang != "" && store.ValidLabelLanguage(lang)):
			parts[i] = value
		default:
			parts[i] = "…"
		}
	}
	return strings.Join(parts, "/")
}

// recordedItem is an item of a unit as an audit row keeps it: the heading,
// field or action of a key as it is, an option's field without the value,
// encoded or not, which is the source's text and not for every holder of
// audit, and "…" for
// all else. It keeps what it knows and no more, so that another form of the
// item on the wire is not recorded by itself. Of a field's key that holds
// ":" an option keeps the part before it.
func recordedItem(item string) string {
	if rest, ok := strings.CutPrefix(item, units.ItemOption); ok {
		if field, _, ok := strings.Cut(rest, ":"); ok && units.ValidKey(field) {
			return units.OptionItem(field, "")
		}
		return "…"
	}
	for _, prefix := range []string{units.ItemGroup, units.ItemField, units.ItemAction} {
		if key, ok := strings.CutPrefix(item, prefix); ok && units.ValidKey(key) {
			return item
		}
	}
	return "…"
}

// beginAudit prepares the row of an authenticated request, whose
// answer w records: the body of an authorized one is read ahead and
// handed on; a refused one's is not read.
func (s *Server) beginAudit(w *statusWriter, r *http.Request, pattern, action string, authorized bool) (*auditInfo, *http.Request) {
	a := &auditInfo{action: action, pattern: pattern, path: recordedPath(r, pattern), method: r.Method, started: time.Now(), target: pathTarget(r, pattern), w: w, authorized: authorized}
	if pattern == unitActionRoute {
		a.keyed = r.PathValue("key")
	}
	if rf := r.PathValue("rf"); rf != "" {
		// A device by its serial number, whichever form the path held.
		a.target = s.deviceTarget(r.PathValue("sn"), rf)
		a.room = s.deviceRoomOf(r.PathValue("sn"), rf)
	}
	if r.Body != nil && authorized && !streamedBodies[pattern] {
		a.body = s.readAhead(r, pattern)
		a.bodyLen = len(a.body)
	}
	a.cubeID, a.sn = s.cubeIDOf(r.Context(), r.PathValue("sn")), r.PathValue("sn")
	return a, r.WithContext(context.WithValue(r.Context(), auditKey, a))
}

// readAhead reads the request's body and hands it on, so that nothing
// after it waits for the client.
func (s *Server) readAhead(r *http.Request, pattern string) []byte {
	limit := int64(maxRequestBody)
	if n, ok := bodyBounds[pattern]; ok {
		limit = n + 1
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, limit))
	r.Body.Close()
	if err != nil {
		s.log.Warn("api: body not read", "error", err)
	}
	r.Body = io.NopCloser(bytes.NewReader(b))
	return b
}

// cubeIDOf is the store's id of the Cube a path names, 0 for none.
func (s *Server) cubeIDOf(ctx context.Context, sn string) int64 {
	if sn == "" || s.opts.Store == nil {
		return 0
	}
	if row, ok, err := s.opts.Store.Cube(ctx, sn); err == nil && ok {
		return row.ID
	}
	return 0
}

// resultOf is how a status went, as an audit row says it.
func resultOf(status int) string {
	switch {
	case status < 300:
		return store.ResultOK
	case status == http.StatusUnauthorized, status == http.StatusForbidden, status == http.StatusTooManyRequests:
		return store.ResultRefused
	}
	return store.ResultFailed
}

// redacted is the body as the row keeps it: the JSON object with the secret
// fields replaced wherever they sit, in an object within the body as at
// its top, a refused body's as an accepted one's (secretKeys), when it is
// an object and short; nothing otherwise, as a bare string or a list has no
// key that would say it is secret. also names further fields that are secret
// here (routeSecrets).
func redacted(body []byte, also ...string) json.RawMessage {
	if len(body) == 0 || len(body) > maxAuditBody || !json.Valid(body) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return nil
	}
	if _, object := v.(map[string]any); !object {
		return nil
	}
	keys := secretKeys()
	out, err := json.Marshal(redactValue(v, append(keys, also...)))
	if err != nil {
		return nil
	}
	return out
}

// secretKeys are the keys a row's body never keeps the value of:
// secretFields, and the secret field of every kind of target of the
// server's backups (serverbackup.Kind), which a body may send inside a
// target's config, where the route refuses it.
func secretKeys() []string {
	keys := slices.Clone(secretFields)
	for _, k := range serverbackup.Kinds() {
		if f, ok := k.Secret(); ok {
			keys = append(keys, f.Key)
		}
	}
	return keys
}

// isSecret reports whether a body's or an answer's field name is one of
// keys, matched as encoding/json matches a key to a struct's field, so
// that no spelling a handler takes is kept: under Unicode's simple case
// folding (strings.EqualFold), which covers the ASCII letters' case, the
// long s (U+017F) for s and the Kelvin sign (U+212A) for k. A misspelt
// name (pass_word) is not matched: no handler takes it as the field.
func isSecret(name string, keys []string) bool {
	return slices.ContainsFunc(keys, func(k string) bool { return strings.EqualFold(name, k) })
}

// redactValue replaces the value of every key of keys in v, at any
// depth, with "…" (isSecret).
func redactValue(v any, keys []string) any {
	switch t := v.(type) {
	case map[string]any:
		for k, e := range t {
			if isSecret(k, keys) {
				t[k] = "…"
			} else {
				t[k] = redactValue(e, keys)
			}
		}
	case []any:
		for i := range t {
			t[i] = redactValue(t[i], keys)
		}
	}
	return v
}

// endAudit writes the row once the answer is out.
func (s *Server) endAudit(ctx context.Context, a *auditInfo, remote string) {
	st := s.opts.Store
	if st == nil {
		return
	}
	if a.skip {
		return
	}
	status := a.w.status
	if status == 0 {
		status = http.StatusOK
	}
	result := resultOf(status)
	if !a.authorized && status == http.StatusNotFound {
		// the mode's 404 of a scoped principal on a route that is not its own
		// (AP Apartments v1.5, Block 10, part 10e): refused, as a 403 would be
		result = store.ResultRefused
	}
	detail := map[string]any{"method": a.method, "path": a.path, "status": status, "ms": time.Since(a.started).Milliseconds()}
	maps.Copy(detail, a.detail)
	if a.bodyLen > 0 {
		detail["bytes"] = a.bodyLen
		if body := keptBody(a); body != nil {
			detail["body"] = body
		}
	}
	if status >= 400 && a.w.answer.Len() > 0 {
		var e struct {
			Error string `json:"error"`
			Code  string `json:"code"`
		}
		err := json.Unmarshal(a.w.answer.Bytes(), &e)
		if unkeptBodies[a.pattern] {
			if e.Code != "" {
				detail["error"] = e.Code
			}
		} else if err == nil && e.Error != "" {
			detail["error"] = e.Error
		} else {
			detail["error"] = strings.TrimSpace(a.w.answer.String())
		}
	}
	if a.p != nil && a.p.integration != nil {
		detail["via"] = a.p.integration.UUID
		if f := a.p.actsFor; f != nil {
			detail["for"] = map[string]any{"id": f.Subject, "name": f.Name, "level": f.LastLevel}
		}
	}
	raw, _ := json.Marshal(detail)
	if a.commandID != 0 {
		// The command's steps are written first, so that whoever reads
		// the row reads its steps.
		s.steps.flush(2 * time.Second)
	}
	e := store.AuditEntry{Time: a.started, Remote: remote, Action: a.action, CubeID: a.cubeID, Target: a.target, Detail: raw, Result: result, CommandID: a.commandID}
	if a.p.named() {
		e.EffectiveUserID, e.RealUserID, e.TokenID = a.p.user.ID, a.p.realUserID(), a.p.token.ID
	}
	// The request's context may be over; the row is written anyway.
	if _, err := st.Audit(context.WithoutCancel(ctx), e); err != nil {
		s.log.Error("api: audit row not written", "action", a.action, "error", err)
	}
	if a.commandID != 0 {
		s.endCommand(ctx, a, status)
	}
	if result == store.ResultOK && changeLines[a.action] == "change" && !a.unchanged {
		s.logChange(a)
	}
}

// auditRevokedKeys writes a row token.revoke for each key the request
// revoked on its way, an approval with attach or an integration's revoke,
// beside the request's own row (AP IntegrationLeftovers, D29-A, D39-A):
// the request's principal, address and time, the result ok and the key as
// its target, as a revoke of that key through the API has them, and in
// detail the cause, which is the request's action, the integration's
// uuid, the key's id, uuid and label (name, as tokenSubject names a key)
// and its heirs, [] for none. Each key has the Info line token revoked,
// as that revoke writes it. It is called with the keys the store's call
// returned, whatever it answers: none where its transaction rolled back,
// and those it revoked where only its read after the commit failed.
func (s *Server) auditRevokedKeys(r *http.Request, integration string, keys []store.RevokedKey) {
	st := s.opts.Store
	a := auditOf(r)
	if st == nil || a == nil {
		return
	}
	remote := s.clientIP(r)
	for _, k := range keys {
		heirs := k.Heirs
		if heirs == nil {
			heirs = []int64{}
		}
		raw, _ := json.Marshal(map[string]any{"cause": a.action, "integration": integration,
			"key": map[string]any{"id": k.ID, "uuid": k.UUID, "name": k.Label}, "heirs": heirs})
		e := store.AuditEntry{Time: a.started, Remote: remote, Action: "token.revoke", Target: "token:" + strconv.FormatInt(k.ID, 10), Detail: raw,
			Result: store.ResultOK}
		if a.p.named() {
			e.EffectiveUserID, e.RealUserID, e.TokenID = a.p.user.ID, a.p.realUserID(), a.p.token.ID
		}
		// The request's context may be over; the row is written anyway.
		if _, err := st.Audit(context.WithoutCancel(r.Context()), e); err != nil {
			s.log.Error("api: audit row of a revoked key not written", "token", k.ID, "cause", a.action, "error", err)
		}
		line := []any{"token", k.ID, "cause", a.action, "integration", integration, "remote", remote}
		if len(k.Heirs) > 0 {
			line = append(line, "heirs", k.Heirs)
		}
		s.log.Info("token revoked", line...)
	}
}

// auditBeside writes a row of its own, and its change line, for a change
// a request made beside what its own row says, by the user u: a second
// factor set up by a sign-in. The row has the request's address, time and
// target, and in detail the cause, which is the request's action. subject,
// where given, is what the change concerns (auditSubject), in the detail
// too; the user else.
func (s *Server) auditBeside(r *http.Request, action string, u store.User, subject ...map[string]any) {
	st := s.opts.Store
	a := auditOf(r)
	if st == nil || a == nil {
		return
	}
	detail := map[string]any{"cause": a.action}
	concerns := userSubject(u)
	if len(subject) == 1 {
		concerns, detail["subject"] = subject[0], subject[0]
	}
	raw, _ := json.Marshal(detail)
	e := store.AuditEntry{Time: a.started, Remote: s.clientIP(r), Action: action, Target: a.target, Detail: raw, Result: store.ResultOK,
		EffectiveUserID: u.ID, RealUserID: u.ID}
	// The request's context may be over; the row is written anyway.
	if _, err := st.Audit(context.WithoutCancel(r.Context()), e); err != nil {
		s.log.Error("api: audit row not written", "action", action, "error", err)
	}
	line := *a
	line.action, line.p, line.subject = action, &principal{mode: modeUsers, user: u}, concerns
	s.logChange(&line)
}

// logChange writes the change line of a request that changed something:
// its action, its target (a device by its serial), what it set (the
// request's body, its secrets removed), what changed from and to and the
// user, role or key it concerns, where the handler said; with who made
// it. A Cube's change is the Cube's line, every other the server's.
func (s *Server) logChange(a *auditInfo) {
	summary := map[string]any{"action": a.action}
	if a.target != "" {
		summary["target"] = a.target
	}
	if body := keptBody(a); body != nil {
		var set map[string]any
		if json.Unmarshal(body, &set) == nil && len(set) > 0 {
			summary["set"] = set
		}
	}
	if len(a.changes) > 0 {
		summary["changes"] = a.changes
	}
	if a.subject != nil {
		summary["subject"] = a.subject
	}
	if a.affected > 0 {
		summary["affected"] = a.affected
	}
	// A unit's change is the unit's line, whatever its action, so that a
	// forgotten one is not read by the holders of read.
	if strings.HasPrefix(a.target, "unit:") {
		s.logUnitChange(a, summary)
		return
	}
	ev := event{Kind: "change", Source: "config", Time: a.started, Summary: summary, Command: a.commandID}
	if a.p.named() {
		ev.userID, ev.realUserID = a.p.user.ID, a.p.realUserID()
	}
	if dev, ok := strings.CutPrefix(a.target, "device:"); ok && deviceSerial.MatchString(dev) {
		ev.Serial = strings.ToUpper(dev)
	}
	// A room's own change (a room setpoint, rename, config, programme,
	// delete or repair) carries its room, for the log's room_id (C4).
	if room, ok := strings.CutPrefix(a.target, "room:"); ok {
		if n, err := strconv.Atoi(room); err == nil && n >= 1 && n <= 255 {
			ev.room = uint8(n)
			ev.deletion = a.action == "room.delete"
		}
	}
	sn := a.sn
	if c, ok := strings.CutPrefix(a.target, "cube:"); ok && sn == "" {
		sn = c
	}
	s.mu.RLock()
	rt := s.cubes[strings.ToLower(sn)]
	s.mu.RUnlock()
	if rt != nil && rt.storeID.Load() != 0 {
		if ev.Serial != "" {
			// A device's own change line names it by its serial alone: its
			// radio address too, so that the log has its life and a stream
			// resolves it, and its room for one that has left the list.
			if rf, ok := rt.client.Snapshot().BySerial(ev.Serial); ok {
				ev.Device = rf.String()
			}
			ev.room = rt.serialRoom(ev.Serial)
			if ev.room == 0 {
				ev.room = a.room // it has left the list since
			}
		}
		s.emitBy(rt, ev)
		return
	}
	if sn != "" {
		summary["cube"] = store.NormalSerial(sn)
	}
	s.logServer(ev)
}

// refusalWindow is the span one row of refused requests covers.
const refusalWindow = time.Minute

// refusalAudit keeps the refused requests of each address for a minute
// and writes them as one row: the first request's action, target and
// path, with the count of requests within the minute and of each
// status. A row is written when its minute ends, at the address's next
// refused request after it, when more addresses are open than the
// limiter tracks (the oldest first), and when the server stops.
type refusalAudit struct {
	window time.Duration
	max    int
	now    func() time.Time
	write  func(refusal)

	mu     sync.Mutex
	open   map[string]*refusal
	closed bool
}

// refusal is one address's refused requests within a minute.
type refusal struct {
	remote, action, target, sn, method, path string
	first, last                              time.Time
	status, count                            int // the first request's status, and how many
	statuses                                 map[int]int
	timer                                    *time.Timer
}

func newRefusalAudit(write func(refusal)) *refusalAudit {
	return &refusalAudit{window: refusalWindow, max: maxTracked, now: time.Now, write: write, open: map[string]*refusal{}}
}

// note counts a refused request of the address.
func (ra *refusalAudit) note(r *http.Request, pattern, action, remote string, status int) {
	if ra == nil {
		return
	}
	if status == 0 {
		status = http.StatusOK
	}
	now := ra.now()
	var due []refusal
	ra.mu.Lock()
	f := ra.open[remote]
	if f != nil && now.Sub(f.first) >= ra.window {
		due = append(due, ra.takeLocked(remote))
		f = nil
	}
	if f == nil {
		for len(ra.open) >= ra.max {
			due = append(due, ra.takeLocked(ra.oldestLocked()))
		}
		nf := &refusal{remote: remote, action: action, target: pathTarget(r, pattern), sn: r.PathValue("sn"), method: r.Method, path: recordedPath(r, pattern),
			first: now, status: status, statuses: map[int]int{}}
		if !ra.closed {
			nf.timer = time.AfterFunc(ra.window, func() { ra.flush(remote, nf) })
		}
		ra.open[remote], f = nf, nf
	}
	f.last = now
	f.count++
	f.statuses[status]++
	if ra.closed {
		due = append(due, ra.takeLocked(remote))
	}
	ra.mu.Unlock()
	for _, d := range due {
		ra.write(d)
	}
}

// flush writes the address's row once its minute is over, if it is
// still the open one.
func (ra *refusalAudit) flush(remote string, f *refusal) {
	ra.mu.Lock()
	if ra.open[remote] != f {
		ra.mu.Unlock()
		return
	}
	d := ra.takeLocked(remote)
	ra.mu.Unlock()
	ra.write(d)
}

// close writes every open row; later refusals are written at once.
func (ra *refusalAudit) close() {
	if ra == nil {
		return
	}
	ra.mu.Lock()
	ra.closed = true
	var due []refusal
	for remote := range ra.open {
		due = append(due, ra.takeLocked(remote))
	}
	ra.mu.Unlock()
	for _, d := range due {
		ra.write(d)
	}
}

// takeLocked removes an open row and stops its timer.
func (ra *refusalAudit) takeLocked(remote string) refusal {
	f := ra.open[remote]
	delete(ra.open, remote)
	if f.timer != nil {
		f.timer.Stop()
	}
	return *f
}

// oldestLocked is the address whose open row began first.
func (ra *refusalAudit) oldestLocked() string {
	oldest, at := "", time.Time{}
	for remote, f := range ra.open {
		if oldest == "" || f.first.Before(at) {
			oldest, at = remote, f.first
		}
	}
	return oldest
}

// writeRefusal writes the row of an address's refused requests.
func (s *Server) writeRefusal(f refusal) {
	ctx := context.Background()
	statuses := map[string]int{}
	for status, n := range f.statuses {
		statuses[strconv.Itoa(status)] = n
	}
	detail := map[string]any{"method": f.method, "path": f.path, "status": f.status, "count": f.count, "statuses": statuses, "last": f.last}
	raw, _ := json.Marshal(detail)
	e := store.AuditEntry{Time: f.first, Remote: f.remote, Action: f.action, CubeID: s.cubeIDOf(ctx, f.sn), Target: f.target, Detail: raw, Result: resultOf(f.status)}
	if _, err := s.opts.Store.Audit(ctx, e); err != nil {
		s.log.Error("api: audit row of refused requests not written", "remote", f.remote, "error", err)
	}
}

// auditView is one row as GET /api/v1/audit shows it: User the login
// name of the user whose rights it had, as before; EffectiveUser that
// user and RealUser who made it, each with its chain (names.go).
type auditView struct {
	ID            int64           `json:"id"`
	Time          time.Time       `json:"time"`
	User          string          `json:"user,omitempty"`
	EffectiveUser *eventUser      `json:"effective_user,omitempty"`
	RealUser      *eventUser      `json:"real_user,omitempty"`
	TokenID       int64           `json:"token_id,omitempty"`
	Remote        string          `json:"remote"`
	Action        string          `json:"action"`
	Cube          string          `json:"cube,omitempty"`
	Target        string          `json:"target,omitempty"`
	Detail        json.RawMessage `json:"detail"`
	Result        string          `json:"result"`
	CommandID     int64           `json:"command_id,omitempty"`
}

// getAudit handles GET /api/v1/audit?before=&limit=&user=: the newest
// rows first, before a time, at most limit (100; at most 1000), of one
// user, made with its rights or by it. A caller through an integration is
// listed a unit's row only where it sees the unit (auditUnits).
func (s *Server) getAudit(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	q := r.URL.Query()
	var before time.Time
	if v := q.Get("before"); v != "" {
		if before, err = time.Parse(time.RFC3339Nano, v); err != nil {
			return fail(http.StatusBadRequest, "before: %v", err)
		}
	}
	limit := 100
	if v := q.Get("limit"); v != "" {
		if limit, err = strconv.Atoi(v); err != nil || limit < 1 || limit > 1000 {
			return fail(http.StatusBadRequest, "limit: 1 to 1000")
		}
	}
	seen, err := s.auditUnits(r.Context(), st, principalOf(r))
	if err != nil {
		return userFail(err)
	}
	rows, err := st.AuditListSeen(r.Context(), before, limit, q.Get("user"), seen)
	if err != nil {
		return userFail(err)
	}
	out := []auditView{}
	n := st.Namer()
	for _, e := range rows {
		out = append(out, viewAudit(r.Context(), n, e))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// viewAudit is an audit row as the API shows it, its users named by n.
func viewAudit(ctx context.Context, n *store.Namer, e store.AuditEntry) auditView {
	v := auditView{ID: e.ID, Time: e.Time, User: e.User, TokenID: e.TokenID, Remote: e.Remote, Action: e.Action, Cube: e.Cube, Target: e.Target,
		Detail: e.Detail, Result: e.Result, CommandID: e.CommandID}
	v.EffectiveUser, v.RealUser = rowUsers(ctx, n, e.EffectiveUserID, e.RealUserID)
	return v
}
