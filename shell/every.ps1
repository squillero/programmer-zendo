# Author: Giovanni Squillero <giovanni.squillero@polito.it>
# Copyright © 2026 Giovanni Squillero / Politecnico di Torino
# https://github.com/squillero/programmer-zendo
# Free under certain conditions — see the license for details.

# Run a command only if enough time has passed since its last run, e.g.
#   every day : git pull          (once per calendar day)
#   every 24h : git pull          (when the clock hour has changed 24 times)
#   every 2 minutes : Get-Date    (2 minute changes: may be just 61 seconds apart)
#   every 120s : Get-Date         (at least 120 seconds apart)
#   every 2 weeks : scoop cleanup '*'   (calendar weeks, starting on Monday)
#
# The PowerShell port of the Bash script every, in the same directory, which
# behaves exactly like the Go version in golang/every: same options, messages,
# exit status, db and lock, so that they can share the db, e.g. with MSYS or
# Cygwin.
# The differences:
#   - there is no shell code: the command always runs as it is, with its
#     arguments, even when it is a single argument with spaces or shell
#     characters, and "-" does not read a script from stdin
#   - -a reads the answer from the console, so it can't ask when stdin is
#     redirected: the command is then not confirmed
#   - the lock (a directory holding the pid of its owner) can't be created
#     atomically from .NET: the pid file is, so the race is only against a
#     Bash run creating the directory at the very same moment
# Works with Windows PowerShell 5.1 and PowerShell 7.

$ErrorActionPreference = 'Continue'

$PROG = [IO.Path]::GetFileNameWithoutExtension($MyInvocation.MyCommand.Name)
$STATE_HOME = if ($env:XDG_STATE_HOME) { $env:XDG_STATE_HOME } else { Join-Path $HOME '.local\state' }
$DB_DIR = Join-Path $STATE_HOME 'every'
$DB = Join-Path $DB_DIR 'last-run.tsv'
$LOCK = "$DB.lock"
$LOCK_TIMEOUT = 2               # seconds to wait for another run to release the db
$CHECK_MAX = 10                 # problems shown by Get-DbProblems
$PRUNE_YEARS = 2                # entries not run for this long are pruned
$PRUNE_AGE = [long]($PRUNE_YEARS * 365 + [Math]::Floor(($PRUNE_YEARS + 3) / 4)) * 86400  # in seconds, leap days included
$ASK_TIMEOUT = 5                # seconds to wait for -a confirmation
$UTF8 = New-Object System.Text.UTF8Encoding($false)

$quiet = 0
$verbose = 0
$dry_run = 0
$clear = 0
$ask = 0

#=[ OUTPUT ]==================================================================

# As the Bash version: a symbol in the level's color, then the message. Colors only when
# stdout is a terminal and NO_COLOR is unset; glyphs only if the console can
# print them
$ESC = [char]27
$FANCY = (-not $env:NO_COLOR) -and (-not [Console]::IsOutputRedirected) -and $Host.UI.SupportsVirtualTerminal
$GLYPHS = [Console]::OutputEncoding.CodePage -eq 65001

function Write-Dot([string]$glyph, [int]$color, [string]$msg) {
    if (-not $msg) { $msg = 'Mu' }
    $sym = if ($GLYPHS) { $glyph } else { '*' }
    if ($FANCY) { $sym = "$ESC[38;5;${color}m$sym$ESC[0m" }
    [Console]::Error.WriteLine("$sym $msg")
}

function dot_error([string]$msg) { Write-Dot ([string][char]0x2716) 203 $msg }
function dot_warning([string]$msg) { Write-Dot ([string][char]0x25B2) 220 $msg }
function dot_info([string]$msg) { Write-Dot ([string][char]0x2022) 26 $msg }
function dot_note([string]$msg) { Write-Dot ([string][char]0x25C6) 183 $msg }

function say([string]$msg) { if ($verbose) { dot_info $msg } }
function say_verbose([string]$msg) { if ($verbose) { dot_note $msg } }
function die([string]$msg) { dot_error "${PROG}: $msg"; exit 2 }

function Write-Indented([string[]]$lines) {
    foreach ($line in $lines) { [Console]::Error.WriteLine("    $line") }
}

#=[ HELP ]====================================================================

# Short help (-h, and usage errors)
function Get-Usage {
    @"
Usage: ${PROG} [-d] [-q|-v] [-a] [-t TAG] INTERVAL : COMMAND [ARGS...]
       ${PROG} [-d] [-q|-v] [-c|-e]

Run COMMAND only if it has not run for INTERVAL; without arguments, list the
tracked commands. INTERVAL counts calendar periods, eg. "30s", "2 minutes",
"1h30m", "daily", "3 weeks", "1y6mo". Successful runs are tracked in a
database for ${PRUNE_AGE} seconds (ie. ${PRUNE_YEARS} years).

Options:
  -q  quiet: errors only
  -v  verbose: say what runs or is skipped, and why
  -a  ask before running; no answer in ${ASK_TIMEOUT} seconds means no
  -d  dry run: change nothing; exit 0 if due, 1 if not
  -t  track the runs under TAG instead of the command
  -c  clear the db
  -e  edit the db with `$EDITOR; with -d, only check the edits
  -h  show this help; -H show the full help

Exit status: the command's if it runs, 1 if not, 2 on usage errors.
"@
}

# Full help (-H): the short help, then the details
function Get-UsageFull {
    (Get-Usage) + "`n" + @"

INTERVAL is a number of periods on one time scale: seconds, minutes, hours,
days, weeks, months or years, eg. "30s", "2 minutes", "24h", "daily",
"3 weeks", "month". The command is due when the clock or calendar has moved
to a new period that many times since the last run (local time; weeks start
on Monday). So "2 minutes" is not "120 seconds": a run at 10:00:59 makes
"2 minutes" due at 10:02:00, but "120 seconds" only at 10:02:59. Likewise
"day" is due after midnight, "24h" after 24 changes of the hour.
  units: s(ec), m(in), h(our), d(ay), w(eek), mo(nth), y(ear),
         and hourly, daily, weekly, monthly, yearly
A combination is converted to the finest unit in it: "1h30m" is 90 minutes,
"1w2d" 9 days, "1y6mo" 18 months. Months and years can't be combined with
the other units, since their length varies.

COMMAND and its ARGS run as they are, with no shell: "find . -exec rm {} ;"
passes ";" to find. There is no shell code: to run several commands, put them
in a script and run that.

The db has one line per command: the time of its last successful run (epoch)
TAB the command. A run that fails leaves it due. Entries not run in the last
${PRUNE_AGE} seconds (ie. ${PRUNE_YEARS} years) are pruned, so longer intervals
can't be honored. The db is locked only while it is being written, never while
a command runs.

Options in detail:
  -q  print no warnings either, only errors; by default only warnings and
      errors are printed
  -v  say whether the command runs or is skipped, with db details and the
      periods passed since the last run on every time scale
  -a  when the command is due, ask before running it; no answer within
      ${ASK_TIMEOUT} seconds means no, and the command stays due
  -d  neither run the command nor update the db
  -t  track the runs under TAG instead of the command itself, so a command
      can be changed without becoming due, and different commands can share
      one schedule, eg. "${PROG} -t backup day : robocopy ..."
  -c  empty the db, so every command is due on its next run
  -e  edit a copy of the db with `$EDITOR; if the result is valid, it replaces
      the db, otherwise the db is left unchanged and the edits are kept in
      the copy, as it is if the db changed while it was being edited. With -d,
      only check the edited copy

Exit status: the command's when it runs; 1 when it doesn't, because it is not
due or was not confirmed; 2 on usage errors. With -d: 0 if the command is due,
1 if not. So "${PROG} week : cmd /c exit; if (`$LASTEXITCODE -eq 0) { ... }"
runs once a week, and "${PROG} -d week : CMD" tests whether CMD is due.
"@
}

#=[ TIME ]====================================================================

# The time scales, finest first, and the length of each in its group's base
# unit: seconds for second..week, months for month and year
$SCALES = @('second', 'minute', 'hour', 'day', 'week', 'month', 'year')
$SCALE_SIZE = @(1, 60, 3600, 86400, 604800, 1, 12)

# Integer division truncating toward zero, as in bash
function idiv([long]$a, [long]$b) { [long](($a - ($a % $b)) / $b) }

function Get-Now { [DateTimeOffset]::UtcNow.ToUnixTimeSeconds() }

function Get-LocalTime([long]$t) { [DateTimeOffset]::FromUnixTimeSeconds($t).ToLocalTime() }

# Parse a human-readable interval; return @(SCALE, N), e.g. minute 90 for
# "1h30m", or $null if it can't
function ConvertFrom-Interval([string[]]$words) {
    $text = (($words | ForEach-Object { "$_ " }) -join '').ToLowerInvariant()
    $text = $text -creplace '([0-9])([a-z])', '$1 $2' -creplace '([a-z])([0-9])', '$1 $2' -replace '[,+]', ' '
    $n = $null
    $group = $null
    $finest = $null
    [long]$total = 0
    foreach ($token in ($text -split '\s+' | Where-Object { $_ -ne '' })) {
        if ($token -match '\A[0-9]+\z') {
            if ($null -ne $n) { return $null }
            try { $n = [long]::Parse($token) } catch { return $null }
            continue
        }
        switch -CaseSensitive -Regex ($token) {
            '\A(and|every)\z' { $i = -1; break }
            '\A(s|sec|secs|second|seconds)\z' { $i = 0; break }
            '\A(m|min|mins|minute|minutes)\z' { $i = 1; break }
            '\A(h|hr|hrs|hour|hours|hourly)\z' { $i = 2; break }
            '\A(d|day|days|daily)\z' { $i = 3; break }
            '\A(w|wk|wks|week|weeks|weekly)\z' { $i = 4; break }
            '\A(mo|mon|month|months|monthly)\z' { $i = 5; break }
            '\A(y|yr|yrs|year|years|yearly|annually)\z' { $i = 6; break }
            default { return $null }
        }
        if ($i -lt 0) { continue }
        # Months and years have no fixed length in seconds: don't mix the groups
        $g = if ($i -lt 5) { 'fixed' } else { 'calendar' }
        if ($null -ne $group -and $group -ne $g) { return $null }
        $group = $g
        if ($null -eq $finest -or $i -lt $finest) { $finest = $i }
        $mult = if ($null -ne $n) { $n } else { 1 }
        $total += $mult * $SCALE_SIZE[$i]
        $n = $null
    }
    if ($null -ne $n -or $null -eq $finest) { return $null }
    $count = idiv $total $SCALE_SIZE[$finest]
    if ($count -le 0) { return $null }
    return , @($SCALES[$finest], $count)
}

# The number of the period that contains epoch $t on each time scale (in the
# order of SCALES), in local time
function Get-Periods([long]$t) {
    $local = Get-LocalTime $t
    $local_t = $t + [long]$local.Offset.TotalSeconds
    $day = idiv $local_t 86400
    # 1970-01-01 was a Thursday: shift by 3 days so weeks start on Monday
    return , @($t, (idiv $local_t 60), (idiv $local_t 3600), $day, (idiv ($day + 3) 7),
        ([long]$local.Year * 12 + $local.Month - 1), [long]$local.Year)
}

# Format seconds as e.g. "2d 3h 5m"
function Format-Duration([long]$s) {
    $out = ''
    if ($s -ge 86400) { $out += "$(idiv $s 86400)d "; $s = $s % 86400 }
    if ($s -ge 3600) { $out += "$(idiv $s 3600)h "; $s = $s % 3600 }
    if ($s -ge 60) { $out += "$(idiv $s 60)m "; $s = $s % 60 }
    if ($s -gt 0 -or $out -eq '') { $out += "${s}s" }
    return $out.TrimEnd(' ')
}

function Format-Date([long]$t) {
    (Get-LocalTime $t).ToString('yyyy-MM-dd HH:mm:ss', [Globalization.CultureInfo]::InvariantCulture)
}

# Format seconds in words, with the two largest units, e.g. "3 days and 12 hours"
function Format-Words([long]$s) {
    $sizes = @(86400, 3600, 60, 1)
    $names = @('day', 'hour', 'minute', 'second')
    for ($i = 0; $i -lt 3; $i++) {
        if ($s -ge $sizes[$i]) { break }
    }
    $out = plural (idiv $s $sizes[$i]) $names[$i]
    if ($i -lt 3) {
        $n = idiv ($s % $sizes[$i]) $sizes[$i + 1]
        if ($n -gt 0) { $out += " and $(plural $n $names[$i + 1])" }
    }
    return $out
}

# "1 day", "2 days", "2 entries"
function plural([long]$n, [string]$word) {
    if ($n -eq 1) { "1 $word" }
    elseif ($word -cmatch '[^aeiou]y\z') { "$n $($word.Substring(0, $word.Length - 1))ies" }
    else { "$n ${word}s" }
}

#=[ QUOTING ]=================================================================

# The db keys commands by their quoted text, so the quoting must be exactly the
# one of the Bash version: bash's "printf %q" (bash 3.2, in a UTF-8 locale)
function Test-Control([char]$c) { [int]$c -lt 0x20 -or [int]$c -eq 0x7f }

function ConvertTo-ShellQuoted([string]$s) {
    if ($s -eq '') { return "''" }
    $sb = New-Object System.Text.StringBuilder
    foreach ($c in $s.ToCharArray()) {
        if (Test-Control $c) { return ConvertTo-AnsiQuoted $s }
    }
    $special = " `t`n'`"\|&;()<>!{}*[?]^$``,"
    for ($i = 0; $i -lt $s.Length; $i++) {
        $c = $s[$i]
        if ($special.IndexOf($c) -ge 0 -or ($c -eq '#' -and $i -eq 0)) { [void]$sb.Append('\') }
        [void]$sb.Append($c)
    }
    return $sb.ToString()
}

# Quote $s in the $'...' form
# Quote s for PowerShell, in single quotes (any of its kinds) doubled
function ConvertTo-PsQuoted([string]$s) {
    return "'" + ($s -replace "(['\u2018\u2019\u201a\u201b])", '$1$1') + "'"
}

function ConvertTo-AnsiQuoted([string]$s) {
    $sb = New-Object System.Text.StringBuilder
    [void]$sb.Append("`$'")
    foreach ($c in $s.ToCharArray()) {
        switch ([int]$c) {
            0x1b { [void]$sb.Append('\E') }
            0x07 { [void]$sb.Append('\a') }
            0x08 { [void]$sb.Append('\b') }
            0x0c { [void]$sb.Append('\f') }
            0x0a { [void]$sb.Append('\n') }
            0x0d { [void]$sb.Append('\r') }
            0x09 { [void]$sb.Append('\t') }
            0x0b { [void]$sb.Append('\v') }
            0x5c { [void]$sb.Append('\\') }
            0x27 { [void]$sb.Append("\'") }
            default {
                if (Test-Control $c) {
                    [void]$sb.Append('\' + [Convert]::ToString([int]$c, 8).PadLeft(3, '0'))
                } else {
                    [void]$sb.Append($c)
                }
            }
        }
    }
    [void]$sb.Append("'")
    return $sb.ToString()
}

# Quote an argument for a Windows command line (the rules of the C runtime)
function ConvertTo-NativeArg([string]$s) {
    if ($s -ne '' -and $s -notmatch '[\s"]') { return $s }
    return '"' + (($s -replace '(\\*)"', '$1$1\"') -replace '(\\+)\z', '$1$1') + '"'
}

#=[ DB ]======================================================================

# The lines of a file, split on LF only (a CR is part of the line, as in awk)
function Read-Lines([string]$path) {
    $text = [IO.File]::ReadAllText($path, $UTF8)
    if ($text -eq '') { return , @() }
    $lines = $text.Split("`n")
    if ($text.EndsWith("`n")) { $lines = $lines[0..($lines.Length - 2)] }
    return , @($lines)
}

function Write-Lines([string]$path, [string[]]$lines) {
    $text = (@($lines) | ForEach-Object { "$_`n" }) -join ''
    [IO.File]::WriteAllText($path, $text, $UTF8)
}

function Test-Blank([string]$line) { $line -match '\A\s*\z' }

# A valid db line: epoch TAB command, with the epoch not in the future
function Test-ValidEntry([string]$line, [long]$now) {
    $f = $line.Split("`t")
    return $f.Length -eq 2 -and $f[0] -match '\A[0-9]+\z' -and [double]$f[0] -le $now -and $f[1] -ne ''
}

function New-TempName([string]$prefix) {
    $chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
    $rnd = -join (1..6 | ForEach-Object { $chars[(Get-Random -Maximum $chars.Length)] })
    return "$prefix.$rnd"
}

# Replace $dest with $src
function Move-Over([string]$src, [string]$dest) {
    if (Test-Path -LiteralPath $dest) {
        [IO.File]::Replace($src, $dest, [NullString]::Value)
    } else {
        [IO.File]::Move($src, $dest)
    }
}

# Lock the db while it is being written: call Unlock-Db as soon as it is done
# (Invoke-Cleanup also releases it, if the run dies meanwhile). The lock is a
# directory holding the pid of its owner, to tell a stale lock
$LOCKED = 0
function Lock-Db {
    $tries = 0
    try { [void][IO.Directory]::CreateDirectory($DB_DIR) } catch { die "cannot create $DB_DIR" }
    while ($true) {
        if (-not (Test-Path -LiteralPath $LOCK)) {
            try {
                [void][IO.Directory]::CreateDirectory($LOCK)
                # Only one run can create the pid file: that one owns the lock
                $fs = [IO.File]::Open((Join-Path $LOCK 'pid'), 'CreateNew', 'Write')
                $bytes = $UTF8.GetBytes("$PID`n")
                $fs.Write($bytes, 0, $bytes.Length)
                $fs.Close()
                $script:LOCKED = 1
                return
            } catch {}
        }
        $owner = $null
        try { $owner = ([IO.File]::ReadAllText((Join-Path $LOCK 'pid'))).Trim() } catch {}
        if ($owner -match '\A[0-9]+\z' -and -not (Get-Process -Id ([int]$owner) -ErrorAction SilentlyContinue)) {
            die "cannot lock ${DB}: stale lock of pid ${owner}, which is gone; remove $LOCK"
        }
        $who = if ($owner) { $owner } else { '?' }
        if ($tries -eq 5) { say_verbose "waiting for ${DB}, in use by pid $who" }
        $tries++
        if ($tries -gt $LOCK_TIMEOUT * 5) {
            die "cannot lock ${DB}: in use by pid $who (remove $LOCK if stale)"
        }
        Start-Sleep -Milliseconds 200
    }
}

function Unlock-Db {
    Remove-Item -LiteralPath $LOCK -Recurse -Force -ErrorAction SilentlyContinue
    $script:LOCKED = 0
}

# Release the lock and remove the temporary directory of -e, if any
$EDIT_DIR = ''
function Invoke-Cleanup {
    if ($LOCKED) { Remove-Item -LiteralPath $LOCK -Recurse -Force -ErrorAction SilentlyContinue }
    if ($EDIT_DIR) { Remove-Item -LiteralPath $EDIT_DIR -Recurse -Force -ErrorAction SilentlyContinue }
}

# Rewrite the db dropping stale entries; with a stamp, also set KEY's last run
# to it. Blank lines are dropped; other bad lines (see Get-DbProblems) are kept
# as they are, for the user to fix with -e
function Update-Db([string]$stamp = '') {
    Lock-Db
    $tmp = New-TempName $DB
    try {
        $out = New-Object System.Collections.Generic.List[string]
        $lines = if (Test-Path -LiteralPath $DB) { Read-Lines $DB } else { @() }
        $cutoff = $NOW - $PRUNE_AGE
        foreach ($line in $lines) {
            if (Test-Blank $line) { continue }
            if (-not (Test-ValidEntry $line $NOW)) { $out.Add($line); continue }
            $f = $line.Split("`t")
            if ($stamp -ne '' -and $f[1] -ceq $KEY) { continue }
            if ([double]$f[0] -lt $cutoff) { continue }
            $out.Add($line)
        }
        if ($stamp -ne '') { $out.Add("$stamp`t$KEY") }
        Write-Lines $tmp $out.ToArray()
        Move-Over $tmp $DB
    } catch {
        Remove-Item -LiteralPath $tmp -Force -ErrorAction SilentlyContinue
        die "cannot update $DB"
    }
    Unlock-Db
}

# Check that the db, or the file $file (an edited copy of it), is valid; return
# one line per problem (at most CHECK_MAX), none if it is valid. A missing or
# empty db is valid: nothing has run yet. Blank lines are ignored
function Get-DbProblems([string]$file = $DB) {
    if (-not (Test-Path -LiteralPath $file)) { return , @() }
    try {
        if (-not (Test-Path -LiteralPath $file -PathType Leaf)) { throw 'not a file' }
        $lines = Read-Lines $file
    } catch {
        return , @('not a readable file')
    }
    $now = if ($null -ne $script:NOW) { $script:NOW } else { Get-Now }
    $problems = New-Object System.Collections.Generic.List[string]
    $seen = @{}
    $n = 0
    for ($i = 0; $i -lt $lines.Length; $i++) {
        $line = $lines[$i]
        $nr = $i + 1
        if (Test-Blank $line) { continue }
        $f = $line.Split("`t")
        $why = $null
        if ($f.Length -ne 2) {
            $why = "expected 2 tab-separated fields, found $(if ($line -eq '') { 0 } else { $f.Length })"
        } elseif ($f[0] -notmatch '\A[0-9]+\z') {
            $why = "timestamp `"$($f[0])`" is not a number"
        } elseif ([double]$f[0] -gt $now) {
            $why = "timestamp $($f[0]) is in the future"
        } elseif ($f[1] -eq '') {
            $why = 'empty command'
        } elseif ($seen.ContainsKey($f[1])) {
            $why = "same command as line $($seen[$f[1]])"
        } else {
            $seen[$f[1]] = $nr
        }
        if ($why) {
            $n++
            if ($n -le $CHECK_MAX) { $problems.Add("line ${nr}: $why") }
        }
    }
    if ($n -gt $CHECK_MAX) { $problems.Add("... and $($n - $CHECK_MAX) more") }
    return , $problems.ToArray()
}

# Warn about bad lines in the db, unless quiet. They are ignored, but kept
function Show-BadLines {
    if ($quiet) { return }
    $problems = Get-DbProblems
    if ($problems.Length -eq 0) { return }
    dot_warning "${PROG}: bad lines in $DB are ignored; fix them with $PROG -e"
    Write-Indented $problems
}

# Print the tracked commands, most recent first
function Show-Db {
    $script:NOW = Get-Now
    $entries = @()
    if (Test-Path -LiteralPath $DB -PathType Leaf) {
        Show-BadLines
        $valid = @((Read-Lines $DB) | Where-Object { Test-ValidEntry $_ $NOW })
        # As sort -rn: by the epoch, then by the whole line, both descending
        $sorted = @($valid | Sort-Object -Descending -Property @{ Expression = { [double]($_.Split("`t")[0]) } }, @{ Expression = { $_ } })
        foreach ($line in $sorted) {
            $f = $line.Split("`t")
            $last = [long]$f[0]
            if ($NOW - $last -gt $PRUNE_AGE) { continue }
            $entries += "$(Format-Date $last) ($(Format-Words ($NOW - $last)) ago): $($f[1])"
        }
    }
    say_verbose "db: $DB ($(plural $entries.Length 'entry'))"
    if ($entries.Length -gt 0) {
        $entries | Write-Output
    } elseif (-not $quiet) {
        dot_warning 'no commands tracked yet'
    }
}

# Edit a copy of the db with $EDITOR; replace the db with it only if it is
# valid and the db did not change while the editor was open. The db is locked
# only to replace it, so other runs of every are not blocked by the editor
function Edit-Db {
    if (-not $env:EDITOR) { die 'EDITOR is not set' }
    $tmpRoot = if ($env:TMPDIR) { $env:TMPDIR } else { [IO.Path]::GetTempPath() }
    try {
        $script:EDIT_DIR = New-TempName (Join-Path $tmpRoot 'every')
        [void][IO.Directory]::CreateDirectory($EDIT_DIR)
    } catch { die 'cannot create a temporary directory' }
    $orig = Join-Path $EDIT_DIR 'original.tsv'
    $copy = Join-Path $EDIT_DIR 'last-run.tsv'
    try {
        if (Test-Path -LiteralPath $DB -PathType Leaf) {
            Copy-Item -LiteralPath $DB -Destination $orig -ErrorAction Stop
        } elseif (Test-Path -LiteralPath $DB) {
            die "$DB is not a regular file"
        } else {
            [IO.File]::WriteAllText($orig, '')
        }
        Copy-Item -LiteralPath $orig -Destination $copy -ErrorAction Stop
    } catch { die "cannot copy $DB" }
    say_verbose "db: $DB, editing $copy"

    # EDITOR may hold options, e.g. "code -w": split it into words. Start-Process
    # waits for GUI editors too, which the call operator would not
    $words = @($env:EDITOR -split '\s+' | Where-Object { $_ -ne '' })
    $ok = $false
    try {
        $editorArgs = @($words | Select-Object -Skip 1) + $copy | ForEach-Object { ConvertTo-NativeArg $_ }
        $p = Start-Process -FilePath $words[0] -ArgumentList ($editorArgs -join ' ') -NoNewWindow -Wait -PassThru -ErrorAction Stop
        $ok = $p.ExitCode -eq 0
    } catch {}
    if (-not $ok) {
        if (-not $quiet) { dot_warning "${PROG}: $env:EDITOR failed: $DB left unchanged" }
        exit 1
    }
    $origBytes = [IO.File]::ReadAllBytes($orig)
    if ([Convert]::ToBase64String($origBytes) -ceq [Convert]::ToBase64String([IO.File]::ReadAllBytes($copy))) {
        say "no changes: $DB left unchanged"
        exit 0
    }

    $script:NOW = Get-Now
    $problems = Get-DbProblems $copy
    if ($problems.Length -gt 0) {
        # Keep the edited copy, so the changes are not lost
        if (-not $quiet) {
            dot_warning "${PROG}: the edited db is not valid: $DB left unchanged, edits kept in $copy"
            Write-Indented $problems
        }
        $script:EDIT_DIR = ''
        exit 1
    }
    if ($dry_run) {
        say "the edited db is valid, but $DB is left unchanged (dry run)"
        exit 0
    }

    Lock-Db
    $current = if (Test-Path -LiteralPath $DB) { [IO.File]::ReadAllBytes($DB) } else { [byte[]]@() }
    if ([Convert]::ToBase64String($origBytes) -cne [Convert]::ToBase64String($current)) {
        Unlock-Db
        if (-not $quiet) { dot_warning "${PROG}: $DB changed while it was being edited: left unchanged, edits kept in $copy" }
        $script:EDIT_DIR = ''
        exit 1
    }
    $tmp = New-TempName $DB
    try {
        # Drop blank lines: deleting every line in an editor often leaves one
        Write-Lines $tmp @((Read-Lines $copy) | Where-Object { -not (Test-Blank $_) })
        Move-Over $tmp $DB
    } catch {
        Remove-Item -LiteralPath $tmp -Force -ErrorAction SilentlyContinue
        die "cannot update $DB"
    }
    Unlock-Db
    say "$DB updated"
}

# Forget all tracked commands
function Clear-Db {
    $count = 0
    if (Test-Path -LiteralPath $DB -PathType Leaf) {
        $count = @((Read-Lines $DB) | Where-Object { $_ -ne '' -and $_.Split("`t").Length -eq 2 }).Length
    }
    $what = plural $count 'entry'
    say_verbose "db: $DB"
    if ($dry_run) {
        if (-not $quiet) { dot_info "would clear $what from the database" }
        return
    }
    if (Test-Path -LiteralPath $DB -PathType Leaf) {
        Lock-Db
        try { Remove-Item -LiteralPath $DB -Force -ErrorAction Stop } catch { die "cannot remove $DB" }
        Unlock-Db
    }
    if (-not $quiet) { dot_info "cleared $what from the database" }
}

# Ask whether to run the command; false on "no", timeout, or no console
function Confirm-Run {
    [Console]::Error.Write("$CMD_TEXT ($last_text)? [y/N] ")
    $answer = ''
    try {
        $deadline = (Get-Date).AddSeconds($ASK_TIMEOUT)
        while ($true) {
            if ([Console]::KeyAvailable) {
                $k = [Console]::ReadKey($true)
                if ($k.Key -eq 'Enter') {
                    [Console]::Error.WriteLine()
                    break
                } elseif ($k.Key -eq 'Backspace') {
                    if ($answer.Length -gt 0) {
                        $answer = $answer.Substring(0, $answer.Length - 1)
                        [Console]::Error.Write("`b `b")
                    }
                } elseif (-not [char]::IsControl($k.KeyChar)) {
                    $answer += $k.KeyChar
                    [Console]::Error.Write($k.KeyChar)
                }
            } elseif ((Get-Date) -gt $deadline) {
                [Console]::Error.WriteLine()
                return $false
            } else {
                Start-Sleep -Milliseconds 50
            }
        }
    } catch {
        [Console]::Error.WriteLine()
        return $false
    }
    return $answer -cmatch '\A[Yy]([Ee][Ss])?\z'
}

#=[ MAIN ]====================================================================

$argv = @($args)

try {
    $edit = 0
    $tag = ''
    $tag_set = 0

    # Options, as getopts: bundled (-qv), with the argument of -t attached
    # (-tTAG) or next, up to the first non-option or "--"
    $ai = 0
    :options while ($ai -lt $argv.Length) {
        $a = [string]$argv[$ai]
        if ($a -eq '--') { $ai++; break }
        if ($a -notmatch '\A-.') { break }
        $ai++
        for ($j = 1; $j -lt $a.Length; $j++) {
            $o = $a[$j]
            switch -CaseSensitive ([string]$o) {
                'q' { $quiet = 1; $verbose = 0 }
                'v' { $verbose = 1; $quiet = 0 }
                'a' { $ask = 1 }
                'd' { $dry_run = 1 }
                'c' { $clear = 1 }
                'e' { $edit = 1 }
                'h' { Get-Usage | Write-Output; exit 0 }
                'H' { Get-UsageFull | Write-Output; exit 0 }
                't' {
                    if ($j + 1 -lt $a.Length) {
                        $tag = $a.Substring($j + 1)
                    } elseif ($ai -lt $argv.Length) {
                        $tag = [string]$argv[$ai]
                        $ai++
                    } else {
                        die '-t needs an argument (see -h)'
                    }
                    $tag_set = 1
                    continue options
                }
                default { [Console]::Error.WriteLine((Get-Usage)); exit 2 }
            }
        }
    }
    $rest = @(if ($ai -lt $argv.Length) { $argv[$ai..($argv.Length - 1)] })

    # The tag is the key of a db line: it can't hold the separators of the db
    if ($tag_set) {
        if ($tag -match '\A\s*\z') { die 'empty tag' }
        if ($tag -match "[`t`n`r]") { die "the tag can't contain tabs or newlines" }
        if (-not ($rest.Length -gt 0 -and -not $clear -and -not $edit)) { die '-t needs an interval and a command (see -h)' }
    }

    if ($edit) {
        if (-not ($rest.Length -eq 0 -and -not $clear)) { die '-e takes no interval, command or -c (see -h)' }
        Edit-Db
        exit 0
    }

    if ($clear) {
        if ($rest.Length -ne 0) { die '-c takes no interval or command (see -h)' }
        Clear-Db
        exit 0
    }

    if ($rest.Length -eq 0) {
        Show-Db
        exit 0
    }

    $interval_words = @()
    $ri = 0
    while ($ri -lt $rest.Length -and [string]$rest[$ri] -ne ':') {
        $interval_words += [string]$rest[$ri]
        $ri++
    }
    if ($ri -ge $rest.Length) { die "missing ':' between the interval and the command (see -h)" }
    $ri++
    if ($interval_words.Length -eq 0) { die 'missing interval (see -h)' }
    if ($ri -ge $rest.Length) { die 'missing command (see -h)' }
    $cmd = @($rest[$ri..($rest.Length - 1)] | ForEach-Object { [string]$_ })

    $interval = ConvertFrom-Interval $interval_words
    if ($null -eq $interval) { die "cannot understand interval '$($interval_words -join ' ')' (see -h)" }
    $KIND = $interval[0]
    $COUNT = [long]$interval[1]
    $INTERVAL_TEXT = plural $COUNT $KIND

    # Entries are purged after PRUNE_AGE, so longer intervals can't be honored
    $too_long = switch ($KIND) {
        'second' { $COUNT -gt $PRUNE_AGE }
        'minute' { $COUNT -gt (idiv $PRUNE_AGE 60) }
        'hour' { $COUNT -gt (idiv $PRUNE_AGE 3600) }
        'day' { $COUNT -gt (idiv $PRUNE_AGE 86400) }
        'week' { $COUNT -gt (idiv $PRUNE_AGE 604800) }
        'month' { $COUNT -gt 12 * $PRUNE_YEARS }
        'year' { $COUNT -gt $PRUNE_YEARS }
    }
    if ($too_long -and -not $quiet) {
        dot_warning "interval '$INTERVAL_TEXT' is longer than $PRUNE_YEARS years, but entries are purged after $(idiv $PRUNE_AGE 86400) days: the command may run sooner"
    }

    $NOW = Get-Now
    $CMD_TEXT = ($cmd | ForEach-Object { ConvertTo-ShellQuoted $_ }) -join ' '
    $KEY = $CMD_TEXT
    if ($tag_set) {
        $KEY = $tag
        $CMD_TEXT = "$CMD_TEXT [$tag]"
    }

    $last = $null
    $entries = 0
    if (Test-Path -LiteralPath $DB -PathType Leaf) {
        Show-BadLines
        # The latest valid run, if the command appears more than once
        foreach ($line in (Read-Lines $DB)) {
            if (-not (Test-ValidEntry $line $NOW)) { continue }
            $f = $line.Split("`t")
            if ($f[1] -cne $KEY) { continue }
            if ($null -eq $last -or [double]$f[0] -gt $last) { $last = [long]$f[0] }
        }
        $entries = ([IO.File]::ReadAllText($DB, $UTF8).Split("`n").Length - 1)
    }

    say_verbose "db: $DB ($(plural $entries 'entry'))"
    if ($null -ne $last) {
        $last_text = "last run $(Format-Duration ($NOW - $last)) ago"
    } else {
        $last_text = 'never run'
    }

    # Periods passed since the last run on each time scale, then how much is left
    # on the requested one before the command is due; empty if it is due now
    $remaining = ''
    if ($null -ne $last) {
        $last_periods = Get-Periods $last
        $now_periods = Get-Periods $NOW
        $diffs_text = @()
        $passed = 0
        for ($i = 0; $i -lt $SCALES.Length; $i++) {
            $d = $now_periods[$i] - $last_periods[$i]
            $diffs_text += plural $d $SCALES[$i]
            if ($SCALES[$i] -eq $KIND) { $passed = $d }
        }
        say_verbose "since the last run: $($diffs_text -join ', ')"
        # Except for seconds, what's left is a number of period starts, not a duration
        $left = $COUNT - $passed
        if ($left -gt 0) {
            if ($KIND -eq 'second') {
                $remaining = "due in $(Format-Duration $left)"
            } elseif ($left -eq 1) {
                $remaining = "due at the start of the next $KIND"
            } else {
                $remaining = "due when $left more ${KIND}s have started"
            }
        }
    }

    if ($remaining -ne '') {
        say "skipping $CMD_TEXT ($last_text, $remaining)"
        if (-not $dry_run) { Update-Db }
        exit 1
    }

    if ($dry_run) {
        say "would run $CMD_TEXT ($last_text)"
        exit 0
    }

    if ($ask -and -not (Confirm-Run)) {
        say "skipping $CMD_TEXT ($last_text, not confirmed)"
        Update-Db
        exit 1
    }

    say "running $CMD_TEXT ($last_text)"
    $status = 0
    if ($cmd[0] -match '[/\\]' -and -not (Test-Path -LiteralPath $cmd[0])) {
        [Console]::Error.WriteLine("${PROG}: $($cmd[0]): No such file or directory")
        $status = 127
    } elseif (-not (Get-Command $cmd[0] -ErrorAction SilentlyContinue)) {
        [Console]::Error.WriteLine("${PROG}: $($cmd[0]): command not found")
        $status = 127
    } else {
        # Arguments like -Name are passed bare, so they bind as parameters; the
        # output of anything but a program is written at once, or exit would lose
        # what the formatter still holds
        $line = '& ' + (ConvertTo-PsQuoted $cmd[0])
        foreach ($arg in @($cmd | Select-Object -Skip 1)) {
            if ($arg -cmatch '\A-[A-Za-z][\w-]*\z') { $line += " $arg" } else { $line += ' ' + (ConvertTo-PsQuoted $arg) }
        }
        if ((Get-Command $cmd[0] | Select-Object -First 1).CommandType -ne 'Application') { $line += ' | Out-Host' }
        $line += '; $ok = $?'
        $ok = $true
        $global:LASTEXITCODE = 0
        try {
            . ([scriptblock]::Create($line))
            if ($LASTEXITCODE) { $status = $LASTEXITCODE } elseif (-not $ok) { $status = 1 }
        } catch {
            [Console]::Error.WriteLine("${PROG}: $($_.Exception.Message)")
            $status = 1
        }
    }
    if ($status -eq 0) {
        $NOW = Get-Now
        Update-Db "$NOW"
    } elseif (-not $quiet) {
        dot_warning "$CMD_TEXT failed with status $status; it will run again next time"
    }
    exit $status
} finally {
    Invoke-Cleanup
}
