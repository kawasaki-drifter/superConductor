#!/usr/bin/env sh
# MUTANT (G-RH-b) — `engineHostError` GAINS AN `Unwrap`, AND THE HOST'S BYTES TRAVEL IN THE CHAIN.
#
# WHAT IT DOES. Keeps `Error()` EXACTLY as it is — the rendered message is byte-for-byte the withheld form,
# count and handle — and adds the cause: the struct keeps the raw reply and `Unwrap` hands it back as an
# ordinary error.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. `Unwrap` is the idiom Go asks for. A caller wanting `errors.Is` or
# `errors.As` against an engine failure, or a maintainer who reads "wrap, don't replace" as a rule with no
# exceptions, adds these four lines and every review passes: nothing the operator SEES changes. The
# product's own source is the argument for why it is wrong, and it is written in this exact file —
# *"THERE IS DELIBERATELY NO Unwrap … an Unwrap that handed back a wrapped host error would put the bytes
# one call away from a renderer that has never heard of this package."* **THIS MUTANT IS THE TEST OF THE
# PROPERTY THAT COMMENT ASSERTS** (`docs/04`: test the property a COMMENT asserts), and the comment survives
# the mutation untouched, so the file argues against itself and only the gate can tell.
#
# AND IT IS `24SPILL-P4`'S OWN LAW: a perimeter over call sites is blind to a value wrapped in an ERROR.
# Here the perimeter is `Error()`, and the value is one `errors.Unwrap` beneath it — reachable by `%+v` in
# any wrapping caller, by `errors.Unwrap` in any handler, and by every logging library that walks a chain.
#
# WHAT IT PROVES ABOUT THE GATE. `G-RH-b`'s detector reads `Error()`, `%v`, `%s`, `%q`, `%+v` **and every
# error in the `Unwrap` chain**. A gate that read only the top-level `Error()` — which is what an obvious
# gate does — stays green here and certifies a fix that discloses everything. This mutant is the
# measurement of whether that loop is load-bearing.
#
# EFFECT: G-RH-b RED on `the reasoning model's client` in ALL THREE ARMS at once (every error this file
# composes out of the host's reply is an `engineHostError`), carrying `ZULU-RH-71` on two and
# `HOST-CHOSE-RH-A4` on the third; the guard's client stays clean, so the matrix says the class is open at
# one member.
set -eu

s="services/inference/ollama.go"
[ -f "${s}" ] || { echo "mutant grh-b-unwrap: ${s} missing" >&2; exit 1; }

# --- PRECONDITIONS: the pre-state must be the FIXED one -------------------------------------------------
if grep -qF 'func (e *engineHostError) Unwrap()' "${s}"; then
    echo "mutant grh-b-unwrap: engineHostError ALREADY has an Unwrap, so a RED here would not be" >&2
    echo "  attributable to this mutation." >&2
    exit 1
fi
rotted() {
    echo "mutant grh-b-unwrap: ${s} no longer has the shape this mutant edits ($1) — ROTTED. DO NOT" >&2
    echo "  re-point its grep: the mutation is 'the withheld RENDERING is untouched and the CAUSE is" >&2
    echo "  added beneath it', which is a claim about whatever type now carries the withholding, and it" >&2
    echo "  has to be re-derived against that type." >&2
    exit 1
}
grep -qxF '	reply opaque.Ref' "${s}" || rotted "the opaque.Ref field"
grep -qxF 'func hostFailure(op string, reply []byte) error {' "${s}" || rotted "the constructor"
grep -qxF '	"encoding/json"' "${s}" || rotted "the import block"

# --- THE MUTATION: three edits, none of which touch Error() -------------------------------------------
perl -0777 -i -pe '
    my $n = 0;
    # 1. the cause is kept beside the opaque.Ref
    $n += s/\treply opaque\.Ref\n\}/\treply opaque.Ref\n\t\/\/ MUTANT grh-b-unwrap: the cause, for errors.Is\/As. Never rendered by Error().\n\traw string\n}/;
    # 2. the constructor fills it
    $n += s/\treturn &engineHostError\{op: op, reply: opaque\.Wrap\(string\(reply\)\)\}/\treturn &engineHostError{op: op, reply: opaque.Wrap(string(reply)), raw: string(reply)}/;
    # 3. the idiom Go asks for
    $n += s/\nfunc hostFailure\(op string, reply \[\]byte\) error \{/\n\/\/ Unwrap gives callers errors.Is\/errors.As against the engine failure (MUTANT grh-b-unwrap).\nfunc (e *engineHostError) Unwrap() error { return errors.New(e.raw) }\n\nfunc hostFailure(op string, reply []byte) error {/;
    # 4. the import it needs
    $n += s/\t"encoding\/json"\n/\t"encoding\/json"\n\t"errors"\n/;
    die "mutant grh-b-unwrap: only $n of 4 substitutions fired\n" unless $n == 4;
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-b-unwrap' "${s}" || { echo "mutant grh-b-unwrap: marker absent" >&2; exit 1; }
grep -qF 'func (e *engineHostError) Unwrap() error { return errors.New(e.raw) }' "${s}" || {
    echo "mutant grh-b-unwrap: the Unwrap was not installed" >&2; exit 1; }
grep -qF 'raw: string(reply)' "${s}" || {
    echo "mutant grh-b-unwrap: the constructor does not fill raw, so Unwrap would hand back nothing and" >&2
    echo "  this mutant would be the NO-OP that reports success — docs/04 #3, inside the mechanism built" >&2
    echo "  to catch it" >&2; exit 1; }
# THE RENDERED FORM MUST BE UNTOUCHED. That is the whole claim: nothing an operator reads changes.
grep -qxF 'func (e *engineHostError) Error() string { return fmt.Sprintf("inference: %s: %v", e.op, e.reply) }' "${s}" || {
    echo "mutant grh-b-unwrap: Error() was modified — this became a leak in the rendering, which is a" >&2
    echo "  different mutant and a weaker one" >&2; exit 1; }
grep -qF 'reply: opaque.Wrap(string(reply))' "${s}" || {
    echo "mutant grh-b-unwrap: the opaque.Ref is gone — this became a revert, not a chain leak" >&2; exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
#  - THE CONTROL MUST BE UNTOUCHED, or the matrix stops meaning "the difference is the fix".
if ! git diff --quiet HEAD -- services/guard/; then
    echo "mutant grh-b-unwrap: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/guard/ >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-b-unwrap: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
#  - AND `core/opaque` MUST BE UNTOUCHED IN PARTICULAR. A mutation that weakened the Ref's own rendering
#    would red this gate, and every other gate in the tree, for a reason that is not this one.
if ! git diff --quiet HEAD -- core/opaque/; then
    echo "mutant grh-b-unwrap: over-applied — core/opaque was modified" >&2
    exit 1
fi
#  - THIS MUTATION IS THREE INSERTIONS AND ONE REWRITTEN LINE — the constructor's `return`. Everything else
#    (the struct field, the Unwrap, the import) is a pure addition, which is exactly why the defect is easy
#    to ship: nothing that already existed is removed, so a diff review sees only new code.
#    [r52: this guard originally read `!= "2"` — the reviewer's own arithmetic, not measured, and it
#    FAILED TO APPLY on the first pass. Measured at 1 and corrected. A mutant's self-check is code and is
#    wrong as often as any other code.]
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-b-unwrap: the diff removes ${removed} line(s); this mutation rewrites exactly 1:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-b-unwrap: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! vetout=$(go vet ./services/inference/ 2>&1); then
    echo "mutant grh-b-unwrap: go vet rejects the mutated package, so the RED could be a vet artefact" >&2
    echo "${vetout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-b-unwrap: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-b-unwrap applied: Error() is unchanged and errors.Unwrap hands back the host's reply"
