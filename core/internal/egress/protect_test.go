package egress

import (
	"errors"
	"syscall"
	"testing"
)

type fakeRawConn struct {
	fd uintptr
	controlErr error
}

func (c fakeRawConn) Control(fn func(uintptr)) error {
	if c.controlErr != nil { return c.controlErr }
	fn(c.fd)
	return nil
}
func (fakeRawConn) Read(func(uintptr) bool) error { return nil }
func (fakeRawConn) Write(func(uintptr) bool) error { return nil }

func resetSocketProtectionForTest() {
	SetSocketProtector(nil)
	SetSocketProtectionRequired(false)
}

func TestProtectSocketOptionalWhenVpnOff(t *testing.T) {
	resetSocketProtectionForTest()
	if err := protectSocket(fakeRawConn{fd: 7}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProtectSocketFailsClosedWhenRequired(t *testing.T) {
	resetSocketProtectionForTest()
	SetSocketProtectionRequired(true)
	if err := protectSocket(fakeRawConn{fd: 7}); !errors.Is(err, errSocketProtectorMissing) {
		t.Fatalf("got %v, want missing-protector error", err)
	}
}

func TestProtectSocketCallsProtector(t *testing.T) {
	resetSocketProtectionForTest()
	defer resetSocketProtectionForTest()
	called := false
	SetSocketProtector(func(fd int) bool {
		called = true
		if fd != 7 { t.Errorf("got fd %d, want 7", fd) }
		return true
	})
	if err := protectSocket(fakeRawConn{fd: 7}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called { t.Fatal("protector was not called") }
}

func TestProtectSocketRejectsUnprotectedFd(t *testing.T) {
	resetSocketProtectionForTest()
	defer resetSocketProtectionForTest()
	SetSocketProtector(func(int) bool { return false })
	if err := protectSocket(fakeRawConn{fd: 7}); !errors.Is(err, errSocketProtectFailed) {
		t.Fatalf("got %v, want protection-failed error", err)
	}
}

func TestProtectSocketPropagatesRawConnError(t *testing.T) {
	resetSocketProtectionForTest()
	defer resetSocketProtectionForTest()
	want := errors.New("raw conn failed")
	SetSocketProtector(func(int) bool { return true })
	if err := protectSocket(fakeRawConn{fd: 7, controlErr: want}); !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

var _ syscall.RawConn = fakeRawConn{}
