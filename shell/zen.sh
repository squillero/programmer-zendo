#!/usr/bin/env bash
# Author: Giovanni Squillero <giovanni.squillero@polito.it>
# Copyright © 2026 Giovanni Squillero / Politecnico di Torino
# https://github.com/squillero/programmer-zendo
# Free under certain conditions; see LICENSE for details.

# The shared library, sourced by every shell and script. Executed instead (as
# zen, through the symlink ~/bin/zen, see the end of the file), it runs one of
# its functions as a command. Executed means run by bash
# (the shebang) with BASH_SOURCE[0] equal to $0; sourced from bash, $0 is the
# caller, and zsh and ksh don't set BASH_VERSION
_zen_executed=0
[[ -n ${BASH_VERSION-} && ${BASH_SOURCE[0]} == "$0" ]] && _zen_executed=1

# Load once per shell. Each file that needs zen.sh sources it, so it also works
# on its own; the variable isn't exported, so scripts and child shells, which
# don't inherit functions, load their own copy
if [[ -n ${_ZEN_ENLIGHTENED-} ]] && (( ! _zen_executed )); then
    unset _zen_executed
    return 0
fi
_ZEN_ENLIGHTENED=1

#=[ FUNCTIONS ]===============================================================

_setup_fancy() {
    [[ ${_FANCY_INITIALIZED:-0} -eq 1 ]] && return
    _FANCY_INITIALIZED=1

    # The symbols of the dot_* printers, colors or not: a plain * on legacy
    # terminals, which lack the glyphs (the Linux text console, DEC VT*, dumb,
    # the old FreeBSD console cons25, Sun and ANSI.SYS)
    DOT_ERROR='✖' DOT_WARNING='▲' DOT_SUCCESS='✔' DOT_INFO='•' DOT_NOTE='◆' DOT_DEBUG='›'
    case "${TERM:-}:${TERM_PROGRAM:-}:${LC_TERMINAL:-}" in
        linux:*|vt*|dumb:*|cons25*|sun*|ansi*)
            DOT_ERROR='*' DOT_WARNING='*' DOT_SUCCESS='*' DOT_INFO='*' DOT_NOTE='*' DOT_DEBUG='*'
            ;;
    esac

    # Every color, with its tput setaf code below 256 colors and with 256 or
    # more ("-": none). Colors are off (each one defined, but empty, so that
    # scripts under `set -u` still work) without a terminal or with NO_COLOR
    local table='
        RED            1    1
        GREEN          2    2
        YELLOW         3  226
        BLUE           4    4
        VIOLET         5    5
        AZURE          -   39
        BRIGHT_BLUE    -  111
        BRIGHT_GREEN   -   46
        BRIGHT_RED     -  203
        BRIGHT_VIOLET  -  183
        CYAN           -   51
        DARKGRAY       -  240
        GOLD           -  220
        GRAY           -  245
        LIME           -  118
        ORANGE         -  208
        PINK           -  213
        TURQUOISE      -   44
        ERROR          1  203
        WARNING        3  220
        SUCCESS        2   46
        INFO           4   26
        NOTE           5  183
        DEBUG          -  242
    '
    local tput on=false name basic rich code value

    COLORS=0
    if tput=$(command -v tput); then
        COLORS=$("$tput" colors 2>/dev/null || echo 0)
        if [[ -z ${NO_COLOR:-} && -t 1 && -n ${TERM:-} && ${TERM:-} != dumb ]]; then
            on=true
        fi
    fi

    FANCY_NORMAL=''
    if $on; then
        FANCY_NORMAL=$("$tput" sgr0)
    fi
    while read -r name basic rich; do
        [[ -n $name ]] || continue
        code=$basic
        (( COLORS >= 256 )) && code=$rich
        value=''
        # shellcheck disable=SC2034  # used by the eval below
        if $on && [[ $code != - ]]; then
            value=$("$tput" setaf "$code")
        fi
        eval "FANCY_${name}=\$value"
    done <<< "$table"
    $on
}

# Set up fancy at least one time
_setup_fancy

# Print the terminal width in columns, or $1 (default 80) if it can't be found.
# It asks the controlling terminal (/dev/tty), so it works inside $(...) and with
# output redirected. Not tput cols: without a terminal on stdout it prints the
# terminfo default (80), which would hide the fallback. Each value is checked to
# be a positive number before it's trusted.
_get_width() {
    local width

    width=$(stty size 2>/dev/null </dev/tty | awk '{ print $2 }')
    [[ $width =~ ^[1-9][0-9]*$ ]] || width=${COLUMNS:-}
    [[ $width =~ ^[1-9][0-9]*$ ]] || width=${1:-80}
    echo "$width"
}

# Fill a line with a message 
_fill_line() {
    local pre post width message filler color

    width=$(( $(_get_width) -1 ))
    message="${1}"
    filler="${2:-=}"
    color="${3:-}"
    if [[ $message != "" ]]; then
        pre="${filler}${filler}[ "
        post=" ]"
    fi

    while (( ${#pre} + ${#message} + ${#post} < $width )); do
        post="${post}${filler}"
    done
    echo "${color}${pre}${FANCY_NORMAL}${message}${color}${post}${FANCY_NORMAL}"
}

# Error, warning, success, info, note and debug pretty printers: the message
# after a symbol (see _setup_fancy) in the level's color
dot_error() {
    local msg="$*"
    echo "${FANCY_ERROR}${DOT_ERROR}${FANCY_NORMAL} ${msg:-Mu}"
}

dot_warning() {
    local msg="$*"
    echo "${FANCY_WARNING}${DOT_WARNING}${FANCY_NORMAL} ${msg:-Mu}"
}

dot_success() {
    local msg="$*"
    echo "${FANCY_SUCCESS}${DOT_SUCCESS}${FANCY_NORMAL} ${msg:-Mu}"
}

dot_info() {
    local msg="$*"
    echo "${FANCY_INFO}${DOT_INFO}${FANCY_NORMAL} ${msg:-Mu}"
}

dot_note() {
    local msg="$*"
    echo "${FANCY_NOTE}${DOT_NOTE}${FANCY_NORMAL} ${msg:-Mu}"
}

# Only when VERBOSE is set
dot_debug() {
    local msg="$*"
    [[ -n "${VERBOSE+set}" ]] || return 0
    # The whole line in gray, not just the symbol
    echo "${FANCY_DEBUG}${DOT_DEBUG} ${msg:-Mu}${FANCY_NORMAL}"
}

# headers
print_h1() {
    _fill_line "$*" "=" "$FANCY_GREEN"
}

print_h2() {
    _fill_line "$*" "-" "$FANCY_GREEN"
}

_debug_enter() {
    [[ -n "${VERBOSE+set}" ]] && print_h1 "ENTERING $*" 
}

_debug_exit() {
    [[ -n "${VERBOSE+set}" ]] && print_h1 "EXITING $*" 
}

# The trace of zen.sh being loaded, printed with VERBOSE set
_zen_trace() {
    dot_debug "Now shell is enlightened $0 (on $SHELL)"
    _debug_exit "$0"
}

# For the -v of a script: export VERBOSE, so the scripts it calls see it, and
# print the trace that zen.sh, already loaded, would have printed with it, so
# that -v works as VERBOSE=1 in the environment. Nothing more if VERBOSE was
# already set (the trace is already out)
set_verbose() {
    if [[ -n "${VERBOSE+set}" ]]; then
        export VERBOSE
        return 0
    fi
    export VERBOSE=1
    _zen_trace
}

# Check if a command is available
is_available() {
    command -v "$1" >/dev/null 2>&1
}

# Print PATH ready to be pasted into a shell: $HOME abbreviated as ~, and the
# characters the shell would interpret escaped with a backslash. A directory
# ends with exactly one /, anything else with none.
# Usage: cook_path [-a] PATH
# With -a the path is made absolute, a relative PATH starting from the current
# directory, and resolved with GNU realpath (grealpath on macOS, from
# coreutils) or, failing that, with the system realpath (BSD on macOS 13+ and
# FreeBSD, GNU on Linux); with neither, it is only made absolute.
cook_path() {
    local absolute=false target realpath_cmd result c
    if [[ ${1-} == -a ]]; then
        absolute=true
        shift
    fi
    # An empty PATH would be looked up as ./ and come out as /
    if [[ -z ${1-} ]]; then
        dot_error "cook_path: missing PATH (usage: cook_path [-a] PATH)" >&2
        return 2
    fi
    target=$1

    if $absolute; then
        if is_available grealpath; then
            realpath_cmd="grealpath"
        elif is_available realpath; then
            realpath_cmd="realpath"
        else
            realpath_cmd="echo"
        fi
        [[ $target == /* ]] || target="${PWD%/}/${target}"
        result=$("$realpath_cmd" "$target" 2>/dev/null)
        [[ -n $result ]] || result=$target
        # Drop the /./ and trailing /. that echo leaves in
        result=${result//\/.\//\/}
        result=${result%/.}
        [[ -n $result ]] || result="/"
    else
        result=$target
    fi

    # Exactly one trailing / on a directory, none on anything else
    while [[ $result == */ && $result != / ]]; do
        result=${result%/}
    done
    if [[ $result != / ]]; then
        [[ -d $result ]] && result="${result}/"
    fi

    # Abbreviate $HOME as ~ (a literal ~ in a ${var/pat/rep} replacement
    # would be tilde-expanded back to $HOME by bash)
    if [[ $result == "${HOME}" ]]; then
        result="~"
    elif [[ $result == "${HOME}/"* ]]; then
        # shellcheck disable=SC2088  # a literal ~ is intended
        result="~/${result#"${HOME}/"}"
    fi

    # Backslash-escape the characters the shell would interpret (backslash
    # first; a leading ~ is left alone)
    result=${result//\\/\\\\}
    for c in ' ' "'" '"' '(' ')' '&' ';' '|' '<' '>' '$' '`' '!' '*' '?' '[' ']' '{' '}' '#'; do
        result=${result//"$c"/\\$c}
    done
    echo "$result"
}

# Print the operating system: osx, linux, freebsd, openbsd, netbsd, dragonfly,
# solaris, cygwin, msys or mingw (MSYS2 MINGW*/UCRT64/CLANG64 shells and Git Bash).
# The names match the etc/os/<os>.sh files. Prints "unknown" and fails if the
# OS can't be recognized. It asks the kernel (uname -s) and falls back to the
# shell's $OSTYPE only when uname is missing: never trust the environment
# variable OS, which Windows sets to "Windows_NT" for every process.
get_os() {
    local kernel
    kernel=$(uname -s 2>/dev/null)
    [[ -n $kernel ]] || kernel=${OSTYPE:-}
    kernel=$(printf '%s' "$kernel" | tr '[:upper:]' '[:lower:]')
    case $kernel in
        darwin*)         echo osx ;;
        linux*)          echo linux ;;
        freebsd*)        echo freebsd ;;
        openbsd*)        echo openbsd ;;
        netbsd*)         echo netbsd ;;
        dragonfly*)      echo dragonfly ;;
        sunos*|solaris*) echo solaris ;;
        cygwin*)         echo cygwin ;;
        msys*)           echo msys ;;
        mingw*)          echo mingw ;;
        *)               echo unknown; return 1 ;;
    esac
}

# source it if available
source_if_exists () {
    if [[ -f "$1" ]]; then
        dot_debug "Sourcing $1"
        # shellcheck source=/dev/null
        source "$1"
    fi
}

# Safe add to path
append_to_path() {
  local dir="$1"
  case ":$PATH:" in
    *":$dir:"*) return 0 ;;  # already present
    *) PATH="$PATH:$dir" ;;
  esac
}
prepend_to_path() {
  local dir="$1"
  case ":$PATH:" in
    *":$dir:"*) return 0 ;;  # already present
    *) PATH="$dir:$PATH" ;;
  esac
}

#=[ FIXED VARS ]==============================================================
export LC_CTYPE=en_US.UTF-8
export LC_ALL=en_US.UTF-8
export LANG=en_US.UTF-8
export PERL_UNICODE=SDL
export LESSCHARSET=utf-8
export PAGER=less
export CC=gcc

#=[ PATH ]====================================================================
# Here, not in init.sh: scripts need these dirs too, also when they run without
# an initialized shell (from cron, ssh host command, another user's shell)
export PATH
[[ -d /usr/local/bin ]] && append_to_path "/usr/local/bin"
[[ -d "/snap/bin" ]] && append_to_path "/snap/bin"

if [[ -d /opt ]]; then
    prepend_to_path "/opt/bin"
    prepend_to_path "/opt/sbin"
    MANPATH="${MANPATH-}:/opt/man"
fi
[[ -d "${HOME}/bin" ]] && prepend_to_path "${HOME}/bin"
[[ -d "${HOME}/etc" ]] && prepend_to_path "${HOME}/etc"
if [[ -d "${HOME}/.local" ]]; then
    PATH="${PATH}:${HOME}/.local/bin"
    MANPATH="${MANPATH-}:${HOME}/.local/share/man"
fi
if [[ -d "${HOME}/opt" ]]; then
    append_to_path "${HOME}/opt/bin"
    append_to_path "${HOME}/opt/sbin"
    MANPATH="${MANPATH-}:${HOME}/opt/man"
fi

#-[ RUST ]--------------------------------------------------------------------
[[ -f "${HOME}/.cargo/env" ]] && source "${HOME}/.cargo/env"

#=============================================================================

_zen_trace

#=[ COMMAND ]=================================================================
# Executed, run a function of zen.sh, one of FUNCTIONS below, as a command, so
# it works outside an initialized shell (in scripts run by every, $SHELL -c,
# cron, ...):
#   zen -f print_h1 "Hello"
#   zen -f dot_info "Something happened"
#   zen -f cook_path -a .
# zen is the symlink ~/bin/zen -> ~/etc/zen.sh, made by do-override.
# zen --install adds a symlink FUNCTION -> zen.sh next to zen for each of
# FUNCTIONS, and run through one of them zen.sh runs the function it is named
# after:
#   print_h1 "Hello"
# Sourced, none of this is defined or run.
if (( ! _zen_executed )); then
    unset _zen_executed
    return 0
fi

# The functions zen runs
FUNCTIONS=(
    cook_path
    dot_debug dot_error dot_info dot_note dot_success dot_warning
    print_h1 print_h2
)

PROG=${0##*/}
# The name zen goes by in its messages: zen through the symlink, otherwise the
# path it was run with (eg. ~/etc/zen.sh)
CMD=$0
[[ $PROG == zen ]] && CMD=zen

# zen_dir: the directory zen is in, where --install adds the symlinks;
# zen_source: the zen.sh they point at, the target of the symlink zen (one hop
# only, so ~/bin/zen -> ~/etc/zen.sh gives ~/etc/zen.sh, not the repo file
# behind it), or zen.sh itself when run directly
zen_dir=$(cd -P "$(dirname "$0")" && pwd -P)
zen_source="${zen_dir}/${PROG}"
if [[ -L $0 ]]; then
    zen_source=$(readlink "$0")
    [[ $zen_source == /* ]] || zen_source="${zen_dir}/${zen_source}"
fi

# Print the usage; with -s (on errors, and with no arguments) only the Usage:
# lines, without the list of FUNCTIONS, which only -h shows
usage() {
    echo "Usage: ${CMD} -f FUNC [ARGS...]"
    printf '       %-15s (%s)\n' "${CMD} -h" "show full help"
    # --install only through the symlink zen (see install), so its line too
    if [[ $PROG == zen && -L $0 ]]; then
        printf '       %-15s (%s)\n' "zen --install" \
            "add symlinks $(cook_path "$zen_dir")FUNCs -> $(cook_path "$zen_source")"
    fi
    [[ ${1-} == -s ]] && return
    cat <<EOF

Call FUNC from zen.sh with ARGS. FUNC must be one of:
$(printf '  %s\n' "${FUNCTIONS[@]}")
EOF
}

# Add a symlink FUNCTION -> zen_source in zen_dir for each of FUNCTIONS.
# zen must be a symlink. Only a missing link is added: a file that is already
# there is left alone, with a debug message if it is zen.sh itself, a warning
# otherwise
install() {
    local f link target errors=0
    if [[ $PROG != zen || ! -L $0 ]]; then
        dot_error "${PROG}: --install needs zen to be a symlink to zen.sh (~/bin/zen, made by do-override)" >&2
        return 2
    fi
    target=$zen_source
    for f in "${FUNCTIONS[@]}"; do
        link="${zen_dir}/${f}"
        if [[ -L $link || -e $link ]]; then
            if [[ $link -ef $target ]]; then
                dot_debug "$(cook_path "$link") is already linked"
            else
                dot_warning "$(cook_path "$link") exists and is not zen.sh: left alone" >&2
                (( errors++ ))
            fi
        elif ln -s "$target" "$link"; then
            dot_success "Linked $(cook_path "$link") -> $(cook_path "$target")"
        else
            (( errors++ ))
        fi
    done
    (( errors == 0 ))
}

func=""
if [[ $PROG == zen || $PROG == zen.sh ]]; then
    case "${1:-}" in
        -f)
            [[ $# -ge 2 ]] || { usage -s >&2; exit 2; }
            func=$2
            shift 2
            ;;
        '')
            usage -s
            exit 0
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        --install)
            install
            exit
            ;;
        -*)
            echo "${CMD}: illegal option ${1}" >&2
            usage -s >&2
            exit 2
            ;;
        *)
            echo "${CMD}: illegal argument ${1}" >&2
            usage -s >&2
            exit 2
            ;;
    esac
else
    func=$PROG
fi

known=false
for f in "${FUNCTIONS[@]}"; do
    [[ $f == "$func" ]] && known=true
done
if ! $known || ! declare -F "$func" >/dev/null; then
    if [[ $func == "$PROG" ]]; then
        # Run under a name that is neither zen nor one of FUNCTIONS (a copy, or
        # a link with another name)
        dot_error "${PROG}: this script runs only as zen or through a symlink to zen.sh named after one of its functions." >&2
        exit 1
    else
        dot_error "${PROG}: unknown function '${func}' (see zen -h)" >&2
    fi
    exit 2
fi

"$func" "$@"
