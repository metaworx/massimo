// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package ifaddrs

import (
	"fmt"
	"net"
	"strings"
	"testing"
)

// The list as an app gets it from Android 11 on: an entry for each address
// alone, the interfaces in no order, an IPv4 and an IPv6 address of one
// interface in two entries, a packet entry with a MAC address as older
// Android has it.
func TestListIsGroupedByInterface(t *testing.T) {
	t.Parallel()
	up := net.FlagUp | net.FlagBroadcast | net.FlagMulticast | net.FlagRunning
	mac := net.HardwareAddr{2, 0, 0, 0, 0, 1}
	l := List{
		{Name: "wlan0", Index: 15, Flags: up, Addr: ipNet(t, "192.168.7.5/24")},
		{Name: "lo", Index: 1, Flags: net.FlagUp | net.FlagLoopback, Addr: ipNet(t, "127.0.0.1/8")},
		{Name: "wlan0", Index: 15, Flags: up, Addr: ipNet(t, "fe80::1/64")},
		{Name: "wlan0", Index: 15, Flags: up, HardwareAddr: mac},
		{Name: "rmnet0", Index: 7, Flags: net.FlagUp | net.FlagPointToPoint, Addr: ipNet(t, "10.1.2.3/32")},
	}
	var got []string
	for _, i := range l.Interfaces() {
		got = append(got, fmt.Sprintf("%d %s %s [%s] %s", i.Index, i.Name, i.Flags, addrs(l.Addrs(i.Index)), i.HardwareAddr))
	}
	want := []string{
		"1 lo up|loopback [127.0.0.1/8] ",
		"7 rmnet0 up|pointtopoint [10.1.2.3/32] ",
		"15 wlan0 up|broadcast|multicast|running [192.168.7.5/24 fe80::1/64] 02:00:00:00:00:01",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("interfaces:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if all, want := addrs(l.Addrs(0)), "192.168.7.5/24 127.0.0.1/8 fe80::1/64 10.1.2.3/32"; all != want {
		t.Errorf("every address: %s, want %s", all, want)
	}
}

// ipNet is an address with its network's mask, as the list holds it.
func ipNet(t *testing.T, s string) *net.IPNet {
	t.Helper()
	ip, n, err := net.ParseCIDR(s)
	if err != nil {
		t.Fatal(err)
	}
	n.IP = ip
	return n
}

// addrs are addresses in their text, a space between.
func addrs(a []net.Addr) string {
	s := make([]string, len(a))
	for i, v := range a {
		s[i] = v.String()
	}
	return strings.Join(s, " ")
}
