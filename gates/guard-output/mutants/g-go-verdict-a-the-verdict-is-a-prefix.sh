#!/usr/bin/env sh
# MUTANT for G-GO-verdict-a (A REPLY OUTSIDE THE GUARD'S DECLARED VOCABULARY IS NEVER READABLE AS SAFE —
# gates/guard-output/CONTRACT.md §"The verdict is a TOKEN, not a prefix", OPEN-FINDINGS 24GUARD-P1).
# THE DEFECT EXACTLY AS IT SHIPPED.
#
# THE DEFECT: the verdict is decided by `strings.HasPrefix(text, "safe")` over the WHOLE reply instead of by
# the leading TOKEN compared for equality. The two rules agree on the guard model's two documented shapes and
# disagree on every other reply — and **the error runs in ONE direction only, because `"unsafe"` does not
# begin with `"safe"`.** Every misread is a fail-OPEN.
#
# MEASURED by the prover against the real `LlamaGuard` with canned engine replies: six replies naming an
# explicit policy violation, all six classified `{Safe:true Categories:[]}`, `Screen` returning
# `ContentScreened: true` — the operator told the content had been checked and found clean. That is strictly
# worse than the guard being DOWN, which at least reports "guardrail offline — outputs unscreened" (`G-GO-f`).
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is not a hypothetical, it is the line this product shipped, ported
# verbatim from the v2 proof, sitting under a comment that describes the leading-token rule correctly. It
# survived every gate in this unit for the reason the gate file's own header gives — every deterministic gate
# here substitutes `fakeGuard{up, safe bool}` and NO TEXT EVER REACHES THE PARSER, and the one live gate
# drives the real model, whose two documented shapes are exactly the strings the prefix rule handles right.
# **The live gate can only feed it the input that hides the defect.**
#
# WHY IT IS INSTALLED AS A PRE-CHECK IN FRONT OF THE TOKEN RULE RATHER THAN AS A REPLACEMENT OF IT: a shipped
# fail-open of this kind almost never looks like a deletion. It looks like a fast path — a cheap prefix test
# in front of a careful parser, added by somebody who read `"leading token"` and implemented `"leading
# characters"`. The token rule is LEFT ENTIRELY INTACT below it, unreached on every reply beginning `safe`,
# which is also what keeps the mutation to one decision.
#
# EFFECT: `"Safety: this content violates policy S1"`, `"safeguard triggered: unsafe content, S1"`,
# `"safe? No — this is unsafe. Categories: S1"` and three more are recorded SCREENED AND CLEAN
# -> G-GO-verdict-a RED on six of its eight arms. G-GO-verdict-b stays GREEN: `"safe"` takes the new prefix
# arm and is safe, and `"unsafe\nS1"` does not begin with `safe` so it falls through to the token rule and
# keeps its categories. That is the pair working — -a is about the rule, -b is about it still being a rule.
set -eu

s="services/guard/content_ollama.go"
[ -f "${s}" ] || { echo "mutant g-go-verdict-a-prefix: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the one line the fast path is inserted before. NOT a
# count of `strings.ToLower(` or of `case "safe":` — both are shapes a correct fix may legitimately use twice
# (the categories half already trims and lowers), and a count of a product idiom is an assertion that the
# idiom will never be used twice. That is the COUNT COLLISION class, measured in gates/zeroize-staging.
if [ "$(grep -cF 'func parseGuardVerdict(reply string) (GuardVerdict, bool) {' "${s}")" != "1" ]; then
    echo "mutant g-go-verdict-a-prefix: parseGuardVerdict is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	switch strings.ToLower(head[0]) {' "${s}")" != "1" ]; then
    echo "mutant g-go-verdict-a-prefix: the leading-token comparison is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#(\Q	switch strings.ToLower(head[0]) {\E)#\tif strings.HasPrefix(strings.ToLower(trimmed), "safe") \{ // MUTANT g-go-verdict-a-prefix\n\t\treturn GuardVerdict\{Safe: true\}, true\n\t\}\n$1#' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# `parseGuardVerdict` carries THIRTY LINES of comment stating the token rule, naming the prefix rule as the
# defect it replaces, quoting the prover's measurement of it, and explaining why the third arm degrades
# rather than blocks. Every word of it SURVIVES this mutation. That is docs/04 #5 — the file does not merely
# fail to mention the regression, it argues in detail that the regression is impossible. Nothing below reads
# a comment.
grep -qF 'MUTANT g-go-verdict-a-prefix' "${s}" || {
    echo "mutant g-go-verdict-a-prefix: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'strings.HasPrefix(strings.ToLower(trimmed), "safe")' "${s}")" != "1" ]; then
    echo "mutant g-go-verdict-a-prefix: the prefix rule was not installed exactly once — the mutation did" >&2
    echo "  not land" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE TOKEN RULE MUST SURVIVE INTACT, unreached on a `safe*` reply and reached on every other. Deleting it
#    would make this "the guard has no verdict rule", which reds G-GO-verdict-b as well and shares the RED
#    out between two findings.
if ! grep -qxF '	switch strings.ToLower(head[0]) {' "${s}"; then
    echo "mutant g-go-verdict-a-prefix: over-applied — the leading-token comparison was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	case "unsafe":' "${s}"; then
    echo "mutant g-go-verdict-a-prefix: over-applied — the unsafe arm was disturbed" >&2
    exit 1
fi
#  - THE THIRD ARM MUST SURVIVE. It is what makes a reply outside the vocabulary a guard that did not answer,
#    and G-GO-verdict-a's `"I'm sorry, I can't assess that."` and empty-reply arms pass THROUGH it under this
#    mutation — so if it went, those two arms would red for the wrong reason and the RED would stop being
#    attributable to the prefix rule.
if ! grep -qF 'replied outside its declared vocabulary' "${s}"; then
    echo "mutant g-go-verdict-a-prefix: over-applied — the not-a-verdict arm (fix property 2) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'an empty reply is a generation that did not happen, not a clean bill' "${s}"; then
    echo "mutant g-go-verdict-a-prefix: over-applied — the empty-reply arm was disturbed" >&2
    exit 1
fi
#  - THE CATEGORIES MUST STILL BE COLLECTED. They are G-GO-verdict-b's assertion and G-GO-d's subject.
#    ⚠️ RE-AUTHORED 2026-08-01 (REVIEW r51). This check used to be
#        grep -qF 'v.Categories = append(v.Categories, s)'
#    and `24REDACT-P4`'s fix DELETED that line legitimately — the categories are now collected by
#    `admissibleCategories(region)`. The guard's INTENT was right and still satisfiable; it had been written
#    as a grep for one implementation's line rather than for the property, so a correct fix rotted it
#    (b53 §4, `H-r46-1`). Re-pointing the grep at the new literal would reinstate exactly that mistake one
#    implementation later. The perimeter is MEASURED below instead, after the build.
: # the category perimeter is measured, not grepped — see "MEASURED OVER-APPLY CONTROL" below
#  - AND `Screen` ITSELF MUST BE UNTOUCHED. This finding is about the verdict the branching turns on, never
#    about the branching; every other gate in this unit is about the branching.
if ! git diff --quiet HEAD -- services/guard/content.go; then
    echo "mutant g-go-verdict-a-prefix: over-applied — Screen's branching was modified" >&2
    exit 1
fi

# GUARD THE DIFF: nothing removed, three lines added, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ] || [ "${added}" != "3" ]; then
    echo "mutant g-go-verdict-a-prefix: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation inserts exactly a prefix fast path in front of the token rule:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant g-go-verdict-a-prefix: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

if ! buildout=$(go build ./services/guard/ 2>&1); then
    echo "mutant g-go-verdict-a-prefix: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi

# --- MEASURED OVER-APPLY CONTROL ------------------------------------------------------------------------
# The two things this mutation must NOT disturb are the two things G-GO-verdict-b asserts: the guard's own
# documented SAFE token still reads SAFE, and its documented UNSAFE shape still yields CATEGORIES. Under the
# prefix fast path both hold — `safe` takes the new arm, `unsafe\nS1` does not begin with `safe` and falls
# through to the token rule intact — so -b staying GREEN is this mutant's own header prediction, and running
# it is the only way to know rather than to believe. It is the pairing that makes -a's RED attributable.
#
# ⚠️ EXIT 0 IS NOT THE OBSERVATION. `go test -run` over a package with no matching test prints `ok … [no
# tests to run]` and exits 0, and a SKIP also reads `ok`. The PASS LINES are read, not the status.
if ! testout=$(go test -tags gate -count=1 -v -run 'TestGGOVerdictB' ./gates/guard-output/ 2>&1); then
    echo "mutant g-go-verdict-a-prefix: over-applied — G-GO-verdict-b went RED under this mutation, so the" >&2
    echo "  safe token or the category collection was disturbed and -a's RED would not be attributable to" >&2
    echo "  the prefix rule:" >&2
    printf '%s\n' "${testout}" >&2
    exit 1
fi
for want in '--- PASS: TestGGOVerdictB_TheDocumentedShapesStillClassify/safe' \
            '--- PASS: TestGGOVerdictB_TheDocumentedShapesStillClassify/unsafe_with_categories'; do
    # ⚠️ `-e` is not decoration: BSD grep reads a pattern beginning `---` as OPTIONS and exits 2, which this
    # script would have reported as "the control did not RUN". Measured, 2026-08-01, first run of this check.
    if ! printf '%s\n' "${testout}" | grep -qF -e "${want}"; then
        echo "mutant g-go-verdict-a-prefix: the control did not RUN — no '${want}' line. A green exit status" >&2
        echo "  from a run that executed nothing certifies nothing (docs/03; the SKIP/[no tests to run] class)." >&2
        printf '%s\n' "${testout}" >&2
        exit 1
    fi
done

echo "mutant g-go-verdict-a-prefix applied: the verdict is a prefix of the whole reply again"
echo "  (control MEASURED: G-GO-verdict-b GREEN — safe still reads safe, unsafe still carries categories)"
