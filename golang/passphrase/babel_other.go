// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

//go:build !windows

package main

import (
	"io/fs"
	"os"
	"strconv"
	"syscall"
)

// What depends on the OS, everywhere but Windows (see babel_windows.go)

// userID returns the effective user ID, as "id -u" prints it, which makes
// the name of the cache directory the same as the Bash version's
func userID() string {
	return strconv.Itoa(os.Geteuid())
}

// isOwned tells whether the file is owned by the effective user
func isOwned(fi fs.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid()
}
