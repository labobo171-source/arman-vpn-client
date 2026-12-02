//go:build !windows && !darwin && (!linux || android) && !android

package egress

import (
	"errors"
	"net/netip"
	"syscall"
)

// This file covers platforms without desktop TUN egress support. Android
// has its own socket-protection implementation in egress_android.go.

var errNotHere = errors.New("the TUN mode is not available on this system")

func forget() {}

func physical(bool, *tunState) (uint32, bool) { return 0, false }

func bestInterface(netip.Addr) (uint32, bool) { return 0, false }

func bind(syscall.RawConn, bool, uint32) error { return errNotHere }

func keepRoute(syscall.RawConn, bool, uint32) error { return errNotHere }

func dnsServers(*tunState) []netip.AddrPort { return nil }

// Supported: not here.
func Supported() error { return errNotHere }
