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
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	defaults := options{lang: "en", words: 3, digits: 5, separator: " ", specials: 1, thousands: true, qrcode: true}
	tests := []struct {
		args []string
		want func(o *options)
	}{
		{nil, func(o *options) {}},
		{[]string{"--italian"}, func(o *options) { o.lang = "it" }},
		{[]string{"-n", "6"}, func(o *options) { o.words = 6 }},
		{[]string{"-n08"}, func(o *options) { o.words = 8 }},
		{[]string{"-d", "0"}, func(o *options) { o.digits = 0 }},
		{[]string{"-sxxq,v"}, func(o *options) {
			o.separator, o.specials, o.qrcode, o.thousands, o.verbose = "-", 3, false, false, true
		}},
		{[]string{"-n", "--italian", "3"}, func(o *options) { o.lang, o.words = "it", 3 }},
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
		if got := groupThousands(in); got != want {
			t.Errorf("groupThousands(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStrength(t *testing.T) {
	// The figures of the security evaluation, in the package documentation
	tests := []struct {
		opts options
		want float64
	}{
		{options{words: 3, digits: 5, specials: 1}, 66.1},
		{options{words: 4, digits: 5, specials: 1}, 80.0},
		{options{words: 2, digits: 5, specials: 1}, 51.7},
		{options{words: 3, digits: 0, specials: 1}, 47.0},
		{options{words: 3, digits: 5, specials: 3}, 80.2},
	}
	for _, tt := range tests {
		if got := strength(7772, tt.opts); math.Abs(got-tt.want) > 0.05 {
			t.Errorf("strength(%+v) = %.2f, want %.1f", tt.opts, got, tt.want)
		}
	}
}

func TestBruteForceStrength(t *testing.T) {
	for passphrase, length := range map[string]int{
		"": 0, "abc": 3, "abc DEF": 7, "snowbound &smasher 86,053 ECONOMIC": 34,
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
	number := regexp.MustCompile(`^\d{1,3}(,\d{3})*$|^\d+$`)
	for _, opts := range []options{
		{words: 4, digits: 5, separator: " ", specials: 1, thousands: true},
		{words: 1, digits: 0, separator: "-", specials: 3},
		{words: 6, digits: 7, separator: "-", specials: 2},
	} {
		for range 100 {
			p := makePassphrase(dict, opts)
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
				core := strings.Trim(part, `!#$%&*+=?@^~_:'"()[]{}`)
				symbols -= len(core)
				switch {
				case upperWord.MatchString(core):
					upper++
				case plainWord.MatchString(core):
				case number.MatchString(core):
					numbers++
					if digits := strings.ReplaceAll(core, ",", ""); len(digits) != opts.digits ||
						opts.thousands != strings.Contains(core, ",") && opts.digits > 3 {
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
		}
	}
}
