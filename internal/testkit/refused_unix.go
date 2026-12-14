// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build unix

package testkit

import (
	"net"
	"os"
	"strconv"
	"syscall"
)

// holdRefused holds a port of the loopback with a TCP socket that is bound
// to it and connected to a second socket this function holds, and returns
// the port's address: a dial to the port is answered with a reset, as at a
// port nothing listens on, and the bind stays, so that the system gives the
// port to no other socket that asks for any port (a bind to port 0, as a
// test's listener makes) while the test runs. release closes the two.
//
// A socket that is only bound, as Windows' is, does not do: macOS and the
// BSDs find its protocol control block in the state CLOSED and drop a SYN
// to the port without an answer, so that a dial times out instead of being
// refused. A connected socket has a block that no new SYN matches (the
// block's far end is the peer's, not the dialler's), and no listener is
// there either, so the SYN gets a reset on macOS, the BSDs and Linux alike.
//
// The peer is a listener that is never accepted from and that nothing
// serves: the connection waits in its queue, and a dial to the peer's port
// is answered, which is no concern of the test's, since the test is given
// the held port's address alone. The socket sets neither SO_REUSEADDR nor
// SO_REUSEPORT, so that on Linux a bind at the port's own address fails as
// at any port held. On macOS and the BSDs it can succeed: their bind check
// refuses a bind at a port that a stream socket holds only where that
// socket has no foreign address, and this one has, so a listener that sets
// SO_REUSEADDR, as Go's do, can bind beside it. What holds there is the
// system's choice of a port: a bind to port 0 never gives the port to
// another socket, and nothing in the project binds a port it was not given,
// which is all the refused address needs. SO_LINGER with no time makes
// the close send a reset and leave no TIME_WAIT, so that the port is free
// at the test's end.
//
// The descriptor is made close-on-exec under syscall.ForkLock, as Go's
// own sockets are where the system has no SOCK_CLOEXEC, so that a child
// the test starts at the same time does not inherit the port.
func holdRefused() (addr string, release func(), err error) {
	peer, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	fd, port, err := boundConnected(peer.Addr().(*net.TCPAddr).Port)
	if err != nil {
		peer.Close()
		return "", nil, err
	}
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), func() {
		syscall.Close(fd) // a reset, no TIME_WAIT: the port is free
		peer.Close()
	}, nil
}

// boundConnected makes the socket of holdRefused: bound to a port of the
// loopback that the system chose, connected to the loopback's peerPort,
// with a close that resets. It returns the descriptor and the port.
func boundConnected(peerPort int) (fd, port int, err error) {
	loopback := [4]byte{127, 0, 0, 1}
	syscall.ForkLock.RLock()
	fd, err = syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err == nil {
		syscall.CloseOnExec(fd)
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return -1, 0, os.NewSyscallError("socket", err)
	}
	fail := func(what string, err error) (int, int, error) {
		syscall.Close(fd)
		return -1, 0, os.NewSyscallError(what, err)
	}
	if err := syscall.SetsockoptLinger(fd, syscall.SOL_SOCKET, syscall.SO_LINGER, &syscall.Linger{Onoff: 1, Linger: 0}); err != nil {
		return fail("setsockopt SO_LINGER", err)
	}
	if err := syscall.Bind(fd, &syscall.SockaddrInet4{Addr: loopback}); err != nil {
		return fail("bind", err)
	}
	sa, err := syscall.Getsockname(fd)
	if err != nil {
		return fail("getsockname", err)
	}
	in4, ok := sa.(*syscall.SockaddrInet4)
	if !ok {
		return fail("getsockname", syscall.EAFNOSUPPORT)
	}
	// The connect to the loopback completes at once, and the socket is
	// blocking; one that a signal interrupted goes on, and asks again.
	for {
		err = syscall.Connect(fd, &syscall.SockaddrInet4{Addr: loopback, Port: peerPort})
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil && err != syscall.EISCONN {
		return fail("connect", err)
	}
	return fd, in4.Port, nil
}
