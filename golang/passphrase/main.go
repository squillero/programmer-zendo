// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

// Passphrase prints a passphrase: random common Italian (or English) words,
// one in uppercase, and a number at a random position, separated by spaces,
// with a special symbol. On a terminal, if qrencode is installed, it also
// prints it as a QR code first, as it was before the uppercase word and the
// special symbols: all in lowercase, without symbols. The symbols are then
// printed in bold and in color: after scanning, the uppercase word and the
// symbols are typed in by hand.
//
// # Security evaluation
//
// Defaults: Italian, 3 words, 5 digits, 1 symbol.
//
// If the attacker knows everything (this program, the options, the wordlist),
// only the random choices count; the method is never the secret (Kerckhoffs):
//
//	3 distinct words out of 12622 (the Italian list)                40.9 bits
//	which word is in uppercase (1 of 3)                              1.6
//	the 5-digit number (00000 to 99999)                             16.6
//	the position of the number (1 of 4)                              2.0
//	the symbol: 15 singles x 4 parts x 2 sides, or 4 pairs x 4 parts  7.1
//	total                                                           68.2 bits
//
// Commas and separators add nothing, since the options fix them. Every choice
// is drawn with crypto/rand, the system CSPRNG, and rand.Int has no modulo
// bias, so the bits are real. 68 bits is more than a random 10-character
// password over the 94 printable ASCII characters (65.5 bits), but far easier
// to remember. The Italian list keeps the most frequent words in subtitles
// that are in a dictionary, up to 20000; the sources give 12622. --english
// draws from the 7772 words of the EFF list instead: each word is worth 12.9
// bits instead of 13.6, 66.1 bits in all.
//
// Other settings, same assumptions (bits, Italian; English in brackets):
//
//	-n 2: 53.1 (51.7)    -n 4: 82.8 (80.0)    -n 5: 97.3 (93.8)    -n 6: 111.6 (107.4)
//	-d 0: 49.1 (47.0)    -x: 75.2 (73.1)      -xx: 82.3 (80.2)
//
// A word is worth 13.6 bits (12.9 in English), a digit 3.3, a symbol 6 to 7:
// words are the cheapest bits to remember. -n 2 is weak.
//
// Average time to crack (2^67 guesses for 68 bits, 2^82 for 83):
//
//	online, rate-limited login (< 100 guesses/s): never, at any setting
//	offline, slow hash (bcrypt, scrypt, Argon2; ~1e4 guesses/s per GPU):
//	  68 bits, ~5e8 GPU-years: safe
//	  83 bits (-n 4), ~1e13 GPU-years: safe
//	offline, fast hash (MD5, SHA-1, NTLM; ~1e11 guesses/s per GPU):
//	  68 bits, ~50 GPU-years, ie. ~19 days on 1000 GPUs: NOT safe
//	  83 bits (-n 4), ~1e6 GPU-years, ie. ~1400 years on 1000 GPUs: safe
//
// So the defaults are fine for web accounts (one passphrase per site) and for
// secrets behind a slow hash. For secrets that can be attacked offline with a
// fast hash or a weak KDF (password-manager master password, disk or archive
// encryption, SSH or GPG key passphrase), use -n 4. For secrets that must
// last decades against well-funded attackers, use -n 5.
//
// If the attacker does not know this program was used, the passphrase is at
// least as strong, and in practice stronger: brute force over ~30 characters
// and dictionary attacks with mangling rules cannot reach it, and a pattern
// attack must also guess the wordlist, the number of words and digits,
// commas, separator and symbols. Do not count on it, though: wordlist
// passphrases are a known pattern, and the 68 bits above are the real
// guarantee.
//
// # Weaknesses and caveats
//
//   - The downloaded lists are trusted. Whoever controls a download (eff.org,
//     GitHub, the owners of the Italian repos, a TLS-intercepting proxy) can
//     serve 1000 distinct words padded to 7000 lines, cutting the words from
//     40.9 to 29.9 bits. Checking the SHA-256 of the lists would close this.
//     The cache is safe: only its owner can write it.
//   - The fallbacks change the numbers: /usr/share/dict on macOS has ~75k
//     words (+10 bits in English, but obscure words), aspell ~41k in English
//     and ~25k in Italian (+7 and +3), any list at least 1000 words (down to
//     -11).
//   - Rerolling until you like the result costs up to log2(rerolls) bits
//     (10 rerolls: 3.3 bits).
//   - The passphrase is printed on the terminal and stays in its scrollback
//     and in tmux/byobu history until cleared. So does the QR code, which
//     anyone (or any camera) seeing the screen can scan: it lacks the
//     uppercase word and the special symbols, but that is only 1.6 and 7.1
//     bits each (59.5 bits left, by default).
//
// The words are picked in memory, so nothing about them shows in the process
// list; qrencode reads the passphrase from stdin, not from its command line.
package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mattn/go-isatty"
)

const (
	guessRate = 1e10 // guesses per second assumed for the time to crack, with -v
	maxWords  = 100
	maxDigits = 100
	minWords  = 1000 // the smallest acceptable wordlist

	// Special symbols: a single character, at the beginning or end of a part,
	// or a pair of brackets or quotes around it
	singles = "!#$%&*+=?@^~_:'"
	pairs   = `""()[]{}`
)

var (
	prog    string
	verbose bool
)

func usage() string {
	return strings.ReplaceAll(usageText, "PROG", prog)
}

const usageText = `Usage: PROG [-v] [-q] [-I|-E] [-n WORDS] [-d DIGITS] [-,] [-s] [-x...]

Print a passphrase made of random common Italian (or English) words, one in
uppercase, and a random number at a random position, separated by spaces, with a
special symbol. On a terminal, if qrencode is installed, also print it as a QR
code first, all in lowercase and without the special symbols; the symbols are
then printed in bold and in color, so that, after scanning, the uppercase word
and the symbols can be typed in by hand.

  -I, --italian  use common Italian words (the default)
  -E, --english  use common English words, from the EFF list
  -n WORDS       number of words (default 3)
  -d DIGITS      number of digits in the number, 0 for no number (default 5);
                 longer numbers are grouped in thousands with "," (1,234,567)
  -,             do not group the digits of the number with ","
  -s             separate with "-" instead of spaces
  -x             add one more special symbol (default 1), each on a random word
                 or on the number: one of !#$%&*+=?@^~_:' at its beginning or
                 end, or "", (), [] or {} around it; repeat for more (-xx gives 3)
  -v             print debug information, such as the wordlist used and the
                 strength of the passphrase, on stderr
  -q             do not print the QR code
  -h, --help     show this help
`

// options are the settings given on the command line
type options struct {
	lang      string
	words     int
	digits    int
	separator string
	specials  int
	thousands bool
	qrcode    bool
	verbose   bool
}

// errHelp asks for the help
var errHelp = errors.New("help")

// usageError is a wrong command line
type usageError struct {
	msg   string
	usage bool // print the usage after the message
}

func (e *usageError) Error() string { return e.msg }

var digitsOnly = regexp.MustCompile(`^[0-9]+$`)

// parseArgs parses the command line as getopts ':n:d:IE,sxvqh' would, after
// taking out the long options
func parseArgs(args []string) (options, error) {
	opts := options{lang: "it", separator: " ", specials: 1, thousands: true, qrcode: true}
	numWords, numDigits := "3", "5"

	// getopts knows no long options: they are taken out of the arguments first
	var short []string
	for _, arg := range args {
		switch {
		case arg == "--italian":
			opts.lang = "it"
		case arg == "--english":
			opts.lang = "en"
		case arg == "--help":
			return opts, errHelp
		case len(arg) > 2 && strings.HasPrefix(arg, "--"):
			return opts, &usageError{"Unknown option " + arg, true}
		default:
			short = append(short, arg)
		}
	}

	i := 0
options:
	for i < len(short) {
		arg := short[i]
		if arg == "--" {
			i++
			break
		}
		if len(arg) < 2 || arg[0] != '-' {
			break
		}
		i++
		for j := 1; j < len(arg); j++ {
			switch c := arg[j]; c {
			case 'n', 'd':
				var value string
				switch {
				case j+1 < len(arg):
					value = arg[j+1:]
				case i < len(short):
					value = short[i]
					i++
				default:
					return opts, &usageError{fmt.Sprintf("Option -%c needs a value", c), true}
				}
				if c == 'n' {
					numWords = value
				} else {
					numDigits = value
				}
				continue options
			case 'I':
				opts.lang = "it"
			case 'E':
				opts.lang = "en"
			case ',':
				opts.thousands = false
			case 's':
				opts.separator = "-"
			case 'x':
				opts.specials++
			case 'v':
				opts.verbose = true
			case 'q':
				opts.qrcode = false
			case 'h':
				return opts, errHelp
			default:
				return opts, &usageError{fmt.Sprintf("Unknown option -%c", c), true}
			}
		}
	}
	if i < len(short) {
		return opts, &usageError{"Unexpected argument: " + short[i], true}
	}

	var ok bool
	if opts.words, ok = parseCount(numWords, 1, maxWords); !ok {
		return opts, &usageError{fmt.Sprintf("The number of words (-n) must be between 1 and %d", maxWords), false}
	}
	if opts.digits, ok = parseCount(numDigits, 0, maxDigits); !ok {
		return opts, &usageError{fmt.Sprintf("The number of digits (-d) must be between 0 and %d", maxDigits), false}
	}
	return opts, nil
}

// parseCount reads a decimal number in [min, max], leading zeros allowed
func parseCount(value string, min, max int) (int, bool) {
	if !digitsOnly.MatchString(value) {
		return 0, false
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < min || n > max {
		return 0, false
	}
	return n, true
}

// debug prints msg on stderr with -v
func debug(msg string) {
	if verbose {
		dotInfo(msg)
	}
}

// randBelow returns a uniform random integer in [0, n), from crypto/rand
func randBelow(n int) int {
	r, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err) // crypto/rand does not fail on supported systems
	}
	return int(r.Int64())
}

// passphrase is a passphrase in parts, the words and the number, with the
// special symbols before and after each part
type passphrase struct {
	parts, before, after []string
	separator            string
}

// plain returns the passphrase as it was before the uppercase word and the
// special symbols: all in lowercase, without symbols
func (p passphrase) plain() string {
	return strings.ToLower(strings.Join(p.parts, p.separator))
}

// withSymbols returns the passphrase with its special symbols, each run of
// them passed through style
func (p passphrase) withSymbols(style func(string) string) string {
	parts := make([]string, len(p.parts))
	for i, part := range p.parts {
		parts[i] = style(p.before[i]) + part + style(p.after[i])
	}
	return strings.Join(parts, p.separator)
}

// String returns the passphrase with its special symbols, as it is
func (p passphrase) String() string {
	return p.withSymbols(func(s string) string { return s })
}

// makePassphrase builds a passphrase from the distinct words of dict
func makePassphrase(dict []string, opts options) passphrase {
	// Distinct random words
	picked := make([]string, 0, opts.words)
	seen := make(map[string]bool)
	for len(picked) < opts.words {
		if w := dict[randBelow(len(dict))]; !seen[w] {
			seen[w] = true
			picked = append(picked, w)
		}
	}

	// One of them in uppercase
	i := randBelow(opts.words)
	picked[i] = strings.ToUpper(picked[i])

	// The number, one random digit at a time, inserted at a random position
	parts := picked
	if opts.digits > 0 {
		var number strings.Builder
		for range opts.digits {
			number.WriteByte(byte('0' + randBelow(10)))
		}
		n := number.String()
		if opts.thousands {
			n = groupThousands(n)
		}
		pos := randBelow(opts.words + 1)
		parts = append(append(append([]string{}, picked[:pos]...), n), picked[pos:]...)
	}
	p := passphrase{
		parts:     parts,
		before:    make([]string, len(parts)),
		after:     make([]string, len(parts)),
		separator: opts.separator,
	}

	// Special symbols on a random part, word or number: either a single
	// character, at its beginning or end, or a pair of brackets or quotes
	// around it; each of the singles and pairs is equally likely, and a later
	// symbol goes outside the earlier ones
	choices := len(singles) + len(pairs)/2
	for range opts.specials {
		c := randBelow(choices)
		i := randBelow(len(parts))
		switch {
		case c >= len(singles):
			c = (c - len(singles)) * 2
			p.before[i] = pairs[c:c+1] + p.before[i]
			p.after[i] += pairs[c+1 : c+2]
		case randBelow(2) == 1:
			p.after[i] += singles[c : c+1]
		default:
			p.before[i] = singles[c:c+1] + p.before[i]
		}
	}
	return p
}

// strength returns the bits of a passphrase made with opts from dictSize
// words, for an attacker who knows the method, the options and the wordlist
func strength(dictSize int, opts options) float64 {
	bits := 0.0
	for i := range opts.words {
		bits += math.Log2(float64(dictSize - i)) // distinct words, in order
	}
	bits += math.Log2(float64(opts.words)) // the word in uppercase
	parts := opts.words
	if opts.digits > 0 {
		bits += float64(opts.digits) * math.Log2(10) // the number
		bits += math.Log2(float64(opts.words + 1))   // its position
		parts++
	}
	// Each symbol: a single at either end, or a pair around, of any part
	symbols := 2*len(singles) + len(pairs)/2
	bits += float64(opts.specials) * math.Log2(float64(symbols*parts))
	return bits
}

// bruteForceStrength returns the bits of passphrase for an attacker who
// does not know how it was made, and so tries every string of its length over
// the 95 printable ASCII characters
func bruteForceStrength(passphrase string) float64 {
	return float64(utf8.RuneCountInString(passphrase)) * math.Log2(95)
}

// crackYears returns the base-10 logarithm of the average years to guess a
// passphrase of the given bits at guessRate, searching half of the space;
// the logarithm, since the years can overflow a float64
func crackYears(bits float64) float64 {
	const secondsPerYear = 365.25 * 24 * 3600
	return (bits-1)*math.Log10(2) - math.Log10(guessRate*secondsPerYear)
}

// formatYears formats 10^log10Years, in scientific notation when very small
// or large
func formatYears(log10Years float64) string {
	if log10Years >= -3 && log10Years < 6 {
		return strconv.FormatFloat(math.Pow(10, log10Years), 'g', 3, 64)
	}
	exp := math.Floor(log10Years)
	return fmt.Sprintf("%.1fe%.0f", math.Pow(10, log10Years-exp), exp)
}

// groupThousands groups the digits of number in threes from the right, with ","
func groupThousands(number string) string {
	grouped := ""
	for len(number) > 3 {
		grouped = "," + number[len(number)-3:] + grouped
		number = number[:len(number)-3]
	}
	return number + grouped
}

// printQRCode prints text as a QR code with qrencode, which reads it from
// stdin, not from its command line, visible in ps
func printQRCode(text string) {
	path, err := exec.LookPath("qrencode")
	if err != nil {
		dotWarning("qrencode not found, no QR code generated")
		return
	}
	if verbose {
		fmt.Println() // apart from the debug information
	}
	cmd := exec.Command(path, "-t", "ANSIUTF8", "-l", "H")
	cmd.Stdin = strings.NewReader(text)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run() // a failure leaves just the text
	fmt.Println()
}

func main() {
	prog = filepath.Base(os.Args[0])
	setupFancy()

	opts, err := parseArgs(os.Args[1:])
	if errors.Is(err, errHelp) {
		fmt.Print(usage())
		os.Exit(0)
	}
	if ue, ok := errors.AsType[*usageError](err); ok {
		dotError(ue.msg)
		if ue.usage {
			fmt.Fprint(os.Stderr, usage())
		}
		os.Exit(2)
	}
	verbose = opts.verbose

	dict := listWords(opts.lang)
	if len(dict) < minWords {
		dotError("No word list found (tried downloading it, /usr/share/dict and aspell)")
		os.Exit(1)
	}
	debug(fmt.Sprintf("Using %d candidate words", len(dict)))

	p := makePassphrase(dict, opts)
	rate := strings.Replace(fmt.Sprintf("%.0e", guessRate), "e+", "e", 1)
	bits := strength(len(dict), opts)
	debug(fmt.Sprintf("Known algorithm (%.1f bits): %s years to crack @ %s guesses/s",
		bits, formatYears(crackYears(bits)), rate))
	bits = bruteForceStrength(p.String())
	debug(fmt.Sprintf("Brute force (%.1f bits): %s years to crack @ %s guesses/s",
		bits, formatYears(crackYears(bits)), rate))

	// First a QR code of the passphrase all in lowercase and without its
	// special symbols, only on a terminal so that pipes get just the text;
	// then the passphrase, with the symbols in bold and in color: after
	// scanning, the uppercase word and the symbols are typed in by hand
	if opts.qrcode && isatty.IsTerminal(os.Stdout.Fd()) {
		printQRCode(p.plain())
	}
	fmt.Println(p.withSymbols(fancySymbols))
}
