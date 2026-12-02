// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

package main

import (
	"fmt"
	"os"

	"github.com/muesli/termenv"
)

// Pretty printers, all on stderr but fancySymbols: colors only when stderr is
// a terminal and NO_COLOR is unset

var (
	fancyProfile = termenv.Ascii
	fancyError   termenv.Color
	fancyWarning termenv.Color
	fancyInfo    termenv.Color

	// The special symbols of the passphrase, on stdout
	symbolProfile = termenv.Ascii
	symbolColor   termenv.Color
)

func setupFancy() {
	// The special symbols in bold magenta, only when stdout is a terminal and
	// NO_COLOR is unset, so that pipes get just the text
	switch p := termenv.NewOutput(os.Stdout).EnvColorProfile(); p {
	case termenv.Ascii:
	case termenv.ANSI:
		symbolProfile, symbolColor = p, p.Color("5")
	default:
		symbolProfile, symbolColor = p, p.Color("213")
	}

	// Colors 203, 208 and 111 with 256 colors or more, otherwise 1, 3 and 4
	p := termenv.NewOutput(os.Stderr).EnvColorProfile()
	switch p {
	case termenv.Ascii:
		return
	case termenv.ANSI:
		fancyError, fancyWarning, fancyInfo = p.Color("1"), p.Color("3"), p.Color("4")
	default:
		fancyError, fancyWarning, fancyInfo = p.Color("203"), p.Color("208"), p.Color("111")
	}
	fancyProfile = p
}

// dot prints msg to stderr after a star of the given color
func dot(color termenv.Color, msg string) {
	if msg == "" {
		msg = "Mu"
	}
	star := "*"
	if color != nil {
		star = fancyProfile.String(star).Foreground(color).String()
	}
	fmt.Fprintln(os.Stderr, star+" "+msg)
}

func dotError(msg string)   { dot(fancyError, msg) }
func dotWarning(msg string) { dot(fancyWarning, msg) }
func dotInfo(msg string)    { dot(fancyInfo, msg) }

// fancySymbols returns the special symbols s in bold and in color, on a
// terminal, or as they are
func fancySymbols(s string) string {
	if s == "" || symbolColor == nil {
		return s
	}
	return symbolProfile.String(s).Foreground(symbolColor).Bold().String()
}
