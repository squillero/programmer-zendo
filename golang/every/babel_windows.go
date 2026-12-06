// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

package main

import (
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf16"
)

// What depends on the OS, on Windows (see babel_other.go)

// ttyPath is the console, read by -a even if stdin is redirected
const ttyPath = "CONIN$"

// defaultShell returns the command that runs shell code, without the code:
// $SHELL -c if SHELL is set (e.g. by Git Bash or MSYS2), as the Bash version
// there; otherwise nil: there is no shell code, as in every.ps1, so the two
// key the same commands alike in the db
func defaultShell() []string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return []string{shell, "-c"}
	}
	return nil
}

// tempDir returns the directory for temporary files: $TMPDIR if set,
// otherwise the system's
func tempDir() string {
	if dir := os.Getenv("TMPDIR"); dir != "" {
		return dir
	}
	return os.TempDir()
}

const (
	processQueryLimitedInformation = 0x1000
	stillActive                    = 259
)

// isAlive tells whether the process pid exists and has not exited; a process
// that can't be queried, e.g. of another user, is taken as alive
func isAlive(pid string) bool {
	n, err := strconv.ParseUint(pid, 10, 32)
	if err != nil {
		return false
	}
	h, err := syscall.OpenProcess(processQueryLimitedInformation, false, uint32(n))
	if err != nil {
		return errors.Is(err, syscall.ERROR_ACCESS_DENIED)
	}
	defer syscall.CloseHandle(h)
	var code uint32
	if err := syscall.GetExitCodeProcess(h, &code); err != nil {
		return true
	}
	return code == stillActive
}

// killSelf does nothing: on Windows a command is never killed by a signal, so
// there's none to die of
func killSelf(sig syscall.Signal) {}

// nativeArgv returns the command that runs argv. Without SHELL, a command that
// isn't an executable on PATH, e.g. dir or ls, runs in PowerShell (pwsh, or
// else powershell) as every.ps1 runs it, so aliases, cmdlets and functions
// work there too, and arguments like -Name bind as parameters
func nativeArgv(argv []string) []string {
	if defaultShell() != nil || strings.ContainsAny(argv[0], `/\`) {
		return argv
	}
	if _, err := exec.LookPath(argv[0]); err == nil {
		return argv
	}
	ps, err := exec.LookPath("pwsh")
	if err != nil {
		if ps, err = exec.LookPath("powershell"); err != nil {
			return argv
		}
	}
	quoted := make([]string, len(argv))
	for i, a := range argv {
		quoted[i] = psQuote(a)
	}
	// The same checks, call and exit status as every.ps1
	script := "if (-not (Get-Command " + quoted[0] + " -ErrorAction SilentlyContinue)) {\n" +
		"  [Console]::Error.WriteLine(" + psQuote(prog+": "+argv[0]+": command not found") + "); exit 127\n}\n" +
		"$line = '& ' + " + psQuote(quoted[0]) + "\n" +
		"foreach ($arg in @(" + strings.Join(quoted[1:], ", ") + ")) {\n" +
		"  if ($arg -cmatch '\\A-[A-Za-z][\\w-]*\\z') { $line += \" $arg\" } " +
		"else { $line += \" '\" + ($arg -replace \"(['\\u2018\\u2019\\u201a\\u201b])\", '$1$1') + \"'\" }\n}\n" +
		"if ((Get-Command " + quoted[0] + " | Select-Object -First 1).CommandType -ne 'Application') { $line += ' | Out-Host' }\n" +
		"$line += '; $ok = $?'\n" +
		"$ok = $true\n" +
		"$global:LASTEXITCODE = 0\n" +
		"try {\n" +
		"  . ([scriptblock]::Create($line))\n" +
		"  if ($LASTEXITCODE) { exit $LASTEXITCODE } elseif (-not $ok) { exit 1 }\n" +
		"} catch {\n" +
		"  [Console]::Error.WriteLine(" + psQuote(prog+": ") + " + $_.Exception.Message); exit 1\n}\n" +
		"exit 0\n"
	// Encoded, so no quoting of the Windows command line gets in the way
	units := utf16.Encode([]rune(script))
	raw := make([]byte, 2*len(units))
	for i, u := range units {
		raw[2*i], raw[2*i+1] = byte(u), byte(u>>8)
	}
	return []string{ps, "-NoLogo", "-NoProfile", "-OutputFormat", "Text", "-EncodedCommand", base64.StdEncoding.EncodeToString(raw)}
}

// psQuote quotes s for PowerShell, in single quotes (any of its kinds) doubled
func psQuote(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range s {
		if strings.ContainsRune("'\u2018\u2019\u201a\u201b", r) {
			b.WriteRune(r)
		}
		b.WriteRune(r)
	}
	b.WriteByte('\'')
	return b.String()
}
