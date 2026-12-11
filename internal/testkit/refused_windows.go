// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"net"
	"os"
	"strconv"
	"sync"
	"syscall"
)

// winsock starts the use of Winsock for this process, which Go's net
// package does lazily, at its first socket: the first call here may come
// before any. A second start only counts, and Go's own never ends it.
var winsock = sync.OnceValue(func() error {
	var d syscall.WSAData
	return syscall.WSAStartup(0x202, &d)
})

// holdRefused binds a TCP socket to a port of the loopback that the
// system chose and leaves it without a listen: a dial to the port is
// refused (WSAECONNREFUSED, after the system's retries, a second or two),
// as at a port nothing listens on, and the bind stays, so that the system
// gives the port to no other socket, and a bind at its address fails as at
// any port held: the socket sets no SO_REUSEADDR, and a bind there without
// SO_EXCLUSIVEADDRUSE fails. release closes the socket.
//
// Windows answers a SYN at a port that a socket only binds with a reset,
// so that the socket stays bound alone: unlike macOS and the BSDs, which
// drop it, so that refused_unix.go connects its socket to a second one.
//
// The handle is made not inheritable, under syscall.ForkLock, as Go's own
// sockets are, so that a child the test starts at the same time does not
// hold the port.
func holdRefused() (addr string, release func(), err error) {
	if err := winsock(); err != nil {
		return "", nil, os.NewSyscallError("WSAStartup", err)
	}
	syscall.ForkLock.RLock()
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, syscall.IPPROTO_TCP)
	if err == nil {
		syscall.CloseOnExec(fd)
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return "", nil, os.NewSyscallError("socket", err)
	}
	if err := syscall.Bind(fd, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}}); err != nil {
		syscall.Closesocket(fd)
		return "", nil, os.NewSyscallError("bind", err)
	}
	sa, err := syscall.Getsockname(fd)
	if err != nil {
		syscall.Closesocket(fd)
		return "", nil, os.NewSyscallError("getsockname", err)
	}
	in4, ok := sa.(*syscall.SockaddrInet4)
	if !ok {
		syscall.Closesocket(fd)
		return "", nil, os.NewSyscallError("getsockname", syscall.EAFNOSUPPORT)
	}
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(in4.Port)), func() { syscall.Closesocket(fd) }, nil
}
