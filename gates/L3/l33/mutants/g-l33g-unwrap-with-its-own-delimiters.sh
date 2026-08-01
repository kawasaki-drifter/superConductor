#!/usr/bin/env sh
# MUTANT for G-L3.3g (obligation L3.3-7). THE SECOND AUTHOR, RE-INTRODUCED: the acceptance half stops
# deriving the delimiters from the one declaration and knows a bracket of its own.
#
# THE DEFECT: `beae5378`'s whole mechanism is that `citeOpen`/`citeClose` are declared ONCE and both
# directions derive from them, so `ResolveCitation(CiteLabel(id), known) == id` cannot be broken by two
# authors drifting. This mutant makes the unwrap independent of the render again. The render still emits
# `[<id>]`; the unwrap now looks for `(<id>)`; the model quotes what it was shown and is refused.
#
# WHY IT IS A REAL SHIPPABLE DEFECT AND NOT THEATRE: it is the state the product was IN, one level up. The
# render lived in services/guard and the acceptance in api/grounding and nothing compared them — this is
# that same disagreement moved inside one file, which is exactly how it would come back. The source comment
# forbids it in as many words: *"the unwrap is not allowed to know a bracket independently of the render"*,
# and `docs/04` #14 is testing what a comment asserts rather than what the code does.
#
# THIS IS THE MUTANT THE BUILDER PROPOSED and its phrasing was precise: perturb the delimiters *"so that
# CiteLabel and ResolveCitation DISAGREE"*. It is worth separating from the version the queue's shorthand
# had compressed it to — "perturb the SHARED delimiters" — because perturbing the shared DECLARATION
# changes both directions at once, keeps them in agreement, and reds nothing. That is the prover's warning
# at 24GROUND-P3 and it is right; it is a warning about the shorthand, not about the builder's mutation.
# Agreement is the property. A mutation that preserves it certifies nothing.
#
# EFFECT: G-L3.3g arm 1 (the assembly accepts the rendered label) and arm 3 (render and recognise are one
# object, observed through the production seam) both fail, while arm 2 (the bare form, branch 1) and arm 4
# (the refusal set) still pass — so the RED is about the LABEL half specifically.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-l33g-own-delimiters: ${f} missing" >&2; exit 1; }

pre='	if strings.HasPrefix(id, citeOpen) && strings.HasSuffix(id, citeClose) && len(id) > len(citeOpen)+len(citeClose) {'
inn='		inner := strings.TrimSpace(id[len(citeOpen) : len(id)-len(citeClose)])'
if [ "$(grep -cF "${pre}" "${f}")" != "1" ]; then
    echo "g-l33g-own-delimiters: the unwrap guard is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF "${inn}" "${f}")" != "1" ]; then
    echo "g-l33g-own-delimiters: the unwrap slice is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE="${pre}" AFTER='	if strings.HasPrefix(id, "(") && strings.HasSuffix(id, ")") && len(id) > 2 { // MUTANT g-l33g-own-delimiters: the unwrap knows a bracket of its own' \
    perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"
BEFORE="${inn}" AFTER='		inner := strings.TrimSpace(id[1 : len(id)-1])' \
    perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33g-own-delimiters' "${f}" || {
    echo "g-l33g-own-delimiters: marker absent — the mutation applied to nothing" >&2; exit 1; }
if [ "$(grep -cF 'strings.HasPrefix(id, "(")' "${f}")" != "1" ]; then
    echo "g-l33g-own-delimiters: the independent delimiter was not installed exactly once" >&2
    exit 1
fi
if grep -qF 'strings.HasPrefix(id, citeOpen)' "${f}"; then
    echo "g-l33g-own-delimiters: the unwrap still derives from the declaration — the mutation did not land" >&2
    exit 1
fi

# Over-application, and this is the guard that makes the mutant mean what it says. THE RENDER MUST BE
# UNTOUCHED: the whole claim is that the two halves DISAGREE. If CiteLabel were changed too they would
# agree again, the round trip would hold, and the mutant would apply cleanly and red NOTHING — the silent
# no-op this project has shipped before (docs/04 #3 inside the mechanism built to catch it).
if ! grep -qF 'func CiteLabel(id string) string { return citeOpen + id + citeClose }' "${f}"; then
    echo "g-l33g-own-delimiters: over-applied — CiteLabel was changed too, so render and recognise would" >&2
    echo "  AGREE again and this mutant would certify nothing" >&2
    exit 1
fi
if ! grep -qF 'citeOpen  = "["' "${f}"; then
    echo "g-l33g-own-delimiters: over-applied — the delimiter declaration itself was changed" >&2
    exit 1
fi
# And branch 1 must survive, or arm 2 (the bare form) reds too and the RED stops localising to the label.
if ! grep -qF 'if Citable(id, known) {' "${f}"; then
    echo "g-l33g-own-delimiters: over-applied — the bare-id branch was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: two lines out, two in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "2" ]; then
    echo "g-l33g-own-delimiters: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the unwrap's guard and its slice (-2/+2):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "g-l33g-own-delimiters: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi

if ! buildout=$(go build ./api/grounding/ ./services/agent/ ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-l33g-own-delimiters: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-l33g-own-delimiters applied: the product renders [id] and accepts (id) — the two authors are back"
