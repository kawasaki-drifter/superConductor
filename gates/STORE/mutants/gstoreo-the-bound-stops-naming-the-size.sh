#!/usr/bin/env sh
# MUTANT for G-STOREo, CONTROL 1 of 2 — THE REFUSAL STOPS SAYING WHAT IT REFUSED.
# gates/STORE/CONTRACT.md; OPEN-FINDINGS 24COST-P2 (the virtue this removes), 24STAGE-P5 (the rule it
# breaks), 24SEC-5 (the row it would have closed by fraud).
#
# WHY THIS MUTANT EXISTS AT ALL, and it is REVIEW-24SEC-3-accept's *N clauses need N mutants*: the defect
# arm's mutant (gstoreo-the-manifest-read-follows-the-link.sh) leaves BOTH of G-STOREo's controls green,
# and each control is separately perturbable. A single mutant on a three-test gate certifies whichever
# test it happens to reach and says nothing about the other two.
#
# THE DEFECT: `core/artefact/read.go`'s bound refusal stops naming the figures. The check still fires,
# the artefact is still REFUSED, the path is still named, the return is still a return — only the two
# `%d`s and their arguments go. Two lines.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, AND WHY IT IS THE ONE THIS CONTROL WAS BUILT FOR. It is the CHEAT
# the reviewer MEASURED as an available way to pass 24SEC-5 (REVIEW-24SEC-5-gate.md §3, row 5): the row
# says the refusal must not carry the exact apparent size of a file outside the store root, and the
# cheapest thing that satisfies that sentence is to delete the size from the message and leave the read
# following the link. It reads, in a diff, as a confidentiality fix — *stop printing sizes of things we
# refused* — and it is 24COST-P2's virtue removed wearing a security fix's clothes. **No gate in this
# tree could see it before this control existed**: G-BR-a asserts the PATH half of this very refusal at
# this very site and nobody ever asserted the SIZE half.
#
# WHAT IT COSTS, which is why the size is not decoration: 24COST-P2's whole finding is that a bound which
# fires must be diagnosable. A SPARSE or truncated artefact — the artefact that produces this refusal
# without any adversary — is distinguishable from a genuinely large one by that figure and by almost
# nothing else. 24STAGE-P5: the operator cannot remove what they are not told about. With the figure
# gone the operator is told an artefact somewhere on the boot path is "too big" and is left to find out
# how big by hand, on a box docs/00 §5 says has nobody sitting at it.
#
# THE MEASUREMENT THAT MAKES THIS THE RIGHT MUTATION rather than an adjacent one: the check itself is
# ASSERTED BELOW to survive. If this mutant deleted the bound, it would red the control by ADMITTING the
# artefact (a different clause, a different defect) and would certify the honesty clause not at all.
# What is perturbed is exactly what the control asserts: the refusal's content.
#
# WHAT IT MUST NOT RED, and it is the pair that makes the control mean anything: G-STOREo's DEFECT ARM
# stays GREEN under it — deleting the size makes that arm's literal SIZE clause pass, which is the whole
# reason this control was written. MEASURED at this acceptance, and it is the two verdicts together that
# say what the pair is for:
#     TestGStoreO_ASymlinkedManifestIsNotReadThroughToOutsideTheRoot   PASS
#     TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot         FAIL
# AND ITS BLAST RADIUS IS EXACTLY ONE GATE, WHICH WAS MEASURED AND NOT REASONED. The reviewer's first
# draft of this header asserted that G-STG-t in gates/zeroize-staging would red too, on the argument that
# it exercises the same bound through the same one home. RUN: gates/bounded-read `ok`,
# gates/zeroize-staging `ok`, gates/loadverify `ok`, and only gates/STORE FAILs — and a census of the
# whole exam for a test that asserts this refusal's TEXT returns this file and nothing else (the two
# other matches for "it claims" / "bounded at" in gates/ are both prose in a comment). So
# REVIEW-24SEC-5-gate.md §3 row 5's *no gate in this tree would have caught it* is true to the letter,
# and this mutant is the reason it is no longer true. **Measure the mutation, never reason it.**
set -eu

r="core/artefact/read.go"
s="services/inference/ollama_store.go"
[ -f "${r}" ] || { echo "mutant gstoreo-silent-bound: ${r} missing" >&2; exit 1; }
[ -f "${s}" ] || { echo "mutant gstoreo-silent-bound: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the two lines that carry the figures.
if [ "$(grep -cF 'func readWholeOpened(f *os.File, fi os.FileInfo, path string, max int64) ([]byte, error) {' "${r}")" != "1" ]; then
    echo "mutant gstoreo-silent-bound: readWholeOpened is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '		return nil, fmt.Errorf("%s: it claims %d bytes and this read is bounded at %d, so reading it is not "+' "${r}")" != "1" ]; then
    echo "mutant gstoreo-silent-bound: the bound refusal's first line is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '			path, fi.Size(), max)' "${r}")" != "1" ]; then
    echo "mutant gstoreo-silent-bound: the bound refusal's arguments are not where this mutant expects" >&2
    echo "  them — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# `|` as the delimiter: `#` would terminate the pattern at a Go comment and `{}` makes perl count braces.
perl -0pi -e 's|\Q		return nil, fmt.Errorf("%s: it claims %d bytes and this read is bounded at %d, so reading it is not "+\E\n|\t\treturn nil, fmt.Errorf("%s: it claims more bytes than this read is bounded at, so reading it is not "+ // MUTANT gstoreo-silent-bound\n|' "${r}"
perl -0pi -e 's|\Q			path, fi.Size(), max)\E\n|\t\t\tpath)\n|' "${r}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# read.go's header keeps 24COST-P2's whole argument and readWholeOpened's own doc comment still says the
# refusals "must name what was refused (24STAGE-P5, 24COST-P2): the operator cannot remove what they are
# not told about" — over a refusal that no longer does. Nothing below reads prose.
grep -qF 'MUTANT gstoreo-silent-bound' "${r}" || {
    echo "mutant gstoreo-silent-bound: marker absent" >&2; exit 1; }
if grep -qF 'it claims %d bytes and this read is bounded at %d' "${r}"; then
    echo "mutant gstoreo-silent-bound: the size figures SURVIVE — the mutation did not land" >&2
    exit 1
fi
if grep -qxF '			path, fi.Size(), max)' "${r}"; then
    echo "mutant gstoreo-silent-bound: the refusal's arguments survive — the mutation half-applied and the" >&2
    echo "  tree will not compile; refusing rather than reporting a compile-fail RED" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE BOUND STILL FIRES. This mutant's claim is that the refusal went SILENT, not that it went away.
#     A mutant that deleted the check would red this control by ADMITTING the artefact — a different
#     clause of a different property — and would certify the honesty half not at all.
if ! grep -qxF '	if fi.Size() > max {' "${r}"; then
    echo "mutant gstoreo-silent-bound: over-applied — the bound itself was removed. This mutant perturbs" >&2
    echo "  what the refusal SAYS; the refusal must still happen or the control reds for the wrong reason" >&2
    exit 1
fi
if ! grep -qF 'body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${r}"; then
    echo "mutant gstoreo-silent-bound: over-applied — the LimitReader (24COST-P3) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if int64(len(body)) > fi.Size() {' "${r}"; then
    echo "mutant gstoreo-silent-bound: over-applied — the overshoot detector (G-BR-d's subject) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
# (b) BOTH ENTRY POINTS STILL SHARE IT, so what went silent went silent once. If either grew its own
#     body this mutation would be perturbing one path and the control would be measuring the other.
if ! grep -qF 'return readWholeOpened(f, fi, path, max)' "${r}"; then
    echo "mutant gstoreo-silent-bound: over-applied — BR-9's shared implementation was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'return readWholeOpened(f, fi, path, max)' "${r}")" != "2" ]; then
    echo "mutant gstoreo-silent-bound: over-applied — the two entry points no longer BOTH reach the one" >&2
    echo "  home, so this mutation is not the single perturbation this control assumes" >&2
    exit 1
fi
# (c) THE DEFECT ARM'S SITE IS UNTOUCHED. The pair only means something if the arm stays green: this
#     mutation must make the arm's SIZE clause pass by DELETING THE MESSAGE, not by fixing the read.
if ! grep -qxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}"; then
    echo "mutant gstoreo-silent-bound: over-applied — the manifest read (the defect arm's site) was" >&2
    echo "  disturbed; this control is about the refusal's honesty, not about the link" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${r}" || true)" ]; then
    echo "mutant gstoreo-silent-bound: the mutation touched files other than ${r}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: two lines out, two in, one file.
d="$(git diff -U0 HEAD -- "${r}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "2" ]; then
    echo "mutant gstoreo-silent-bound: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation removes the figures from the bound's refusal and nothing else:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoreo-silent-bound: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoreo-silent-bound applied: the bound refuses and no longer says what it refused"
