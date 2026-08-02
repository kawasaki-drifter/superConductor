#!/usr/bin/env sh
# MUTANT for G-L3.3g ARM 5 (obligation L3.3-7's tolerance half — the product accepts the citation form it
# renders, INCLUDING the form a model actually emits it in). The outer whitespace tolerance is deleted.
#
# THE DEFECT: the model writes its citations inside prose, so what arrives is `" <id> "` or `"[<id>]\n"` —
# the right id with a space or a newline around it. With the trimmed candidate gone none of those resolve, the
# citation is dropped as dangling, and a claim the corpus fully supports downgrades to "general reasoning,
# not grounded in your data" (ANSWER) or becomes the literal `UNKNOWN` (REPORT). That is `24GROUND-P2`'s
# defect — an appliance telling the operator it does not know something it does know — reached through the
# OVER-REFUSAL door of `docs/01` §7 instead of the drift door.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: `strings.TrimSpace` next to a verbatim candidate reads as redundant
# ("we already tried the string as written"), and the round that ships this deletion will be a round
# TIGHTENING the resolver — every gate in the tree stays green, so the only signal it removed anything is
# this arm. The product's own justification for the tolerance is the one this contract's first amendment gives
# for `CitableID`'s TrimSpace: one space in a hand-edited corpus, one newline out of a text pipeline.
#
# WHY THE ARM AND THIS MUTANT WERE WRITTEN AT THE ACCEPTANCE, AND MEASURED FIRST: the builder owed the hole
# (`H-b39-4`) and was right that no gate held the tolerance. I measured it rather than believing it — an
# `rsync -a` copy with this exact line deleted, copy destroyed after: `gates/L3/...` 5/5 ok, `verb-cite` ok,
# `SPINE` 6/6 ok, `guard-output` ok, `L2.3` ok. NOTHING WENT RED. The arm is what makes this mutation
# observable, and the mutation is the evidence that the arm is not decoration.
#
# EFFECT (MEASURED per form, and the measurement corrected what I first wrote here — the claim was "the
# first two forms" and it is ONE): G-L3.3g arm 5 fails on exactly its FIRST form, the padded BARE id
# (`" <id> "` does not resolve). Arms 1-4 pass and G-L3.3f stays green in all four arms — with the verbatim
# candidate still first, a colliding known-set still produces two candidates and still refuses, so this
# mutant removes a tolerance and not the injectivity.
#
# WHY THE PADDED LABEL SURVIVES IT, which is the part worth recording: `trimmed` is still COMPUTED and still
# handed to `unwrapCiteLabel`, so `" [<id>] "` is still unwrapped and still resolves. The outer trim has TWO
# consumers — the candidate list and the unwrap's input — and this mutation removes only the first. So the
# clause is not one property but two, and the second is held by arm 5's form 2 through the LABEL path, where
# `g-l33g-unwrap-with-its-own-delimiters` is the mutant that reds it. Stated because a reader would otherwise
# take arm 5 form 2 to be certified by this mutant, and it is not.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-l33g-outer-trim: ${f} missing" >&2; exit 1; }

# RE-ANCHORED AND RE-DERIVED 2026-08-02 (REVIEW r57). `24GROUND-P5` moved the candidate enumeration out of
# `resolutionCandidates` into `citationForms`, the ONE declaration of what this package reads a citation AS,
# and renamed the accumulator; every `consider(…)` anchor in this unit reported ROTTED. RE-DERIVE, NEVER
# RE-POINT: the property this mutant removes is *surrounding whitespace is tolerated on the citation as the
# model emitted it*, which is enumerated at exactly one place, and that place is the `add` of the trimmed
# form inside `citationForms`. The mutation's shape, its effect and its arm are unchanged.
outer='	add(trimmed)'
if [ "$(grep -cF "${outer}" "${f}")" != "1" ]; then
    echo "g-l33g-outer-trim: the trimmed form is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
# `trimmed` must remain USED after the deletion or the tree stops compiling and a compile-fail RED certifies
# nothing. The unwrap consumes it; asserted rather than remembered, because if that ever changes this mutant
# must delete the binding too.
if ! grep -qF 'if inner, wrapped := unwrapCiteLabel(trimmed); wrapped {' "${f}"; then
    echo "g-l33g-outer-trim: nothing else consumes `trimmed`, so removing this line leaves an unused" >&2
    echo "  variable and the tree will not build — re-author the mutation to drop the binding too" >&2
    exit 1
fi

BEFORE="${outer}" AFTER='	// MUTANT g-l33g-outer-trim: surrounding whitespace is no longer tolerated on a citation' \
    perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-l33g-outer-trim' "${f}" || {
    echo "g-l33g-outer-trim: marker absent — the mutation applied to nothing" >&2; exit 1; }
if grep -qF '	add(trimmed)' "${f}"; then
    echo "g-l33g-outer-trim: the trimmed form is still enumerated — the mutation did not land" >&2
    exit 1
fi

# Over-application: every other form survives, so the RED localises to the outer tolerance. The verbatim
# form is the slice SEED rather than a call — it is enumerated by construction, which is why it is asserted
# in that shape and not as an `add`.
for clause in '	forms := []string{cite}' '		add(inner)' '		add(strings.TrimSpace(inner))'; do
    if ! grep -qF "${clause}" "${f}"; then
        echo "g-l33g-outer-trim: over-applied — the enumerated form '${clause}' was disturbed too" >&2
        exit 1
    fi
done
if ! grep -qF 'if len(candidates) != 1 {' "${f}"; then
    echo "g-l33g-outer-trim: over-applied — the uniqueness test was disturbed, so G-L3.3f would red and" >&2
    echo "  the RED would stop being about the tolerance" >&2
    exit 1
fi
# And CitableID's own TrimSpace is a DIFFERENT property (L3.3-5, G-L3.3e) with its own mutant. Disturbing it
# here would red that gate too and merge two obligations into one uninterpretable failure.
if ! grep -qF 'func CitableID(id string) bool { return strings.TrimSpace(id) != "" }' "${f}"; then
    echo "g-l33g-outer-trim: over-applied — CitableID's whitespace test is a different obligation" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, in ONE product file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "g-l33g-outer-trim: the diff against HEAD is -${removed}/+${added} lines; the intended mutation" >&2
    echo "  replaces exactly the trimmed candidate with a comment (-1/+1):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- api services cmd | grep -v "^${f}$" || true)" ]; then
    echo "g-l33g-outer-trim: it touched a product file other than ${f}:" >&2
    git diff --name-only HEAD -- api services cmd >&2
    exit 1
fi

if ! buildout=$(go build ./api/grounding/ ./services/agent/ ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-l33g-outer-trim: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-l33g-outer-trim applied: a citation quoted with surrounding whitespace no longer resolves"
