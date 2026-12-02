# passphrase

Print a passphrase made of random common words, one in uppercase, and a number at a random position, with a special symbol: e.g. `quintuple #smith 30,704 HARMONY`.

```sh
passphrase                 # 3 English words, a 5-digit number, 1 symbol (~66 bits)
passphrase -n 4 -x         # 4 words and 2 symbols
passphrase --italian -s    # Italian words, separated by "-"
passphrase -q | pbcopy     # no QR code (none is printed on a pipe anyway)
passphrase -h              # the help
```

The English words come from the [EFF large wordlist](https://www.eff.org/dice); the Italian ones are the 10,000 most frequent words in subtitles that are also in a dictionary, without accents and 4 to 8 letters long. The list is downloaded once and cached in `$TMPDIR/passphrase-<uid>/`; offline, the program falls back on `/usr/share/dict` or `aspell`. On a terminal, if [qrencode](https://fukuchi.org/works/qrencode/) is installed, the passphrase is also printed as a QR code. Every choice is drawn from `crypto/rand`. The security evaluation, with the strength of each setting and the caveats, is in the package documentation (`go doc`).

A Go port of a Bash script, with the same options and messages; the two share the cached wordlists.

```sh
go install github.com/squillero/programmer-zendo/golang/passphrase@latest
go test .
```

#### LICENSE

Copyright © 2026 by [Giovanni Squillero](https://squillero.github.io/) / Politecnico di Torino  
[https://github.com/squillero/programmer-zendo](https://github.com/squillero/programmer-zendo)  
Free under certain conditions — see the license for details.  
