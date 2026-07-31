#!/usr/bin/env sh
# MUTANT for G-STOREq, CLAUSE 1 + CLAUSE 2 — THE QUESTION IS ASKED AND THE ANSWER IS OFF BY ONE.
# OPEN-FINDINGS 24SEC-8 (MED, prover pass 61), gates/STORE/CONTRACT.md.
#
# WHY THIS ONE EXISTS BESIDE gstoreq-the-second-name-question-is-not-asked. That mutant removes the CALL;
# this one leaves the call, the descriptor, the platform seam and the refusal text all standing and
# perturbs only the COMPARISON. A gate that only observed the call would certify a fix whose test is
# `names > 2`, and the difference between the two is the whole property: one name is the appliance's own
# derivation, two is a second name on the bytes. N separately-perturbable clauses need N mutants
# (24SEC-3s two-mutant reasoning, and reviewer r26).
#
# THE DEFECT: `names > 1` becomes `names > 2`.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, and this is the reason it is not theatre: st_nlink counts DIRECTORY
# ENTRIES, and the off-by-one that produces this is a plausible reading of the artefact rather than a typo
# — *"the file has its own name, so a second entry means the count reaches 2, so refuse above 2"*. It is
# the same arithmetic slip as counting a directory link count from 2 rather than 1. Every comment in the
# file survives it, `just lint` is silent about it, and the refusal it does not issue is invisible.
#
# WHAT IT COSTS: exactly what 24SEC-8 costs. One extra hard link at the appliance-derived manifest path is
# under the threshold, so Available==TRUE, Resolve returns the OUT-OF-ROOT file own sha256 as the
# artefact IDENTITY, Open hands back its bytes through the seam router.NewVerifying is wired with, and
# VerifyArtefact==NIL — plus the exact-size and first-byte oracles beside them. It is not a narrower defect
# than the deleted call; it is the SAME defect reached by an arithmetic slip instead of a revert.
#
# WHAT IT MUST NOT RED: G-STOREq CROSS-CRITERION half (the operator loadout is still admitted; this mutant
# only ADMITS more, so a refusal-side half cannot be what reds), G-STOREo, G-STOREn, G-STOREp, G-STOREi,
# gates/bounded-read.
#
# ITS POST-CONDITION IS SITE-SCOPED (H-r29-4): `names > 1` is compared inside refuseASecondName and nowhere
# else today, but a whole-file claim about an arithmetic idiom is the exact shape that rotted
# gstoren-the-entry-kind-question-is-narrowed one round ago, so the check below reads that function alone.
set -eu

r="core/artefact/read.go"
[ -f "${r}" ] || { echo "mutant gstoreq-off-by-one: ${r} missing" >&2; exit 1; }

# --- Anchor: the enclosing function, then the comparison, INSIDE it ------------------------------------
if [ "$(grep -cxF 'func refuseASecondName(fi os.FileInfo, path string) error {' "${r}")" != "1" ]; then
    echo "mutant gstoreq-off-by-one: refuseASecondName is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -cxF '	if names > 1 {')" != "1" ]; then
    echo "mutant gstoreq-off-by-one: the sole-name comparison is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
# The count must still come from the DESCRIPTOR, or this mutant is perturbing a different fix than the one
# that shipped (the builder priced an os.Lstat(path) shape and rejected it as check-then-use — 24SEC-11).
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'hardLinkCount(fi)')" != "1" ]; then
    echo "mutant gstoreq-off-by-one: the count no longer comes from the FileInfo the open paid for —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's|\Q	if names > 1 {\E|\tif names > 2 { // MUTANT gstoreq-off-by-one: a second directory entry is under the threshold|' "${r}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# refuseASecondName keeps its entire 50-line doc comment, including *"a target that already had three names
# would make this read 4"* — a sentence that is now arithmetic about a threshold the function does not use
# — and the refusal string still says *"reachable by ANOTHER NAME"* while admitting exactly that. Nothing
# below reads prose.
grep -qF 'MUTANT gstoreq-off-by-one' "${r}" || {
    echo "mutant gstoreq-off-by-one: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'if names > 2 {')" != "1" ]; then
    echo "mutant gstoreq-off-by-one: the loosened comparison was not installed exactly once in" >&2
    echo "  refuseASecondName — the mutation did not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'if names > 1 {')" != "0" ]; then
    echo "mutant gstoreq-off-by-one: the original comparison survives — the mutation did not land" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE CALL SURVIVES, at the site, and it is the OTHER mutant that removes it. Without this check a RED
#     here could be that mutant reached by a different route, and the two would certify one clause twice.
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'refuseASecondName(fi, path)')" != "1" ]; then
    echo "mutant gstoreq-off-by-one: over-applied — the call site was disturbed; this mutant leaves the" >&2
    echo "  question asked and perturbs only the answer" >&2
    exit 1
fi
# (b) THE FAIL-SAFE BRANCH SURVIVES. *I could not establish it* is never *it is fine* — a mutant that also
#     flipped that would be perturbing two decisions and attributing the RED to whichever it reached first.
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'if !ok {')" != "1" ]; then
    echo "mutant gstoreq-off-by-one: over-applied — the could-not-establish refusal was disturbed" >&2
    exit 1
fi
# (c) THE REFUSAL STILL NAMES NO NUMBER. gstoreq-the-refusal-names-the-count owns that clause; if this
#     mutant also disclosed the count, a RED could be either.
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'path, names)')" != "0" ]; then
    echo "mutant gstoreq-off-by-one: over-applied — the refusal now carries the count as well" >&2
    exit 1
fi
# (d) THE NO-FOLLOW OPEN AND THE ONE HOME ARE UNTOUCHED — 24SEC-5 stays closed, the bound stays shared.
if ! grep -qxF '	f, fi, err := OpenRegularNoFollow(path)' "${r}"; then
    echo "mutant gstoreq-off-by-one: over-applied — the no-follow open was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if fi.Size() > max {' "${r}"; then
    echo "mutant gstoreq-off-by-one: over-applied — the bound in the one home was disturbed" >&2
    exit 1
fi
# (e) ReadWhole still does not ask, so the cross-criterion half stays green for its own reason.
if [ "$(sed -n '/^func ReadWhole(/,/^}/p' "${r}" | grep -c 'refuseASecondName')" != "0" ]; then
    echo "mutant gstoreq-off-by-one: over-applied — ReadWhole was given the question" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${r}" || true)" ]; then
    echo "mutant gstoreq-off-by-one: the mutation touched files other than ${r}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${r}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant gstoreq-off-by-one: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the comparison:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoreq-off-by-one: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoreq-off-by-one applied: one second name is under the threshold"
