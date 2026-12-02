//go:build android

package egress

import (
	"errors"
	"net/netip"
	"sync"
	"sync/atomic"
	"syscall"
)

var (
	socketProtectorMu sync.RWMutex
	socketProtector   func(int) bool
	protectionNeeded  atomic.Bool
)

var errNotHere = errors.New("desktop TUN interface binding is not available on Android")

var (
	errSocketProtectorMissing = errors.New("Android VPN socket protector is not registered")
	errSocketProtectFailed   = errors.New("Android refused to protect an outbound VPN-core socket")
)

// SetSocketProtector installs the callback backed by VpnService.protect(fd).
// The callback must remain valid until all core-owned outbound sockets stop.
func SetSocketProtector(protect func(fd int) bool) {
	socketProtectorMu.Lock()
	socketProtector = protect
	socketProtectorMu.Unlock()
}

// SetSocketProtectionRequired makes missing/failed protection fail closed.
// Enable it before bringing up the Android TUN; disable it after stopping the
// TUN and its core workers.
func SetSocketProtectionRequired(required bool) {
	protectionNeeded.Store(required)
}

func forget() {}

func physical(bool, *tunState) (uint32, bool) { return 0, false }
func bestInterface(netip.Addr) (uint32, bool) { return 0, false }
func bind(syscall.RawConn, bool, uint32) error { return errNotHere }
func keepRoute(syscall.RawConn, bool, uint32) error { return errNotHere }
func dnsServers(*tunState) []netip.AddrPort { return nil }

// Control excludes a core-owned socket from Android's VPN TUN. Unlike the
// desktop implementation, Android must protect the file descriptor rather
// than bind it to a physical interface.
func Control(_ string, _ string, c syscall.RawConn) error {
	socketProtectorMu.RLock()
	protect := socketProtector
	socketProtectorMu.RUnlock()
	if protect == nil {
		if protectionNeeded.Load() {
			return errSocketProtectorMissing
		}
		return nil
	}
	var protectErr error
	if err := c.Control(func(fd uintptr) {
		if !protect(int(fd)) {
			protectErr = errSocketProtectFailed
		}
	}); err != nil {
		return err
	}
	return protectErr
}

// Supported reports that Android delegates socket exclusion to VpnService.
func Supported() error { return nil }
