#!/usr/bin/env sh
# MUTANT (G-RFT-d) — THE BOOT/SEAM VERIFIER STOPS CLASSIFYING. THE MARKS SURVIVE AND NOBODY READS THEM.
#
# `Store.VerifyRecord` is the oracle of `attestRecord`, cmd/scd's BOOT/SEAM detector — 24REC-P10's subject
# and 24REC-P11's. Its half of the fix is two tokens: the named result `(err error)` and a one-line top-level
# `defer` that runs `attestationOutcome` OUTSIDE `withheldEngineWords`. This mutant takes both off and
# restores the pre-fix signature exactly.
#
# THE STORY. A named result whose only consumer is a one-line defer is the single most-refactored-away idiom
# in Go. `err` is never referenced in the body; a reader sees `return withheldEngineWords(...)` and a result
# name that appears nowhere, and "unnamed results are clearer here" is a code-review comment somebody makes
# every week. `go vet` says nothing — a named result is not an error — `gofmt` is clean, and every non-gate
# test passes. The marks `readFailed` leaves are all still there; there is simply nothing left that reads
# them on this path.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS, AND THE RED ATTRIBUTES TO ONE DETECTOR. Measured at
# acceptance: d1's matrix shows `record.time_unix_ns` and `record_anchor.count` `not-pub ✗` under
# `attestRecord` ONLY, with `recordEnvelope`'s column entirely `PUB ✓` — because Append's own defer is
# untouched. d2 reds too, and it can only red here, because VerifyRecord is the only oracle it drives.
#
# ⭐ THIS IS THE MUTANT THAT MAKES "AT EVERY DETECTOR" MEAN SOMETHING. CONTRACT.md §1 quantifies over the
# DETECTOR axis and G-RFT-b enumerates it from the package; a fix wired at one of the two would satisfy a
# gate that drove either one alone. Its twin `g-rft-d-the-writer-stops-classifying` removes the other, and
# the pair is what shows d1 grades the product of the axes rather than a diagonal of it.
#
# ⚠️ IT MUST NOT TOUCH Append's DEFER, in store.go — asserted untouched after, by file.
#
# Verified against CODE: the anchor is the FUNCTION HEADER AND ITS FIRST STATEMENT together, so a mutation
# that hit some other defer cannot pass the self-check. No comment is consulted.
set -eu
f=services/knowledge/record_chain.go
g=services/knowledge/store.go

head='func (s *Store) VerifyRecord(ctx context.Context) (err error) {'
defr='	defer func() { err = s.attestationOutcome(ctx, err) }()'
bare='func (s *Store) VerifyRecord(ctx context.Context) error {'

if [ "$(grep -cF "${head}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-boot-verifier-stops-classifying: VerifyRecord's header is not in ${f} in the shape" >&2
    echo "    this mutant rewrites (expected exactly 1 occurrence of the named-result form). Re-author." >&2
    exit 1
fi
if [ "$(grep -cF "${defr}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-boot-verifier-stops-classifying: the classifying defer is not in ${f} exactly once." >&2
    echo "    Re-author against the shape it has now." >&2
    exit 1
fi
if [ "$(grep -cF "${defr}" "${g}")" -ne 1 ]; then
    echo "g-rft-d-the-boot-verifier-stops-classifying: Append's classifying defer is not in ${g} in the" >&2
    echo "    shape this mutant asserts it leaves alone. Re-author." >&2
    exit 1
fi

# Header AND its immediately-following defer, matched as ONE unit: the defer line alone appears in store.go
# too, and an anchor that could match either is an anchor that names nothing.
perl -0pi -e 's/func \(s \*Store\) VerifyRecord\(ctx context\.Context\) \(err error\) \{\n\tdefer func\(\) \{ err = s\.attestationOutcome\(ctx, err\) \}\(\)\n/func (s *Store) VerifyRecord(ctx context.Context) error {\n/' "${f}"

if grep -qF "${head}" "${f}"; then
    echo "g-rft-d-the-boot-verifier-stops-classifying: VerifyRecord still has its named result — the" >&2
    echo "    mutation did not apply." >&2
    exit 1
fi
if [ "$(grep -cF "${bare}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-boot-verifier-stops-classifying: the pre-fix signature is not there either — the" >&2
    echo "    edit landed somewhere unintended." >&2
    exit 1
fi
if grep -qF "${defr}" "${f}"; then
    echo "g-rft-d-the-boot-verifier-stops-classifying: a classifying defer survives in ${f}. The header" >&2
    echo "    was rewritten without its defer, which would not compile and is not a gate verdict." >&2
    exit 1
fi
# THE WRITER'S HALF MUST SURVIVE, or the RED cannot attribute to the BOOT/SEAM detector.
if [ "$(grep -cF "${defr}" "${g}")" -ne 1 ]; then
    echo "g-rft-d-the-boot-verifier-stops-classifying: Append's defer in ${g} was disturbed. This mutant" >&2
    echo "    must unwire ONE detector, or d1's per-detector attribution says nothing." >&2
    exit 1
fi
exit 0
