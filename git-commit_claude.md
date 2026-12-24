<!--
Author: Giovanni Squillero <giovanni.squillero@polito.it>
Copyright © 2026 Giovanni Squillero / Politecnico di Torino
https://github.com/squillero/programmer-zendo
Free under certain conditions — see the license for details.
-->
# Git commits: Conventional Commits 1.0.0

```text
<type>[(scope)][!]: <short description>

[long description(s)]

[footer(s)]
```

Types:
- build: build system, external deps (scopes e.g. gulp, broccoli, npm)
- ci: CI config/scripts (scopes e.g. Travis, Circle, BrowserStack, SauceLabs)
- docs: documentation only
- feat: new feature
- fix: bug fix
- perf: performance improvement
- refactor: neither fix nor feature
- style: no change in meaning (whitespace, formatting, semicolons)
- test: add/correct tests

`!` draws attention, e.g. breaking change.
