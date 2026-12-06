// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

package main

import (
	"errors"
	"os"
	"strconv"
	"syscall"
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
