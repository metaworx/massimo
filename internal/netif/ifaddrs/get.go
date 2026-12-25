// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build linux && cgo

package ifaddrs

/*
#include <ifaddrs.h>
#include <net/if.h>
#include <netinet/in.h>
#include <netpacket/packet.h>
#include <sys/socket.h>
*/
import "C"

import (
	"fmt"
	"net"
	"slices"
	"strings"
	"unsafe"
)

// Get reads the list. An entry whose interface has gone while it was read
// is left out; where no entry's interface is found, that is the error.
func Get() (List, error) {
	var head *C.struct_ifaddrs
	if rc, err := C.getifaddrs(&head); rc != 0 {
		return nil, fmt.Errorf("ifaddrs: getifaddrs: %w", err)
	}
	defer C.freeifaddrs(head)
	var out List
	var failed error
	indices := map[string]int{}
	for a := head; a != nil; a = a.ifa_next {
		name, _, _ := strings.Cut(C.GoString(a.ifa_name), ":")
		index, ok := indices[name]
		if !ok {
			// The kernel takes an alias's name for its interface's.
			n, err := C.if_nametoindex(a.ifa_name)
			if n == 0 {
				failed = fmt.Errorf("ifaddrs: the index of %s: %w", name, err)
				continue
			}
			index = int(n)
			indices[name] = index
		}
		e := Entry{Name: name, Index: index, Flags: flags(uint(a.ifa_flags))}
		if a.ifa_addr != nil {
			switch a.ifa_addr.sa_family {
			case C.AF_INET, C.AF_INET6:
				e.Addr = network(a.ifa_addr, a.ifa_netmask)
			case C.AF_PACKET:
				e.HardwareAddr = hardware(a.ifa_addr)
			}
		}
		out = append(out, e)
	}
	if len(out) == 0 && failed != nil {
		return nil, failed
	}
	return out, nil
}

// flags are the flags of an entry as package net names them.
func flags(f uint) net.Flags {
	var out net.Flags
	for _, b := range []struct {
		bit  uint
		flag net.Flags
	}{
		{C.IFF_UP, net.FlagUp},
		{C.IFF_BROADCAST, net.FlagBroadcast},
		{C.IFF_LOOPBACK, net.FlagLoopback},
		{C.IFF_POINTOPOINT, net.FlagPointToPoint},
		{C.IFF_MULTICAST, net.FlagMulticast},
		{C.IFF_RUNNING, net.FlagRunning},
	} {
		if f&b.bit != 0 {
			out |= b.flag
		}
	}
	return out
}

// network is the address addr with the mask mask, of addr's family, in the
// form net gives: an IPv4 address in its 16 bytes with a mask of 4, the
// whole address where there is no mask.
func network(addr, mask *C.struct_sockaddr) *net.IPNet {
	v6 := addr.sa_family == C.AF_INET6
	ip := bytesOf(addr, v6)
	m := net.IPMask(slices.Repeat([]byte{0xff}, len(ip)))
	if mask != nil {
		m = net.IPMask(bytesOf(mask, v6))
	}
	if !v6 {
		ip = net.IPv4(ip[0], ip[1], ip[2], ip[3])
	}
	return &net.IPNet{IP: ip, Mask: m}
}

// bytesOf are the address bytes of a socket address of IPv6 or IPv4.
func bytesOf(sa *C.struct_sockaddr, v6 bool) net.IP {
	if v6 {
		in := (*C.struct_sockaddr_in6)(unsafe.Pointer(sa))
		return C.GoBytes(unsafe.Pointer(&in.sin6_addr), net.IPv6len)
	}
	in := (*C.struct_sockaddr_in)(unsafe.Pointer(sa))
	return C.GoBytes(unsafe.Pointer(&in.sin_addr), net.IPv4len)
}

// hardware is the MAC address of a packet socket's address, nil for none,
// for one of zeros and for a tunnel's IPv4 address.
func hardware(sa *C.struct_sockaddr) net.HardwareAddr {
	ll := (*C.struct_sockaddr_ll)(unsafe.Pointer(sa))
	n := int(ll.sll_halen)
	if n == 0 || n > len(ll.sll_addr) || n == net.IPv4len {
		return nil
	}
	b := C.GoBytes(unsafe.Pointer(&ll.sll_addr[0]), C.int(n))
	if !slices.ContainsFunc(b, func(c byte) bool { return c != 0 }) {
		return nil
	}
	return b
}
