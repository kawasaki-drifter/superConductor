#!/usr/bin/env sh
# MUTANT (G-L23j) — THE SILENT DOWNGRADE: the operator asserts `-se-custody`, the persistent SE key cannot
# be obtained, and instead of REFUSING the box quietly seals under the PBKDF2 software interim and reports
# the mission provisioned.
#
# This is the v1 lie wearing the shipping default's clothes, and it is the single most plausible bug
# someone could ship here — it reads as resilience ("don't let a keychain hiccup take the appliance down").
# What it actually does: the wrapping key becomes extractable, so DeletePersistentKey shreds nothing and
# docs/00 §3's "destroying the key destroys the data" is void, while the store still calls itself sealed.
# gates/L2.3/CONTRACT.md "Forbidden" #3 names exactly this: "a software-fallback that seals with a software
# key and reports it as SE".
#
# NOTE the seam this mutant covers (OPEN-FINDINGS 24SEAL-P2): `g-l23a-software-key-accepted.sh` mutates the
# EPHEMERAL refusal and asserts, as an over-application guard, that the PERSISTENT one is still present. It
# touched the persistent path, protected it, and never asked who goes red if THAT one goes — because a
# mutant certifies its own gate and no gate owned the persistent path. This mutant is on the other side of
# that line: it attacks the shipping family's caller.
#
# G-L23j must go RED.
set -eu

# Anchored on the provisionDEKWithSE call, because `if derr != nil { return nil, nil, nil, derr }` also
# appears verbatim in the PBKDF2 branch below and an unanchored match would mutate the wrong one.
# \n and \t are NOT escapes inside \Q…\E, so newlines/indentation sit outside the quoted spans as \n\s*.
# `#` is the s/// delimiter: Go braces inside \Q…\E unbalance perl's brace-delimited form.
#
# RE-ANCHORED 2026-07-29 (REPORT-24SEAL-P5 H-3, the builder's, and it was right). The anchor named the
# ARGUMENT LIST verbatim — `(missionID, wrappedPath)` — and gates/provision-dek/CONTRACT.md §3's caller
# obligation then required that exact call to gain a `sealedPath` parameter. The contract mandated an edit
# that unsatisfied a mutant anchored on the pre-edit text, and the mutant aborted with FAILED TO APPLY.
# "Guard positionally" does not cover this one: the mandated edit and the anchor were the same tokens.
# What does cover it is not naming what the contract is about to change — the call's arguments are matched
# as `[^\n]*` and echoed back through $1, so the anchor now says "this call, whatever it takes", and the
# thing it actually pins is the fail-closed block underneath. Two checks below confirm the call site is
# still there and still singular, because `[^\n]*` is exactly the kind of loosening that quietly matches
# something else.
perl -0pi -e 's#(\Qdek, shred, derr = provisionDEKWithSE(\E[^\n]*\))\n\s*\Qif derr != nil {\E\n\s*\Qreturn nil, nil, nil, derr\E\n\s*\}#$1\n\t\tif derr != nil {\n\t\t\tmaterial, rerr := os.ReadFile(keyFile)\n\t\t\tif rerr != nil {\n\t\t\t\treturn nil, nil, nil, derr\n\t\t\t}\n\t\t\tdefer scrub(material)\n\t\t\tvar kerr error\n\t\t\tdek, kerr = deriveMissionDEK(material, missionID)\n\t\t\tif kerr != nil {\n\t\t\t\treturn nil, nil, nil, derr\n\t\t\t}\n\t\t\tshred = func() error { return nil }\n\t\t}#' \
    cmd/scd/provision.go

# Verify against CODE. The comment block at provisionSealedStore still says "Fail-closed: any error returns
# no store ... it does NOT fall back" ON PURPOSE — a check that read the comment would report success over
# a gutted refusal (docs/04 #5, and the reviewer's own mutant #5 was fooled exactly that way).
#
# ROT REPAIRED 2026-07-29 (REPORT-24ZERO-P2 §4.1, the builder's, and it was the worst of the five rots
# because it was SILENT). The payload was `shred = func() {}`, written when the SE-shred closure was
# `func()`. gates/zeroize-shred/CONTRACT.md §3 then mandated `func() error`, so the injected text stopped
# COMPILING — and nothing here noticed, because the did-it-apply grep found the text it had just written.
# The gate then failed at `setup: build cmd/scd: exit status 1` and the runner printed a clean
# `RED (gate TestG_L23j_... caught it)`. G-L23j was certified by a compile error, not by the downgrade it
# exists to catch. The payload is now type-correct; the underlying runner property — that apply_one cannot
# tell a compile-fail RED from a real RED — is NOT this file's to fix and is gated separately as G0.11.
if ! grep -qF 'shred = func() error { return nil }' cmd/scd/provision.go; then
    echo "g-l23j-se-custody-falls-back-to-pbkdf2: mutation did not apply — the SE-custody branch still fails closed" >&2
    exit 1
fi

# ...and it must COMPILE. A payload that does not build reds the gate at `setup: build` while certifying
# nothing, and that failure is indistinguishable from a real catch in the runner's output. This is the
# repair for the rot above, made local: the one mutant that has already suffered it checks its own payload.
if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "g-l23j-se-custody-falls-back-to-pbkdf2: the mutated tree DOES NOT COMPILE — a compile-fail RED" >&2
    echo "  certifies nothing. Re-check the payload against the current signature of the SE-shred closure." >&2
    echo "$buildout" >&2
    exit 1
fi

# The loosened anchor, checked: the call site must still exist and be singular. A `[^\n]*` that drifted
# onto some other call would mutate the wrong branch and this mutant would certify nothing while looking
# exactly like a pass.
if [ "$(grep -cF 'dek, shred, derr = provisionDEKWithSE(' cmd/scd/provision.go)" != "1" ]; then
    echo "g-l23j-se-custody-falls-back-to-pbkdf2: the provisionDEKWithSE call site is not singular — the loosened anchor cannot be trusted" >&2
    exit 1
fi

# ...and the PBKDF2 branch's own fail-closed must be untouched, or this mutant is wider than the gate it
# certifies. That branch reads the key material and returns on error; it must still be there exactly once.
if [ "$(grep -cF 'return nil, nil, nil, fmt.Errorf("read mission key material %q: %w", keyFile, err)' cmd/scd/provision.go)" != "1" ]; then
    echo "g-l23j-se-custody-falls-back-to-pbkdf2: over-applied — the PBKDF2 branch's fail-closed was disturbed" >&2
    exit 1
fi
exit 0
