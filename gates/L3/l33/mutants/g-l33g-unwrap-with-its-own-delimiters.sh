#!/usr/bin/env sh
# MUTANT for G-L3.3g (obligation L3.3-7). THE SECOND AUTHOR, RE-INTRODUCED: the acceptance half stops
# deriving the delimiters from the one declaration and knows a bracket of its own.
#
# THE DEFECT: `beae5378`'s whole mechanism is that `citeOpen`/`citeClose` are declared ONCE and both
# directions derive from them, so *"the product accepts the citation form it itself renders"* cannot be
# broken by two authors drifting. This mutant makes the unwrap independent of the render again. The render
# still emits `[<id>]`; the unwrap now looks for `(<id>)`; the model quotes what it was shown and is refused.
#
# WHY IT IS A REAL SHIPPABLE DEFECT AND NOT THEATRE: it is the state the product was IN, one level up. The
# render lived in services/guard and the acceptance in api/grounding and nothing compared them — this is
# that same disagreement moved inside one file, which is exactly how it would come back. The source comment
# forbids it in as many words: *"the unwrap cannot come to know a bracket independently of the render"*, and
# `docs/04` #14 is testing what a comment asserts rather than what the code does.
#
# THIS IS THE MUTANT THE BUILDER PROPOSED and its phrasing was precise: perturb the delimiters *"so that
# CiteLabel and ResolveCitation DISAGREE"*. It is worth separating from the version the queue's shorthand
# had compressed it to — "perturb the SHARED delimiters" — because perturbing the shared DECLARATION
# changes both directions at once, keeps them in agreement, and reds nothing. That is the prover's warning
# at 24GROUND-P3 and it is right; it is a warning about the shorthand, not about the builder's mutation.
# Agreement is the property. A mutation that preserves it certifies nothing.
#
# RE-AUTHORED 2026-08-01 at the 24GROUND-P3 acceptance, and the rot was intrinsic rather than gratuitous:
# `d7d712a6` moved the unwrap out of `ResolveCitation`'s body and into `unwrapCiteLabel`, a function whose
# whole job is the delimiters. The mutation is unchanged in meaning and is now expressed against that one
# function — arguably where it always belonged. The builder said it did not shape the fix to keep an exam's
# grep happy, and that is the correct order: a fix written to preserve a mutant's anchor string is the exam
# learning the implementation's shape, backwards.
#
# MEASURED EFFECT (`--apply-all gates/L3/l33`, arms read individually and recorded in
# REVIEW-24GROUND-P3-accept.md), and it is WIDER than the pre-fix version of this mutant claimed — in two
# ways, both measured rather than reasoned. G-L3.3g arms 1, 3 AND 5 fail: the assembly refuses the label the
# product renders (arm 1), the production seam's own invitation does not resolve (arm 3), and the PADDED
# label of arm 5 goes with them, because every one of those inputs reaches `known` only through the unwrap.
# Arm 2 (the bare form) and arm 4 (the refusal set) still pass, so the RED is about the LABEL path
# specifically. **Arm 5's inclusion was not predicted when this header was first written — the arm did not
# exist yet — and it is stated rather than quietly absorbed: it is the second consumer of the outer trim,
# which `g-l33g-drop-the-outer-trim` does NOT cover.**
# **AND G-L3.3f REDS TOO, which is not over-application but the finding itself:** with the unwrap looking
# for `(`, the string `[<victim>]` is no longer read as the victim's LABEL, so it is read as the PLANT's
# bare id — which is in `known` — and it resolves to the plant. Breaking the label's one-author property
# re-opens 24GROUND-P3's redirect. The two obligations are not independent in that direction, and the
# mutant is recorded against G-L3.3g because that is the property the mutation deletes.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-l33g-own-delimiters: ${f} missing" >&2; exit 1; }

pre='	if !strings.HasPrefix(s, citeOpen) || !strings.HasSuffix(s, citeClose) {'
slice='	return s[len(citeOpen) : len(s)-len(citeClose)], true'
if [ "$(grep -cF "${pre}" "${f}")" != "1" ]; then
    echo "g-l33g-own-delimiters: the unwrap's delimiter test is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF "${slice}" "${f}")" != "1" ]; then
    echo "g-l33g-own-delimiters: the unwrap slice is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE="${pre}" AFTER='	if !strings.HasPrefix(s, "(") || !strings.HasSuffix(s, ")") { // MUTANT g-l33g-own-delimiters: the unwrap knows a bracket of its own' \
    perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"
BEFORE="${slice}" AFTER='	return s[1 : len(s)-1], true' \
    perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33g-own-delimiters' "${f}" || {
    echo "g-l33g-own-delimiters: marker absent — the mutation applied to nothing" >&2; exit 1; }
if [ "$(grep -cF 'strings.HasPrefix(s, "(")' "${f}")" != "1" ]; then
    echo "g-l33g-own-delimiters: the independent delimiter was not installed exactly once" >&2
    exit 1
fi
if grep -qF 'strings.HasPrefix(s, citeOpen)' "${f}"; then
    echo "g-l33g-own-delimiters: the unwrap still derives from the declaration — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'return s[1 : len(s)-1], true' "${f}")" != "1" ]; then
    echo "g-l33g-own-delimiters: the independent slice was not installed exactly once, so the unwrap may" >&2
    echo "  still be deriving its OFFSETS from the declaration while testing its own bracket" >&2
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
# And the bare form must survive, or arm 2 reds too and the RED stops localising to the label. The bare
# form is the VERBATIM one plus its trimmed sibling; both are asserted, because dropping either one would
# change which arms fail and this mutant's recorded effect would stop being true.
#
# RE-DERIVED 2026-08-02 (REVIEW r57). This mutant's MUTATION never rotted — it targets `unwrapCiteLabel`,
# which `24GROUND-P5` did not touch. What rotted is this guard, because the enumeration it quantifies over
# moved into `citationForms`. The question it asks is identical: are the two bare forms still enumerated?
# The verbatim one is now the slice SEED rather than a call, so it is asserted in that shape.
if ! grep -qF '	forms := []string{cite}' "${f}"; then
    echo "g-l33g-own-delimiters: over-applied — the verbatim form was disturbed" >&2
    exit 1
fi
if ! grep -qF '	add(trimmed)' "${f}"; then
    echo "g-l33g-own-delimiters: over-applied — the trimmed form was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: two lines out, two in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "2" ]; then
    echo "g-l33g-own-delimiters: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the unwrap's delimiter test and its slice (-2/+2):" >&2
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
