// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package ciconfig_test

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const goreleaserNameTemplate = "noca_{{ .Version }}_{{ .Os }}_{{ .Arch }}"

type goreleaserIgnore struct {
	Goos   string `yaml:"goos"`
	Goarch string `yaml:"goarch"`
}

type goreleaserBuild struct {
	ID     string             `yaml:"id"`
	Goos   []string           `yaml:"goos"`
	Goarch []string           `yaml:"goarch"`
	Ignore []goreleaserIgnore `yaml:"ignore"`
}

type goreleaserArchive struct {
	ID              string `yaml:"id"`
	Format          string `yaml:"format"`
	NameTemplate    string `yaml:"name_template"`
	FormatOverrides []struct {
		Goos   string `yaml:"goos"`
		Format string `yaml:"format"`
	} `yaml:"format_overrides"`
}

// TestGoReleaserPackagesWindowsZipAndKeepsPosixTarGz keeps the goreleaser
// contract: Linux/macOS archives stay byte-identical tar.gz builds while the
// new windows/amd64 target ships as a zip named after the shared template.
func TestGoReleaserPackagesWindowsZipAndKeepsPosixTarGz(t *testing.T) {
	var config struct {
		Builds   []goreleaserBuild   `yaml:"builds"`
		Archives []goreleaserArchive `yaml:"archives"`
	}
	if err := yaml.Unmarshal([]byte(readRepositoryFile(t, ".goreleaser.yaml")), &config); err != nil {
		t.Fatal(err)
	}
	if len(config.Builds) != 1 || config.Builds[0].ID != "noca" {
		t.Fatalf("expected a single noca goreleaser build, got %+v", config.Builds)
	}
	build := config.Builds[0]

	// The pre-Windows target set (linux and darwin on amd64 and arm64) must be
	// preserved exactly; windows contributes amd64 only.
	wantTargets := map[string]bool{
		"linux/amd64": true, "linux/arm64": true,
		"darwin/amd64": true, "darwin/arm64": true,
		"windows/amd64": true,
	}
	gotTargets := goreleaserTargets(build)
	if !reflect.DeepEqual(gotTargets, wantTargets) {
		t.Fatalf("goreleaser targets = %v, want %v", gotTargets, wantTargets)
	}

	if len(config.Archives) != 1 {
		t.Fatalf("archives = %+v, want exactly one", config.Archives)
	}
	archive := config.Archives[0]
	if archive.ID != "default" || archive.Format != "tar.gz" {
		t.Errorf("default archive = %q/%q, want %q/tar.gz", archive.ID, archive.Format, "default")
	}
	if archive.NameTemplate != goreleaserNameTemplate {
		t.Errorf("name_template = %q, want %q", archive.NameTemplate, goreleaserNameTemplate)
	}
	if len(archive.FormatOverrides) != 1 ||
		archive.FormatOverrides[0].Goos != "windows" ||
		archive.FormatOverrides[0].Format != "zip" {
		t.Errorf("format_overrides = %+v, want one windows->zip override", archive.FormatOverrides)
	}
}

func goreleaserTargets(build goreleaserBuild) map[string]bool {
	targets := make(map[string]bool)
	for _, goos := range build.Goos {
		for _, goarch := range build.Goarch {
			if !goreleaserIgnored(build.Ignore, goos, goarch) {
				targets[goos+"/"+goarch] = true
			}
		}
	}
	return targets
}

func goreleaserIgnored(rules []goreleaserIgnore, goos, goarch string) bool {
	for _, rule := range rules {
		if rule.Goos == goos && rule.Goarch == goarch {
			return true
		}
	}
	return false
}

// TestWindowsInstallerScriptsParseWithPowerShell validates both native
// installers with the PowerShell AST parser; hosts without PowerShell skip.
func TestWindowsInstallerScriptsParseWithPowerShell(t *testing.T) {
	powershell, err := exec.LookPath("powershell.exe")
	if err != nil {
		if powershell, err = exec.LookPath("pwsh"); err != nil {
			t.Skip("PowerShell is not installed")
		}
	}
	var quoted []string
	for _, name := range []string{"install.ps1", "install-agent-skill.ps1"} {
		path, absErr := filepath.Abs(filepath.Join("..", "..", "scripts", name))
		if absErr != nil {
			t.Fatal(absErr)
		}
		quoted = append(quoted, "'"+strings.ReplaceAll(path, "'", "''")+"'")
	}
	script := fmt.Sprintf(
		"$nocaErrors = 0; foreach ($nocaPath in @(%s)) { "+
			"$nocaTokens = $null; $nocaParseErrors = $null; "+
			"[void][System.Management.Automation.Language.Parser]::ParseFile($nocaPath, [ref]$nocaTokens, [ref]$nocaParseErrors); "+
			"$nocaErrors += $nocaParseErrors.Count; foreach ($nocaError in $nocaParseErrors) { Write-Output $nocaError.Message } }; "+
			"Write-Output (\"PARSE_ERRORS=\" + $nocaErrors)",
		strings.Join(quoted, ", "),
	)
	output, err := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-Command", script).CombinedOutput()
	if err != nil {
		t.Fatalf("PowerShell parse run failed: %v: %s", err, output)
	}
	if !strings.Contains(string(output), "PARSE_ERRORS=0") {
		t.Fatalf("PowerShell parser reported syntax errors: %s", output)
	}
}

// TestWindowsInstallerScriptsMirrorReleasePackaging checks that the native
// Windows installers carry the shared SPDX header, verify release SHA-256
// checksums before unpacking, and use the goreleaser Windows archive naming.
func TestWindowsInstallerScriptsMirrorReleasePackaging(t *testing.T) {
	if template := readRepositoryFile(t, ".goreleaser.yaml"); !strings.Contains(template, `name_template: "`+goreleaserNameTemplate+`"`) {
		t.Fatalf(".goreleaser.yaml must keep the archive name template %q", goreleaserNameTemplate)
	}

	t.Run("install.ps1", func(t *testing.T) {
		script := readRepositoryFile(t, "scripts/install.ps1")
		assertInstallerSPDXHeader(t, script)
		assertScriptContainsAll(t, "install.ps1", script, []string{
			"checksums.txt",
			"Get-FileHash",
			"-Algorithm SHA256",
			"Expand-NocaArchive",
			"noca.exe",
			"[Net.SecurityProtocolType]::Tls12",
			"$env:NOCA_VERSION",
			"https://github.com/NVIDIA/NOCA",
			// The User PATH registry value is edited through HKCU\Environment
			// directly so %VAR% references and the value kind survive.
			"DoNotExpandEnvironmentNames",
			"GetValueKind('Path')",
			"OpenSubKey('Environment', $true)",
			"-NoModifyPath",
			// Zip-slip containment: entries are enumerated and validated
			// through ZipFile.OpenRead before anything is written.
			"[System.IO.Compression.ZipFile]::OpenRead",
			"[IO.Path]::IsPathRooted",
			"$segment -eq '..'",
			// ';' and control characters are rejected in $InstallDir so a
			// single validated segment is appended to the User PATH.
			`$InstallDir -match '[\x00-\x1F;]'`,
		})
		// goreleaser renders noca_<version>_windows_amd64.zip for windows.
		if !regexp.MustCompile(`noca_[^\r\n]*windows_amd64\.zip`).MatchString(script) {
			t.Error("install.ps1 must build the goreleaser Windows archive name noca_<version>_windows_amd64.zip")
		}
		// SetEnvironmentVariable('Path', ..., 'User') expands %VAR% references
		// and rewrites the value as REG_SZ, flattening the stock PATH.
		if strings.Contains(script, "SetEnvironmentVariable('Path'") {
			t.Error("install.ps1 must not flatten the User PATH via SetEnvironmentVariable('Path', ...)")
		}
		// The extraction call site (not the helper definition) must run
		// after the checksum verification.
		assertVerifiedBeforeUnpack(t, script, "Get-FileHash", "Expand-NocaArchive -ArchivePath $ArchivePath")
	})

	t.Run("install-agent-skill.ps1", func(t *testing.T) {
		script := readRepositoryFile(t, "scripts/install-agent-skill.ps1")
		assertInstallerSPDXHeader(t, script)
		assertScriptContainsAll(t, "install-agent-skill.ps1", script, []string{
			"checksums.txt",
			"Get-FileHash",
			"-Algorithm SHA256",
			"NOCA_AGENT_SKILL_BASE_URL",
			"NOCA_AGENT_SKILL_VERSION",
			"NOCA_AGENT_SKILL_NAME",
			"NOCA_AGENT_SKILL_AGENT",
			"noca-cli",
			".codex",
			".claude",
			".agents",
			"-Uninstall",
			"[Net.SecurityProtocolType]::Tls12",
			"https://github.com/NVIDIA/NOCA",
			// The inbox bsdtar under System32 is used, not whatever tar.exe
			// resolves first on PATH.
			`System32\tar.exe`,
		})
		if strings.Contains(script, "Get-Command tar.exe") {
			t.Error("install-agent-skill.ps1 must not resolve tar.exe through PATH via Get-Command")
		}
		assertVerifiedBeforeUnpack(t, script, "Get-FileHash", "& $TarPath -xzf")
	})
}

// assertScriptContainsAll verifies script contains every wanted fragment,
// naming scriptName in each failure message.
func assertScriptContainsAll(t *testing.T, scriptName, script string, wants []string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(script, want) {
			t.Errorf("%s missing %q", scriptName, want)
		}
	}
}

func assertInstallerSPDXHeader(t *testing.T, script string) {
	t.Helper()
	for _, want := range []string{
		"# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION",
		"# SPDX-License-Identifier: Apache-2.0",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("installer missing SPDX header %q", want)
		}
	}
}

func assertVerifiedBeforeUnpack(t *testing.T, script, verify, unpack string) {
	t.Helper()
	verifyAt := strings.Index(script, verify)
	unpackAt := strings.Index(script, unpack)
	if verifyAt < 0 || unpackAt < 0 || verifyAt > unpackAt {
		t.Errorf("installer must verify the SHA-256 checksum (%s) before unpacking (%s)", verify, unpack)
	}
}
