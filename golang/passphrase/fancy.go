// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

package main

import (
	"fmt"
	"os"
	"strings"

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
	// Old Windows consoles show escape codes only if asked; a no-op elsewhere
	termenv.EnableVirtualTerminalProcessing(termenv.NewOutput(os.Stdout))
	termenv.EnableVirtualTerminalProcessing(termenv.NewOutput(os.Stderr))

	// The special symbols in bold magenta, only when stdout is a terminal and
	// NO_COLOR is unset, so that pipes get just the text
	switch p := termenv.NewOutput(os.Stdout).EnvColorProfile(); p {
	case termenv.Ascii:
	case termenv.ANSI:
		symbolProfile, symbolColor = p, p.Color("5")
	default:
		symbolProfile, symbolColor = p, p.Color("213")
	}

	// Colors 203, 220 and 26 with 256 colors or more, otherwise 1, 3 and 4
	p := termenv.NewOutput(os.Stderr).EnvColorProfile()
	switch p {
	case termenv.Ascii:
		return
	case termenv.ANSI:
		fancyError, fancyWarning, fancyInfo = p.Color("1"), p.Color("3"), p.Color("4")
	default:
		fancyError, fancyWarning, fancyInfo = p.Color("203"), p.Color("220"), p.Color("26")
	}
	fancyProfile = p
}

// The symbols of the dot printers, as in the shell version: a plain * on
// legacy terminals, which lack the glyphs
var dotSymbols = map[string]string{
	"error": "✖", "warning": "▲", "success": "✔", "info": "•", "note": "◆", "debug": "Ж",
}

// legacyTerm tells whether term is a legacy terminal, as in the shell version:
// the Linux text console, DEC VT*, dumb, the old FreeBSD console cons25, Sun
// and ANSI.SYS
func legacyTerm(term string) bool {
	switch term {
	case "linux", "dumb":
		return true
	}
	for _, prefix := range []string{"vt", "cons25", "sun", "ansi"} {
		if strings.HasPrefix(term, prefix) {
			return true
		}
	}
	return false
}

// dot prints msg to stderr after the symbol of the given level, in color
func dot(level string, color termenv.Color, msg string) {
	if msg == "" {
		msg = "Mu"
	}
	symbol := dotSymbols[level]
	if legacyTerm(os.Getenv("TERM")) {
		symbol = "*"
	}
	if color != nil {
		symbol = fancyProfile.String(symbol).Foreground(color).String()
	}
	fmt.Fprintln(os.Stderr, symbol+" "+msg)
}

func dotError(msg string)   { dot("error", fancyError, msg) }
func dotWarning(msg string) { dot("warning", fancyWarning, msg) }
func dotInfo(msg string)    { dot("info", fancyInfo, msg) }

// fancySymbols returns the special symbols s in bold and in color, on a
// terminal, or as they are
func fancySymbols(s string) string {
	if s == "" || symbolColor == nil {
		return s
	}
	return symbolProfile.String(s).Foreground(symbolColor).Bold().String()
}
