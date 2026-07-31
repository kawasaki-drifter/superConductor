#!/usr/bin/env sh
# MUTANT for G-STOREq, CLAUSE 2 + CLAUSE 3 — THE QUESTION IS ASKED, CORRECTLY, AFTER THE ARTEFACT HAS
# ALREADY BEEN SIZED AND READ. OPEN-FINDINGS 24SEC-8 (MED, prover pass 61), gates/STORE/CONTRACT.md.
#
# WHY THIS ONE EXISTS BESIDE THE OTHER TWO, and it is the reason there are four mutants on this gate rather
# than one. The other two perturb WHETHER the provenance question is asked and WHAT ANSWER counts. This one
# leaves both perfectly intact and moves it BELOW the read. The refusal still fires, on exactly the right
# artefacts, with exactly the right wording — and two of the row measured oracles come back, because they
# are emitted by the code that now runs FIRST. The builder measured the partition and it is clean: this
# mutation reds the indistinguishability and SIZE clauses and NOTHING ELSE, where the other two red all
# seven lines. A single mutant reddening through the seven-line set would have certified the ORDER not at
# all (REPORT-24SEC-8-builder.md §4, mutation M7).
#
# THE DEFECT: `refuseASecondName` moves from between the open and the read to after `readWholeOpened`
# returns. The refusal is still returned, and nothing about it is weakened.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, and it is the most likely of the four to be written by somebody
# competent: *read the artefact, then validate it before returning* is the ordinary shape of a validating
# reader, and it is what the surrounding code invites — `readWholeOpened` already owns the descriptor and
# already returns the bytes, so hanging a provenance check off its result reads as tidier than threading a
# refusal between the open and the read. Nothing in the diff looks like a weakened guard.
#
# WHAT IT COSTS, and this is the entire content of *IT IS ASKED BEFORE ANY BYTE MOVES*: the size refusal in
# `readWholeOpened` reports the artefact EXACT APPARENT SIZE, and `encoding/json` reports its FIRST BYTE one
# caller up. Over an artefact the appliance really did open inside its own store those are 24COST-P2
# virtues; over bytes that live outside the root and were reached by a `link(2)` that needed no read
# permission on them, they are an oracle. Under this mutation the oversized canary is refused BY THE BOUND
# — naming 3000017 — before anything asks whose bytes they are, and the appliance has reported the size of
# a file it may not read.
#
# WHAT IT MUST NOT RED, and the asymmetry is what makes this a statement about the ORDER: CLAUSE 1 stays
# GREEN — the valid canary is still refused, so Available/Resolve/Open/VerifyArtefact all still fail closed
# and no out-of-root identity is served. G-STOREq CROSS-CRITERION half stays green (ReadWhole untouched).
# G-STOREo, G-STOREn, G-STOREp, G-STOREi and gates/bounded-read stay green: the bound, the LimitReader and
# the overshoot detector are asserted below to be exactly where they were.
#
# ITS POST-CONDITIONS ARE SITE-SCOPED (H-r29-4): every claim below about what moved is read out of
# ReadWholeNoFollow body alone. A whole-file grep for `refuseASecondName` is true before and after this
# mutation — the call is still there, one screen lower — so a whole-file post-condition would report a
# successful application over a tree where nothing had moved at all.
set -eu

r="core/artefact/read.go"
[ -f "${r}" ] || { echo "mutant gstoreq-bound-first: ${r} missing" >&2; exit 1; }

# --- Anchor: the enclosing function, and the ORDER inside it -------------------------------------------
if [ "$(grep -cF 'func ReadWholeNoFollow(path string, max int64) ([]byte, error) {' "${r}")" != "1" ]; then
    echo "mutant gstoreq-bound-first: ReadWholeNoFollow is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
# THE PRECONDITION IS AN ORDER, SO THE ANCHOR IS AN ORDER: the provenance question must be asked on a line
# strictly ABOVE the call to the one home. A pair of existence checks would be satisfied by the mutated
# tree itself.
q="$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -n 'refuseASecondName(fi, path)' | cut -d: -f1)"
h="$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -n 'readWholeOpened(f, fi, path, max)' | cut -d: -f1)"
if [ -z "${q}" ] || [ -z "${h}" ] || [ "${q}" -ge "${h}" ]; then
    echo "mutant gstoreq-bound-first: the provenance question is not asked ABOVE the read in" >&2
    echo "  ReadWholeNoFollow (question at line ${q:-none}, read at line ${h:-none} of the body) — that" >&2
    echo "  ORDER is the state this mutant exists to perturb; it has ROTTED, re-author it" >&2
    exit 1
fi

# `|` as the delimiter and the comment matched as a SHAPE: the block four comment lines contain
# APOSTROPHES, and an apostrophe inside a single-quoted `perl -e` argument ends the argument (measured —
# the first draft of the sibling mutant died with *Substitution pattern not terminated*, which the runner
# reported as FAILED TO APPLY). Matching them as `(?:\t\t//…)*` also means this mutant does not rot the day
# somebody rewords them.
perl -0pi -e 's|\Q	if serr := refuseASecondName(fi, path); serr != nil {\E\n(?:\t\t//[^\n]*\n)*\Q		_ = f.Close()
		return nil, serr
	}
	return readWholeOpened(f, fi, path, max)
\E|\t// MUTANT gstoreq-bound-first: read it, THEN ask whose bytes they were\n\tbody, rerr := readWholeOpened(f, fi, path, max)\n\tif rerr != nil {\n\t\treturn nil, rerr\n\t}\n\tif serr := refuseASecondName(fi, path); serr != nil {\n\t\treturn nil, serr\n\t}\n\treturn body, nil\n|' "${r}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# refuseASecondName keeps the paragraph headed *IT IS ASKED BEFORE ANY BYTE MOVES AND BEFORE THE BOUND,
# which is what closes the two operator-visible oracles the row measured*, and the sentence *Neither is
# reached* — directly above a call site where both are reached first. The mutated tree states this mutant
# defect, in prose, as its own justification. Nothing below reads prose.
grep -qF 'MUTANT gstoreq-bound-first' "${r}" || {
    echo "mutant gstoreq-bound-first: marker absent" >&2; exit 1; }
mq="$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -n 'refuseASecondName(fi, path)' | cut -d: -f1)"
mh="$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -n 'readWholeOpened(f, fi, path, max)' | cut -d: -f1)"
if [ -z "${mq}" ] || [ -z "${mh}" ] || [ "${mq}" -le "${mh}" ]; then
    echo "mutant gstoreq-bound-first: the question is not BELOW the read after the mutation (question" >&2
    echo "  ${mq:-none}, read ${mh:-none}) — the mutation did not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'refuseASecondName(fi, path)')" != "1" ]; then
    echo "mutant gstoreq-bound-first: the question is asked other than exactly once — the mutation" >&2
    echo "  duplicated it rather than moving it" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE REFUSAL IS UNWEAKENED — same function, same threshold, same wording. This mutant moves ONE call
#     and changes nothing about what it decides; a RED must be attributable to the ORDER alone.
if ! grep -qxF '	if names > 1 {' "${r}"; then
    echo "mutant gstoreq-bound-first: over-applied — the sole-name test itself was disturbed" >&2
    exit 1
fi
if [ "$(sed -n '/^func refuseASecondName(/,/^}/p' "${r}" | grep -c 'hardLinkCount(fi)')" != "1" ]; then
    echo "mutant gstoreq-bound-first: over-applied — the descriptor-side answer was disturbed" >&2
    exit 1
fi
# (b) THE ONE HOME IS UNTOUCHED, all three of it. If the bound, the LimitReader or the overshoot detector
#     moved, the RED could be gates/bounded-read defect arriving here rather than the order.
if ! grep -qxF '	if fi.Size() > max {' "${r}"; then
    echo "mutant gstoreq-bound-first: over-applied — the bound in the one home was disturbed" >&2
    exit 1
fi
if ! grep -qF 'body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${r}"; then
    echo "mutant gstoreq-bound-first: over-applied — the LimitReader (24COST-P3) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if int64(len(body)) > fi.Size() {' "${r}"; then
    echo "mutant gstoreq-bound-first: over-applied — the overshoot detector (G-BR-d) was disturbed" >&2
    exit 1
fi
# (c) THE NO-FOLLOW OPEN SURVIVES — 24SEC-5 stays closed, so G-STOREo defect arm stays green.
if ! grep -qxF '	f, fi, err := OpenRegularNoFollow(path)' "${r}"; then
    echo "mutant gstoreq-bound-first: over-applied — the no-follow open was disturbed" >&2
    exit 1
fi
# (d) ReadWhole is untouched in both respects: it still does not ask, and it still reaches the one home.
if [ "$(sed -n '/^func ReadWhole(/,/^}/p' "${r}" | grep -c 'refuseASecondName')" != "0" ]; then
    echo "mutant gstoreq-bound-first: over-applied — ReadWhole was given the question" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWhole(/,/^}/p' "${r}" | grep -c 'return readWholeOpened(f, fi, path, max)')" != "1" ]; then
    echo "mutant gstoreq-bound-first: over-applied — ReadWhole no longer reaches the one home" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${r}" || true)" ]; then
    echo "mutant gstoreq-bound-first: the mutation touched files other than ${r}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: -5/+6, and the figures are MEASURED rather than counted by hand. The mutation as written
# moves eight lines and writes nine, but `git diff -U0` reports the MINIMAL edit and the two `if serr :=`
# lines are common to both sides — they do not move, the code around them does. A guard whose numbers were
# reasoned rather than run fails a mutation that applied perfectly, which is a FAILED-TO-APPLY that is a
# fact about the guard: measured here at 24ff4374.
d="$(git diff -U0 HEAD -- "${r}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "5" ] || [ "${added}" != "6" ]; then
    echo "mutant gstoreq-bound-first: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation moves exactly the provenance question below the read:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoreq-bound-first: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoreq-bound-first applied: the bound and the parser speak about the artefact before anything asks whose it is"
