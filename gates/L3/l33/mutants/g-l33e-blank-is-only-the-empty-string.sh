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
# RE-AUTHORED THREE TIMES, and the third time it went back to the shape the first time had. That history is
# the interesting part of this file, because the mutation did not change: the PRODUCT's defence-in-depth did,
# twice, in opposite directions.
#
# (1) 2026-08-01, at the 24GROUND-P2 review. The original also dropped the `strings` import, because
#     CitableID was the only user of it and an unused import is a compile failure — and a compile-fail RED
#     certifies nothing. `beae5378` gave the file three more uses of `strings`, so the import had to STAY.
#     The mutant's own rot check caught that and refused to apply: the check working.
#
# (2) 2026-08-01, same review. THE ONE-LINE MUTATION THEN APPLIED CLEANLY AND RED NOTHING — measured,
#     `--apply-all gates/L3/l33`: *"GREEN (gate STAYED GREEN under this mutant)"*. `beae5378`'s
#     `ResolveCitation` opened with `id := strings.TrimSpace(cite)` BEFORE it asked `Citable`, so a
#     whitespace-only citation was already the empty string by the time `CitableID` saw it and weakening
#     `CitableID` alone changed no outcome the gate observes. The mutation was widened to BOTH normalisation
#     sites — the property's real perimeter at that commit.
#
# (3) 2026-08-01, at the 24GROUND-P3 acceptance, and this is why the file is back to one line.
#     `d7d712a6` DELETED that second defence: the unconditional leading `TrimSpace` is gone, replaced by a
#     candidate SET whose FIRST member is the citation VERBATIM (`consider(cite)`), precisely so that a
#     cited id which is itself admitted is asked about rather than answered with its trimmed neighbour
#     (24GROUND-P3's whitespace half). That is the right fix and it is not a weakening — but it means the
#     whitespace citation now reaches `Citable` UNMODIFIED, so `CitableID` is once again the only thing
#     standing between `known[" "]` and a Measured claim footnoted to a space.
#
#     THE PERIMETER MOVED BACK, so the mutation moves back with it: one line, and it is measured RED rather
#     than argued (`--apply-all`, recorded in REVIEW-24GROUND-P3-accept.md). The law this file keeps
#     re-learning: a mutant's perimeter is a property of the CODE AT THIS COMMIT, never of the mutation's
#     history. A fix that removes a redundant defence RESTORES a single-site mutant, exactly as the fix that
#     added one destroyed it.
#
#     THE RESIDUAL FROM (2) IS UNCHANGED AND STILL UNGATED, restated because it did not go away when the
#     mutation narrowed: weakening `CitableID` is ALSO a real defect one layer out —
#     `guard.CorpusChunkForContext` admits a whitespace-only chunk id, so `known[" "]` is set and a
#     whitespace label is offered to the model as an invitation to cite — and NO GATE IN THE TREE OBSERVES
#     THAT. The obligation was frozen on the class decision (L3.3-5, "the class decision is what must hold
#     alone") and the id space was named as a residual then. Recorded in
#     REVIEW-24GROUND-P2-24GROUND-P3.md and carried forward.
#
# The diff is ONE line out, one in.
#
# EFFECT: G-L3.3e arm 3 (`a_whitespace_only_citation_is_not_an_identifier_either`) fails on all four
# whitespace ids, while arms 1/2 (the empty string) and the anti-vacuity control still pass -> G-L3.3e RED
# on exactly the arm this mutant names. G-L3.3f and G-L3.3g are untouched: the label path is unchanged and
# neither of their fixtures contains a blank-ish id.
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

# THE PERIMETER CHECK, and it is the reason this mutant is one line again rather than two — see (3) in the
# header. The mutation is a NO-OP unless the citation reaches `Citable` UNNORMALISED. If a future round
# re-introduces an unconditional normalisation ahead of the membership test, `CitableID`'s weakening is
# masked again and this mutant must widen again. So the condition is ASSERTED here rather than assumed: it
# fails loudly instead of silently certifying nothing.
#
# RE-DERIVED 2026-08-02 (REVIEW r57), and this is the one of the six repairs where re-pointing the grep
# would have been WRONG rather than merely lazy. It used to rest on a single line — `consider(cite)`, the
# verbatim candidate — because at that time the enumeration and the membership test were the same loop, so
# one anchor carried both halves of the perimeter. `24GROUND-P5` SPLIT THEM: `citationForms` now enumerates
# and `resolutionCandidates` now tests, in two functions. The perimeter is therefore two facts that must
# JOIN, and it is stated as two:
#   (a) the citation VERBATIM is one of the enumerated forms — now the slice SEED, not a call; and
#   (b) the membership test ranges over exactly those forms and filters each through `Citable`.
# A guard that asserted only (a) would pass over a `resolutionCandidates` that had stopped consulting
# `citationForms` at all, and this mutant would then certify nothing while reporting that it applied.
if [ "$(grep -cF '	forms := []string{cite}' "${f}")" != "1" ]; then
    echo "mutant g-l33e-blank-only: the citation VERBATIM is no longer one of the enumerated forms, so it" >&2
    echo "  may never reach Citable unnormalised and this one-line mutation may be a NO-OP." >&2
    echo "  Re-derive the property's perimeter and re-author (see header (2) and (3))." >&2
    exit 1
fi
if [ "$(grep -cF '	for _, candidate := range citationForms(cite) {' "${f}")" != "1" ]; then
    echo "mutant g-l33e-blank-only: the membership test no longer ranges over citationForms, so the" >&2
    echo "  enumerated verbatim form is not evidence that Citable is asked about it — the perimeter's two" >&2
    echo "  halves no longer JOIN. Re-derive and re-author." >&2
    exit 1
fi
if [ "$(grep -cF '		if !Citable(candidate, known) {' "${f}")" != "1" ]; then
    echo "mutant g-l33e-blank-only: the enumerated forms are no longer filtered through Citable, so" >&2
    echo "  weakening CitableID would not change what resolves; re-derive and re-author." >&2
    exit 1
fi
if grep -qE '^	id := strings\.TrimSpace\(cite\)' "${f}"; then
    echo "mutant g-l33e-blank-only: an unconditional normalisation has returned to the front of the" >&2
    echo "  resolver — the perimeter is two sites again; re-author (header (2))" >&2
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
# The LABEL path must survive, or G-L3.3f/g red too and the RED stops localising to the whitespace arm.
# Anchored on the acceptance of the label form as a PROPERTY of resolutionCandidates rather than on the
# unwrap's internals, which is where the previous version of this line rotted (it copied the inline slice
# expression that `d7d712a6` moved into unwrapCiteLabel).
if ! grep -qF 'if inner, wrapped := unwrapCiteLabel(trimmed); wrapped {' "${f}"; then
    echo "mutant g-l33e-blank-only: over-applied — the label form is no longer accepted, so G-L3.3g would" >&2
    echo "  red as well and this mutant would stop isolating the whitespace arm" >&2
    exit 1
fi
# RE-ANCHORED 2026-07-30 at the 24CITE-P1 acceptance, and the class is worth naming because this project
# keeps choosing the direction that breaks it. This guard used to read
# `grep -qF 'if !grounding.CitableID(c.ID) {' cmd/scd/verbs.go`. The call did not go away — it MOVED, into
# `services/guard.CorpusChunkForContext`, which is the one home gates/verb-cite/CONTRACT.md §2 froze the
# rule into, and the guard then ACCUSED THE BUILDER OF DISTURBING A CALL IT STILL MAKES. AN
# OVER-APPLICATION GUARD THAT PINS A CALL SITE CANNOT SURVIVE THE RULE MOVING TO ONE HOME. So it is pinned
# on the PROPERTY instead: the product still consults the rule, wherever the product decided it lives. What
# guarantees this mutant did not disturb that site is not this line — it is the one-line diff and the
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
