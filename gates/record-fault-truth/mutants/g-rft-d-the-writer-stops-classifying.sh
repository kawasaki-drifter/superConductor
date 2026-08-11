#!/usr/bin/env sh
# MUTANT (G-RFT-d) — THE WRITER STOPS CLASSIFYING. THE TWIN OF g-rft-d-the-boot-verifier-stops-classifying,
# ON THE OTHER DETECTOR.
#
# `Store.Append` is the oracle of `recordEnvelope`, cmd/scd's WRITER detector — the one that has carried the
# `errors.Is` guard since 24REC-P8. Its half of 24REC-P11 is the same two tokens: a named result and a
# top-level defer running `attestationOutcome` outside `withheldEngineWords`. This mutant takes both off.
#
# THE STORY IS THE SAME REFACTOR AND SHARPER HERE, because on this function the defer looks positively
# dangerous: `Append`'s error space is much wider than an attestation — an invalid envelope, a failed
# marshal, a connection that would not open, an INSERT that would not commit — and a reader who has not
# noticed that `attestationOutcome` ASKS FOR THE MARK before classifying anything reasonably concludes that
# a blanket defer here would publish a record fault over a malformed envelope, and removes it. That reader
# is wrong for a reason that lives in a different function, which is exactly the kind of wrongness a gate
# has to catch instead of a review.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS, AND THE RED ATTRIBUTES TO THE OTHER DETECTOR. Measured at
# acceptance: d1 reds naming 2 cells, and they are `recordEnvelope`'s — `attestRecord`'s column stays
# entirely `PUB ✓` because VerifyRecord's defer is untouched. d2 stays GREEN, correctly: it drives the boot
# verifier only, and a unit whose writer half is unwired must not be certified by the arm that never asks
# the writer anything.
#
# ⭐ WITH ITS TWIN THIS IS WHAT MAKES "AT EVERY DETECTOR" MEAN SOMETHING (CONTRACT.md §1). Either mutant
# alone leaves the other detector correct; a gate that drove one detector would stay green under one of the
# two, and that gate would certify a half-wired fix.
#
# ⚠️ IT MUST NOT TOUCH VerifyRecord's DEFER, in record_chain.go — asserted untouched after, by file.
#
# Verified against CODE: the anchor is the FUNCTION HEADER AND ITS FIRST STATEMENT together. No comment is
# consulted.
set -eu
f=services/knowledge/store.go
g=services/knowledge/record_chain.go

head='func (s *Store) Append(ctx context.Context, e envelope.Envelope) (err error) {'
defr='	defer func() { err = s.attestationOutcome(ctx, err) }()'
bare='func (s *Store) Append(ctx context.Context, e envelope.Envelope) error {'

if [ "$(grep -cF "${head}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-writer-stops-classifying: Append's header is not in ${f} in the shape this mutant" >&2
    echo "    rewrites (expected exactly 1 occurrence of the named-result form). Re-author." >&2
    exit 1
fi
if [ "$(grep -cF "${defr}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-writer-stops-classifying: the classifying defer is not in ${f} exactly once." >&2
    exit 1
fi
if [ "$(grep -cF "${defr}" "${g}")" -ne 1 ]; then
    echo "g-rft-d-the-writer-stops-classifying: VerifyRecord's classifying defer is not in ${g} in the" >&2
    echo "    shape this mutant asserts it leaves alone. Re-author." >&2
    exit 1
fi

perl -0pi -e 's/func \(s \*Store\) Append\(ctx context\.Context, e envelope\.Envelope\) \(err error\) \{\n\tdefer func\(\) \{ err = s\.attestationOutcome\(ctx, err\) \}\(\)\n/func (s *Store) Append(ctx context.Context, e envelope.Envelope) error {\n/' "${f}"

if grep -qF "${head}" "${f}"; then
    echo "g-rft-d-the-writer-stops-classifying: Append still has its named result — the mutation did not" >&2
    echo "    apply." >&2
    exit 1
fi
if [ "$(grep -cF "${bare}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-writer-stops-classifying: the pre-fix signature is not there either — the edit" >&2
    echo "    landed somewhere unintended." >&2
    exit 1
fi
if grep -qF "${defr}" "${f}"; then
    echo "g-rft-d-the-writer-stops-classifying: a classifying defer survives in ${f}. The header was" >&2
    echo "    rewritten without its defer, which would not compile and is not a gate verdict." >&2
    exit 1
fi
# THE BOOT/SEAM HALF MUST SURVIVE, or the RED cannot attribute to the WRITER.
if [ "$(grep -cF "${defr}" "${g}")" -ne 1 ]; then
    echo "g-rft-d-the-writer-stops-classifying: VerifyRecord's defer in ${g} was disturbed. This mutant" >&2
    echo "    must unwire ONE detector, or d1's per-detector attribution says nothing." >&2
    exit 1
fi
exit 0
