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
# A session that neither finishes nor writes for this long is wedged, not thinking. On 2026-09-19 an
# arc-6 builder exited without emitting its report and the driver waited on the dead child for 30
# minutes; the watchdog below turns that hang into a failed role, which the two-consecutive-fails halt
# already handles. Override with CONDUCT_SESSION_TIMEOUT (seconds) for a genuinely long unit.
SESSION_TIMEOUT="${CONDUCT_SESSION_TIMEOUT:-1200}"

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
    waited=0; lastsize=-1; timedout=0
    while kill -0 "${cpid}" 2>/dev/null; do
        sleep 15
        waited=$((waited + 15))
        size=$(wc -c < "${log}" 2>/dev/null | tr -d ' ')
        if [ "${size}" != "${lastsize}" ]; then
            lastsize="${size}"; waited=0        # progress resets the clock
        fi
        if [ "${waited}" -ge "${SESSION_TIMEOUT}" ]; then
            timedout=1
            pkill -TERM -P "${cpid}" 2>/dev/null
            kill -TERM "${cpid}" 2>/dev/null
            sleep 3
            pkill -KILL -P "${cpid}" 2>/dev/null
            kill -KILL "${cpid}" 2>/dev/null
            break
        fi
    done
    wait "${cpid}" 2>/dev/null
    rc=$?
    if [ "${timedout}" -eq 1 ]; then
        rc=124
        printf '\n[CONDUCT: session killed — no exit and no output for %ss; treated as failed role]\n' "${SESSION_TIMEOUT}" >> "${log}"
    fi
    after=$(git rev-parse HEAD)
    commits="none"
    if [ "${before}" != "${after}" ]; then
        commits=$(git log --oneline "${before}..${after}" | tr '\n' ';' | cut -c1-160)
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
