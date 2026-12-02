// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParseEFF(t *testing.T) {
	text := "11111\tabacus\r\n11112\tabdomen\n11113\tt-shirt\n71111\tbad\nnoise\n\n66666\tzoom"
	if got, want := parseEFF(text), []string{"abacus", "abdomen", "zoom"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestParseItalian(t *testing.T) {
	freq := "e 100\nnon 95\nè 90\nl' 85\nperché 80\ndall' 78\ncasa 75\r\nquell’ 72\nmario 70\nperche 65\nCittà 60\nlunghissimo 55\n  tavolo 50\nmp3 45\n"
	dict := "casa\r\nperché\nnon\ncittà\nlunghissimo\ntavolo\ne\nl\nmp\ndall\nquell\n"
	want := []string{"perche", "casa", "citta", "tavolo"}
	if got := parseItalian(freq, dict); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPlainLetters(t *testing.T) {
	for in, want := range map[string]string{
		"perché": "perche", "così": "cosi", "PIÙ": "piu", "dell'": "dell", "façade": "facade", "mp3": "mp", "ø": "",
	} {
		if got := plainLetters(in); got != want {
			t.Errorf("plainLetters(%q) = %q, want %q", in, got, want)
		}
	}
}

// testWords returns n distinct lowercase words, up to 26^4
func testWords(n int) []string {
	words := make([]string, n)
	for i := range words {
		w := []byte("waaaax")
		for j, k := 4, i; k > 0; j, k = j-1, k/26 {
			w[j] = byte('a' + k%26)
		}
		words[i] = string(w)
	}
	return words
}

func TestCache(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cache")
	s := wordSource{cacheDir: dir, cacheFile: filepath.Join(dir, "list.txt")}
	if _, err := s.cachedWords(); err == nil {
		t.Fatal("cachedWords succeeded without a cache")
	}

	words := testWords(fullListSize)
	s.cacheWords(words)
	fi, err := os.Stat(dir)
	if err != nil || fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("cache directory: %v, %v", fi, err)
	}
	got, err := s.cachedWords()
	if err != nil || !slices.Equal(got, words) {
		t.Fatalf("cachedWords: %d words, %v", len(got), err)
	}

	// A short list looks wrong
	s.cacheWords(testWords(fullListSize - 1))
	if _, err := s.cachedWords(); err == nil {
		t.Error("cachedWords accepted a short list")
	}

	// A symlink is not trusted
	s.cacheWords(words)
	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(s.cacheFile, link); err != nil {
		t.Fatal(err)
	}
	s.cacheFile = link
	if _, err := s.cachedWords(); err == nil {
		t.Error("cachedWords followed a symlink")
	}
}
