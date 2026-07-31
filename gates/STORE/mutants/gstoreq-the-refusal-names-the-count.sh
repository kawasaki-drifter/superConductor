#!/usr/bin/env sh
# MUTANT for G-STOREq, CLAUSE 2 — THE REFUSAL IS CORRECT, FIRES AT THE RIGHT TIME, AND IS ITSELF THE ORACLE.
# OPEN-FINDINGS 24SEC-8 (MED, prover pass 61), gates/STORE/CONTRACT.md, builder hole H-24SEC-8-1.
#
# WHY THIS MUTANT EXISTS, AND IT IS THE ONE THE BUILDER FOUND RATHER THAN THE REVIEWER. Under it, every
# other clause of this gate is satisfied: the question is asked, on the descriptor, before any byte moves,
# with the right threshold; Available is false, Resolve refuses, Open refuses, VerifyArtefact refuses; no
# size and no content of the out-of-root file is disclosed. What the refusal now carries is the LINK COUNT
# — and the count is a fact about the OTHER OBJECT. A target that already had three names makes this read
# 4, and `link(2)` needs no read permission on the source, so the appliance has just reported a property of
# a file the linker could not read. That is the exact class 24SEC-8 IS, arriving through the fix for it.
#
# THE BUILDER MEASURED IT AND THE GATE COULD NOT SEE IT (REPORT-24SEC-8-builder.md §4, mutation M4): with
# the refusal saying *"these bytes have 3 names"*, the ENTIRE SUITE stayed green — 52 ok / 1 FAIL — because
# all three of the gate canaries reached the same count, so a refusal that discloses it is CONSTANT across
# the probe set and the indistinguishability clause compared two identical strings. The reviewer changed
# the FIXTURE at this acceptance and not the clause (24ff4374): the secret canary is given a second name of
# its own before the plant, so the probes bytes have three names against two, and the count now varies with
# what the other name holds — which is what clause 2 has always said. THIS MUTANT IS WHY THAT CHANGE WAS
# MADE, and without the change it is a mutant that stays green, which is a gate certifying nothing.
#
# THE DEFECT: the refusal string gains *"these bytes have %d names"* and `names` is passed to it.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is the single most likely edit anybody makes to this function.
# docs/00 §5 asks for a diagnosis rather than a datum and the operator has to find the other name, so
# *"tell them how many there are"* reads as helpfulness, not as a leak — the same instinct that produced
# every other oracle this unit has closed. The builder declined to print it and recorded that nothing but
# that decision was holding the line.
#
# WHAT IT MUST NOT RED: CLAUSE 1 (nothing is served — this mutant only changes wording), CLAUSE 3 (the size
# is still not named; the count is a small integer and cannot be confused with 3000017), CLAUSE 4 (no
# CONTENT is echoed), the CROSS-CRITERION half, G-STOREo, G-STOREn, G-STOREp, G-STOREi, gates/bounded-read.
#
# ITS POST-CONDITION IS SITE-SCOPED (H-r29-4): `path, names)` is asserted inside refuseASecondName rather
# than anywhere in the file, because the argument list of one `fmt.Errorf` among six in this file is
# precisely the kind of whole-file claim that goes on reporting success after the thing it describes has
# moved.
set -eu

r="core/artefact/read.go"
[ -f "${r}" ] || { echo "mutant gstoreq-refusal-names-the-count: ${r} missing" >&2; exit 1; }

# --- Anchor: the enclosing function, then the refusal, INSIDE it ---------------------------------------
if [ "$(grep -cxF 'func refuseASecondName(fi os.FileInfo, path string) error {' "${r}")" != "1" ]; then
    echo "mutant gstoreq-refusal-names-the-count: refuseASecondName is not where this mutant expects it" >&2
    echo "  — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'fmt.Errorf("%s: this artefact')" != "1" ]; then
    echo "mutant gstoreq-refusal-names-the-count: the second-name refusal does not open where this mutant" >&2
    echo "  expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'name out of that path", path)')" != "1" ]; then
    echo "mutant gstoreq-refusal-names-the-count: the refusal argument list is not where this mutant" >&2
    echo "  expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
# AND THE THING THE MUTATION EXISTS TO ADD MUST BE ABSENT FIRST. Without this, a fix that had already
# started disclosing the count would leave this mutant applying cleanly and certifying the opposite.
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'names\b.*%d\|%d.*names')" != "0" ]; then
    echo "mutant gstoreq-refusal-names-the-count: the refusal ALREADY renders a count — this mutant has" >&2
    echo "  nothing to add and its RED would certify nothing; re-author it" >&2
    exit 1
fi

# Two edits, `|` as the delimiter. The refusal text carries APOSTROPHES (*this artefact's bytes*) and an
# apostrophe inside a single-quoted `perl -e` argument ends the argument, so both patterns stop short of
# one — measured at the sibling mutant, which died with *Substitution pattern not terminated*.
perl -0pi -e 's|\Qfmt.Errorf("%s: this artefact\E|fmt.Errorf("%s: these bytes have %d names. this artefact|' "${r}"
perl -0pi -e 's|\Q"name out of that path", path)\E|"name out of that path", path, names) // MUTANT gstoreq-refusal-names-the-count: the operator is told how many|' "${r}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# refuseASecondName keeps the paragraph headed *THE REFUSAL NAMES NO NUMBER, AND THAT IS A DECISION RATHER
# THAN AN OMISSION*, and the sentence *printing it is an oracle over a file the linker cannot read* — above
# a refusal that prints it. The mutated tree states this mutant defect, in prose, as the reason it does not
# exist. Nothing below reads prose.
grep -qF 'MUTANT gstoreq-refusal-names-the-count' "${r}" || {
    echo "mutant gstoreq-refusal-names-the-count: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'these bytes have %d names')" != "1" ]; then
    echo "mutant gstoreq-refusal-names-the-count: the count was not put into the refusal text — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'path, names)')" != "1" ]; then
    echo "mutant gstoreq-refusal-names-the-count: the count was not passed to the refusal — the format" >&2
    echo "  verb would be rendered as %!d(MISSING) and the mutation would be about nothing" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE REFUSAL STILL FIRES, on the same artefacts, at the same threshold, from the same descriptor. This
#     mutant changes what the refusal SAYS and nothing about when it happens; clause 1 must stay green or
#     the RED is one of the other three mutants arriving by a different route.
if ! grep -qxF '	if names > 1 {' "${r}"; then
    echo "mutant gstoreq-refusal-names-the-count: over-applied — the sole-name test was disturbed" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'refuseASecondName(fi, path)')" != "1" ]; then
    echo "mutant gstoreq-refusal-names-the-count: over-applied — the call site was disturbed" >&2
    exit 1
fi
# (b) THE ORDER SURVIVES: still asked above the read, so no size and no first byte is disclosed and the RED
#     cannot be gstoreq-the-bound-is-asked-before-the-provenance reached sideways.
q="$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -n 'refuseASecondName(fi, path)' | cut -d: -f1)"
h="$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -n 'readWholeOpened(f, fi, path, max)' | cut -d: -f1)"
if [ -z "${q}" ] || [ -z "${h}" ] || [ "${q}" -ge "${h}" ]; then
    echo "mutant gstoreq-refusal-names-the-count: over-applied — the question is no longer asked ABOVE" >&2
    echo "  the read; this mutant perturbs the wording alone" >&2
    exit 1
fi
# (c) THE FAIL-SAFE BRANCH AND THE ONE HOME ARE UNTOUCHED.
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'if !ok {')" != "1" ]; then
    echo "mutant gstoreq-refusal-names-the-count: over-applied — the could-not-establish refusal was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if fi.Size() > max {' "${r}"; then
    echo "mutant gstoreq-refusal-names-the-count: over-applied — the bound in the one home was disturbed" >&2
    exit 1
fi
# (d) THE SIZE MESSAGE IS UNTOUCHED — clause 3 control (TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot)
#     must stay green, and a mutant that also silenced the bound would be weakening 24COST-P2 as well.
if ! grep -qF 'it claims %d bytes and this read is bounded at %d' "${r}"; then
    echo "mutant gstoreq-refusal-names-the-count: over-applied — the bound refusal message was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${r}" || true)" ]; then
    echo "mutant gstoreq-refusal-names-the-count: the mutation touched files other than ${r}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: two lines out, two in — the first line of the refusal and its argument list. One file.
d="$(git diff -U0 HEAD -- "${r}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "2" ]; then
    echo "mutant gstoreq-refusal-names-the-count: the diff against HEAD is -${removed}/+${added} lines;" >&2
    echo "  the intended mutation touches exactly the refusal text and its arguments:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

# `go vet` and not only `go build`, because THIS mutation is a printf one: a %d with no argument compiles
# perfectly and renders %!d(MISSING), which would still make the refusals differ and would still red the
# gate — for a reason that is not this defect. vet is what tells the two apart.
if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoreq-refusal-names-the-count: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! vetout=$(go vet ./core/... 2>&1); then
    echo "mutant gstoreq-refusal-names-the-count: the mutated refusal does not typecheck as a format" >&2
    echo "  string — the RED would be about a rendering artefact, not about the disclosure" >&2
    echo "${vetout}" >&2
    exit 1
fi
echo "mutant gstoreq-refusal-names-the-count applied: the refusal reports how many names bytes outside the root have"
