#!/usr/bin/env sh
# MUTANT (G0.2h, `untracked-exotic-code` arm) — the code half greps git's RENDERING, `??` included.
# The cheapest fix to the defect above, and it is still wrong.
#
# THIS IS THE MUTANT THAT MAKES G0.2h WORTH HAVING. g02h-code-half-ignores-untracked.sh proves the
# guard sees unstaged work; a maintainer who reds it will reach for the one-token repair — widen the
# old regex from `^\s*[AM] +…` to `^\s*(\?\?|[AM]) +…` — and every `??` arm goes green again. This
# mutant IS that repair, and the exotic arm is what catches it: git ESCAPES a non-ASCII path in the
# porcelain rendering, so `core/café.go` renders `?? "core/caf\303\251.go"` and the widened matcher
# is silent over it. Same class, one layer down. The rule has to enumerate the PATH SET — which is
# what `-z` and `xargs -0` are for, and what the gates/ half was already fixed to do.
#
# A REAL BUG SOMEONE COULD SHIP: it is the fix that would be written in five minutes by someone who
# read only the first mutant's failure message, and it passes the arm that mutant names.
#
# WHY THE FIXTURE ALREADY DISCRIMINATES, MEASURED 2026-08-01 rather than assumed. `git status
# --porcelain` COLLAPSES a wholly-untracked directory to one record naming the DIRECTORY, and a
# collapsed `?? core/` matches the widened regex — which would make this mutant VACUOUS. It is not,
# because scratchRepoTrackingGates commits core/keep.go, so core/ is not wholly untracked and the
# records are per-file:  ?? "core/caf\303\251.go"  and  ?? core/leak.go. Measured both ways in a
# scratch repository before this mutant was written. (The collapse itself is live and unfixed — see
# H-r35-1 — but it is not what this arm rides on.)
#
# IT MUST NOT RED THE OTHER ARMS. staged-code renders `A  core/leak.go` and untracked-code renders
# `?? core/leak.go`; both match the widened regex, so both stay GREEN. That is the whole point: a
# red here means "the rendering was believed" and nothing else.
#
# Verified against CODE: the code half's path-set comparison, exactly one occurrence. Read from
# here-documents, NOT from `$( … )`: bash 3.2 (this platform's /bin/sh) MIS-PARSES an unquoted `case`
# pattern's `)` inside a command substitution, and `sh -n` is green over it because the body is not
# parsed until it executes. Measured this round, on this repository's own runner.
set -eu

f=scripts/check-gates-protected.sh

before="$(cat <<'MUTANT_BEFORE'
  code_hit="$(emit_paths | xargs -0 sh -c '
    n="$1"; shift
    for rec in "$@"; do
      if [ "${n}" = 3 ]; then p="${rec#???}"; else p="${rec}"; fi
      case "${p}" in
        core/*|services/*|api/*|cmd/*|ingestion/*) printf "%s\n" "${p}" ;;
      esac
    done
  ' _ "${strip}")"
MUTANT_BEFORE
)"

after="$(cat <<'MUTANT_AFTER'
  # MUTANT g02h-code-half-matches-a-rendering
  code_hit="$(git status --porcelain 2>/dev/null | grep -E '^[[:space:]]*(\?\?|[AM]) +(core/|services/|api/|cmd/|ingestion/)' || true)"
MUTANT_AFTER
)"

# Counted on ONE unique line, not on "${before}": `grep -F` with a multi-line pattern treats every
# line as a SEPARATE pattern, so counting the block would count each of its lines independently and
# report a number that means nothing. The whole block is verified by the post-checks instead.
n="$(grep -cF 'code_hit="$(emit_paths | xargs -0 sh -c ' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g02h-code-half-matches-a-rendering: expected exactly 1 path-set comparison in the code half," >&2
    echo "                                    found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF 'code_hit="$(emit_paths | xargs -0 sh -c ' "${f}"; then
    echo "g02h-code-half-matches-a-rendering: the path-set comparison survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g02h-code-half-matches-a-rendering' "${f}"; then
    echo "g02h-code-half-matches-a-rendering: the rendering grep is not present — mutation did not apply" >&2
    exit 1
fi
# The gates/ half must be untouched: this mutant is about the code half alone, and a mutation that
# also disarmed the gates/ rule would red G0.2h for a reason that has nothing to do with 24EXAM-P2.
if ! grep -qF 'gates_hit="$(emit_paths | xargs -0 sh -c ' "${f}"; then
    echo "g02h-code-half-matches-a-rendering: the gates/ half was damaged — re-author this mutant." >&2
    exit 1
fi
exit 0
