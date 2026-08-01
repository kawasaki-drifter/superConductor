#!/usr/bin/env sh
# MUTANT (G-OPQ-b, clause b2) — THE HANDLE STOPS DEPENDING ON THE VALUE, AND EVERY DOCUMENT LOOKS LIKE
# EVERY OTHER DOCUMENT.
#
# WHAT IT DELETES. The MAC is fed a domain-separation string instead of the value. The handle is still
# keyed per process (b3 green), still identical for the same value within a boot (b1 green — trivially, it
# is identical for EVERYTHING), still 8 bytes of hex, still non-disclosing. It has simply stopped being
# about anything.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT AND NOT A STRAW MAN. It is the ordinary shape of a wrong-variable
# slip, and this is the exact edit that produces it: someone adds domain separation to the MAC —
#
#       mac.Write([]byte("opaque-handle-v1"))   // domain separation
#       mac.Write([]byte(v))
#
# — and the second line is lost to a rebase, a bad merge, or a hand-applied review comment. Nothing
# downstream complains. The type still compiles, the package tests that check "the handle is not the value"
# still pass, every log line still carries a plausible sixteen-hex-character token, and the reviewer reading
# the diff sees a security improvement being added rather than a value being dropped. This is `docs/04` #3
# in one line: a mechanism that reports success while referring to nothing.
#
# AND IT IS SILENT AT THE ONLY PLACE IT MATTERS. The operator reading `target.log` after an incident sees
# four withheld lines carrying one handle and concludes the failure was about one document. It was about
# four. A gate that asserted only "the handle correlates" (b1) and "the handle is not an oracle" (b3) would
# call this the most secure handle in the tree.
#
# G-OPQ-b must go RED on b2 specifically, with b1 and b3 passing in the same run. G-OPQ-a is untouched.
set -eu

perl -0777 -i -pe 's/\t_, _ = mac\.Write\(\[\]byte\(v\)\) \/\/ hash\.Hash.s Write never returns an error \(documented, stdlib-wide\)/\t_, _ = mac.Write([]byte("opaque-handle-v1")) \/\/ MUTANT gopq-b: domain separation added, the value dropped/' core/opaque/opaque.go

# --- Verify against CODE. ---------------------------------------------------------------------------
if ! grep -qF 'mac.Write([]byte("opaque-handle-v1")) // MUTANT gopq-b' core/opaque/opaque.go; then
    echo "gopq-b-the-handle-forgets-the-value: mutation did not apply — the MAC input was not replaced" >&2
    exit 1
fi
if grep -qF 'mac.Write([]byte(v))' core/opaque/opaque.go; then
    echo "gopq-b-the-handle-forgets-the-value: PARTIAL — the value still reaches the MAC, so handles still" >&2
    echo "                                     distinguish and this mutant has deleted nothing" >&2
    exit 1
fi
# The keyed construction must survive: the claim is that the handle forgot the VALUE, not that it stopped
# being keyed. If the key had gone too, b3 would red and this would be the other mutant wearing this name.
if ! grep -qF 'hmac.New(sha256.New, handleKey)' core/opaque/opaque.go; then
    echo "gopq-b-the-handle-forgets-the-value: precondition broken — the handle is no longer keyed" >&2
    exit 1
fi
exit 0
