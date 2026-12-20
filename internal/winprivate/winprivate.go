// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package winprivate

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// errReparsePoint and errWrongKind signal that the opened object was
// inspected and rejected rather than unreadable; PrivatePath maps them to
// a plain "not private" verdict.
var (
	errReparsePoint = errors.New("winprivate: path is a reparse point")
	errWrongKind    = errors.New("winprivate: path kind mismatch")
)

func currentUserSID() (*windows.SID, error) {
	identity, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return identity.User.Sid, nil
}

// LinkedPath reports whether info denotes a symlink or reparse point.
func LinkedPath(info os.FileInfo) bool {
	if info.Mode()&os.ModeSymlink != 0 {
		return true
	}
	attributes, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && attributes.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// openNoFollow opens path without following reparse points and verifies
// that the opened object is not itself a symlink, junction, or reparse
// point and has the expected kind. Binding every ACL operation to the
// returned handle eliminates the pathname check/use TOCTOU between
// validation and descriptor access.
func openNoFollow(path string, access uint32, directory bool) (windows.Handle, error) {
	namePtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	handle, err := windows.CreateFile(
		namePtr,
		access,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS,
		0)
	if err != nil {
		return 0, err
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		windows.CloseHandle(handle)
		return 0, err
	}
	if info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		windows.CloseHandle(handle)
		return 0, fmt.Errorf("%w: %s", errReparsePoint, path)
	}
	if (info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0) != directory {
		windows.CloseHandle(handle)
		kind := "file"
		if directory {
			kind = "directory"
		}
		return 0, fmt.Errorf("%w: %s is not a %s", errWrongKind, path, kind)
	}
	return handle, nil
}

func setProtectedDACL(handle windows.Handle, sddl string) error {
	descriptor, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	defer runtime.KeepAlive(descriptor)
	acl, _, err := descriptor.DACL()
	if err != nil {
		return err
	}
	return windows.SetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}

// RestrictDirectory replaces the directory DACL with a protected
// D:P(A;OICI;FA;;;<current user>) so only the current user has access and
// children inherit the same private descriptor.
func RestrictDirectory(path string) error {
	sid, err := currentUserSID()
	if err != nil {
		return err
	}
	// SetSecurityInfo requires READ_CONTROL on the handle even for a
	// DACL-only change.
	handle, err := openNoFollow(path, windows.READ_CONTROL|windows.WRITE_DAC, true)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	return setProtectedDACL(handle, "D:P(A;OICI;FA;;;"+sid.String()+")")
}

// RestrictFile replaces the file DACL with a protected D:P(A;;FA;;;<current user>).
func RestrictFile(path string) error {
	sid, err := currentUserSID()
	if err != nil {
		return err
	}
	// SetSecurityInfo requires READ_CONTROL on the handle even for a
	// DACL-only change.
	handle, err := openNoFollow(path, windows.READ_CONTROL|windows.WRITE_DAC, false)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	return setProtectedDACL(handle, "D:P(A;;FA;;;"+sid.String()+")")
}

// BroadenWithEveryone keeps the current user's full access but additionally
// grants Everyone read access. Tests use it to verify that broad
// permissions are rejected on Windows.
func BroadenWithEveryone(path string) error {
	sid, err := currentUserSID()
	if err != nil {
		return err
	}
	// SetSecurityInfo requires READ_CONTROL on the handle even for a
	// DACL-only change. Tests broaden both files and directories, so the
	// kind is probed by pathname; openNoFollow re-verifies it on the
	// handle and fails closed on any race.
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	handle, err := openNoFollow(path, windows.READ_CONTROL|windows.WRITE_DAC, info.IsDir())
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	return setProtectedDACL(handle, "D:P(A;;FA;;;"+sid.String()+")(A;;GR;;;S-1-1-0)")
}

// PrivatePath reports whether path is private to the current user: the
// opened object is not a symlink or reparse point, it has the expected
// kind, its owner is the current user (or the token's default owner), and
// its security descriptor has SE_DACL_PROTECTED set with every
// Access-Allowed ACE naming only the current user. Ownership and DACL
// authorization are deliberately separate: the owner SID is never accepted
// as a DACL grantee.
func PrivatePath(path string, directory bool) (bool, error) {
	sid, err := currentUserSID()
	if err != nil {
		return false, err
	}
	handle, err := openNoFollow(path, windows.READ_CONTROL, directory)
	if err != nil {
		if errors.Is(err, errReparsePoint) || errors.Is(err, errWrongKind) {
			return false, nil
		}
		return false, err
	}
	defer windows.CloseHandle(handle)
	descriptor, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false, err
	}
	defer runtime.KeepAlive(descriptor)
	owner, _, err := descriptor.Owner()
	if err != nil {
		return false, err
	}
	token := windows.GetCurrentProcessToken()
	if !owner.Equals(sid) && !matchesDefaultOwner(token, owner) {
		return false, nil
	}
	control, _, err := descriptor.Control()
	if err != nil {
		return false, err
	}
	if control&windows.SE_DACL_PROTECTED == 0 {
		return false, nil
	}
	acl, _, err := descriptor.DACL()
	if err != nil {
		return false, err
	}
	if acl == nil {
		return false, nil
	}
	private, grants := daclGrantsOnlyUser(acl, sid)
	return private && grants > 0, nil
}

// rawACL mirrors the memory layout of windows.ACL. The windows package does
// not export the ACL's AclSize field, so it is read through this mirror to
// bound-check ACE iteration.
type rawACL struct {
	aclRevision uint8
	sbz1        uint8
	aclSize     uint16
	aceCount    uint16
	sbz2        uint16
}

// daclGrantsOnlyUser reports whether every Access-Allowed ACE names the
// current user, plus how many ACEs name the current user. The owner SID is
// deliberately NOT a grantee: ownership may legitimately be a group (such
// as Administrators on elevated runs), but only the current user may hold
// an Access-Allowed ACE. The walk is fail-closed: every read is bounded by
// the ACL's declared AclSize, and truncated or malformed ACEs as well as
// unexpected ACE types reject the DACL instead of being skipped.
func daclGrantsOnlyUser(acl *windows.ACL, user *windows.SID) (bool, int) {
	private, grants := scanACEs(acl, user)
	runtime.KeepAlive(acl)
	return private, grants
}

func scanACEs(acl *windows.ACL, user *windows.SID) (bool, int) {
	base := unsafe.Pointer(acl)
	size := uintptr((*rawACL)(unsafe.Pointer(acl)).aclSize)
	headerSize := uintptr(unsafe.Sizeof(windows.ACE_HEADER{}))
	offset := uintptr(unsafe.Sizeof(*acl))
	grants := 0
	for range int(acl.AceCount) {
		if offset+headerSize > size {
			return false, grants
		}
		header := (*windows.ACE_HEADER)(unsafe.Add(base, offset))
		if uintptr(header.AceSize) < headerSize {
			return false, grants
		}
		if offset+uintptr(header.AceSize) > size {
			return false, grants
		}
		switch header.AceType {
		case windows.ACCESS_ALLOWED_ACE_TYPE:
			trustee, ok := allowedACETrustee(base, offset, size, header)
			if !ok {
				return false, grants
			}
			if !trustee.Equals(user) {
				return false, grants
			}
			grants++
		case windows.ACCESS_DENIED_ACE_TYPE:
			// Deny ACEs never grant access.
		default:
			// Fail closed on ACE types this walk does not understand
			// (object, callback, audit, alarm, ...).
			return false, grants
		}
		offset += uintptr(header.AceSize)
	}
	return true, grants
}

// allowedACETrustee returns the trustee SID of the Access-Allowed ACE at
// offset after validating alignment and that the fixed ACE body and the
// complete SID fit inside both the ACE and the ACL. ok is false for any
// truncated or malformed ACE.
func allowedACETrustee(base unsafe.Pointer, offset, aclSize uintptr, header *windows.ACE_HEADER) (trustee *windows.SID, ok bool) {
	aceSize := uintptr(header.AceSize)
	// sidOffset is the start of SidStart within an ACCESS_ALLOWED_ACE
	// (ACE_HEADER 4 bytes + Mask 4 bytes).
	sidOffset := uintptr(unsafe.Offsetof(windows.ACCESS_ALLOWED_ACE{}.SidStart))
	// sidHeaderSize is the fixed Windows SID header: Revision (1 byte) +
	// SubAuthorityCount (1 byte) + IdentifierAuthority (6 bytes).
	const sidHeaderSize = 8
	// maxSubAuthorities is SID_MAX_SUB_AUTHORITIES.
	const maxSubAuthorities = 15
	// Every Windows ACE size is DWORD-aligned.
	if aceSize%4 != 0 {
		return nil, false
	}
	// The fixed ACE body and the fixed SID header must fit inside
	// the declared ACE before SidStart is dereferenced.
	if aceSize < sidOffset+sidHeaderSize {
		return nil, false
	}
	subAuthCount := *(*uint8)(unsafe.Add(base, offset+sidOffset+1))
	if subAuthCount > maxSubAuthorities {
		return nil, false
	}
	sidLen := sidHeaderSize + 4*uintptr(subAuthCount)
	if aceSize < sidOffset+sidLen {
		return nil, false
	}
	if offset+sidOffset+sidLen > aclSize {
		return nil, false
	}
	body := (*windows.ACCESS_ALLOWED_ACE)(unsafe.Add(base, offset))
	return (*windows.SID)(unsafe.Pointer(&body.SidStart)), true
}

// matchesDefaultOwner reports whether owner is the token's default owner
// (TOKEN_OWNER), which can be the Administrators SID when elevated. It
// mirrors internal/credentials/files_windows.go.
func matchesDefaultOwner(token windows.Token, owner *windows.SID) bool {
	var size uint32
	if err := windows.GetTokenInformation(token, windows.TokenOwner, nil, 0, &size); err != windows.ERROR_INSUFFICIENT_BUFFER {
		return false
	}
	if size < uint32(unsafe.Sizeof(uintptr(0))) {
		return false
	}
	buffer := make([]byte, size)
	if windows.GetTokenInformation(token, windows.TokenOwner, &buffer[0], size, &size) != nil {
		return false
	}
	defaultOwner := *(**windows.SID)(unsafe.Pointer(&buffer[0]))
	matches := defaultOwner != nil && owner.Equals(defaultOwner)
	runtime.KeepAlive(buffer)
	return matches
}
