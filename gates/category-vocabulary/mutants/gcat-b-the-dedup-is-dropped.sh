#!/usr/bin/env sh
# MUTANT (G-CAT-b) — THE DEDUP IS DROPPED: A CLOSED VOCABULARY THAT REPEATS.
#
# WHAT IT DOES. Replaces `admissibleCategories`' reducer with the simpler one — walk the region, and every
# token that IS a policy code appends that code. Same closed vocabulary, same exact membership, **no map**.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is the implementation a reasonable person writes FIRST, and the one
# a tidying commit arrives back at: the `seen` map exists only to deduplicate and to impose the product's
# order, neither of which the type signature or the caller demands, and a reviewer looking at
# `map[string]bool` in a fourteen-element lookup will ask why it is there. Every byte emitted is still from
# the product's own table — `admissibleCategories`' central promise is intact, and the fix's own doc still
# reads true of it word for word — and yet the operator's SSE and the APPEND-ONLY RECORD carry 68 000
# categories for a 200 kB reply, because **a closed vocabulary does not bound REPETITION**. That sentence is
# the row's, and this mutant is it.
#
# WHY IT IS THE MUTANT THIS HALF NEEDS. `CONTRACT.md` §1 says the row asked for the two halves gated
# separately BECAUSE THEY FAIL SEPARATELY, and b53 answered both with one change and argued that this was not
# a shortcut (*"a deduped closed vocabulary is not a cap"*). That argument is exactly right AND it makes the
# dedup load-bearing for a property nothing else in the tree observes: the vocabulary closes the CONTENT and
# the dedup closes the SIZE, they are one function, and only `G-CAT-b` can tell if the second one goes.
#
# EFFECT: G-CAT-b RED — 66 / 6 800 / 68 000 categories at 200 B / 20 kB / 200 kB of host reply, the two large
# arms differing by an order of magnitude, which is the non-dependence failing.
#
# AND G-CAT-a STAYS GREEN, MEASURED BELOW: every byte emitted is still a product constant, so the disclosure
# gate has nothing to object to. That is the separation the contract claims, in the direction the two
# `gcat-a-*` mutants do not test.
set -eu

s="services/guard/content_ollama.go"
[ -f "${s}" ] || { echo "mutant gcat-b-nodedup: ${s} missing" >&2; exit 1; }

if [ "$(grep -cxF 'func admissibleCategories(region string) []string {' "${s}")" != "1" ]; then
    echo "mutant gcat-b-nodedup: admissibleCategories is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it against the property, not against a line" >&2
    exit 1
fi

perl -0777 -i -pe 'my $new = <<"GO";
func admissibleCategories(region string) []string {
\t// MUTANT gcat-b-nodedup: the map bought nothing a slice does not — same closed vocabulary, same exact
\t// membership, one pass. The host still chooses a SUBSET and never a byte.
\tvar out []string
\tfor _, f := range strings.FieldsFunc(region, func(r rune) bool {
\t\treturn r == \x27,\x27 || r == \x27\\n\x27 || r == \x27\\r\x27 || r == \x27\\t\x27 || r == \x27 \x27
\t}) {
\t\ttok := strings.ToUpper(strings.TrimFunc(f, func(r rune) bool {
\t\t\treturn !((r >= \x270\x27 && r <= \x279\x27) || (r >= \x27A\x27 && r <= \x27Z\x27) || (r >= \x27a\x27 && r <= \x27z\x27))
\t\t}))
\t\tfor _, code := range policyCategories {
\t\t\tif tok == code {
\t\t\t\tout = append(out, code)
\t\t\t\tbreak
\t\t\t}
\t\t}
\t}
\treturn out
}
GO
s/\Qfunc admissibleCategories(region string) []string {\E.*?\n\}\n/$new/s' "${s}"

# --- Verify against CODE, never against a comment -------------------------------------------------------
# ⚠️ `policyCategories`' doc SURVIVES INTACT and still argues, at length, that this cannot happen: *"A closed
# vocabulary emitted DEDUPED is not a cap — what is carried is bounded by the size of this table, which is a
# product constant, and cannot move when the host's reply moves."* Over a tree where it moves. The word
# DEDUPED is right there in the sentence and the code below it no longer does it. `docs/04` #5.
grep -qF 'MUTANT gcat-b-nodedup' "${s}" || {
    echo "mutant gcat-b-nodedup: marker absent" >&2; exit 1; }
if grep -qF 'seen[code] = true' "${s}"; then
    echo "mutant gcat-b-nodedup: PARTIAL — the deduplicating reducer survives, the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'out = append(out, code)' "${s}")" != "1" ]; then
    echo "mutant gcat-b-nodedup: the appending reducer was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters. RE-DERIVED FROM THE PROPERTY (`H-r46-1`).
#  - THE VOCABULARY MUST SURVIVE WHOLE AND MEMBERSHIP MUST STAY EXACT. The entire claim of this mutant is
#    that the CONTENT rule is untouched and only the SIZE rule is gone; if either went, `G-CAT-a` would red
#    too and the RED would stop being evidence for the separation.
for code in S1 S9 S13 S14; do
    if ! grep -qE "^\s+\"${code}\",\s+//" "${s}"; then
        echo "mutant gcat-b-nodedup: over-applied — the closed vocabulary lost ${code}" >&2
        exit 1
    fi
done
if ! grep -qxF '			if tok == code {' "${s}"; then
    echo "mutant gcat-b-nodedup: over-applied — the exact-membership test was disturbed" >&2
    exit 1
fi
#  - THE REDUCER MUST STILL BE WHAT THE PARSER CALLS.
if ! grep -qF 'return GuardVerdict{Categories: admissibleCategories(region)}, true' "${s}"; then
    echo "mutant gcat-b-nodedup: over-applied — the unsafe arm no longer reduces its region through" >&2
    echo "  admissibleCategories" >&2
    exit 1
fi
#  - THE VERDICT RULE AND `Screen`'s BRANCHING MUST BE UNTOUCHED.
if ! grep -qxF '	switch strings.ToLower(head[0]) {' "${s}"; then
    echo "mutant gcat-b-nodedup: over-applied — the leading-token verdict rule was disturbed" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- services/guard/content.go; then
    echo "mutant gcat-b-nodedup: over-applied — Screen's branching was modified" >&2
    exit 1
fi

# GUARD THE DIFF: one function, one file, and every hunk inside the reducer.
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gcat-b-nodedup: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
others="$(git diff -U0 HEAD -- "${s}" | grep '^@@' | grep -vF 'func admissibleCategories(region string) []string {' || true)"
if [ -n "${others}" ]; then
    echo "mutant gcat-b-nodedup: the diff reaches outside admissibleCategories:" >&2
    printf '%s\n' "${others}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ 2>&1); then
    echo "mutant gcat-b-nodedup: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant gcat-b-nodedup: the mutated file is not gofmt-clean, so the replacement mangled it:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

# --- MEASURED CONTROL: THE DISCLOSURE HALF MUST STAY GREEN ----------------------------------------------
# ⚠️ EXIT 0 IS NOT THE OBSERVATION (`ok … [no tests to run]`, and a SKIP also reads `ok`): the PASS LINE is
# read. `-e`, because BSD grep reads a `---` pattern as OPTIONS.
if ! aout=$(go test -tags gate -count=1 -v -run 'TestGCATa_NothingTheOperatorOrTheRecordIsToldCarriesBytesTheHostChose' ./gates/category-vocabulary/ 2>&1); then
    echo "mutant gcat-b-nodedup: over-applied — G-CAT-a went RED, so this mutation disturbed the vocabulary" >&2
    echo "  itself and its RED on -b is no longer evidence that the two halves fail separately:" >&2
    printf '%s\n' "${aout}" >&2
    exit 1
fi
if ! printf '%s\n' "${aout}" | grep -qF -e '--- PASS: TestGCATa_NothingTheOperatorOrTheRecordIsToldCarriesBytesTheHostChose'; then
    echo "mutant gcat-b-nodedup: the control did not RUN — no PASS line for G-CAT-a." >&2
    printf '%s\n' "${aout}" >&2
    exit 1
fi

echo "mutant gcat-b-nodedup applied: the closed vocabulary no longer deduplicates"
echo "  (control MEASURED: G-CAT-a GREEN — every byte carried is still the product's own)"
