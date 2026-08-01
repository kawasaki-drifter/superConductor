#!/usr/bin/env sh
# MUTANT for G-L3.3e ARM 3 (a citation must be an IDENTIFIER — obligation L3.3-5, OPEN-FINDINGS
# 24GROUND-P1). THE SHORT FIX, which is the defect a fix for this finding is most likely to ship:
# `strings.TrimSpace(id) != ""` becomes `id != ""`.
#
# THE DEFECT: a whitespace-only citation is a member of the id space, is in the KnownSet, and is not an
# identifier an operator can follow to a source — one space in a hand-edited corpus, or a trailing newline
# from a text pipeline. With `id != ""` the guard is satisfied, `len(kept)` is 1, the downgrade never fires,
# and the claim ships Measured with a footnote pointing at nothing.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: `id != ""` is what the finding's own row proposes verbatim ("reject ''
# when building the KnownSet"), and the product's own comment at grounding.go:56 exists BECAUSE that reading
# is the tempting one. This mutant is the check that the comment is not the only thing holding the property.
#
# RE-AUTHORED 2026-08-01 at the 24GROUND-P2 review. This mutant USED TO also drop the `strings` import,
# because CitableID was the only user of it and leaving an unused import in is a compile failure — and a
# compile-fail RED certifies nothing. `beae5378` (grounding.CiteLabel / grounding.ResolveCitation) gave the
# file three more uses of `strings`, so the import must now STAY and dropping it is what would break the
# build. The mutant's own rot check caught this and refused to apply, which is the check working: it is
# recorded in REVIEW-24GROUND-P2-24GROUND-P3.md as one of FIVE mutants the landed fix rotted.
# The diff is now ONE line out, one in.
#
# EFFECT: G-L3.3e arm 3 (`a_whitespace_only_citation_is_not_an_identifier_either`) fails on all four
# whitespace ids, while arms 1/2 (the empty string) and the anti-vacuity control still pass -> G-L3.3e RED
# on exactly the arm this mutant names.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "mutant g-l33e-blank-only: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'func CitableID(id string) bool { return strings.TrimSpace(id) != "" }' "${f}")" != "1" ]; then
    echo "mutant g-l33e-blank-only: CitableID is not where this mutant expects it — it has ROTTED against" >&2
    echo "  the source it targets; re-author it" >&2
    exit 1
fi
# The `strings` import stays, and this asserts WHY rather than assuming it: some OTHER function in the file
# must still use the package, or removing CitableID's only use of it leaves an unused import and the tree
# stops compiling. If this ever goes back to being CitableID's sole use, the mutant must drop the import
# again — so the condition is measured here rather than remembered.
if [ "$(grep -c 'strings\.' "${f}")" -lt "2" ]; then
    echo "mutant g-l33e-blank-only: ${f} no longer uses strings anywhere but CitableID, so the import must" >&2
    echo "  be dropped along with the predicate or the tree will not build — this mutant has ROTTED the" >&2
    echo "  other way; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Qfunc CitableID(id string) bool { return strings.TrimSpace(id) != "" }\E#func CitableID(id string) bool { return id != "" } // MUTANT g-l33e-blank-only: only the EMPTY STRING is not an identifier#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33e-blank-only' "${f}" || { echo "mutant g-l33e-blank-only: marker absent" >&2; exit 1; }
if grep -qF 'strings.TrimSpace(id)' "${f}"; then
    echo "mutant g-l33e-blank-only: the whitespace test is still there — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'func CitableID(id string) bool { return id != "" }' "${f}")" != "1" ]; then
    echo "mutant g-l33e-blank-only: the short predicate was not installed exactly once" >&2
    exit 1
fi

# Over-application: `Citable` must still consult BOTH halves and the KnownSet builder must still drop an
# uncitable chunk — otherwise this mutant would red arms 1 and 2 as well and would no longer isolate the
# whitespace arm from the empty-string arm.
if ! grep -qF 'func Citable(id string, known KnownSet) bool { return CitableID(id) && known[id] }' "${f}"; then
    echo "mutant g-l33e-blank-only: over-applied — Citable itself was disturbed" >&2
    exit 1
fi
# RE-ANCHORED 2026-07-30 at the 24CITE-P1 acceptance, and the class is worth naming because this project
# keeps choosing the direction that breaks it. This guard used to read
# `grep -qF 'if !grounding.CitableID(c.ID) {' cmd/scd/verbs.go`. The call did not go away — it MOVED, into
# `services/guard.CorpusChunkForContext`, which is the one home gates/verb-cite/CONTRACT.md §2 froze the
# rule into, and the guard then ACCUSED THE BUILDER OF DISTURBING A CALL IT STILL MAKES. AN
# OVER-APPLICATION GUARD THAT PINS A CALL SITE CANNOT SURVIVE THE RULE MOVING TO ONE HOME. So it is pinned
# on the PROPERTY instead: the product still consults the rule, wherever the product decided it lives. What
# guarantees this mutant did not disturb that site is not this line — it is the two-line diff and the
# product-tree scope check below, which are location-independent by construction.
if ! grep -rqF 'grounding.CitableID(' --include='*.go' api services cmd; then
    echo "mutant g-l33e-blank-only: over-applied — NOTHING in the product consults the citation rule any" >&2
    echo "  more, so a RED here would be about the rule's absence and not about its predicate" >&2
    exit 1
fi

# GUARD THE DIFF: exactly the predicate, in one file, and NOTHING in any other.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-l33e-blank-only: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the predicate (-1/+1):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
# Scoped to the PRODUCT trees, not to the whole worktree: a root-level document that some other process left
# dirty is not this mutant over-applying, and a guard that cannot tell those apart accuses the wrong party
# (measured — AUDIT-LOG.md, dirty from an out-of-loop pass, failed this check on its first run).
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "mutant g-l33e-blank-only: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi

if ! buildout=$(go build ./api/grounding/ ./services/agent/ ./cmd/scd/ 2>&1); then
    echo "mutant g-l33e-blank-only: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-l33e-blank-only applied: a whitespace-only citation is an identifier again"
