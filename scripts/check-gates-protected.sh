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
#   --code             the working tree again, asking the OTHER half of the same §2 lane rule: does the
#                      path set contain PRODUCTION CODE (24EXAM-P2). See the block below.
#
# Exit 1 iff at least one path in the set is under gates/ (or, in --code, under a code prefix), and the
# offending paths are printed. Exit 0 otherwise. Exit 2 if the question itself was malformed.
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
  echo "usage: check-gates-protected.sh [--code | --staged | --range <before> <after>]" >&2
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
  # --code is the WORKTREE scope with a different question. It is a mode of its own rather than a
  # modifier because worktree is the only scope with a caller: the prover guard. A --staged or
  # --range code mode would be a name with no handler behind it (docs/04 #3).
  --code) strip=3 ;;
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

# --- THE CODE HALF OF THE SAME RULE (OPEN-FINDINGS.md 24EXAM-P2) -----------------------------------
#
# docs/03-METHOD.md §2 gives the prover two prohibitions, not one: it may not write gates/, and it may
# not write CODE. drive.sh had the two halves eleven lines apart, and the round that fixed the first
# left the second asking `^\s*[AM] +(core/|services/|api/|cmd/|ingestion/)` — the exact question that
# same round had just proved wrong, blind twice over: to git's rendering, and to `??`. MEASURED at
# 4be26bf8: an unstaged core/probe/leak.go and the guard is SILENT; the next `git add -A` lands it as
# somebody else's work, and `git add -A` in this project is not hypothetical.
#
# So it asks the PATH SET, over the same NUL record stream, one prefix comparison per path.
#
# THIS SITS BESIDE THE gates/ BLOCK BELOW AND NOT INSIDE IT, on purpose and at a cost. Folding the two
# questions into one matcher would have to rewrite the `gates/*)` case arm and the xargs call around
# it — and those are the anchors of g02d-drop-the-anchor and g02d-compare-the-rendering, whose splice
# is terminated by that call's own last line. Replacing a mutated line makes its mutant VACUOUS,
# silently; guarding BESIDE it does not. What IS shared is emit_paths, so the -z record stream still
# has exactly one implementation.
#
# WHAT IT DELIBERATELY DOES NOT CLAIM: that the five prefixes are the right set. They are drive.sh's,
# carried over unchanged, so this is a fix to HOW the question is asked and not a quiet re-scoping of
# WHICH question. The idle classifier's wider list is a different question and is left where it is
# (H-24EXAM-3).
if [ "${mode}" = --code ]; then
  code_hit="$(emit_paths | xargs -0 sh -c '
    n="$1"; shift
    for rec in "$@"; do
      if [ "${n}" = 3 ]; then p="${rec#???}"; else p="${rec}"; fi
      case "${p}" in
        core/*|services/*|api/*|cmd/*|ingestion/*) case "${rec}" in "?? "*) : ;; *) printf "%s\n" "${p}" ;; esac ;; # MUTANT g02h-code-half-ignores-untracked
      esac
    done
  ' _ "${strip}")"

  if [ -n "${code_hit}" ]; then
    echo "REJECTED: this path set contains PRODUCTION CODE — the prover may only write findings"
    echo "(docs/03-METHOD.md §2). Offending paths:"
    printf '%s\n' "${code_hit}" | sed 's/^/  /'
    exit 1
  fi
  exit 0
fi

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
