// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

package main

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	defaults := options{lang: "it", words: 3, digits: 5, separator: " ", specials: 1, thousands: "."}
	tests := []struct {
		args []string
		want func(o *options)
	}{
		{nil, func(o *options) {}},
		{[]string{"--italian"}, func(o *options) {}},
		{[]string{"--english"}, func(o *options) { o.lang, o.thousands = "en", "," }},
		{[]string{"-E"}, func(o *options) { o.lang, o.thousands = "en", "," }},
		{[]string{"-E", "-."}, func(o *options) { o.lang = "en" }},
		{[]string{"-0"}, func(o *options) { o.thousands = "" }},
		{[]string{"-E0"}, func(o *options) { o.lang, o.thousands = "en", "" }},
		{[]string{"-0", "-,"}, func(o *options) { o.thousands = "," }},
		{[]string{"-,0"}, func(o *options) { o.thousands = "" }},
		{[]string{"-E", "-I"}, func(o *options) {}},
		{[]string{"--english", "-In4"}, func(o *options) { o.words = 4 }},
		{[]string{"-qE"}, func(o *options) { o.lang, o.qrcode, o.explain, o.thousands = "en", true, true, "," }},
		{[]string{"-i"}, func(o *options) { o.explain = true }},
		{[]string{"-iq"}, func(o *options) { o.explain, o.qrcode = true, true }},
		{[]string{"-n", "6"}, func(o *options) { o.words = 6 }},
		{[]string{"-n08"}, func(o *options) { o.words = 8 }},
		{[]string{"-d", "0"}, func(o *options) { o.digits = 0 }},
		{[]string{"-sxxq,v"}, func(o *options) {
			o.separator, o.specials, o.qrcode, o.explain, o.thousands, o.verbose = "-", 3, true, true, ",", true
		}},
		{[]string{"-.", "-,"}, func(o *options) { o.thousands = "," }},
		{[]string{"-,."}, func(o *options) { o.thousands = "." }},
		{[]string{"-n", "--english", "3"}, func(o *options) { o.lang, o.words, o.thousands = "en", 3, "," }},
		{[]string{"-x", "--"}, func(o *options) { o.specials = 2 }},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			got, err := parseArgs(tt.args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := defaults
			tt.want(&want)
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestParseArgsErrors(t *testing.T) {
	tests := []struct {
		args []string
		msg  string
	}{
		{[]string{"--foo"}, "Unknown option --foo"},
		{[]string{"-z"}, "Unknown option -z"},
		{[]string{"-n"}, "Option -n needs a value"},
		{[]string{"-x", "foo"}, "Unexpected argument: foo"},
		{[]string{"-"}, "Unexpected argument: -"},
		{[]string{"-n", "0"}, "The number of words (-n) must be between 1 and 100"},
		{[]string{"-n", "101"}, "The number of words (-n) must be between 1 and 100"},
		{[]string{"-n", "-3"}, "The number of words (-n) must be between 1 and 100"},
		{[]string{"-d", "x"}, "The number of digits (-d) must be between 0 and 100"},
		{[]string{"-d", "99999999999999999999999"}, "The number of digits (-d) must be between 0 and 100"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			_, err := parseArgs(tt.args)
			ue, ok := errors.AsType[*usageError](err)
			if !ok || ue.msg != tt.msg {
				t.Errorf("got %v, want %q", err, tt.msg)
			}
		})
	}
	for _, args := range [][]string{{"-h"}, {"--help"}, {"-z", "--help"}} {
		if _, err := parseArgs(args); !errors.Is(err, errHelp) {
			t.Errorf("%q: got %v, want help", args, err)
		}
	}
}

func TestGroupThousands(t *testing.T) {
	for in, want := range map[string]string{
		"": "", "1": "1", "123": "123", "1234": "1,234", "123456": "123,456", "0001234567": "0,001,234,567",
	} {
		if got := groupThousands(in, ","); got != want {
			t.Errorf("groupThousands(%q, \",\") = %q, want %q", in, got, want)
		}
	}
	if got := groupThousands("1234567", "."); got != "1.234.567" {
		t.Errorf("groupThousands(\"1234567\", \".\") = %q", got)
	}
}

func TestStrength(t *testing.T) {
	// The figures of the security evaluation, in the package documentation
	tests := []struct {
		opts         options
		italian, eff float64 // 12621 and 7772 words
	}{
		{options{words: 3, digits: 5, specials: 1}, 67.9, 65.8},
		{options{words: 2, digits: 5, specials: 1}, 52.9, 51.5},
		{options{words: 4, digits: 5, specials: 1}, 82.6, 79.8},
		{options{words: 5, digits: 5, specials: 1}, 97.1, 93.6},
		{options{words: 6, digits: 5, specials: 1}, 111.4, 107.2},
		{options{words: 3, digits: 0, specials: 1}, 49.0, 46.9},
		{options{words: 3, digits: 5, specials: 2}, 74.9, 72.8},
		{options{words: 3, digits: 5, specials: 3}, 81.9, 79.8},
	}
	for _, tt := range tests {
		for _, c := range []struct {
			dictSize int
			want     float64
		}{{12621, tt.italian}, {7772, tt.eff}} {
			if got := strength(c.dictSize, tt.opts); math.Abs(got-c.want) > 0.05 {
				t.Errorf("strength(%d, %+v) = %.2f, want %.1f", c.dictSize, tt.opts, got, c.want)
			}
		}
	}
}

func TestBruteForceStrength(t *testing.T) {
	for passphrase, length := range map[string]int{
		"": 0, "abc": 3, "abc DEF": 7, "snowbound &smasher 86053 ECONOMIC": 33,
	} {
		want := float64(length) * math.Log2(95)
		if got := bruteForceStrength(passphrase); math.Abs(got-want) > 1e-9 {
			t.Errorf("bruteForceStrength(%q) = %.2f, want %.2f", passphrase, got, want)
		}
	}
}

func TestFormatYears(t *testing.T) {
	for _, tt := range []struct {
		bits float64
		want string
	}{
		{66.1, "125"}, {60, "1.83"}, {45, "5.6e-5"}, {55, "0.0571"}, {30, "1.7e-9"}, {80, "1.9e6"}, {1500, "5.6e433"},
	} {
		if got := formatYears(crackYears(tt.bits)); got != tt.want {
			t.Errorf("formatYears(crackYears(%v)) = %q, want %q", tt.bits, got, tt.want)
		}
	}
}

func TestMakePassphrase(t *testing.T) {
	dict := make([]string, 1000)
	for i := range dict {
		dict[i] = fmt.Sprintf("w%03dx", i)
	}
	plainWord := regexp.MustCompile(`^w\d{3}x$`)
	upperWord := regexp.MustCompile(`^W\d{3}X$`)
	number := regexp.MustCompile(`^[1-9]\d{0,2}([,.]\d{3})*$|^[1-9]\d*$`)
	for _, opts := range []options{
		{words: 4, digits: 5, separator: " ", specials: 1},
		{words: 3, digits: 5, separator: " ", specials: 1, thousands: ","},
		{words: 1, digits: 0, separator: "-", specials: 3},
		{words: 6, digits: 7, separator: "-", specials: 2, thousands: "."},
	} {
		for range 100 {
			pp := makePassphrase(dict, opts)
			p := pp.String()
			parts := strings.Split(p, opts.separator)
			want := opts.words
			if opts.digits > 0 {
				want++
			}
			if len(parts) != want {
				t.Fatalf("%q: %d parts, want %d", p, len(parts), want)
			}
			upper, numbers, symbols := 0, 0, 0
			seen := map[string]bool{}
			for _, part := range parts {
				symbols += len(part)
				core := strings.Trim(part, `!#$%&*+=?@^_:'"()[]{}`)
				symbols -= len(core)
				switch {
				case upperWord.MatchString(core):
					upper++
				case plainWord.MatchString(core):
				case number.MatchString(core):
					numbers++
					grouped := strings.ContainsAny(core, ",.")
					if digits := strings.NewReplacer(",", "", ".", "").Replace(core); len(digits) != opts.digits ||
						grouped != (opts.thousands != "" && opts.digits > 3) ||
						grouped && !strings.Contains(core, opts.thousands) {
						t.Errorf("%q: bad number %q", p, core)
					}
				default:
					t.Fatalf("%q: bad part %q", p, part)
				}
				if seen[strings.ToLower(core)] {
					t.Errorf("%q: repeated word %q", p, core)
				}
				seen[strings.ToLower(core)] = true
			}
			if upper != 1 || numbers != min(opts.digits, 1) {
				t.Errorf("%q: %d uppercase words and %d numbers", p, upper, numbers)
			}
			// A pair counts for 2 characters
			if symbols < opts.specials || symbols > 2*opts.specials {
				t.Errorf("%q: %d symbol characters for %d symbols", p, symbols, opts.specials)
			}

			// Plain, the same parts, trimmed and in lowercase
			trimmed := make([]string, len(parts))
			for i, part := range parts {
				trimmed[i] = strings.ToLower(strings.Trim(part, `!#$%&*+=?@^_:'"()[]{}`))
			}
			if got, want := pp.plain(), strings.Join(trimmed, opts.separator); got != want {
				t.Errorf("%q: plain() = %q, want %q", p, got, want)
			}

			// Styled, the symbols and nothing else
			styled := pp.withSymbols(func(s string) string { return "<" + s + ">" })
			if got := strings.NewReplacer("<", "", ">", "").Replace(styled); got != p {
				t.Errorf("%q: withSymbols() = %q", p, styled)
			}
			if strings.Count(styled, "<") != 2*len(parts) {
				t.Errorf("%q: withSymbols() = %q, want every part styled on both sides", p, styled)
			}

			// The part in uppercase is the one named in the instructions
			if !upperWord.MatchString(pp.parts[pp.upper]) {
				t.Errorf("%q: part %d, %q, is not the one in uppercase", p, pp.upper, pp.parts[pp.upper])
			}
			nLines := 3
			if pp.thousands != "" {
				nLines++
			}
			if lines := pp.instructions("en"); len(lines) != nLines || lines[0] != pp.plain() ||
				!strings.HasPrefix(lines[nLines-1], "The "+explanations["en"].word(pp.wordIndex(pp.upper))+" ") {
				t.Errorf("%q: instructions %q", p, lines)
			}
		}
	}
}

func TestInstructions(t *testing.T) {
	p := passphrase{
		parts:  []string{"casa", "58.420", "TAVOLO"},
		upper:  2,
		number: 1,
		symbols: []symbol{
			{part: 0, text: "[]"},
			{part: 0, text: "!"},
			{part: 1, text: "+", end: true},
			{part: 2, text: `""`},
			{part: 1, text: "()"},
		},
		separator: " ",
		thousands: ".",
	}
	if got, want := p.String(), `![casa] (58.420+) "TAVOLO"`; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	for lang, want := range map[string][]string{
		"it": {
			"casa 58.420 tavolo",
			"Usa il punto (.) come separatore per le migliaia",
			"Scrivi la prima parola fra parentesi quadre, poi metti un punto esclamativo (!) all'inizio della prima parola, " +
				"poi metti un più (+) alla fine del numero, poi scrivi la seconda parola fra virgolette, " +
				"poi scrivi il numero fra parentesi tonde",
			"La seconda parola è scritta tutta in MAIUSCOLO",
		},
		"en": {
			"casa 58.420 tavolo",
			"Use the period (.) as the thousands separator",
			"Put the first word in square brackets, then put an exclamation mark (!) at the start of the first word, " +
				"then put a plus sign (+) at the end of the number, then put the second word in double quotes, " +
				"then put the number in round brackets",
			"The second word is written all in UPPERCASE",
		},
	} {
		if got := p.instructions(lang); !slices.Equal(got, want) {
			t.Errorf("instructions(%q) = %q, want %q", lang, got, want)
		}
	}
}

func TestOrdinals(t *testing.T) {
	for lang, want := range map[string]map[int]string{
		"it": {0: "prima parola", 3: "quarta parola", 9: "decima parola", 10: "parola numero 11", 100: "parola numero 101"},
		"en": {0: "first word", 3: "fourth word", 9: "tenth word", 10: "11th word", 11: "12th word", 12: "13th word",
			20: "21st word", 21: "22nd word", 22: "23rd word", 100: "101st word", 110: "111th word"},
	} {
		for i, w := range want {
			if got := explanations[lang].word(i); got != w {
				t.Errorf("%s: word(%d) = %q, want %q", lang, i, got, w)
			}
		}
	}
}

func TestExplanations(t *testing.T) {
	// Every single and pair has a name, in every language
	for lang, e := range explanations {
		for _, c := range singles {
			if e.singles[string(c)] == "" {
				t.Errorf("%s: no name for %q", lang, c)
			}
		}
		for i := 0; i < len(pairs); i += 2 {
			if e.pairs[pairs[i:i+2]] == "" {
				t.Errorf("%s: no name for %q", lang, pairs[i:i+2])
			}
		}
	}
}
