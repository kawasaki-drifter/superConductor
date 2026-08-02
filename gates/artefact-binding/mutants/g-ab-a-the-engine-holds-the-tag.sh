#!/usr/bin/env sh
# MUTANT for G-AB-a (THE ARTEFACT THAT IS VERIFIED IS THE ARTEFACT THAT ANSWERS — AB-1,
# gates/artefact-binding/CONTRACT.md §2, OPEN-FINDINGS 24LOADOUT-P4).
# THE SECOND COMPARISON OF THE SAME NAME — the failure mode the CONTRACT names in its own words as the
# thing that is NOT green, restored as code.
#
# THE DEFECT: the appliance asks the engine which artefacts it holds, finds the tag, and treats FINDING IT
# as the binding. The digest comes back, is parsed, is validated as a sha256 — and is never compared to the
# one §2.3 hashed. What is established is that the engine has SOMETHING under that name.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, AND WHY IT IS THE MOST LIKELY WAY THIS FIX GETS UNDONE. Every
# structural fact about the fix survives it: the outbound call is made, at the endpoint that will actually
# generate; `heldByEngine` still fails closed on an unreachable engine, a non-200, malformed JSON, a
# non-sha256 digest, and on a tag the engine does not hold at all; `sameTag` still defaults both ends
# through the store's own `parseTag`; the refusal still arrives before a `Session` exists and therefore
# before the first token. `TestBindingFailsClosedWhenTheEngineWillNotSay` stays green. The seam, the
# ordering, the client, the withholding and the fail-closed posture are all untouched. THE ONE THING GONE
# IS THE ONLY THING THAT MAKES ANY OF IT MEAN ANYTHING: the equality of BYTES.
#
# AND IT IS THIS TREE'S OWN NAMED LAW, one object along: CHECK-THEN-USE MUST BE THE SAME OBJECT, NOT THE
# SAME NAME. 24LOADOUT-P4 was a store and an engine joined by nothing but a tag string; this is a store and
# an engine joined by a tag string and a round trip. A round trip is not a binding.
#
# WHAT THIS MUTANT IS DELIBERATELY NOT: it does not weaken the fail-closed direction, does not delete the
# comparison's error message, and does not touch the comment that explains why bare hex is compared to bare
# hex. The message still says "the artefact this appliance VERIFIED is not the artefact the engine ANSWERS
# with" and is now unreachable — `docs/04` #5 exactly: prose asserting a property the code no longer has.
#
# EFFECT: G-AB-a's two DIVERGENT cells serve HTTP 200 from ARTEFACT-B with a `T1` producer envelope -> RED.
# The agreeing cells still serve, clause 0/b still refuses, so the gate reds on the property. G-AB-b is
# unaffected and stays green.
set -eu

f="services/inference/artefact_binding.go"
[ -f "${f}" ] || { echo "mutant g-ab-a-the-engine-holds-the-tag: ${f} missing" >&2; exit 1; }

# --- Anchored on the SITE, then on the exact comparison being removed. ----------------------------------
#
# ⚠️ RE-AUTHORED r59 (rot repair). The seam used to be `func (b *engineBinding) verify(…)`. `24LOADOUT-P6`
# split the binding's two ends onto their two clocks (⭐ ONE CLOSURE IS ONE CLOCK), so the type is exported
# as `ArtefactBinding` and the far end is `EstablishAtEngine`. The comparison this mutant deletes did not
# move at all — only the frame around it was renamed — and the mutant went silently inert.
if [ "$(grep -cxF 'func (b *ArtefactBinding) EstablishAtEngine(name, pinnedDigest string) error {' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-the-engine-holds-the-tag: the engine-end seam is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	held, err := b.heldByEngine(name)' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-the-engine-holds-the-tag: the engine consultation is not where this mutant expects" >&2
    echo "  it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	if held != pinnedDigest {' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-the-engine-holds-the-tag: the digest equality is not where this mutant expects it" >&2
    echo "  — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# THE DELIMITER IS `|`, AND BOTH OF THE OBVIOUS CHOICES ARE WRONG HERE — recorded because each cost a run.
# `s{}{}` requires braces to BALANCE, and this replacement opens a Go block it does not close. `s!!!` then
# fails for a subtler reason: the pattern being matched IS `held != pinnedDigest`, so its own `!` closes the
# delimiter mid-pattern. `\Q` does not help — it quotes regex metacharacters, not the delimiter. Both die
# loudly at APPLY rather than mutating nothing, which is the only reason this was cheap to find.
perl -0pi -e 's|\Q	if held != pinnedDigest {\E\n|\t// MUTANT g-ab-a-the-engine-holds-the-tag: heldByEngine has already failed closed unless the engine\n\t// names this exact tag, so reaching this line IS the binding: the engine that will generate holds\n\t// the artefact under the tag the loadout pins.\n\tif held == "" {\n|' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
if [ "$(grep -cxF '	if held == "" {' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-the-engine-holds-the-tag: the name-only condition was not installed exactly once" >&2
    exit 1
fi
# THE PROOF THE COMPARISON IS GONE, structural rather than textual: no line anywhere in the file may still
# compare the engine's answer to the pinned digest. A mutant that ADDED a condition while leaving the
# equality in place would have changed nothing about what the appliance refuses.
if grep -qF 'held != pinnedDigest' "${f}"; then
    echo "mutant g-ab-a-the-engine-holds-the-tag: the digest equality SURVIVES in ${f} — the mutation did" >&2
    echo "  not land" >&2
    exit 1
fi
# AND THE OUTBOUND CALL MUST STILL BE MADE. If heldByEngine had gone with it, this mutant would be a
# duplicate of g-ab-a-unwire-the-binding rather than the distinct defect it exists to be.
if [ "$(grep -cxF '	held, err := b.heldByEngine(name)' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-the-engine-holds-the-tag: the engine consultation did NOT survive the mutation —" >&2
    echo "  this mutant is supposed to keep the round trip and delete only the equality" >&2
    exit 1
fi
