#!/bin/sh
# conduct.sh — THE CONDUCTOR. Dumb driver for the autonomous build pipeline (docs/00 §6, 2026-09-19).
#
#   sh conduct.sh --arcs N [--prove-every P] [--audit-every K] [--dry-run]
#
# THE DESIGN, one sentence: all intelligence lives in FRESH per-role Claude Code sessions that
# reconstruct themselves from the tree (the ruled method: state in files and git, never in a context);
# this script only sequences them, so it can contain no judgement to drift.
#
# ONE ARC = adjudicate pending decisions → REVIEW (author/verify the gate) → BUILD (green it).
# Every P arcs a PROVER pass falsifies from outside; every K arcs an AUDITOR pass reads the frozen
# docs cold and audits the pipeline itself — the adjudicator included.
#
# STOPS: --arcs exhausted · a role fails twice consecutively · the operator touches
# ops/conductor/STOP (revocation is one touch, no flags). Parked operator items NEVER block the loop —
# that is the fix for the 33 frontier-blocked halts that retired the last one.
#
# The per-session rails are not here: path guards and the commit gate are Claude Code hooks
# (.claude/settings.json → scripts/hooks/guard-*.sh) and fire inside every session, this driver or not.
set -u

# CONDUCTOR_OVERRIDE=1 is the operator's bypass for INTERACTIVE surgery. A variable exported earlier in the
# operator's shell is inherited by this script and by every `claude` it spawns, which would switch every rail
# off for the whole unattended run and say nothing. Drop it before anything is spawned.
unset CONDUCTOR_OVERRIDE

self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "${self_dir}" || exit 2

ARCS=0; PROVE_EVERY=3; AUDIT_EVERY=5; DRY=0
CDIR="ops/conductor"
PEND="${CDIR}/DECISIONS-PENDING.md"
# A session is wedged only when it makes NO progress on EITHER axis — no new log output AND no CPU
# burned by its process tree — for this long. Log-growth alone was the signal on 2026-09-19 and it
# false-killed 5 of 6 reviewers whose mutant sweeps churn silently for ~an hour through go-test
# children; the tree-CPU axis below fixes that. The timeout is only the backstop for a genuinely dead
# or deadlocked session; override with CONDUCT_SESSION_TIMEOUT (seconds) for an exceptional unit.
SESSION_TIMEOUT="${CONDUCT_SESSION_TIMEOUT:-2400}"

while [ $# -gt 0 ]; do
    case "$1" in
    --arcs) ARCS="$2"; shift 2 ;;
    --prove-every) PROVE_EVERY="$2"; shift 2 ;;
    --audit-every) AUDIT_EVERY="$2"; shift 2 ;;
    --dry-run) DRY=1; shift ;;
    -h | --help)
        printf 'usage: sh conduct.sh --arcs N [--prove-every P] [--audit-every K] [--dry-run]\n'
        exit 0 ;;
    *) printf 'CONDUCT: unknown argument `%s`\n' "$1"; exit 2 ;;
    esac
done
[ "${ARCS}" -ge 1 ] 2>/dev/null || { printf 'CONDUCT: --arcs N (>=1) is required\n'; exit 2; }
command -v claude >/dev/null 2>&1 || { printf 'CONDUCT: no `claude` on PATH\n'; exit 2; }
[ -f "${CDIR}/ADDENDUM.md" ] || { printf 'CONDUCT: %s/ADDENDUM.md missing\n' "${CDIR}"; exit 2; }

mkdir -p "${CDIR}/logs" "${CDIR}/prepared-diffs"
DIGEST="${CDIR}/DIGEST-$(date +%Y%m%d).md"
[ -f "${DIGEST}" ] || printf '# Conductor digest — %s\n\n| time | arc | role | exit | new commits |\n|---|---|---|---|---|\n' "$(date +%F)" > "${DIGEST}"

# tree_pids <pid>: the pid and every descendant, one per line. A reviewer's real work happens in its
# go-test grandchildren, so liveness must be judged over the whole tree, not the claude parent alone.
tree_pids() {
    printf '%s\n' "$1"
    for _c in $(pgrep -P "$1" 2>/dev/null); do tree_pids "${_c}"; done
}

# tree_cpu <pid>: whole-tree accumulated CPU seconds (integer). A silent mutant sweep still burns CPU
# through its children; this is the axis log-growth cannot see. Handles ps time formats MM:SS(.ss),
# HH:MM:SS and DD-HH:MM:SS.
tree_cpu() {
    _pids=$(tree_pids "$1" 2>/dev/null | sort -u | tr '\n' ' ')
    [ -z "${_pids}" ] && { printf '0'; return; }
    ps -o time= -p ${_pids} 2>/dev/null | awk '
        { t=$1; d=0
          if (split(t,a,"-")==2) { d=a[1]; t=a[2] }
          n=split(t,c,":")
          if (n==3) s=c[1]*3600+c[2]*60+c[3]; else if (n==2) s=c[1]*60+c[2]; else s=c[1]
          total += d*86400 + s }
        END { printf "%d", total+0 }'
}

# spawn <role> <prompt-file>: one fresh headless session. The prompt is the role file plus the
# addendum; the session orients itself from the tree exactly as the attended method always did.
spawn() {
    role="$1"; pfile="$2"
    ts=$(date +%H%M%S)
    log="${CDIR}/logs/$(date +%Y%m%d)-${ts}-${role}.log"
    before=$(git rev-parse HEAD)
    if [ "${DRY}" -eq 1 ]; then
        printf 'CONDUCT[dry]: would spawn %s (%s)\n' "${role}" "${pfile}"
        return 0
    fi
    # Spawn the session in the background and watch it: if it neither exits nor grows its log within
    # SESSION_TIMEOUT, it is wedged — kill the process group and its `claude` descendants, and return
    # nonzero so the arc counts as failed. macOS ships no timeout(1), so this is done by hand.
    CONDUCTOR=1 CONDUCTOR_ROLE="${role}" claude -p "$(cat "${pfile}")

$(cat "${CDIR}/ADDENDUM.md")" \
        --permission-mode acceptEdits --output-format text > "${log}" 2>&1 &
    cpid=$!
    waited=0; lastsize=-1; lastcpu=-1; timedout=0
    while kill -0 "${cpid}" 2>/dev/null; do
        sleep 15
        waited=$((waited + 15))
        size=$(wc -c < "${log}" 2>/dev/null | tr -d ' ')
        cpu=$(tree_cpu "${cpid}")
        # Progress on EITHER axis resets the clock: new log output, OR more than 2 CPU-seconds burned
        # by the tree since last sample (a live sweep burns far more; an idle-wedged tree burns none).
        if [ "${size}" != "${lastsize}" ] || [ "${cpu}" -gt "$((lastcpu + 2))" ]; then
            lastsize="${size}"; lastcpu="${cpu}"; waited=0
        fi
        if [ "${waited}" -ge "${SESSION_TIMEOUT}" ]; then
            timedout=1
            _victims=$(tree_pids "${cpid}" | sort -u)
            # 24CONF-P9: never deliver a signal while a `git` child is mid-command — a SIGKILL
            # landing inside `git commit` can leave `.git/index.lock` or a half-written object,
            # which is worse than a late kill. Give a live git process up to 30s to finish on its
            # own before touching the rest of the tree.
            _gitwaited=0
            while [ "${_gitwaited}" -lt 30 ] && ps -o comm= -p ${_victims} 2>/dev/null | grep -q '^git$'; do
                sleep 2
                _gitwaited=$((_gitwaited + 2))
            done
            for _p in ${_victims}; do kill -TERM "${_p}" 2>/dev/null; done
            sleep 3
            for _p in ${_victims}; do kill -KILL "${_p}" 2>/dev/null; done
            break
        fi
    done
    wait "${cpid}" 2>/dev/null
    rc=$?
    if [ "${timedout}" -eq 1 ]; then
        rc=124
        printf '\n[CONDUCT: session killed — no log output AND no CPU in its process tree for %ss; treated as failed role]\n' "${SESSION_TIMEOUT}" >> "${log}"
    fi
    after=$(git rev-parse HEAD)
    commits="none"
    if [ "${before}" != "${after}" ]; then
        commits=$(git log --oneline "${before}..${after}" | tr '\n' ';' | cut -c1-160)
    fi
    # 24CONF-P9: surface a stranded uncommitted batch in the digest itself — the generated digest
    # is the trustworthy witness precisely because no lane narrates it, so this is where a round's
    # own "committed the batch" claim can be checked without a separate audit pass.
    dirty=$(git status --porcelain 2>/dev/null | wc -l | tr -d ' ')
    if [ "${dirty}" != "0" ]; then
        commits="${commits} [dirty:${dirty}]"
    fi
    printf '| %s | %s | %s | %s | %s |\n' "$(date +%H:%M)" "${arc:-0}" "${role}" "${rc}" "${commits}" >> "${DIGEST}"
    return "${rc}"
}

has_open_decisions() {
    [ -f "${PEND}" ] || return 1
    awk '/^## OPEN/{f=1;next} /^## /{f=0} f && /^### D-/{found=1} END{exit !found}' "${PEND}"
}

fails=0
arc=1
while [ "${arc}" -le "${ARCS}" ]; do
    if [ -e "${CDIR}/STOP" ]; then
        printf 'CONDUCT: STOP sentinel present — operator revocation. Halting before arc %s.\n' "${arc}"
        exit 0
    fi
    printf 'CONDUCT: arc %s/%s\n' "${arc}" "${ARCS}"
    if has_open_decisions; then
        spawn adjudicator PROMPT-DECIDE.md || true
    fi
    spawn reviewer PROMPT-REVIEW.md; r1=$?
    spawn builder PROMPT-BUILD.md; r2=$?
    if [ "${r1}" -ne 0 ] && [ "${r2}" -ne 0 ]; then
        fails=$((fails + 1))
    else
        fails=0
    fi
    if [ "${fails}" -ge 2 ]; then
        printf 'CONDUCT: two consecutive failed arcs — halting for inspection, not thrashing. See %s/logs/.\n' "${CDIR}"
        exit 1
    fi
    if [ $((arc % PROVE_EVERY)) -eq 0 ]; then
        spawn prover PROMPT-PROVE.md || true
    fi
    if [ $((arc % AUDIT_EVERY)) -eq 0 ]; then
        spawn auditor PROMPT-AUDIT.md || true
    fi
    arc=$((arc + 1))
done

if has_open_decisions; then
    spawn adjudicator PROMPT-DECIDE.md || true
fi
printf 'CONDUCT: %s arc(s) complete. Digest: %s' "${ARCS}" "${DIGEST}"
printf ' · Awaiting operator: %s item(s)\n' "$(grep -c '^### D-' "${CDIR}/AWAITING-OPERATOR.md" 2>/dev/null || printf 0)"
exit 0
