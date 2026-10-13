#!/bin/sh
# conduct.sh — THE CONDUCTOR. Dumb driver for the autonomous build pipeline (docs/00 §6, 2026-09-19).
#
#   sh conduct.sh --arcs N [--prove-every P] [--audit-every K] [--review-slots S] [--dry-run]
#
# THE DESIGN, one sentence: all intelligence lives in FRESH per-role Claude Code sessions that
# reconstruct themselves from the tree (the ruled method: state in files and git, never in a context);
# this script only sequences them, so it can contain no judgement to drift.
#
# ONE ARC = adjudicate pending decisions → REVIEW (author/verify the gate) → REVIEW again, slot 2
# (keep a RED gate waiting for the builder — ops/conductor/ARC-SLOT-2.md) → BUILD (green it).
# The second reviewer slot is the operator's change of 2026-10-13: the reviewer's phases alternate
# (accept one round, gate the next), so with one reviewer per arc the builder had nothing to build
# every other arc, and ended two consecutive rounds "no unblocked work". --review-slots 1 restores
# the old shape.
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

# RUN FROM A COPY. Bash executes a script by reading it from the file AS IT GOES, so a lane rewriting
# conduct.sh mid-run (they may, and should — 24CONF-P9 landed that way) hands the live process a torn
# line; that crashed a run on 2026-09-20 ("hen: command not found"). The first thing this script does
# is copy itself to .conduct-run.sh and exec the copy: lanes edit conduct.sh, the run reads the copy,
# and their improvements take effect at the next launch. CONDUCT_IS_COPY marks the copy so it does
# not recurse. This replaces the launch-time cp it used to depend on someone remembering.
if [ "${CONDUCT_IS_COPY:-0}" != "1" ]; then
    cp -- "$(basename -- "$0")" .conduct-run.sh || exit 2
    CONDUCT_IS_COPY=1 exec sh .conduct-run.sh "$@"
fi

# JOB CONTROL ON, so every backgrounded session lands in its OWN process group. A session that
# abandons a backgrounded job (a stray `just tripwire` — the prompt forbids it; sessions do it anyway)
# leaves orphans that keep that group id after claude exits, which is the only reliable way to find
# and reap them BEFORE the next role spawns onto the same tree.
set -m

ARCS=0; PROVE_EVERY=3; AUDIT_EVERY=5; DRY=0; REVIEW_SLOTS=2
CDIR="ops/conductor"
PEND="${CDIR}/DECISIONS-PENDING.md"
# A session is wedged only when it makes NO progress on EITHER axis — no new log output AND no CPU
# burned by its process tree — for this long. Log-growth alone was the signal on 2026-09-19 and it
# false-killed 5 of 6 reviewers whose mutant sweeps churn silently for ~an hour through go-test
# children; the tree-CPU axis below fixes that. The timeout is only the backstop for a genuinely dead
# or deadlocked session; override with CONDUCT_SESSION_TIMEOUT (seconds) for an exceptional unit.
SESSION_TIMEOUT="${CONDUCT_SESSION_TIMEOUT:-2400}"
# A backgrounded job a session abandoned gets this long to finish on its own before it is killed —
# it may be a legitimate sweep mid-flight, and killing mid-`git` is worse than waiting (24CONF-P9).
ORPHAN_GRACE="${CONDUCT_ORPHAN_GRACE:-600}"

# ONE DRIVER AT A TIME. Two overlapping drivers race each other's sessions on the same git tree —
# and this driver has been launched several times in a day. mkdir is atomic; a lock whose recorded
# pid is no longer alive is stale (a hard kill) and is reclaimed rather than blocking forever.
LOCK="${CDIR}/.driver.lock"
if [ -d "${LOCK}" ]; then
    _lpid=$(cat "${LOCK}/pid" 2>/dev/null)
    if [ -n "${_lpid}" ] && kill -0 "${_lpid}" 2>/dev/null; then
        printf 'CONDUCT: another driver (pid %s) holds %s — refusing to run two at once\n' "${_lpid}" "${LOCK}"
        exit 2
    fi
    rm -rf -- "${LOCK}"
fi
mkdir -p -- "${CDIR}" && mkdir -- "${LOCK}" || { printf 'CONDUCT: could not take %s\n' "${LOCK}"; exit 2; }
printf '%s' "$$" > "${LOCK}/pid"
trap 'rm -rf -- "${LOCK}" 2>/dev/null' EXIT

while [ $# -gt 0 ]; do
    case "$1" in
    --arcs) ARCS="$2"; shift 2 ;;
    --prove-every) PROVE_EVERY="$2"; shift 2 ;;
    --audit-every) AUDIT_EVERY="$2"; shift 2 ;;
    --review-slots) REVIEW_SLOTS="$2"; shift 2 ;;
    --dry-run) DRY=1; shift ;;
    -h | --help)
        printf 'usage: sh conduct.sh --arcs N [--prove-every P] [--audit-every K] [--review-slots S] [--dry-run]\n'
        exit 0 ;;
    *) printf 'CONDUCT: unknown argument `%s`\n' "$1"; exit 2 ;;
    esac
done
[ "${ARCS}" -ge 1 ] 2>/dev/null || { printf 'CONDUCT: --arcs N (>=1) is required\n'; exit 2; }
case "${REVIEW_SLOTS}" in 1 | 2) ;; *) printf 'CONDUCT: --review-slots must be 1 or 2\n'; exit 2 ;; esac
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

# kill_group <pgid>: signal every process in a session's group AND every descendant of its leader —
# never while a `git` child is mid-command (24CONF-P9: a SIGKILL inside `git commit` leaves
# .git/index.lock or a half-written object, which is worse than a late kill). TERM, then KILL.
kill_group() {
    _victims=$( { pgrep -g "$1" 2>/dev/null; tree_pids "$1"; } | sort -u | tr '\n' ' ')
    [ -z "${_victims}" ] && return 0
    _gitwaited=0
    while [ "${_gitwaited}" -lt 30 ] && ps -o comm= -p ${_victims} 2>/dev/null | grep -q '^git$'; do
        sleep 2; _gitwaited=$((_gitwaited + 2))
    done
    for _p in ${_victims}; do kill -TERM "${_p}" 2>/dev/null; done
    sleep 3
    for _p in ${_victims}; do kill -KILL "${_p}" 2>/dev/null; done
}

# spawn <role> <prompt-file> [slot-brief]: one fresh headless session. The prompt is the role file plus
# the addendum; the session orients itself from the tree exactly as the attended method always did.
# A slot brief, when given and present, is appended LAST: it says which of an arc's sessions this one
# is. The role — and so every rail keyed on CONDUCTOR_ROLE — is unchanged by it.
spawn() {
    role="$1"; pfile="$2"; slot="${3:-}"
    label="${role}"
    [ -n "${slot}" ] && [ -f "${slot}" ] && label="${role} (slot 2)"
    ts=$(date +%H%M%S)
    log="${CDIR}/logs/$(date +%Y%m%d)-${ts}-${role}.log"
    before=$(git rev-parse HEAD)
    if [ "${DRY}" -eq 1 ]; then
        printf 'CONDUCT[dry]: would spawn %s (%s)\n' "${label}" "${pfile}"
        return 0
    fi
    # The prompt goes over STDIN, not argv: as an argument it sat in full in `ps` output, was bound by
    # ARG_MAX, and left stdin open so claude stalled 3s waiting on it. Backgrounded under set -m, so
    # the session owns its process group and any job it abandons stays findable by that group id.
    prompt=$(mktemp) || return 2
    { cat -- "${pfile}"; printf '\n\n'; cat -- "${CDIR}/ADDENDUM.md"
      if [ -n "${slot}" ] && [ -f "${slot}" ]; then printf '\n\n'; cat -- "${slot}"; fi
    } > "${prompt}"
    CONDUCTOR=1 CONDUCTOR_ROLE="${role}" claude -p \
        --permission-mode acceptEdits --output-format text < "${prompt}" > "${log}" 2>&1 &
    cpid=$!
    rm -f -- "${prompt}"
    waited=0; lastsize=-1; lastcpu=-1; timedout=0; last_tree=""
    while kill -0 "${cpid}" 2>/dev/null; do
        sleep 15
        waited=$((waited + 15))
        # Snapshot the descendant tree while claude lives: a child that detaches into its own session
        # (setsid) escapes the process group, but it was a descendant at snapshot time, so this pid
        # list catches it after claude exits and it has been reparented to init.
        last_tree=$(tree_pids "${cpid}" 2>/dev/null | grep -v "^${cpid}$" | sort -u)
        size=$(wc -c < "${log}" 2>/dev/null | tr -d ' ')
        cpu=$(tree_cpu "${cpid}")
        # Progress on EITHER axis resets the clock: new log output, OR more than 2 CPU-seconds burned
        # by the tree since last sample (a live sweep burns far more; an idle-wedged tree burns none).
        if [ "${size}" != "${lastsize}" ] || [ "${cpu}" -gt "$((lastcpu + 2))" ]; then
            lastsize="${size}"; lastcpu="${cpu}"; waited=0
        fi
        if [ "${waited}" -ge "${SESSION_TIMEOUT}" ]; then
            timedout=1
            kill_group "${cpid}"
            break
        fi
    done
    wait "${cpid}" 2>/dev/null
    rc=$?
    if [ "${timedout}" -eq 1 ]; then
        rc=124
        printf '\n[CONDUCT: session killed — no log output AND no CPU in its process tree for %ss; treated as failed role]\n' "${SESSION_TIMEOUT}" >> "${log}"
    fi
    # ORPHAN REAP — the fix for the exam-residue churn. Anything still alive in the session's process
    # group after claude exited is a backgrounded job the session abandoned. Left running, it races
    # the NEXT role on the same tree — a stray `just tripwire` temp-committing under a builder —
    # which is how temp-mutants get stranded and why "rc=0" told us nothing. Give it a bounded grace
    # to finish on its own (it may be a legitimate sweep), then kill what remains, never mid-git,
    # and NEVER spawn the next role until this group is empty.
    # survivors <pgid>: pids still alive that belong to the session — its process group (inherited
    # pgid) UNION the last-snapshotted descendants (catches setsid-detached children). One per line.
    survivors() {
        { pgrep -g "$1" 2>/dev/null
          for _p in ${last_tree}; do kill -0 "${_p}" 2>/dev/null && printf '%s\n' "${_p}"; done
        } | grep -v "^$1$" | sort -u
    }
    orphans=0
    _surv=$(survivors "${cpid}")
    if [ -n "${_surv}" ]; then
        orphans=$(printf '%s\n' "${_surv}" | wc -l | tr -d ' ')
        _g=0
        while [ "${_g}" -lt "${ORPHAN_GRACE}" ] && [ -n "$(survivors "${cpid}")" ]; do
            sleep 5; _g=$((_g + 5))
        done
        _surv=$(survivors "${cpid}")
        if [ -n "${_surv}" ]; then
            kill_group "${cpid}"
            for _p in ${_surv}; do kill -TERM "${_p}" 2>/dev/null; done
            sleep 3
            for _p in ${_surv}; do kill -KILL "${_p}" 2>/dev/null; done
            printf '\n[CONDUCT: %s orphaned background process(es) outlived the session — killed after %ss grace]\n' "${orphans}" "${ORPHAN_GRACE}" >> "${log}"
        else
            printf '\n[CONDUCT: %s orphaned background process(es) outlived the session — finished within grace]\n' "${orphans}" >> "${log}"
        fi
    fi
    after=$(git rev-parse HEAD)
    commits="none"
    if [ "${before}" != "${after}" ]; then
        if git merge-base --is-ancestor "${before}" "${after}" 2>/dev/null; then
            commits=$(git log --oneline "${before}..${after}" | tr '\n' ';' | cut -c1-160)
        else
            # HEAD is not a descendant of where we started: a reset/rewind. gates/D0 does this
            # legitimately MID-sweep, but a session ENDING here means work was discarded. Say so
            # loudly — "none" would read as nothing happened.
            commits="HEAD MOVED BACKWARD $(printf '%s' "${before}" | cut -c1-9)->$(printf '%s' "${after}" | cut -c1-9) (work discarded?)"
        fi
    fi
    # 24CONF-P9: surface a stranded uncommitted batch in the digest itself — the generated digest
    # is the trustworthy witness precisely because no lane narrates it. The driver's OWN digest file
    # is modified every row and is excluded, so [dirty] means a lane left something behind.
    dirty=$(git status --porcelain 2>/dev/null | grep -v 'DIGEST-' | wc -l | tr -d ' ')
    [ "${dirty}" != "0" ] && commits="${commits} [dirty:${dirty}]"
    [ "${orphans}" != "0" ] && commits="${commits} [orphans:${orphans}]"
    printf '| %s | %s | %s | %s | %s |\n' "$(date +%H:%M)" "${arc:-0}" "${label}" "${rc}" "${commits}" >> "${DIGEST}"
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
    r1b=${r1}
    if [ "${REVIEW_SLOTS}" -ge 2 ] && [ -f "${CDIR}/ARC-SLOT-2.md" ]; then
        spawn reviewer PROMPT-REVIEW.md "${CDIR}/ARC-SLOT-2.md"; r1b=$?
    fi
    spawn builder PROMPT-BUILD.md; r2=$?
    if [ "${r1}" -ne 0 ] && [ "${r1b}" -ne 0 ] && [ "${r2}" -ne 0 ]; then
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
