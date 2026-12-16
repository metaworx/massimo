// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import "golang.org/x/sys/windows/registry"

// systemZoneKey is the key name of the host's zone in Windows' registry,
// "W. Europe Standard Time"; "" where it cannot be read. windowsZones maps
// it to an IANA name (timezone.go).
func systemZoneKey() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\TimeZoneInformation`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue("TimeZoneKeyName")
	if err != nil {
		return ""
	}
	return v
}
