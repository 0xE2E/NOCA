// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package relay

import (
	"os"
	"path/filepath"
	"testing"
)

// Windows drive-letter paths previously produced file://C:/... DSNs that
// SQLite rejected with "invalid uri authority"; the leading-slash
// file:///C:/... form must open cleanly even when a path component contains
// a space (url.URL percent-encodes it).
func TestOpenLedgerWindowsSpacedDirectory(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	spaced := filepath.Join(dir, "dir with space")
	if err := os.Mkdir(spaced, 0o700); err != nil {
		t.Fatal(err)
	}
	registry := filepath.Join(spaced, "servers.yaml")

	s, err := OpenLedger(t.Context(), registry)
	if err != nil {
		t.Fatalf("OpenLedger on Windows path containing a space: %v", err)
	}
	defer func() { _ = s.Db.Close() }()

	v, err := s.Transaction(t.Context(), func(tx *LedgerTx) (value, error) {
		var tables int
		if err := tx.Conn.QueryRowContext(tx.Ctx,
			"SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('records','nonces')").Scan(&tables); err != nil {
			return nil, err
		}
		if tables != 2 {
			t.Fatalf("initialized ledger tables = %d, want records and nonces", tables)
		}
		if err := tx.Put("unit", "row", value{"hello": "world"}); err != nil {
			return nil, err
		}
		return tx.Get("unit", "row")
	})
	if err != nil {
		t.Fatal(err)
	}
	if Text(v["hello"]) != "world" {
		t.Fatalf("round-tripped record = %v, want hello=world", v["hello"])
	}
}

func TestSqliteFileDSNForOS(t *testing.T) {
	const pragma = "_pragma=busy_timeout(10000)&_pragma=secure_delete(ON)"
	tests := []struct {
		name string
		goos string
		path string
		want string
	}{
		{name: "drive path", goos: "windows", path: `C:\dir\db`, want: "file:///C:/dir/db?" + pragma},
		{name: "drive path with space", goos: "windows", path: `C:\dir with space\db`, want: "file:///C:/dir%20with%20space/db?" + pragma},
		{name: "drive path with hash", goos: "windows", path: `C:\dir\hash#tag\db`, want: "file:///C:/dir/hash%23tag/db?" + pragma},
		{name: "drive path with question mark", goos: "windows", path: `C:\dir\q?uestion\db`, want: "file:///C:/dir/q%3Fuestion/db?" + pragma},
		{name: "drive path with percent", goos: "windows", path: `C:\dir\50%off\db`, want: "file:///C:/dir/50%25off/db?" + pragma},
		{name: "unc path", goos: "windows", path: `\\server\share\dir\authorization.sqlite3`, want: "file://server/share/dir/authorization.sqlite3?" + pragma},
		{name: "unc path with special characters", goos: "windows", path: `\\server\share\dir with space\db#1`, want: "file://server/share/dir%20with%20space/db%231?" + pragma},
		{name: "extended prefix path keeps leading slash form", goos: "windows", path: `\\?\C:\dir\db`, want: "file://///%3F/C:/dir/db?" + pragma},
		{name: "linux path", goos: "linux", path: "/home/dev/.noca/authorization.sqlite3", want: "file:///home/dev/.noca/authorization.sqlite3?" + pragma},
		{name: "linux path with space", goos: "linux", path: "/dir with space/db", want: "file:///dir%20with%20space/db?" + pragma},
		{name: "darwin path", goos: "darwin", path: "/Users/dev/authorization.sqlite3", want: "file:///Users/dev/authorization.sqlite3?" + pragma},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := sqliteFileDSNForOS(tc.goos, tc.path); got != tc.want {
				t.Errorf("sqliteFileDSNForOS(%q, %q) = %q, want %q", tc.goos, tc.path, got, tc.want)
			}
		})
	}
}
