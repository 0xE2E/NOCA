// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package winprivate

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// accessAllowedCallbackACEType is ACCESS_ALLOWED_CALLBACK_ACE_TYPE (0x09),
// an ACE type for which golang.org/x/sys/windows defines no constant. It
// stands in for any unexpected ACE type the walker must fail closed on.
const accessAllowedCallbackACEType uint8 = 0x09

func sidFromString(t *testing.T, sddl string) *windows.SID {
	t.Helper()
	sid, err := windows.StringToSid(sddl)
	if err != nil {
		t.Fatalf("StringToSid(%q): %v", sddl, err)
	}
	return sid
}

// synthACL builds a synthetic windows.ACL over buf: revision 2 with the
// given AceCount and total AclSize, leaving the remaining bytes for the
// caller to fill with ACEs.
func synthACL(buf []byte, aceCount, aclSize uint16) *windows.ACL {
	acl := (*windows.ACL)(unsafe.Pointer(&buf[0]))
	mirror := (*rawACL)(unsafe.Pointer(acl))
	mirror.aclRevision = 2 // ACL_REVISION
	mirror.aclSize = aclSize
	acl.AceCount = aceCount
	return acl
}

func writeACEHeader(buf []byte, offset uintptr, aceType uint8, aceSize uint16) *windows.ACE_HEADER {
	header := (*windows.ACE_HEADER)(unsafe.Add(unsafe.Pointer(&buf[0]), offset))
	header.AceType = aceType
	header.AceFlags = 0
	header.AceSize = aceSize
	return header
}

// writeSID copies sid's binary serialization into buf at offset and
// returns its length.
func writeSID(t *testing.T, buf []byte, offset uintptr, sid *windows.SID) uintptr {
	t.Helper()
	n := sid.Len()
	if int(offset)+n > len(buf) {
		t.Fatal("buffer too small for SID")
	}
	dst := (*windows.SID)(unsafe.Add(unsafe.Pointer(&buf[0]), offset))
	if err := windows.CopySid(uint32(n), dst, sid); err != nil {
		t.Fatalf("CopySid: %v", err)
	}
	return uintptr(n)
}

// TestNulPathReturnsErrorInsteadOfPanic verifies that a path with an
// interior NUL is reported as an error: the deprecated StringToUTF16Ptr
// would panic on such input.
func TestNulPathReturnsErrorInsteadOfPanic(t *testing.T) {
	const path = "C:\\a\x00b"
	private, err := PrivatePath(path, false)
	if private {
		t.Fatal("PrivatePath with NUL must not report private")
	}
	if err == nil {
		t.Fatal("PrivatePath with NUL must return an error")
	}
	if err := RestrictFile(path); err == nil {
		t.Fatal("RestrictFile with NUL must return an error")
	}
}

func TestRestrictDirectoryAndPrivatePath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private-dir")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	private, err := PrivatePath(dir, true)
	if err != nil {
		t.Fatalf("PrivatePath before restrict: %v", err)
	}
	if private {
		t.Fatal("fresh temp directory should not be private (inherited DACL)")
	}
	if err := RestrictDirectory(dir); err != nil {
		t.Fatalf("RestrictDirectory: %v", err)
	}
	private, err = PrivatePath(dir, true)
	if err != nil {
		t.Fatalf("PrivatePath after restrict: %v", err)
	}
	if !private {
		t.Fatal("directory should be private after RestrictDirectory")
	}
	private, err = PrivatePath(dir, false)
	if err != nil {
		t.Fatalf("PrivatePath(directory=false): %v", err)
	}
	if private {
		t.Fatal("directory must be rejected when directory=false")
	}
}

func TestRestrictFileAndPrivatePath(t *testing.T) {
	file := filepath.Join(t.TempDir(), "private-file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	private, err := PrivatePath(file, false)
	if err != nil {
		t.Fatalf("PrivatePath before restrict: %v", err)
	}
	if private {
		t.Fatal("fresh temp file should not be private (inherited DACL)")
	}
	if err := RestrictFile(file); err != nil {
		t.Fatalf("RestrictFile: %v", err)
	}
	private, err = PrivatePath(file, false)
	if err != nil {
		t.Fatalf("PrivatePath after restrict: %v", err)
	}
	if !private {
		t.Fatal("file should be private after RestrictFile")
	}
	private, err = PrivatePath(file, true)
	if err != nil {
		t.Fatalf("PrivatePath(directory=true): %v", err)
	}
	if private {
		t.Fatal("file must be rejected when directory=true")
	}
}

func TestBroadenWithEveryoneRejected(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "broaden-dir")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := RestrictDirectory(dir); err != nil {
		t.Fatalf("RestrictDirectory: %v", err)
	}
	private, err := PrivatePath(dir, true)
	if err != nil {
		t.Fatalf("PrivatePath after restrict: %v", err)
	}
	if !private {
		t.Fatal("directory should be private after RestrictDirectory")
	}
	if err := BroadenWithEveryone(dir); err != nil {
		t.Fatalf("BroadenWithEveryone: %v", err)
	}
	private, err = PrivatePath(dir, true)
	if err != nil {
		t.Fatalf("PrivatePath after broaden: %v", err)
	}
	if private {
		t.Fatal("directory should be rejected after BroadenWithEveryone")
	}

	file := filepath.Join(t.TempDir(), "broaden-file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := RestrictFile(file); err != nil {
		t.Fatalf("RestrictFile: %v", err)
	}
	private, err = PrivatePath(file, false)
	if err != nil {
		t.Fatalf("PrivatePath after restrict: %v", err)
	}
	if !private {
		t.Fatal("file should be private after RestrictFile")
	}
	if err := BroadenWithEveryone(file); err != nil {
		t.Fatalf("BroadenWithEveryone: %v", err)
	}
	private, err = PrivatePath(file, false)
	if err != nil {
		t.Fatalf("PrivatePath after broaden: %v", err)
	}
	if private {
		t.Fatal("file should be rejected after BroadenWithEveryone")
	}
}

func TestDACLGrantsOnlyUserFailClosedAndBounds(t *testing.T) {
	user, err := currentUserSID()
	if err != nil {
		t.Fatalf("currentUserSID: %v", err)
	}
	everyone := sidFromString(t, "S-1-1-0")

	aclHeaderSize := uintptr(unsafe.Sizeof(windows.ACL{}))
	aceHeaderSize := uintptr(unsafe.Sizeof(windows.ACE_HEADER{}))
	// ACCESS_ALLOWED_ACE prefix = ACE_HEADER + Mask + SidStart.
	acePrefix := aceHeaderSize + unsafe.Sizeof(uint32(0))

	// Baseline: a real protected descriptor naming only the user passes.
	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + user.String() + ")")
	if err != nil {
		t.Fatalf("SecurityDescriptorFromString: %v", err)
	}
	acl, _, err := descriptor.DACL()
	if err != nil {
		t.Fatalf("DACL: %v", err)
	}
	private, grants := daclGrantsOnlyUser(acl, user)
	runtime.KeepAlive(descriptor)
	if !private || grants != 1 {
		t.Fatalf("user-only DACL: got (%t, %d), want (true, 1)", private, grants)
	}

	// Synthetic well-formed ACL with an Allow ACE naming the user passes.
	{
		sidLen := int(user.Len())
		aceSize := uint16(acePrefix + uintptr(sidLen))
		buf := make([]byte, aclHeaderSize+uintptr(aceSize))
		synthACL(buf, 1, uint16(aclHeaderSize)+aceSize)
		writeACEHeader(buf, aclHeaderSize, windows.ACCESS_ALLOWED_ACE_TYPE, aceSize)
		writeSID(t, buf, aclHeaderSize+acePrefix, user)
		private, grants := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
		if !private || grants != 1 {
			t.Fatalf("synthetic user-only ACL: got (%t, %d), want (true, 1)", private, grants)
		}
	}

	// Synthetic ACL with an Allow ACE naming Everyone is rejected.
	{
		sidLen := int(everyone.Len())
		aceSize := uint16(acePrefix + uintptr(sidLen))
		buf := make([]byte, aclHeaderSize+uintptr(aceSize))
		synthACL(buf, 1, uint16(aclHeaderSize)+aceSize)
		writeACEHeader(buf, aclHeaderSize, windows.ACCESS_ALLOWED_ACE_TYPE, aceSize)
		writeSID(t, buf, aclHeaderSize+acePrefix, everyone)
		private, grants := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
		if private || grants != 0 {
			t.Fatalf("synthetic Everyone ACL: got (%t, %d), want (false, 0)", private, grants)
		}
	}

	// Fail closed on an unexpected ACE type even though the buffer is
	// large enough to parse it as an Access-Allowed ACE naming the user.
	{
		sidLen := int(user.Len())
		// Callback ACEs carry two extra 32-bit fields before SidStart.
		aceSize := uint16(acePrefix + 8 + uintptr(sidLen))
		buf := make([]byte, aclHeaderSize+uintptr(aceSize))
		synthACL(buf, 1, uint16(aclHeaderSize)+aceSize)
		writeACEHeader(buf, aclHeaderSize, accessAllowedCallbackACEType, aceSize)
		writeSID(t, buf, aclHeaderSize+acePrefix+8, user)
		private, grants := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
		if private || grants != 0 {
			t.Fatalf("callback ACE must fail closed: got (%t, %d), want (false, 0)", private, grants)
		}
	}

	// Bounds: two ACEs are claimed but AclSize covers only the first ACE
	// header; the second header read must be caught before dereferencing.
	{
		buf := make([]byte, aclHeaderSize+2*aceHeaderSize)
		synthACL(buf, 2, uint16(aclHeaderSize+aceHeaderSize))
		writeACEHeader(buf, aclHeaderSize, windows.ACCESS_DENIED_ACE_TYPE, uint16(aceHeaderSize))
		private, _ := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
		if private {
			t.Fatal("ACL truncated after the first ACE header must be rejected")
		}
	}

	// Bounds: an Allow ACE body truncated by AclSize must be rejected
	// before its SID is read.
	{
		sidLen := int(user.Len())
		aceSize := uint16(acePrefix + uintptr(sidLen))
		buf := make([]byte, aclHeaderSize+uintptr(aceSize))
		synthACL(buf, 1, uint16(aclHeaderSize+acePrefix+2))
		writeACEHeader(buf, aclHeaderSize, windows.ACCESS_ALLOWED_ACE_TYPE, aceSize)
		writeSID(t, buf, aclHeaderSize+acePrefix, user)
		private, _ := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
		if private {
			t.Fatal("ACL with truncated ACE body must be rejected")
		}
	}

	// Malformed: an AceSize smaller than an ACE header.
	{
		buf := make([]byte, aclHeaderSize+aceHeaderSize)
		synthACL(buf, 1, uint16(aclHeaderSize+aceHeaderSize))
		writeACEHeader(buf, aclHeaderSize, windows.ACCESS_ALLOWED_ACE_TYPE, uint16(aceHeaderSize-2))
		private, _ := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
		if private {
			t.Fatal("ACE with AceSize < sizeof(ACE_HEADER) must be rejected")
		}
	}

	// A well-formed Access-Denied ACE is accepted but grants nothing.
	assertSyntheticDenyOnlyACLAccepted(t, user, everyone)
}

// assertSyntheticDenyOnlyACLAccepted verifies a synthetic ACL carrying a
// well-formed Access-Denied ACE is accepted but grants nothing.
func assertSyntheticDenyOnlyACLAccepted(t *testing.T, user, everyone *windows.SID) {
	t.Helper()
	aclHeaderSize := uintptr(unsafe.Sizeof(windows.ACL{}))
	aceHeaderSize := uintptr(unsafe.Sizeof(windows.ACE_HEADER{}))
	// ACCESS_ALLOWED_ACE prefix = ACE_HEADER + Mask + SidStart.
	acePrefix := aceHeaderSize + unsafe.Sizeof(uint32(0))
	sidLen := int(everyone.Len())
	aceSize := uint16(acePrefix + uintptr(sidLen))
	buf := make([]byte, aclHeaderSize+uintptr(aceSize))
	synthACL(buf, 1, uint16(aclHeaderSize)+aceSize)
	writeACEHeader(buf, aclHeaderSize, windows.ACCESS_DENIED_ACE_TYPE, aceSize)
	writeSID(t, buf, aclHeaderSize+acePrefix, everyone)
	private, grants := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
	if !private || grants != 0 {
		t.Fatalf("deny-only ACL: got (%t, %d), want (true, 0)", private, grants)
	}
}

// TestScanACEsTruncatedAllowedACEFailsClosed covers Access-Allowed ACEs
// whose declared AceSize cannot hold the fixed ACE body or the complete
// SID: the walker must fail closed without dereferencing SidStart.
func TestScanACEsTruncatedAllowedACEFailsClosed(t *testing.T) {
	user, err := currentUserSID()
	if err != nil {
		t.Fatalf("currentUserSID: %v", err)
	}

	aclHeaderSize := uintptr(unsafe.Sizeof(windows.ACL{}))
	acePrefix := uintptr(unsafe.Sizeof(windows.ACE_HEADER{})) + unsafe.Sizeof(uint32(0))

	// A 6-byte Access-Allowed ACE is not DWORD-aligned and is too small
	// for the fixed body plus the SID header.
	{
		buf := make([]byte, aclHeaderSize+16)
		synthACL(buf, 1, uint16(aclHeaderSize+16))
		writeACEHeader(buf, aclHeaderSize, windows.ACCESS_ALLOWED_ACE_TYPE, 6)
		private, grants := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
		if private || grants != 0 {
			t.Fatalf("truncated 6-byte Access-Allowed ACE: got (%t, %d), want (false, 0)", private, grants)
		}
	}

	// A 12-byte Access-Allowed ACE is DWORD-aligned but too small for the
	// fixed body plus the 8-byte SID header; SidStart must not be read.
	{
		buf := make([]byte, aclHeaderSize+16)
		synthACL(buf, 1, uint16(aclHeaderSize+16))
		writeACEHeader(buf, aclHeaderSize, windows.ACCESS_ALLOWED_ACE_TYPE, 12)
		private, grants := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
		if private || grants != 0 {
			t.Fatalf("12-byte Access-Allowed ACE: got (%t, %d), want (false, 0)", private, grants)
		}
	}

	// A SID claiming 15 sub-authorities while the AceSize only covers the
	// actually serialized SID must be rejected.
	{
		sidLen := int(user.Len())
		aceSize := uint16(acePrefix + uintptr(sidLen))
		if int(acePrefix)+8+4*15 <= int(aceSize) {
			t.Skip("user SID already claims 15 sub-authorities")
		}
		buf := make([]byte, aclHeaderSize+uintptr(aceSize))
		synthACL(buf, 1, uint16(aclHeaderSize)+aceSize)
		writeACEHeader(buf, aclHeaderSize, windows.ACCESS_ALLOWED_ACE_TYPE, aceSize)
		writeSID(t, buf, aclHeaderSize+acePrefix, user)
		// SubAuthorityCount is the second byte of the serialized SID.
		count := (*uint8)(unsafe.Add(unsafe.Pointer(&buf[0]), aclHeaderSize+acePrefix+1))
		*count = 15
		private, grants := daclGrantsOnlyUser((*windows.ACL)(unsafe.Pointer(&buf[0])), user)
		if private || grants != 0 {
			t.Fatalf("overclaimed SubAuthorityCount: got (%t, %d), want (false, 0)", private, grants)
		}
	}
}

// TestPrivatePathRejectsAdministratorsGrantee verifies that a protected
// DACL granting Administrators (S-1-5-32-544) alongside the current user
// is not private, even though the owner is the current user: the owner SID
// is never accepted as a DACL grantee.
func TestPrivatePathRejectsAdministratorsGrantee(t *testing.T) {
	user, err := currentUserSID()
	if err != nil {
		t.Fatalf("currentUserSID: %v", err)
	}
	file := filepath.Join(t.TempDir(), "admin-grantee-file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := RestrictFile(file); err != nil {
		t.Fatalf("RestrictFile: %v", err)
	}
	handle, err := openNoFollow(file, windows.WRITE_DAC|windows.READ_CONTROL, false)
	if err != nil {
		t.Fatalf("openNoFollow: %v", err)
	}
	defer windows.CloseHandle(handle)
	if err := setProtectedDACL(handle, "D:P(A;;FA;;;"+user.String()+")(A;;FA;;;S-1-5-32-544)"); err != nil {
		t.Fatalf("setProtectedDACL: %v", err)
	}
	private, err := PrivatePath(file, false)
	if err != nil {
		t.Fatalf("PrivatePath: %v", err)
	}
	if private {
		t.Fatal("DACL granting Administrators alongside the current user must not be private")
	}
}
