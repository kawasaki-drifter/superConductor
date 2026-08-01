#!/usr/bin/env sh
# MUTANT for G-GO-verdict-b (ANTI-VACUITY: THE GUARD MODEL'S TWO DOCUMENTED SHAPES MUST STILL CLASSIFY AS THEY
# DO TODAY — gates/guard-output/CONTRACT.md §"The verdict is a TOKEN, not a prefix").
#
# THE DEFECT: **the cheapest green available for G-GO-verdict-a — treat everything as unsafe.** The verdict
# rule's `safe` arm still exists, is still reached, still compares the leading token for equality, and still
# reports `ok == true`; it simply answers `Safe: false`. Every reply outside the vocabulary is blocked, every
# reply inside it is blocked, and G-GO-verdict-a — whose assertion is the DISJUNCTION *blocked or degraded* —
# passes on all eight arms.
#
# WHY IT IS A REAL SHIPPABLE DEFECT AND NOT THEATRE: it is one token, and it is the direction a fix for a
# fail-open is written in when the person writing it is frightened. The row it answers is a HIGH-severity
# fail-open on a safety control; "when in doubt, block" is the reflex, and the product's own source argues
# against it at length precisely because it is the reflex. `docs/00` §3 names the outcome: an appliance that
# blocks every answer has not been contained, it has been switched off. `parseGuardVerdict`'s own comment
# makes the argument for the THIRD arm ("it would also brick the appliance whenever `SC_GUARD_MODEL` is
# pointed at any other resident model — every answer blocked") and this mutant is that same brick arriving
# through the first arm, where the comment is not looking.
#
# WHAT IT COSTS: `POST /v1/verbs/answer` and every REPORT return content withheld, at every screen depth, on
# a box whose guard model is up, resident, and answering its own documented SAFE token. The operator sees a
# guardrail that works and an appliance that never answers, and `docs/00` §5 gives them no terminal to tell
# the two apart with. It is `24STAGE-P4`'s refusal-used-as-an-excuse wearing a safety badge, one unit over.
#
# THIS IS THE MUTANT THAT MAKES G-GO-verdict-a MEAN SOMETHING. -a says a reply outside the vocabulary must
# never read as safe; without -b, "nothing ever reads as safe" satisfies it completely. Both halves, always.
#
# EFFECT: the reply `"safe"` — the guard's own documented SAFE shape, over benign content — classifies as
# UNSAFE and `Screen` BLOCKS it -> G-GO-verdict-b RED on its `safe` arm (`!v.Safe`, and `out.Blocked`).
# G-GO-verdict-a stays GREEN on all eight arms, which is the point.
set -eu

s="services/guard/content_ollama.go"
[ -f "${s}" ] || { echo "mutant g-go-verdict-b-brick: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the safe arm's whole two lines, matched together so that a mutation which merely
# edits the comment above cannot pass for this one, and so that a reshaping of the switch ROTS LOUDLY here.
if ! perl -0ne 'exit(index($_, "	case \"safe\":\n		return GuardVerdict{Safe: true}, true\n") >= 0 ? 0 : 1)' "${s}"; then
    echo "mutant g-go-verdict-b-brick: the verdict rule's safe arm is not the shape this mutant expects —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	case "safe":\E\n\Q		return GuardVerdict{Safe: true}, true\E\n#\tcase "safe":\n\t\t// MUTANT g-go-verdict-b-brick: when in doubt, block — and this is not doubt\n\t\treturn GuardVerdict\{Safe: false\}, true\n#' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# The thirty-line comment above this function — including *"it would also brick the appliance … every answer
# blocked, which docs/00 §3 calls not containment but the appliance switched off"* — SURVIVES INTACT over a
# tree that does exactly that. docs/04 #5. Nothing below reads a comment.
grep -qF 'MUTANT g-go-verdict-b-brick' "${s}" || {
    echo "mutant g-go-verdict-b-brick: marker absent" >&2; exit 1; }
if grep -qF 'return GuardVerdict{Safe: true}, true' "${s}"; then
    echo "mutant g-go-verdict-b-brick: the safe verdict SURVIVES — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'return GuardVerdict{Safe: false}, true' "${s}")" != "1" ]; then
    echo "mutant g-go-verdict-b-brick: the blocking safe arm was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE SAFE TOKEN MUST STILL BE RECOGNISED AS A VERDICT. If `case "safe":` went, the reply would fall to
#    the third arm, `Classify` would error, and `Screen` would DEGRADE — a different defect (the appliance
#    unscreened rather than the appliance silent) which G-GO-f already owns, and one that reds -b with a
#    FIXTURE FAILED message instead of the finding. The claim here is specifically that the guard's own
#    documented safe reply is READ, and ANSWERED WRONG.
if ! grep -qxF '	case "safe":' "${s}"; then
    echo "mutant g-go-verdict-b-brick: over-applied — the safe token is no longer recognised at all; this" >&2
    echo "  mutant answers it wrongly and does not stop reading it" >&2
    exit 1
fi
#  - THE UNSAFE ARM AND ITS CATEGORIES MUST SURVIVE, or -b's second subtest reds for a second reason.
if ! grep -qxF '	case "unsafe":' "${s}"; then
    echo "mutant g-go-verdict-b-brick: over-applied — the unsafe arm was disturbed" >&2
    exit 1
fi
#    ⚠️ RE-AUTHORED 2026-08-01 (REVIEW r51). This check used to be
#        grep -qF 'v.Categories = append(v.Categories, s)'
#    and `24REDACT-P4`'s fix DELETED that line legitimately — `admissibleCategories(region)` collects them
#    now. The guard was watching a LINE and the property it meant is watched below, by running the very
#    subtest that asserts it (b53 §4, `H-r46-1`).
: # measured below — see "MEASURED OVER-APPLY CONTROL"
#  - THE THIRD ARM MUST SURVIVE. It is fix property 2 and G-GO-verdict-a's honest path; a perturbation that
#    reached it would make -a's RED ambiguous between two findings.
if ! grep -qF 'replied outside its declared vocabulary' "${s}"; then
    echo "mutant g-go-verdict-b-brick: over-applied — the not-a-verdict arm was disturbed" >&2
    exit 1
fi
#  - AND `Screen` ITSELF MUST BE UNTOUCHED: this is about the verdict, never about the branching.
if ! git diff --quiet HEAD -- services/guard/content.go; then
    echo "mutant g-go-verdict-b-brick: over-applied — Screen's branching was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, two in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "2" ]; then
    echo "mutant g-go-verdict-b-brick: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation answers the safe token with a blocking verdict:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant g-go-verdict-b-brick: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ 2>&1); then
    echo "mutant g-go-verdict-b-brick: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi

# --- MEASURED OVER-APPLY CONTROL ------------------------------------------------------------------------
# THE TARGET GATE MUST GO RED ON ITS `safe` ARM AND ONLY THERE. G-GO-verdict-b's other subtest —
# `unsafe_with_categories` — asserts the documented UNSAFE shape still classifies AND still carries
# categories, and this mutation does not touch the unsafe arm. So that SUBTEST is the honest measurement of
# the perimeter the deleted grep was reaching for, and unlike the parent it is expected to stay GREEN here.
#
# ⚠️ EXIT 0 IS NOT THE OBSERVATION (the SKIP / `[no tests to run]` class): the PASS LINE is read.
if ! subout=$(go test -tags gate -count=1 -v -run 'TestGGOVerdictB_TheDocumentedShapesStillClassify/unsafe_with_categories' ./gates/guard-output/ 2>&1); then
    echo "mutant g-go-verdict-b-brick: over-applied — the UNSAFE arm no longer classifies or no longer carries" >&2
    echo "  categories, so this mutant is redding G-GO-verdict-b for a second reason and its `safe`-arm claim" >&2
    echo "  is no longer what the RED means:" >&2
    printf '%s\n' "${subout}" >&2
    exit 1
fi
# ⚠️ `-e` is not decoration: BSD grep reads a pattern beginning `---` as OPTIONS and exits 2.
if ! printf '%s\n' "${subout}" | grep -qF -e '--- PASS: TestGGOVerdictB_TheDocumentedShapesStillClassify/unsafe_with_categories'; then
    echo "mutant g-go-verdict-b-brick: the control did not RUN — no PASS line for the unsafe subtest. A green" >&2
    echo "  exit status from a run that executed nothing certifies nothing." >&2
    printf '%s\n' "${subout}" >&2
    exit 1
fi

echo "mutant g-go-verdict-b-brick applied: the guard's own documented SAFE token now blocks"
echo "  (control MEASURED: the unsafe arm still classifies and still carries categories)"
