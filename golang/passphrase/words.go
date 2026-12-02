// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/text/unicode/norm"
)

const (
	effURL = "https://www.eff.org/files/2016/07/18/eff_large_wordlist.txt"
	// Italian: the most frequent words in subtitles, kept only if they are in
	// a dictionary without proper nouns (which drops names and English words)
	itFreqURL = "https://raw.githubusercontent.com/hermitdave/FrequencyWords/master/content/2018/it/it_50k.txt"
	itDictURL = "https://raw.githubusercontent.com/napolux/paroleitaliane/master/paroleitaliane/60000_parole_italiane.txt"

	downloadTimeout = 5 * time.Second
	fullListSize    = 7000  // a full downloaded list has 7772 (English) or ~12600 (Italian) entries: fewer means it looks wrong
	itListSize      = 20000 // a cap on the most common Italian words kept; the sources give fewer
)

var (
	lowerWord = regexp.MustCompile(`^[a-z]+$`)
	shortWord = regexp.MustCompile(`^[a-z]{4,8}$`)
	effIndex  = regexp.MustCompile(`^[1-6]{5}$`)
)

// wordSource tells where the words of a language come from
type wordSource struct {
	lang       string
	cacheDir   string
	cacheFile  string
	localDicts []string
	fetch      func() ([]string, error)
}

// newWordSource returns the sources of lang, "en" or "it". The downloaded list
// is cached in a private directory under the temporary directory, which the
// system may wipe at any time (then it is downloaded again).
func newWordSource(lang string) wordSource {
	dir := filepath.Join(os.TempDir(), fmt.Sprintf("passphrase-%d", os.Geteuid()))
	if lang == "it" {
		return wordSource{
			lang:       lang,
			cacheDir:   dir,
			cacheFile:  filepath.Join(dir, "it_common_words.txt"),
			localDicts: []string{"/usr/share/dict/italian", "/usr/local/share/dict/italian"},
			fetch:      fetchItalianWords,
		}
	}
	return wordSource{
		lang:      "en",
		cacheDir:  dir,
		cacheFile: filepath.Join(dir, "eff_large_wordlist.txt"),
		localDicts: []string{"/usr/share/dict/words", "/usr/share/dict/american-english",
			"/usr/share/dict/british-english", "/usr/dict/words", "/usr/local/share/dict/words"},
		fetch: fetchEnglishWords,
	}
}

// listWords returns the candidate words, sorted and distinct: a list of
// common words, cached or online, otherwise lowercase words of 4 to 8 letters
// from the system dictionary
func listWords(lang string) []string {
	words := newWordSource(lang).words()
	slices.Sort(words)
	return slices.Compact(words)
}

func (s wordSource) words() []string {
	if words, err := s.cachedWords(); err == nil {
		debug("Using " + s.cacheFile)
		return words
	}
	if words, err := s.fetch(); err == nil {
		s.cacheWords(words)
		return words
	}
	debug("Cannot download the word list, using local resources")
	for _, dict := range s.localDicts {
		if data, err := os.ReadFile(dict); err == nil {
			debug("Using dictionary " + dict)
			return filterWords(lines(string(data)), shortWord)
		}
	}
	if path, err := exec.LookPath("aspell"); err == nil {
		debug("Using aspell")
		out, _ := exec.Command(path, "-d", s.lang, "dump", "master").Output()
		words := lines(string(out))
		for i, w := range words {
			words[i], _, _ = strings.Cut(w, "/")
		}
		return filterWords(words, shortWord)
	}
	return nil
}

// isCacheDirSafe tells whether the cache directory is a real directory owned
// by the current user, so that, in a shared /tmp, no one else can plant or
// read the list
func (s wordSource) isCacheDirSafe() bool {
	fi, err := os.Lstat(s.cacheDir)
	return err == nil && fi.IsDir() && isOwned(fi)
}

// cachedWords returns the cached wordlist; it fails if it is missing or looks wrong
func (s wordSource) cachedWords() ([]string, error) {
	if !s.isCacheDirSafe() {
		return nil, errors.New("unsafe cache directory")
	}
	fi, err := os.Lstat(s.cacheFile)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || !isOwned(fi) {
		return nil, errors.New("unsafe cache file")
	}
	data, err := os.ReadFile(s.cacheFile)
	if err != nil {
		return nil, err
	}
	return fullList(filterWords(lines(string(data)), lowerWord))
}

// cacheWords saves words in the cache, atomically; failures are ignored, the
// cache is only a shortcut
func (s wordSource) cacheWords(words []string) {
	_ = os.Mkdir(s.cacheDir, 0o700)
	if !s.isCacheDirSafe() {
		return
	}
	tmp, err := os.CreateTemp(s.cacheDir, "words.")
	if err != nil {
		return
	}
	_, err = tmp.WriteString(strings.Join(words, "\n") + "\n")
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), s.cacheFile)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return
	}
	debug("Cached the list in " + s.cacheFile)
}

// isOwned tells whether the file is owned by the effective user
func isOwned(fi fs.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid()
}

// download returns the content of url; it fails if it cannot be downloaded
func download(url string) (string, error) {
	client := http.Client{Timeout: downloadTimeout}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("%s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	return string(data), err
}

// fetchEnglishWords returns the English EFF wordlist, downloaded from effURL;
// it fails if the download fails or the list looks wrong
func fetchEnglishWords() ([]string, error) {
	text, err := download(effURL)
	if err != nil {
		return nil, err
	}
	words, err := fullList(parseEFF(text))
	if err == nil {
		debug("Downloaded " + effURL)
	}
	return words, err
}

// fetchItalianWords returns the most frequent Italian words of 4 to 8 letters,
// up to itListSize, from itFreqURL, that are also in itDictURL; it
// fails if a download fails or the list looks wrong
func fetchItalianWords() ([]string, error) {
	freq, err := download(itFreqURL)
	if err != nil {
		return nil, err
	}
	dict, err := download(itDictURL)
	if err != nil {
		return nil, err
	}
	words, err := fullList(parseItalian(freq, dict))
	if err == nil {
		debug("Downloaded " + itFreqURL + " and " + itDictURL)
	}
	return words, err
}

// parseEFF returns the words of the EFF list: lines "DDDDD<TAB>word", with
// the five dice D from 1 to 6, keeping only words of lowercase letters (which
// drops the four hyphenated ones)
func parseEFF(text string) []string {
	var words []string
	for _, line := range lines(text) {
		fields := strings.Split(line, "\t")
		if len(fields) >= 2 && effIndex.MatchString(fields[0]) && lowerWord.MatchString(fields[1]) {
			words = append(words, fields[1])
		}
	}
	return words
}

// parseItalian returns the first distinct words, up to itListSize, of freq (lines
// "word count", most frequent first) that are also in dict (one word per
// line), both turned into plain letters, keeping only words of 4 to 8 letters
// and dropping elided ones, which end with an apostrophe
func parseItalian(freq, dict string) []string {
	known := make(map[string]bool)
	for _, line := range lines(dict) {
		known[plainLetters(firstField(line))] = true
	}
	var words []string
	seen := make(map[string]bool)
	for _, line := range lines(freq) {
		// An elided word, such as dall', is dropped, not cut down to dall
		field := firstField(line)
		if strings.HasSuffix(field, "'") || strings.HasSuffix(field, "’") {
			continue
		}
		w := plainLetters(field)
		if !shortWord.MatchString(w) || !known[w] || seen[w] {
			continue
		}
		seen[w] = true
		words = append(words, w)
		if len(words) == itListSize {
			break
		}
	}
	return words
}

// plainLetters returns w in lowercase, with the accents taken off its letters
// (è becomes e) and anything but a to z dropped (l' becomes l)
func plainLetters(w string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r
		}
		return -1
	}, norm.NFD.String(strings.ToLower(w)))
}

// fullList returns words, or an error if they are too few for a full downloaded list
func fullList(words []string) ([]string, error) {
	if len(words) < fullListSize {
		return nil, fmt.Errorf("only %d words in the list", len(words))
	}
	return words, nil
}

// lines splits text in lines, dropping any carriage return
func lines(text string) []string {
	return strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
}

// firstField returns the first field of line, separated by blanks, as awk's $1
func firstField(line string) string {
	if fields := strings.Fields(line); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

// filterWords returns the words that match re
func filterWords(words []string, re *regexp.Regexp) []string {
	var kept []string
	for _, w := range words {
		if re.MatchString(w) {
			kept = append(kept, w)
		}
	}
	return kept
}
