// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package netcfg

import (
	"context"
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func hearChanges(changed func()) (func(context.Context), error) {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK, unix.NETLINK_ROUTE)
	if err != nil {
		return nil, err
	}
	const groups = unix.RTMGRP_LINK | unix.RTMGRP_IPV4_IFADDR | unix.RTMGRP_IPV4_ROUTE | unix.RTMGRP_IPV6_IFADDR | unix.RTMGRP_IPV6_ROUTE
	if err := unix.Bind(fd, &unix.SockaddrNetlink{Family: unix.AF_NETLINK, Groups: groups}); err != nil {
		unix.Close(fd)
		return nil, err // Android keeps it from applications
	}
	return hearSocket(fd, func([]byte) bool { return true }, changed), nil
}

// hearSocket is hearChanges on fd, a non-blocking socket on which the kernel
// says what changes, a message of it at a time; counts says of which.
func hearSocket(fd int, counts func(msg []byte) bool, changed func()) func(context.Context) {
	f := os.NewFile(uintptr(fd), "network changes")
	return func(ctx context.Context) {
		defer f.Close()
		defer context.AfterFunc(ctx, func() { _ = f.Close() })()
		for buf := make([]byte, 64<<10); ; {
			n, err := f.Read(buf)
			switch {
			case errors.Is(err, unix.ENOBUFS): // more than the socket holds: some of it was a change
				changed()
			case err != nil:
				return
			case counts(buf[:n]):
				changed()
			}
		}
	}
}
