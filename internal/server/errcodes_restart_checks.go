// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of what the next start of serve refuses of the settings (AP
// ErrorCauses, D2-A): GET /api/v1/restart's refused and POST
// /api/v1/reload's. cmd/massimo names which refusal a check of the
// start's met by a *StartCheckError (startchecks.go), and NewRefusal
// gives the refusal its code and params, the check's English text staying
// its error; the settings file's own refusals, which stop a start before
// any check, have codes of their own too (env.FileError; D6-A). An error
// that is neither has the code of its cause where internal/cause knows
// one, and else none, and a page shows its text. cmd/massimo then names
// a secret's value by its variable in the error and in the params alike
// (reload.go).

import (
	"bufio"
	"errors"
	"net/http"

	"go.metaworx.ch/massimo/internal/env"
)

// The settings file's own refusals, of its text: a line that is not
// KEY=VALUE, UTF-16 text and a line too long to read. path is the file,
// no secret, and line the number of the line, 1 for a file that is
// UTF-16 text as a whole.
var (
	codeSettingsFileNotKeyValue = errorCode("settings_file_not_key_value", "%s:%d: expected KEY=VALUE", "path", "line")
	codeSettingsFileEncoding    = errorCode("settings_file_encoding", "%s:%d: UTF-16 text, save it as UTF-8", "path", "line")
	codeSettingsFileLineTooLong = errorCode("settings_file_line_too_long", "%s:%d: the line is too long to read", "path", "line")
)

// The settings of the log, HSTS, the trusted proxies, the callers of
// plain HTTP, the addresses of the home network, the restart, SIGHUP, the
// switches and the Cubes' hidden devices: a value the start's parser does
// not take.
var (
	codeStartLogFormatBad        = errorCode("start_log_format_bad", "%s %q: want json or plain", "variable", "value")
	codeStartLogProcessFormatBad = errorCode("start_log_process_format_bad", "%s %q: want json, plain or none", "variable", "value")
	codeStartLogSizeBad          = errorCode("start_log_size_bad", "%s %q: want bytes or a number with k, M or G", "variable", "value")
	codeStartLogKeepBad          = errorCode("start_log_keep_bad", "%s %q: want a number of files, 0 or more", "variable", "value")
	codeStartLogLevelBad         = errorCode("start_log_level_bad", "%s %q: want debug, info, warn or error", "variable", "value")
	codeStartHSTSBad             = errorCode("start_hsts_bad", "%s %q: want a number of days, 0 or more", "variable", "value")
	codeStartTrustedProxyBad     = errorCode("start_trusted_proxy_bad", "%s: %q is neither an address nor a CIDR", "variable", "value")
	codeStartPlainHTTPBad        = errorCode("start_plain_http_bad", "%s: %q is neither an address, a CIDR nor all", "variable", "value")
	codeStartRestartBad          = errorCode("start_restart_bad", "%s %q: want auto, exit or off", "variable", "value")
	codeStartSighupBad           = errorCode("start_sighup_bad", "%s %q: want auto, reload or stop", "variable", "value")
	codeStartSwitchBad           = errorCode("start_switch_bad", "%s %q: want on or off", "variable", "value")
	codeStartCubeHiddenBad       = errorCode("start_cube_hidden_bad", "%s: %q is no radio address of six hex digits", "variable", "value")
	codeStartLANAddressBad       = errorCode("start_lan_address_bad", "%s: %q is no host name or IP address of another computer", "variable", "value")
)

// The settings of TLS: a mode the start does not take, settings that do
// not go together, files and names missing, a name no certificate is
// issued for, a file of a certificate, a key or the DNS hook that the
// check cannot use, for reason, its cause, and a certificate and a key
// that do not load, named by their settings, cert_variable and
// key_variable, never by their paths, the check's text their detail.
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
	codeStartTLSKeyMismatch       = errorCode("start_tls_key_mismatch", "the certificate of %s and the key of %s do not belong together (%s)", "cert_variable", "key_variable", "detail")
	codeStartTLSPairUnusable      = errorCode("start_tls_pair_unusable", "the certificate of %s and the key of %s do not load (%s)", "cert_variable", "key_variable", "detail")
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
	// StartPlainHTTP is an entry of the callers of plain HTTP, the value,
	// that is neither an address, a CIDR nor all.
	StartPlainHTTP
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
	// StartTLSKeyMismatch is TLS from files whose private key is not the
	// certificate's.
	StartTLSKeyMismatch
	// StartTLSPairUnusable is TLS from files whose certificate and key do
	// not load otherwise, as PEM that is none.
	StartTLSPairUnusable
	// StartLANAddress is an entry of MASSIMO_LAN_ADDRESSES or
	// MASSIMO_PROXY_LAN_ADDRESS, the value, that is no host name or IP
	// address of another computer.
	StartLANAddress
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
	StartPlainHTTP:            codeStartPlainHTTPBad,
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
	StartTLSKeyMismatch:       codeStartTLSKeyMismatch,
	StartTLSPairUnusable:      codeStartTLSPairUnusable,
	StartLANAddress:           codeStartLANAddressBad,
}

// StartCheckError is a refusal of one of the start's checks that the
// server says with a code: Check, which refusal; Variable, the setting
// refused, empty for a refusal that names none; Value, its value as the
// refusal's text names it, empty for none; and Err, the check's own
// error, whose text is this one's. A code takes of these what it names:
// its reason is Err's cause, its detail Err's text, and its
// cert_variable and key_variable are MASSIMO_TLS_CERT and
// MASSIMO_TLS_KEY.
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
// *StartCheckError or of the settings file's own refusal
// (*env.FileError), else of its cause where internal/cause knows one,
// else none. A value among the params is as the settings have it, and
// so is the text a detail holds: the caller names a secret's by its
// variable.
func NewRefusal(settings []string, err error) Refusal {
	f := startFailure(err)
	return Refusal{Settings: settings, Error: f.Error, Code: f.Code, Params: f.Params}
}

// startFailure is err as NewRefusal gives it.
func startFailure(err error) failure {
	var se *StartCheckError
	if !errors.As(err, &se) || startCheckCodes[se.Check] == nil {
		if f, ok := settingsFileFailure(err); ok {
			return f
		}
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
		case "cert_variable":
			args[i] = env.TLSCert
		case "key_variable":
			args[i] = env.TLSKey
		case "detail":
			args[i] = se.Err.Error()
		}
	}
	// A refusal of a list has no status of its own: only the code and the
	// params of the answer's refusal are taken.
	he := c.refusal(http.StatusConflict, args...)
	return failure{Error: err.Error(), Code: c.name, Params: he.params}
}

// settingsFileFailure is err as NewRefusal gives it where it is a
// refusal of the settings file's text (env.FileError), false for any
// other error, a read of the file that failed among them.
func settingsFileFailure(err error) (failure, bool) {
	var fe *env.FileError
	if !errors.As(err, &fe) {
		return failure{}, false
	}
	var c *errCode
	switch {
	case errors.Is(fe, env.ErrNotKeyValue):
		c = codeSettingsFileNotKeyValue
	case errors.Is(fe, env.ErrUTF16):
		c = codeSettingsFileEncoding
	case errors.Is(fe, bufio.ErrTooLong):
		c = codeSettingsFileLineTooLong
	default:
		return failure{}, false
	}
	// A file that is UTF-16 text as a whole is so from its first line on.
	he := c.refusal(http.StatusConflict, fe.Path, max(fe.Line, 1))
	return failure{Error: err.Error(), Code: c.name, Params: he.params}, true
}
