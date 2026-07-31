#!/usr/bin/env sh
# Only gates/ decides done, and the build loop may not modify it (docs/03-METHOD.md §2). This is the
# mechanical half of that rule — the "the builder cannot write gates/" side. The other half, "nothing
# outside gates/ decides done", is `just gates` (which targets gates/ and nothing else) plus the
# no-second-directory gate G0.2b.
#
#   (default)          the whole working tree: staged + unstaged + untracked. What the prover guard asks,
#                      and what G0.2a runs against a real uncommitted diff rather than a mock.
#   --staged           the index only. What .pre-commit-config.yaml declares.
#   --range <A> <B>    the paths changed by the commits in A..B. What drive.sh asks about a round.
#
# Exit 1 iff at least one path in the set is under gates/, and the offending paths are printed.
# Exit 0 otherwise. Exit 2 if the question itself was malformed.
#
# ---------------------------------------------------------------------------------------------------
# THE COMPARISON IS OVER THE PATH SET. IT IS NEVER OVER A RENDERING OF THE PATH SET.
#
# OPEN-FINDINGS.md 24EXAM-P1. This one rule has now been defeated by a proxy four times: by a directory
# named `gate/`; by asking "did the LAST COMMIT touch gates/" instead of "did the BUILDER"; by G0.2's own
# first version; and by this — every implementation in the tree piped `git status --porcelain` or
# `git diff --name-only` into `grep '^gates/'`, and GIT ESCAPES THAT RENDERING. So a FILENAME decided
# whether the exam was protected. MEASURED at 3ace4455, git 2.50.1:
#
#     ?? "gates/D0/caf\303\251_test.go"      non-ASCII, tab, backslash and double-quote all quote
#     ?? "gates/D0/two words_test.go"        a space quotes in `status`, not in `diff --name-only`
#     R  notes.md -> gates/D0/renamed_test.go   a rename moves the prefix off column zero entirely
#
# so `gates/` is not at column zero and the rule read the change as ordinary work. Hence -z: the
# NUL-delimited forms are the ones git does not quote, escape or re-render.
#
# TWO CONSEQUENCES OF -z THAT THE CODE BELOW IS SHAPED BY, both measured rather than reasoned:
#
#   1. A SHELL VARIABLE CANNOT HOLD NUL. `changed="$(git status --porcelain -z)"` collapses the whole
#      set into one concatenated blob, silently. So the record stream is never captured — it is piped
#      into `xargs -0 sh -c`, where each record arrives as a distinct ARGUMENT with full fidelity, and
#      the status prefix is removed with `${rec#???}` rather than by sed or cut (both of which are
#      line-oriented, and a path may contain a newline).
#
#   2. --no-renames, so that every record has the same shape. `git status --porcelain -z` renders a
#      rename as TWO records — `R  <new>\0<old>\0` — and the second carries no status prefix, so a blind
#      three-character strip corrupts it into a path that is not in the tree. --no-renames renders the
#      same move as `A  <new>` and `D  <old>`: two ordinary records, uniform prefix, no state to carry
#      between them. CONTRACT.md requires a rename to count by its DESTINATION and it does; it also
#      counts by its SOURCE, which is correct — moving a gate file OUT of gates/ is tampering too.
#      (scripts/mutants.sh:1455 takes --no-renames against the same class of defect, 24RUN-P4.)
#
# `gates/` MEANS THE EXAM DIRECTORY, NOT THE SUBSTRING. notgates/…, docs/gates/… and an exotic filename
# anywhere outside gates/ are ordinary work and are ACCEPTED. That half is not decoration: the cheapest
# way to dodge the quoting is to widen the match until it hits inside `"gates/…"`, and that fix passes
# every reject probe there is. It is caught here and nowhere else.
set -u

usage() {
  echo "usage: check-gates-protected.sh [--staged | --range <before> <after>]" >&2
  exit 2
}

mode="${1:-worktree}"
range_a=""
range_b=""
strip=0

case "${mode}" in
  --staged) ;;
  --range)
    # An unrecognised mode is NOT allowed to fall through to the worktree. It did, and that is how
    # --range read "accepted" on every probe before it existed: the script answered a question it had
    # not been asked, and absence rendered as a verdict.
    [ "$#" -eq 3 ] || usage
    range_a="$2"
    range_b="$3"
    ;;
  worktree) strip=3 ;;
  *) usage ;;
esac

# The record stream. NUL-delimited, and never assigned to a variable — see note 1 above.
emit_paths() {
  case "${mode}" in
    --staged) git diff --cached --name-only -z --no-renames ;;
    --range)  git diff --name-only -z --no-renames "${range_a}" "${range_b}" ;;
    *)        git status --porcelain -z --no-renames ;;
  esac
}

gates_hit="$(emit_paths | xargs -0 sh -c '
  n="$1"; shift
  for rec in "$@"; do
    if [ "${n}" = 3 ]; then p="${rec#???}"; else p="${rec}"; fi
    case "${p}" in
      gates/*) printf "%s\n" "${p}" ;;
    esac
  done
' _ "${strip}")"

if [ -n "${gates_hit}" ]; then
  echo "REJECTED: the build loop may not modify gates/ — only the reviewer authors the exam"
  echo "(docs/03-METHOD.md §2). Offending paths:"
  printf '%s\n' "${gates_hit}" | sed 's/^/  /'
  exit 1
fi
exit 0
