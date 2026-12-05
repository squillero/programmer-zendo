// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

// Passphrase prints a passphrase: random common Italian (or English) words,
// one in uppercase, and a number at a random position, separated by spaces,
// with a special symbol, which is printed in bold and in color on a terminal.
// With -i, it also prints, to be sent on separate channels (one over the
// phone, say), the passphrase as it was before the uppercase word and the
// special symbols, all in lowercase and without symbols, then the
// instructions, in Italian or in English, as the words: the thousands
// separator of the number, if grouped; where the symbols go; and which word is
// in uppercase.
// -q implies -i and, if qrencode is installed, also prints a QR code of the
// first line right above it; after scanning, the uppercase word and the
// symbols are typed in by hand.
//
// # Security evaluation
//
// Defaults: Italian, 3 words, 5 digits, 1 symbol.
//
// If the attacker knows everything (this program, the options, the wordlist),
// only the random choices count; the method is never the secret (Kerckhoffs):
//
//	3 distinct words out of 12621 (the Italian list)                40.9 bits
//	which word is in uppercase (1 of 3)                              1.6
//	the 5-digit number (10000 to 99999)                             16.5
//	the position of the number (1 of 4)                              2.0
//	the symbol: 14 singles x 4 parts x 2 sides, or 4 pairs x 4 parts  7.0
//	total                                                           67.9 bits
//
// Thousands separators and word separators add nothing, since the options fix
// them. Every choice is drawn with crypto/rand, the system CSPRNG, and
// rand.Int has no modulo bias, so the bits are real. 68 bits is more than a
// random 10-character
// password over the 94 printable ASCII characters (65.5 bits), but far easier
// to remember. The Italian list keeps the most frequent words in subtitles
// that are in a dictionary, up to 20000; the sources give 12621. --english
// draws from the 7772 words of the EFF list instead: each word is worth 12.9
// bits instead of 13.6, 65.8 bits in all.
//
// Other settings, same assumptions (bits, Italian; English in brackets):
//
//	-n 2: 52.9 (51.5)    -n 4: 82.6 (79.8)    -n 5: 97.1 (93.6)    -n 6: 111.4 (107.2)
//	-d 0: 49.0 (46.9)    -x: 74.9 (72.8)      -xx: 81.9 (79.8)
//
// A word is worth 13.6 bits (12.9 in English), a digit 3.3 (the first, never
// 0, 3.2), a symbol 6 to 7: words are the cheapest bits to remember. -n 2 is
// weak.
//
// Average time to crack (2^67 guesses for 68 bits, 2^82 for 83):
//
//	online, rate-limited login (< 100 guesses/s): never, at any setting
//	offline, slow hash (bcrypt, scrypt, Argon2; ~1e4 guesses/s per GPU):
//	  68 bits, ~4e8 GPU-years: safe
//	  83 bits (-n 4), ~1e13 GPU-years: safe
//	offline, fast hash (MD5, SHA-1, NTLM; ~1e11 guesses/s per GPU):
//	  68 bits, ~40 GPU-years, ie. ~16 days on 1000 GPUs: NOT safe
//	  83 bits (-n 4), ~1e6 GPU-years, ie. ~1200 years on 1000 GPUs: safe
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
//     anyone (or any camera) seeing the screen can scan.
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
)

const (
	guessRate = 1e10 // guesses per second assumed for the time to crack, with -v
	maxWords  = 100
	maxDigits = 100
	minWords  = 1000 // the smallest acceptable wordlist

	// Special symbols: a single character, at the beginning or end of a part,
	// or a pair of brackets or quotes around it; only characters on both the
	// standard Italian and US keyboards
	singles = "!#$%&*+=?@^_:'"
	pairs   = `""()[]{}`
)

var (
	prog    string
	verbose bool
)

func usage() string {
	return strings.ReplaceAll(usageText, "PROG", prog)
}

const usageText = `Usage: PROG [-v] [-q] [-i] [-I|-E] [-n WORDS] [-d DIGITS] [-,|-.|-0] [-s] [-x...]

Print a passphrase made of random common Italian (or English) words, one in
uppercase, and a random number at a random position, separated by spaces, with a
special symbol, in bold and in color on a terminal.

  -I, --italian  use common Italian words (the default)
  -E, --english  use common English words, from the EFF list
  -n WORDS       number of words (default 3)
  -d DIGITS      number of digits in the number, 0 for no number (default 5)
  -,             group the digits of the number in thousands with "," (1,234,567),
                 the default in English
  -.             group the digits of the number in thousands with "." (1.234.567),
                 the default in Italian
  -0             do not group the digits of the number (1234567)
  -s             separate with "-" instead of spaces
  -x             add more special symbols, default 1, repeat for more
                 (eg. -xx gives 3)
  -v             print debug information, such as the wordlist used and the
                 strength of the passphrase, on stderr
  -i             also print, to send on separate channels, the passphrase all
                 lowercase and without symbols, and the instructions: the
                 thousands separator, where the symbols go, and the uppercase
                 word
  -q             as -i, with a QR code (with qrencode) of the first line
  -h, --help     show this help
`

// options are the settings given on the command line
type options struct {
	lang      string
	words     int
	digits    int
	separator string
	specials  int
	thousands string // the separator of the thousands in the number, if any
	qrcode    bool
	explain   bool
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

// parseArgs parses the command line as getopts ':n:d:IE,.0sxvqih' would, after
// taking out the long options
func parseArgs(args []string) (options, error) {
	opts := options{lang: "it", separator: " ", specials: 1}
	numWords, numDigits := "3", "5"
	thousands := "auto" // by language, see below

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
			case ',', '.':
				thousands = string(c)
			case '0':
				thousands = ""
			case 's':
				opts.separator = "-"
			case 'x':
				opts.specials++
			case 'v':
				opts.verbose = true
			case 'q':
				opts.qrcode, opts.explain = true, true
			case 'i':
				opts.explain = true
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

	// Without -, -. or -0, group the digits as the language does
	if thousands == "auto" {
		thousands = "."
		if opts.lang == "en" {
			thousands = ","
		}
	}
	opts.thousands = thousands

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

// symbol is a special symbol on a part of the passphrase
type symbol struct {
	part int    // the index of the part
	text string // a single character, or a pair of brackets or quotes
	end  bool   // a single character at the end of the part, not at its beginning
}

// passphrase is a passphrase in parts, the words and the number, with the
// special symbols on them
type passphrase struct {
	parts     []string // one of the words in uppercase
	upper     int      // the index of the part in uppercase
	number    int      // the index of the number, -1 if there is none
	symbols   []symbol // in the order they were added, each outside the earlier ones
	separator string
	thousands string // the separator of the thousands in the number, if it has one
}

// plain returns the passphrase as it was before the uppercase word and the
// special symbols: all in lowercase, without symbols
func (p passphrase) plain() string {
	return strings.ToLower(strings.Join(p.parts, p.separator))
}

// withSymbols returns the passphrase with its special symbols, each run of
// them passed through style
func (p passphrase) withSymbols(style func(string) string) string {
	before := make([]string, len(p.parts))
	after := make([]string, len(p.parts))
	for _, s := range p.symbols {
		switch {
		case len(s.text) == 2:
			before[s.part] = s.text[:1] + before[s.part]
			after[s.part] += s.text[1:]
		case s.end:
			after[s.part] += s.text
		default:
			before[s.part] = s.text + before[s.part]
		}
	}
	parts := make([]string, len(p.parts))
	for i, part := range p.parts {
		parts[i] = style(before[i]) + part + style(after[i])
	}
	return strings.Join(parts, p.separator)
}

// explanations are the sentences of the instructions, in each language
var explanations = map[string]struct {
	upper, start, end, around, then string
	thousands                       map[string]string // the sentence for each thousands separator
	the, ofThe, number, ofNumber    string            // before a word, "of" before a word, the number, "of" the number
	word                            func(int) string  // the part at an index, as "second word"
	singles, pairs                  map[string]string // with their article, if any
}{
	"it": {
		upper: "%s è scritta tutta in MAIUSCOLO",
		thousands: map[string]string{
			".": "Usa il punto (.) come separatore per le migliaia",
			",": "Usa la virgola (,) come separatore per le migliaia",
		},
		start:    "metti %s all'inizio %s",
		end:      "metti %s alla fine %s",
		around:   "scrivi %s fra %s",
		then:     ", poi ",
		the:      "la ",
		ofThe:    "della ",
		number:   "il numero",
		ofNumber: "del numero",
		word: func(i int) string {
			ordinals := []string{"prima", "seconda", "terza", "quarta", "quinta",
				"sesta", "settima", "ottava", "nona", "decima"}
			if i < len(ordinals) {
				return ordinals[i] + " parola"
			}
			return fmt.Sprintf("parola numero %d", i+1)
		},
		singles: map[string]string{
			"!": "un punto esclamativo", "#": "un diesis", "$": "un dollaro", "%": "un percento",
			"&": "una e commerciale", "*": "un asterisco", "+": "un più", "=": "un uguale",
			"?": "un punto interrogativo", "@": "una chiocciola", "^": "un accento circonflesso",
			"_": "un trattino basso", ":": "i due punti", "'": "un apostrofo",
		},
		pairs: map[string]string{
			`""`: "virgolette", "()": "parentesi tonde", "[]": "parentesi quadre", "{}": "parentesi graffe",
		},
	},
	"en": {
		upper: "%s is written all in UPPERCASE",
		thousands: map[string]string{
			".": "Use the period (.) as the thousands separator",
			",": "Use the comma (,) as the thousands separator",
		},
		start:    "put %s at the start %s",
		end:      "put %s at the end %s",
		around:   "put %s in %s",
		then:     ", then ",
		the:      "the ",
		ofThe:    "of the ",
		number:   "the number",
		ofNumber: "of the number",
		word: func(i int) string {
			ordinals := []string{"first", "second", "third", "fourth", "fifth",
				"sixth", "seventh", "eighth", "ninth", "tenth"}
			if i < len(ordinals) {
				return ordinals[i] + " word"
			}
			suffix := "th"
			if n := i + 1; n%100 < 11 || n%100 > 13 {
				switch n % 10 {
				case 1:
					suffix = "st"
				case 2:
					suffix = "nd"
				case 3:
					suffix = "rd"
				}
			}
			return fmt.Sprintf("%d%s word", i+1, suffix)
		},
		singles: map[string]string{
			"!": "an exclamation mark", "#": "a hash", "$": "a dollar sign", "%": "a percent sign",
			"&": "an ampersand", "*": "an asterisk", "+": "a plus sign", "=": "an equals sign",
			"?": "a question mark", "@": "an at sign", "^": "a caret",
			"_": "an underscore", ":": "a colon", "'": "an apostrophe",
		},
		pairs: map[string]string{
			`""`: "double quotes", "()": "round brackets", "[]": "square brackets", "{}": "curly brackets",
		},
	},
}

// instructions returns the lines, in lang, that together give the
// passphrase: the passphrase all in lowercase and without symbols, the
// thousands separator of the number, if it has one, where the special symbols
// go, in the order they are to be added, and which word is in uppercase. The words are named by their position among the words, the
// number not counted, as in "the second word", and the number as "the number".
func (p passphrase) instructions(lang string) []string {
	e := explanations[lang]
	name := func(i int) string {
		if i == p.number {
			return e.number
		}
		return e.the + e.word(p.wordIndex(i))
	}
	of := func(i int) string {
		if i == p.number {
			return e.ofNumber
		}
		return e.ofThe + e.word(p.wordIndex(i))
	}
	steps := make([]string, len(p.symbols))
	for k, s := range p.symbols {
		switch {
		case len(s.text) == 2:
			steps[k] = fmt.Sprintf(e.around, name(s.part), e.pairs[s.text])
		case s.end:
			steps[k] = fmt.Sprintf(e.end, e.singles[s.text]+" ("+s.text+")", of(s.part))
		default:
			steps[k] = fmt.Sprintf(e.start, e.singles[s.text]+" ("+s.text+")", of(s.part))
		}
	}
	lines := []string{p.plain()}
	if p.thousands != "" {
		lines = append(lines, e.thousands[p.thousands])
	}
	return append(lines, capitalize(strings.Join(steps, e.then)), capitalize(fmt.Sprintf(e.upper, name(p.upper))))
}

// wordIndex returns the index of part i among the words, the number not counted
func (p passphrase) wordIndex(i int) int {
	if p.number >= 0 && i > p.number {
		return i - 1
	}
	return i
}

// capitalize returns s with its first letter, if ASCII, in uppercase
func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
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
	upper := randBelow(opts.words)
	picked[upper] = strings.ToUpper(picked[upper])

	// The number, one random digit at a time, inserted at a random position
	parts, at, thousands := picked, -1, ""
	if opts.digits > 0 {
		// The first digit is never 0, so the number keeps all its digits
		var number strings.Builder
		number.WriteByte(byte('1' + randBelow(9)))
		for range opts.digits - 1 {
			number.WriteByte(byte('0' + randBelow(10)))
		}
		n := number.String()
		if opts.thousands != "" {
			n = groupThousands(n, opts.thousands)
		}
		if n != number.String() {
			thousands = opts.thousands
		}
		pos := randBelow(opts.words + 1)
		parts = append(append(append([]string{}, picked[:pos]...), n), picked[pos:]...)
		if upper >= pos {
			upper++
		}
		at = pos
	}
	p := passphrase{parts: parts, upper: upper, number: at, separator: opts.separator, thousands: thousands}

	// Special symbols on a random part, word or number: either a single
	// character, at its beginning or end, or a pair of brackets or quotes
	// around it; each of the singles and pairs is equally likely, and a later
	// symbol goes outside the earlier ones
	choices := len(singles) + len(pairs)/2
	for range opts.specials {
		c := randBelow(choices)
		i := randBelow(len(parts))
		if c >= len(singles) {
			c = (c - len(singles)) * 2
			p.symbols = append(p.symbols, symbol{part: i, text: pairs[c : c+2]})
		} else {
			p.symbols = append(p.symbols, symbol{part: i, text: singles[c : c+1], end: randBelow(2) == 1})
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
		bits += math.Log2(9) + float64(opts.digits-1)*math.Log2(10) // the number, not starting with 0
		bits += math.Log2(float64(opts.words + 1))                  // its position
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

// groupThousands groups the digits of number in threes from the right, with sep
func groupThousands(number, sep string) string {
	grouped := ""
	for len(number) > 3 {
		grouped = sep + number[len(number)-3:] + grouped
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
	cmd := exec.Command(path, "-t", "ANSIUTF8", "-l", "H")
	cmd.Stdin = strings.NewReader(text)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run() // a failure leaves just the text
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

	// The passphrase, with the symbols in bold and in color on a terminal;
	// then, with -i, the lines to send apart: the passphrase all in lowercase
	// and without symbols, with, with -q, its QR code right above it (after
	// scanning, the uppercase word and the symbols are typed in by hand), and
	// the instructions
	fmt.Println(p.withSymbols(fancySymbols))
	if opts.explain {
		fmt.Println()
		if opts.qrcode {
			printQRCode(p.plain())
		}
		for _, line := range p.instructions(opts.lang) {
			fmt.Println(line)
		}
	}
}
