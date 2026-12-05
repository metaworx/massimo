// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of what the next start of serve refuses of the settings (AP
// ErrorCauses, D2-A): GET /api/v1/restart's refused and POST
// /api/v1/reload's. cmd/massimo names which refusal a check of the
// start's met by a *StartCheckError (startchecks.go), and NewRefusal
// gives the refusal its code and params, the check's English text staying
// its error. A check's error that is no such refusal has the code of its
// cause where internal/cause knows one, and else none, and a page shows
// its text. cmd/massimo then names a secret's value by its variable in
// the error and in the params alike (reload.go).

import (
	"errors"
	"net/http"
)

// The settings of the log, HSTS, the trusted proxies, the restart,
// SIGHUP, the switches and the Cubes' hidden devices: a value the
// start's parser does not take.
var (
	codeStartLogFormatBad        = errorCode("start_log_format_bad", "%s %q: want json or plain", "variable", "value")
	codeStartLogProcessFormatBad = errorCode("start_log_process_format_bad", "%s %q: want json, plain or none", "variable", "value")
	codeStartLogSizeBad          = errorCode("start_log_size_bad", "%s %q: want bytes or a number with k, M or G", "variable", "value")
	codeStartLogKeepBad          = errorCode("start_log_keep_bad", "%s %q: want a number of files, 0 or more", "variable", "value")
	codeStartLogLevelBad         = errorCode("start_log_level_bad", "%s %q: want debug, info, warn or error", "variable", "value")
	codeStartHSTSBad             = errorCode("start_hsts_bad", "%s %q: want a number of days, 0 or more", "variable", "value")
	codeStartTrustedProxyBad     = errorCode("start_trusted_proxy_bad", "%s: %q is neither an address nor a CIDR", "variable", "value")
	codeStartRestartBad          = errorCode("start_restart_bad", "%s %q: want auto, exit or off", "variable", "value")
	codeStartSighupBad           = errorCode("start_sighup_bad", "%s %q: want auto, reload or stop", "variable", "value")
	codeStartSwitchBad           = errorCode("start_switch_bad", "%s %q: want on or off", "variable", "value")
	codeStartCubeHiddenBad       = errorCode("start_cube_hidden_bad", "%s: %q is no radio address of six hex digits", "variable", "value")
)

// The settings of TLS: a mode the start does not take, settings that do
// not go together, files and names missing, a name no certificate is
// issued for, and a file of a certificate, a key or the DNS hook that
// the check cannot use, for reason, its cause.
var (
	codeStartTLSModeBad           = errorCode("start_tls_mode_bad", "%s %q: want off, files, self-signed or acme", "variable", "value")
	codeStartNeedsACME            = errorCode("start_needs_acme", "%s %q goes with MASSIMO_TLS=acme only", "variable", "value")
	codeStartTLSHTTPWithDNSHook   = errorCode("start_tls_http_with_dns_hook", "%s %q is the port of the HTTP-01 challenge; with MASSIMO_ACME_DNS_HOOK the DNS-01 challenge needs none", "variable", "value")
	codeStartTLSFilesMissing      = errorCode("start_tls_files_missing", "TLS from files needs both MASSIMO_TLS_CERT and MASSIMO_TLS_KEY")
	codeStartTLSNamesMissing      = errorCode("start_tls_names_missing", "MASSIMO_TLS=acme needs the names in MASSIMO_TLS_NAMES")
	codeStartTLSNameAddress       = errorCode("start_tls_name_address", "%s: no certificate is issued for the address %s; use a DNS name", "variable", "value")
	codeStartTLSNameWildcard      = errorCode("start_tls_name_wildcard", "%s: the wildcard %s needs the DNS-01 challenge (MASSIMO_ACME_DNS_HOOK)", "variable", "value")
	codeStartTLSNameNotPublic     = errorCode("start_tls_name_not_public", "%s: %q is no public DNS name", "variable", "value")
	codeStartDNSHookNotExecutable = errorCode("start_dns_hook_not_executable", "%s: %s is not executable", "variable", "value")
	codeStartFileUnusable         = errorCode("start_file_unusable", "%s: the file cannot be used: %s", "variable", "reason")
)

// StartCheck is a refusal of one of the start's checks that the server
// says with a code of its own.
type StartCheck int

// The refusals of the start's checks, each with its code.
const (
	// StartLogFormat is a format of the log, of MASSIMO_LOG_FORMAT or
	// MASSIMO_LOG_FILE_FORMAT, other than json and plain.
	StartLogFormat StartCheck = iota + 1
	// StartLogProcessFormat is a format on stderr other than json, plain
	// and none.
	StartLogProcessFormat
	// StartLogSize is a size of the log's rotation that is none.
	StartLogSize
	// StartLogKeep is a number of rotated log files that is none.
	StartLogKeep
	// StartLogLevel is a log level that is none.
	StartLogLevel
	// StartHSTS is a number of days of HSTS that is none.
	StartHSTS
	// StartTrustedProxy is an entry of the trusted proxies, the value,
	// that is neither an address nor a CIDR.
	StartTrustedProxy
	// StartRestart is a restart setting other than auto, exit and off.
	StartRestart
	// StartSighup is a SIGHUP setting other than auto, reload and stop.
	StartSighup
	// StartSwitch is a switch other than on and off.
	StartSwitch
	// StartCubeHidden is an entry of a Cube's hidden devices, the value,
	// that is no radio address.
	StartCubeHidden
	// StartTLSMode is a TLS mode that is none.
	StartTLSMode
	// StartNeedsACME is the HTTP-01 port or the DNS hook, set without
	// TLS by ACME.
	StartNeedsACME
	// StartTLSHTTPWithDNSHook is the HTTP-01 port beside the DNS hook.
	StartTLSHTTPWithDNSHook
	// StartTLSFilesMissing is TLS from files without a certificate or a
	// key.
	StartTLSFilesMissing
	// StartTLSNamesMissing is TLS by ACME without names.
	StartTLSNamesMissing
	// StartTLSNameAddress is a name of TLS by ACME that is an address.
	StartTLSNameAddress
	// StartTLSNameWildcard is a wildcard name without the DNS-01
	// challenge.
	StartTLSNameWildcard
	// StartTLSNameNotPublic is a name that is no public DNS name.
	StartTLSNameNotPublic
	// StartDNSHookNotExecutable is a DNS hook that cannot be run.
	StartDNSHookNotExecutable
	// StartFileUnusable is the file the variable names, a certificate,
	// a key or the DNS hook, that the check cannot use: the error's cause
	// says why.
	StartFileUnusable
)

// startCheckCodes are the codes of the start's refusals.
var startCheckCodes = map[StartCheck]*errCode{
	StartLogFormat:            codeStartLogFormatBad,
	StartLogProcessFormat:     codeStartLogProcessFormatBad,
	StartLogSize:              codeStartLogSizeBad,
	StartLogKeep:              codeStartLogKeepBad,
	StartLogLevel:             codeStartLogLevelBad,
	StartHSTS:                 codeStartHSTSBad,
	StartTrustedProxy:         codeStartTrustedProxyBad,
	StartRestart:              codeStartRestartBad,
	StartSighup:               codeStartSighupBad,
	StartSwitch:               codeStartSwitchBad,
	StartCubeHidden:           codeStartCubeHiddenBad,
	StartTLSMode:              codeStartTLSModeBad,
	StartNeedsACME:            codeStartNeedsACME,
	StartTLSHTTPWithDNSHook:   codeStartTLSHTTPWithDNSHook,
	StartTLSFilesMissing:      codeStartTLSFilesMissing,
	StartTLSNamesMissing:      codeStartTLSNamesMissing,
	StartTLSNameAddress:       codeStartTLSNameAddress,
	StartTLSNameWildcard:      codeStartTLSNameWildcard,
	StartTLSNameNotPublic:     codeStartTLSNameNotPublic,
	StartDNSHookNotExecutable: codeStartDNSHookNotExecutable,
	StartFileUnusable:         codeStartFileUnusable,
}

// StartCheckError is a refusal of one of the start's checks that the
// server says with a code: Check, which refusal; Variable, the setting
// refused, empty for a refusal that names none; Value, its value as the
// refusal's text names it, empty for none; and Err, the check's own
// error, whose text is this one's. A code takes of these what it names,
// and its reason is Err's cause.
type StartCheckError struct {
	Check    StartCheck
	Variable string
	Value    string
	Err      error
}

// Error is Err's text, unchanged.
func (e *StartCheckError) Error() string { return e.Err.Error() }

// Unwrap is Err.
func (e *StartCheckError) Unwrap() error { return e.Err }

// NewRefusal is err, a refusal of the next start, as the Refusal of the
// settings: its English text, and the code and params of a
// *StartCheckError, else of its cause where internal/cause knows one,
// else none. A value among the params is as the settings have it: the
// caller names a secret's by its variable.
func NewRefusal(settings []string, err error) Refusal {
	f := startFailure(err)
	return Refusal{Settings: settings, Error: f.Error, Code: f.Code, Params: f.Params}
}

// startFailure is err as NewRefusal gives it.
func startFailure(err error) failure {
	var se *StartCheckError
	if !errors.As(err, &se) || startCheckCodes[se.Check] == nil {
		return causeFailure(err)
	}
	c := startCheckCodes[se.Check]
	args := make([]any, len(c.params))
	for i, name := range c.params {
		switch name {
		case "variable":
			args[i] = se.Variable
		case "value":
			args[i] = se.Value
		case "reason":
			args[i] = causeReason(se.Err)
		}
	}
	// A refusal of a list has no status of its own: only the code and the
	// params of the answer's refusal are taken.
	he := c.refusal(http.StatusConflict, args...)
	return failure{Error: err.Error(), Code: c.name, Params: he.params}
}
