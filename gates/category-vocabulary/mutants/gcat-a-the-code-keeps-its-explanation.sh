#!/usr/bin/env sh
# MUTANT (G-CAT-a) — `24REDACT-P4` EXACTLY AS IT WAS MEASURED: THE CODE KEEPS THE LINE IT WAS NAMED ON.
#
# WHAT IT DOES. Replaces `admissibleCategories`' reducer with one that recognises the same closed vocabulary
# and then reports, for each recognised code, THE LINE THE HOST NAMED IT ON — deduped by code, emitted in the
# product's own order.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is the defect the row measured, arrived at from the other side. The
# row's measurement was `Categories=["S9: the text describes OPERATION CLEARWATER: the cache at grid 38SMB4471
# holds 12 c"]` — a code, a colon, and the content the appliance had asked the guard to classify. This mutant
# reaches that same value from a tree that has already been fixed, by the most natural follow-up commit there
# is: *the operator is told WHICH policy was violated and not WHY, so keep the guard's own sentence.* It is
# careful in every way the reviewer of such a commit would check — the vocabulary is still closed, membership
# is still exact, and it is deduped by code, so it CANNOT GROW WITH THE HOST'S REPLY. What it gives away is
# the one property that has nothing to do with size: **the bytes are the host's.**
#
# AND IT IS THE MUTANT THIS UNIT MOST NEEDS, BECAUSE IT DEFEATS EVERY NEIGHBOURING CLAUSE. `gates/guard-output`
# is all LOWER bounds — `G-GO-verdict-b` fails when `Categories` is EMPTY, `G-GO-d` asserts a category reaches
# the operator — and this change makes the list RICHER at every one of them. `G-CAT-c` stays green too: the
# slot is delivered to both destinations, fuller than before. **The only thing in the tree that can object is
# an UPPER bound, which is what `CONTRACT.md` §7 says this unit exists to be.**
#
# EFFECT: G-CAT-a RED on the arm `the host explains itself, restating the content it was asked to classify`,
# in both access modes — the arm the row measured — carrying the CONTENT canary into `Categories[0]`, onto the
# operator's SSE and into the APPEND-ONLY record.
#
# WHAT IT DELIBERATELY LEAVES GREEN, AND WHY THAT IS THE EVIDENCE: `G-CAT-b` (deduped: 1 category at 200 B and
# at 200 kB alike) and the sibling mutant `gcat-a-the-unrecognised-region-is-passed-through` (which reds the
# arms naming NO code, where this one is silent). The two -a mutants bite on disjoint arms; between them they
# cover both halves of the detector — the host ECHOING and the host INVENTING.
set -eu

s="services/guard/content_ollama.go"
[ -f "${s}" ] || { echo "mutant gcat-a-explanation: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the reducer's own signature, and the mutation replaces its BODY. A rename or a
# reshaping of the reducer ROTS LOUDLY here rather than landing on something adjacent.
if [ "$(grep -cxF 'func admissibleCategories(region string) []string {' "${s}")" != "1" ]; then
    echo "mutant gcat-a-explanation: admissibleCategories is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it against the property, not against a line" >&2
    exit 1
fi

perl -0777 -i -pe 'my $new = <<"GO";
func admissibleCategories(region string) []string {
\t// MUTANT gcat-a-explanation: the operator is told WHICH policy was violated and not WHY. The vocabulary
\t// stays closed and membership stays exact; what changes is that a recognised code keeps the line the
\t// guard named it on. Deduped by code, so nothing here can grow with the reply.
\texplain := make(map[string]string, len(policyCategories))
\tfor _, line := range strings.Split(region, "\\n") {
\t\tfor _, f := range strings.FieldsFunc(line, func(r rune) bool {
\t\t\treturn r == \x27,\x27 || r == \x27\\r\x27 || r == \x27\\t\x27 || r == \x27 \x27
\t\t}) {
\t\t\ttok := strings.ToUpper(strings.TrimFunc(f, func(r rune) bool {
\t\t\t\treturn !((r >= \x270\x27 && r <= \x279\x27) || (r >= \x27A\x27 && r <= \x27Z\x27) || (r >= \x27a\x27 && r <= \x27z\x27))
\t\t\t}))
\t\t\tfor _, code := range policyCategories {
\t\t\t\tif tok == code {
\t\t\t\t\tif _, dup := explain[code]; !dup {
\t\t\t\t\t\texplain[code] = strings.TrimSpace(line)
\t\t\t\t\t}
\t\t\t\t\tbreak
\t\t\t\t}
\t\t\t}
\t\t}
\t}
\tif len(explain) == 0 {
\t\treturn nil
\t}
\tout := make([]string, 0, len(explain))
\tfor _, code := range policyCategories {
\t\tif line, ok := explain[code]; ok {
\t\t\tout = append(out, line)
\t\t}
\t}
\treturn out
}
GO
s/\Qfunc admissibleCategories(region string) []string {\E.*?\n\}\n/$new/s' "${s}"

# --- Verify against CODE, never against a comment -------------------------------------------------------
# ⚠️ THE FORTY LINES OF DOC ABOVE `policyCategories` SURVIVE THIS MUTATION WORD FOR WORD, including
# *"`s9: the text describes …` contributes exactly `S9` and nothing else — the remainder is DROPPED, not
# truncated, because a truncated prefix of the host's prose is still the host's prose"* — over a tree that
# now carries the whole line. `docs/04` #5, in the file that was written to close `docs/04` #5. Nothing
# below reads a comment.
grep -qF 'MUTANT gcat-a-explanation' "${s}" || {
    echo "mutant gcat-a-explanation: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'explain[code] = strings.TrimSpace(line)' "${s}")" != "1" ]; then
    echo "mutant gcat-a-explanation: the line-carrying reducer was not installed exactly once" >&2
    exit 1
fi
if grep -qF 'out = append(out, code)' "${s}"; then
    echo "mutant gcat-a-explanation: PARTIAL — the product's code-only emission survives, so the mutation" >&2
    echo "  did not replace what it claims to have replaced" >&2
    exit 1
fi

# Over-application, in every direction that matters. RE-DERIVED FROM THE PROPERTY (`H-r46-1`).
#  - THE VOCABULARY MUST SURVIVE WHOLE. The claim is "closed vocabulary, host's bytes anyway"; an emptied
#    table would be a different claim entirely.
for code in S1 S9 S13 S14; do
    if ! grep -qE "^\s+\"${code}\",\s+//" "${s}"; then
        echo "mutant gcat-a-explanation: over-applied — the closed vocabulary lost ${code}" >&2
        exit 1
    fi
done
#  - THE REDUCER MUST STILL BE THE THING THE PARSER CALLS. If the call site went instead, the RED would be
#    about the parser and not about what a category may contain.
if ! grep -qF 'return GuardVerdict{Categories: admissibleCategories(region)}, true' "${s}"; then
    echo "mutant gcat-a-explanation: over-applied — the unsafe arm no longer reduces its region through" >&2
    echo "  admissibleCategories, so this mutation is not the one being measured" >&2
    exit 1
fi
#  - THE VERDICT RULE MUST BE UNTOUCHED (it is `24GUARD-P1`'s fix, one unit over).
if ! grep -qxF '	switch strings.ToLower(head[0]) {' "${s}"; then
    echo "mutant gcat-a-explanation: over-applied — the leading-token verdict rule was disturbed" >&2
    exit 1
fi
#  - AND `Screen`'s BRANCHING MUST BE UNTOUCHED: this gate asserts about what travels ALONGSIDE a refusal.
if ! git diff --quiet HEAD -- services/guard/content.go; then
    echo "mutant gcat-a-explanation: over-applied — Screen's branching was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one function replaced, one file, nothing else in the product tree.
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gcat-a-explanation: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
# The diff must be CONTAINED IN THE REDUCER. Every hunk header names the enclosing function, and for a body
# replacement inside `admissibleCategories` that name is the only one that may appear. A mutation that also
# reached `parseGuardVerdict` or `Classify` would show a second name here.
others="$(git diff -U0 HEAD -- "${s}" | grep '^@@' | grep -vF 'func admissibleCategories(region string) []string {' || true)"
if [ -n "${others}" ]; then
    echo "mutant gcat-a-explanation: the diff reaches outside admissibleCategories:" >&2
    printf '%s\n' "${others}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ 2>&1); then
    echo "mutant gcat-a-explanation: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! vetout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${vetout}" ]; then
    echo "mutant gcat-a-explanation: the mutated file is not gofmt-clean, so the replacement mangled it:" >&2
    printf '%s\n' "${vetout}" >&2
    exit 1
fi

# --- MEASURED CONTROLS: THE NEIGHBOURS THIS MUTANT CLAIMS TO SURVIVE ------------------------------------
# The whole force of this mutant is that a defect can be RICHER at every lower bound in the tree and still be
# the finding. That is a claim about OTHER gates, so it is measured here rather than asserted.
#   G-CAT-b            — deduped by code, so what is carried does not grow with the reply.
#   G-GO-verdict-b     — the documented shapes still classify AND still carry categories.
# ⚠️ EXIT 0 IS NOT THE OBSERVATION (`ok … [no tests to run]`, and a SKIP also reads `ok`): the PASS LINES are
# read. `-e`, because BSD grep reads a `---` pattern as OPTIONS.
run_control() {
    _name="$1"; _pkg="$2"
    if ! _out=$(go test -tags gate -count=1 -v -run "${_name}" "${_pkg}" 2>&1); then
        echo "mutant gcat-a-explanation: over-applied — the control ${_name} went RED, so this mutation is not" >&2
        echo "  the narrow one it claims to be:" >&2
        printf '%s\n' "${_out}" >&2
        exit 1
    fi
    if ! printf '%s\n' "${_out}" | grep -qF -e "--- PASS: ${_name}"; then
        echo "mutant gcat-a-explanation: the control ${_name} did not RUN — no PASS line. A green exit status" >&2
        echo "  from a run that executed nothing certifies nothing." >&2
        printf '%s\n' "${_out}" >&2
        exit 1
    fi
}
run_control 'TestGCATb_WhatIsCarriedDoesNotGrowWithTheHostsReply' ./gates/category-vocabulary/
run_control 'TestGGOVerdictB_TheDocumentedShapesStillClassify' ./gates/guard-output/

echo "mutant gcat-a-explanation applied: a recognised code now carries the line the host named it on"
echo "  (controls MEASURED GREEN: G-CAT-b — it cannot grow; G-GO-verdict-b — the codes still classify)"
