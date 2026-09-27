#!/bin/sh
# scripts/bus-broker.sh -- the file-bus broker (ops tooling, commissioned 2026-09-27, G-BUS).
# Frozen surface: gates/bus-broker/CONTRACT.md. Read it before changing anything here -- CLI flags,
# exit codes, stdout line shapes, the mailbox schema, and the boss-subprocess protocol are all frozen
# there, not decided by this file.
#
#   sh scripts/bus-broker.sh --dir <bus-dir> --boss <cmd> [--boss-args "<extra args>"]
#
# ONE INVOCATION PROCESSES AT MOST ONE to-boss.jsonl ENTRY, THEN RETURNS CONTROL (CONTRACT.md §1, §9).
# This script never loops waiting for work, never puts itself in the background, never registers with
# any scheduler or init system, and never re-execs itself -- the operator's hard constraint (the first
# attended run of the live relay is Dave's, awake). Run it again (by hand, by a future scheduled task,
# by anything) to process the next entry. (Deliberately not naming the specific forbidden constructs
# here in prose -- CONTRACT.md §9's lexical check greps this file's own source for their literal
# spelling, and a comment merely describing them would trip it for no behavioural reason; see
# CONTRACT.md §9 and gates/bus-broker/g_bus_g_no_autostart_test.go for the frozen list.)
#
# Exit codes (CONTRACT.md §1): 0 = one entry answered (stdout: `BUS-BROKER: ANSWERED id=<id>
# route=<from-boss|escalate>`). 2 = idle, nothing pending (`BUS-BROKER: IDLE`). 3 = another invocation
# holds the mailbox lock, nothing was read past the lock attempt (`BUS-BROKER: LOCKED`). 1 = internal
# error -- the boss subprocess failed or its output didn't satisfy the verdict contract; nothing was
# written for the entry in question (this exit code IS the retry-safety contract for a boss failure).
#
# Locking (CONTRACT.md §8, restart-safety): a `mkdir`-based lock directory under --dir
# (`.broker.lock`), holding a `pid` file naming the acquiring process. There is no `flock(1)` binary on
# this box's macOS `/bin/sh` (BSD userland does not ship one; `shlock` exists but doesn't give
# release-on-SIGKILL for free either), so this uses the mechanism that macOS `sh` actually has and that
# gives the same OBSERVABLE property the reviewer's restart-safety story needs: on every acquire
# attempt, if the lock directory already exists, read its recorded pid and `kill -0` it -- a process
# killed by SIGKILL is reaped by the kernel immediately, so `kill -0` on its pid fails from the very
# next invocation onward, and this script then reclaims the stale lock directory itself before
# retrying the mkdir. That is what "flock-style locks release on process death, tied to the file
# descriptor" cashes out to when there is no fd-backed advisory lock available at all: not the same
# mechanism, but the same guarantee (a killed holder's lock is gone by the next attempt, not stuck).
# Verified against the real gate (`TestGBUSe_KillDuringSlowBossLosesNothingAndCorruptsNothing`), not
# just asserted -- see REPORT-bus-broker.md.
#
# JSON handling uses `jq` (present on this box: `/usr/bin/jq`). `scripts/eval-run.sh` hand-rolled its
# own JSON in awk specifically because jq was NOT on the box when it was written (its own header
# comment says so); that has changed, and depending on jq here traded a large hand-rolled parser (this
# schema needs full string-escape-aware JSON construction for `from-boss.jsonl`, not just the read-only
# array-shape check eval-run.sh needed) for a small, well-tested one. Recorded as a HOLE in
# REPORT-bus-broker.md: if this ever needs to run somewhere jq is not installed, the JSON layer (four
# functions below) is the only part that would need a hand-rolled replacement.
set -u

self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
default_root=$(CDPATH= cd -- "${self_dir}/.." && pwd)

dir=""
boss=""
boss_args=""

usage() {
    printf 'usage: sh scripts/bus-broker.sh --dir <bus-dir> --boss <cmd> [--boss-args "<extra args>"]\n'
}

err_exit() {
    printf 'BUS-BROKER: ERROR %s\n' "$1" >&2
    exit 1
}

while [ $# -gt 0 ]; do
    case "$1" in
    --dir)
        [ $# -ge 2 ] || err_exit "--dir needs a value"
        dir="$2"
        shift 2
        ;;
    --boss)
        [ $# -ge 2 ] || err_exit "--boss needs a value"
        boss="$2"
        shift 2
        ;;
    --boss-args)
        [ $# -ge 2 ] || err_exit "--boss-args needs a value"
        boss_args="$2"
        shift 2
        ;;
    -h | --help)
        usage
        exit 0
        ;;
    *)
        err_exit "unknown argument: $1"
        ;;
    esac
done

# Real-use defaults (CONTRACT.md §11: no gate here exercises either default -- every gate passes both
# flags explicitly). --dir defaults to the repo's own ops/bus. --boss defaults to a one-line adapter
# (scripts/bus-boss-claude.sh) rather than the bare `claude` binary: CONTRACT.md §3 invokes `<cmd>
# <entry-file> [<boss-args>]`, i.e. the entry file's PATH as cmd's first positional argument, but
# `claude`'s own CLI takes its prompt either as literal positional TEXT or piped over stdin with
# `-p`/`--print` -- it has no "argument is a file path, read it" mode, so `claude` cannot be `--boss`
# directly. See scripts/bus-boss-claude.sh's own header for the exact invocation this settled on, and
# REPORT-bus-broker.md's HOLES for why (checked against `claude --help`, never run end-to-end this
# session, per the operator's explicit constraint).
if [ -z "$dir" ]; then
    dir="${default_root}/ops/bus"
fi
if [ -z "$boss" ]; then
    boss="${self_dir}/bus-boss-claude.sh"
fi

mkdir -p "$dir" 2> /dev/null || err_exit "cannot create --dir: $dir"

to_boss="$dir/to-boss.jsonl"
from_boss="$dir/from-boss.jsonl"
escalate="$dir/escalate-to-dave.md"
lockdir="$dir/.broker.lock"

# ---- locking (see header comment) --------------------------------------------------------------------

lock_acquire() {
    if mkdir "$lockdir" 2> /dev/null; then
        echo $$ > "$lockdir/pid" 2> /dev/null
        return 0
    fi
    holder=""
    if [ -f "$lockdir/pid" ]; then
        holder=$(cat "$lockdir/pid" 2> /dev/null)
    fi
    if [ -n "$holder" ] && kill -0 "$holder" 2> /dev/null; then
        return 1 # genuinely held by a live process
    fi
    # Stale (holder dead, or the lock dir exists with no/blank pid file) -- reclaim once and retry.
    rm -rf "$lockdir" 2> /dev/null
    if mkdir "$lockdir" 2> /dev/null; then
        echo $$ > "$lockdir/pid" 2> /dev/null
        return 0
    fi
    return 1 # lost the race to reclaim -- treat as locked; a later invocation can retry
}

# ---- JSON helpers (jq-backed; see header comment) -----------------------------------------------------

# validate_entry RAW -- sets VALID (0 ok, 1 malformed) and VREASON. CONTRACT.md §2: malformed iff not
# valid JSON, or valid JSON that is not an object, or an object missing any of id/ts/asker/question.
validate_entry() {
    if ! printf '%s' "$1" | jq -e 'type == "object"' > /dev/null 2>&1; then
        VALID=1
        VREASON="not valid JSON, or valid JSON that is not an object"
        return
    fi
    for f in id ts asker question; do
        if ! printf '%s' "$1" | jq -e --arg f "$f" 'has($f)' > /dev/null 2>&1; then
            VALID=1
            VREASON="missing required field: $f"
            return
        fi
    done
    VALID=0
    VREASON=""
}

# field RAW NAME -- prints the (raw text, JSON-unescaped) value of a top-level string field, or "" if
# absent/null.
field() {
    printf '%s' "$1" | jq -r --arg f "$2" '.[$f] // ""'
}

# verdict_of_boss_output TEXT -- sets BVERDICT/BBODY from the LAST NON-BLANK LINE of TEXT if it parses
# as CONTRACT.md §3's frozen shape ({"verdict":"RULE"|"ESCALATE","body":"<string>"}); returns 1
# otherwise (a boss-output-shape failure, distinct from a nonzero boss exit code, but handled the same
# way by the caller -- both are "boss failure", CONTRACT.md §3).
verdict_of_boss_output() {
    last=$(printf '%s\n' "$1" | awk '/[^[:space:]]/{last=$0} END{print last}')
    if [ -z "$last" ]; then
        return 1
    fi
    v=$(printf '%s' "$last" | jq -r 'if (type=="object" and (.verdict=="RULE" or .verdict=="ESCALATE") and (.body|type)=="string") then .verdict else "" end' 2> /dev/null)
    if [ -z "$v" ]; then
        return 1
    fi
    BVERDICT="$v"
    BBODY=$(printf '%s' "$last" | jq -r '.body')
    return 0
}

# ---- "answered" (CONTRACT.md §2's one definition everything else rests on) ----------------------------

is_answered_from_boss() {
    [ -f "$from_boss" ] || return 1
    grep -qF "\"question_id\":\"$1\"" "$from_boss" 2> /dev/null
}

is_answered_escalate() {
    [ -f "$escalate" ] || return 1
    grep -qxF "### D-bus-$1" "$escalate" 2> /dev/null
}

# ---- main ----------------------------------------------------------------------------------------------

if ! lock_acquire; then
    printf 'BUS-BROKER: LOCKED\n'
    exit 3
fi
trap 'rm -rf "$lockdir" 2> /dev/null' EXIT

if [ ! -f "$to_boss" ]; then
    printf 'BUS-BROKER: IDLE\n'
    exit 2
fi

while IFS= read -r raw || [ -n "$raw" ]; do
    [ -z "$raw" ] && continue

    validate_entry "$raw"
    if [ "$VALID" -ne 0 ]; then
        hash=$(printf '%s' "$raw" | shasum -a 256 | awk '{print $1}')
        pseudo_id="malformed-$(printf '%s' "$hash" | cut -c1-16)"
        if is_answered_escalate "$pseudo_id"; then
            continue
        fi
        raw_trunc=$(printf '%s' "$raw" | cut -c1-500)
        esc_text=$(printf '\n### D-bus-%s\n**Raw line:** `%s`\n**Reason:** malformed to-boss.jsonl entry -- %s' \
            "$pseudo_id" "$raw_trunc" "$VREASON")
        printf '%s\n' "$esc_text" >> "$escalate"
        printf 'BUS-BROKER: ANSWERED id=%s route=escalate\n' "$pseudo_id"
        exit 0
    fi

    id=$(field "$raw" id)
    if is_answered_from_boss "$id" || is_answered_escalate "$id"; then
        continue
    fi

    ts=$(field "$raw" ts)
    asker=$(field "$raw" asker)
    question=$(field "$raw" question)

    entry_file=$(mktemp "${TMPDIR:-/tmp}/bus-broker-entry.XXXXXX") || err_exit "cannot create a scratch entry file"
    printf '%s\n' "$raw" > "$entry_file"

    boss_out=$("$boss" "$entry_file" $boss_args)
    boss_rc=$?
    rm -f "$entry_file"

    if [ "$boss_rc" -ne 0 ] || ! verdict_of_boss_output "$boss_out"; then
        printf 'BUS-BROKER: ERROR boss invocation failed or its output did not satisfy CONTRACT.md §3 (exit=%s)\n' "$boss_rc" >&2
        exit 1
    fi

    if [ "$BVERDICT" = "RULE" ]; then
        ts_now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
        line=$(jq -nc --arg qid "$id" --arg ts "$ts_now" --arg ruling "$BBODY" \
            '{question_id: $qid, ts: $ts, verdict: "RULE", ruling: $ruling, label: "delegated"}')
        printf '%s\n' "$line" >> "$from_boss"
        printf 'BUS-BROKER: ANSWERED id=%s route=from-boss\n' "$id"
        exit 0
    else
        question_oneline=$(printf '%s' "$question" | tr '\n\r' '  ')
        esc_text=$(printf '\n### D-bus-%s\n**Asked by:** %s\n**Asked:** %s\n**Question:** %s\n**Verdict:** ESCALATE\n**Reason:** %s' \
            "$id" "$asker" "$ts" "$question_oneline" "$BBODY")
        printf '%s\n' "$esc_text" >> "$escalate"
        printf 'BUS-BROKER: ANSWERED id=%s route=escalate\n' "$id"
        exit 0
    fi
done < "$to_boss"

printf 'BUS-BROKER: IDLE\n'
exit 2
