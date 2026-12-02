# passphrase

Print a passphrase made of random common Italian (or English) words, one in uppercase, and a number at a random position, with a special symbol: e.g. `ostinata 84,526 PETROLIO?`.

```sh
passphrase                 # 3 Italian words, a 5-digit number, 1 symbol (~68 bits)
passphrase -n 4 -x         # 4 words and 2 symbols
passphrase -E -s           # English words (or --english), separated by "-"
passphrase -q              # also a QR code, all in lowercase and without symbols
passphrase -i              # also three lines to send on separate channels
passphrase -h              # the help
```

The Italian words are the most frequent words in subtitles that are also in a dictionary, without accents and 4 to 8 letters long, up to 20,000 (the sources give about 12,600); the English ones come from the [EFF large wordlist](https://www.eff.org/dice). The list is downloaded once and cached in `$TMPDIR/passphrase-<uid>/`; offline, the program falls back on `/usr/share/dict` or `aspell`. On a terminal, the special symbols are printed in bold and in color. With `-q`, if [qrencode](https://fukuchi.org/works/qrencode/) is installed, the passphrase is first printed as a QR code, all in lowercase and without the special symbols: after scanning, the uppercase word and the symbols are typed in by hand. With `-i`, three more lines follow, to be sent on separate channels (one over the phone, say): the passphrase all in lowercase and without symbols, which word is in uppercase, and where the symbols go, in Italian or in English as the words, e.g.

```text
casa 58,420 tavolo
La parola tavolo è scritta in MAIUSCOLO
Scrivi casa fra parentesi quadre, poi metti un più (+) alla fine del numero
```

Every choice is drawn from `crypto/rand`. The security evaluation, with the strength of each setting and the caveats, is in the package documentation (`go doc`).

```sh
go install github.com/squillero/programmer-zendo/golang/passphrase@latest
go test .
```

#### LICENSE

Copyright © 2026 by [Giovanni Squillero](https://squillero.github.io/) / Politecnico di Torino  
[https://github.com/squillero/programmer-zendo](https://github.com/squillero/programmer-zendo)  
Free under certain conditions — see the license for details.  
