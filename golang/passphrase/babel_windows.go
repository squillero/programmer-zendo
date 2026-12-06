// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

package main

import (
	"io/fs"
	"os"
	"strings"
)

// What depends on the OS, on Windows (see babel_other.go)

// userID returns the name of the user, which has no numeric ID on Windows;
// anything but letters, digits, "-" and "_" is dropped, so that it is safe
// in a file name
func userID() string {
	id := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return -1
	}, os.Getenv("USERNAME"))
	if id == "" {
		return "user"
	}
	return id
}

// isOwned tells whether the file is owned by the user. Windows has no file
// owner in fs.FileInfo, but the temporary directory, where the cache is, is
// private to each user (%LOCALAPPDATA%\Temp): anything in it is taken as owned
func isOwned(fs.FileInfo) bool {
	return true
}
