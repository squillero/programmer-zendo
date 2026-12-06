// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

//go:build !windows

package main

import (
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// What depends on the OS, everywhere but Windows (see babel_windows.go)

// ttyPath is the terminal, read by -a even if stdin is redirected
const ttyPath = "/dev/tty"

// defaultShell returns the command that runs shell code, without the code:
// $SHELL -c, or /bin/sh -c
func defaultShell() []string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	return []string{shell, "-c"}
}

// tempDir returns the directory for temporary files, as mktemp picks it
func tempDir() string {
	if dir := os.Getenv("TMPDIR"); dir != "" {
		return dir
	}
	return "/tmp"
}

// isAlive tells whether the process pid exists, like "kill -0"
func isAlive(pid string) bool {
	n, err := strconv.Atoi(pid)
	return err == nil && syscall.Kill(n, 0) == nil
}

// killSelf makes every die of sig, as the command it ran did
func killSelf(sig syscall.Signal) {
	signal.Reset(sig)
	syscall.Kill(os.Getpid(), sig)
	time.Sleep(time.Second)
}

// nativeArgv returns argv as is: there, commands are executables
func nativeArgv(argv []string) []string { return argv }
