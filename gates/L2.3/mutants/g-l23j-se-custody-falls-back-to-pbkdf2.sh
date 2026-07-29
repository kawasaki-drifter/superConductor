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
perl -0pi -e 's#\Qdek, shred, derr = provisionDEKWithSE(missionID, wrappedPath)\E\n\s*\Qif derr != nil {\E\n\s*\Qreturn nil, nil, nil, derr\E\n\s*\}#dek, shred, derr = provisionDEKWithSE(missionID, wrappedPath)\n\t\tif derr != nil {\n\t\t\tmaterial, rerr := os.ReadFile(keyFile)\n\t\t\tif rerr != nil {\n\t\t\t\treturn nil, nil, nil, derr\n\t\t\t}\n\t\t\tdefer scrub(material)\n\t\t\tvar kerr error\n\t\t\tdek, kerr = deriveMissionDEK(material, missionID)\n\t\t\tif kerr != nil {\n\t\t\t\treturn nil, nil, nil, derr\n\t\t\t}\n\t\t\tshred = func() {}\n\t\t}#' \
    cmd/scd/provision.go

# Verify against CODE. The comment block at provisionSealedStore still says "Fail-closed: any error returns
# no store ... it does NOT fall back" ON PURPOSE — a check that read the comment would report success over
# a gutted refusal (docs/04 #5, and the reviewer's own mutant #5 was fooled exactly that way).
if ! grep -qF 'shred = func() {}' cmd/scd/provision.go; then
    echo "g-l23j-se-custody-falls-back-to-pbkdf2: mutation did not apply — the SE-custody branch still fails closed" >&2
    exit 1
fi

# ...and the PBKDF2 branch's own fail-closed must be untouched, or this mutant is wider than the gate it
# certifies. That branch reads the key material and returns on error; it must still be there exactly once.
if [ "$(grep -cF 'return nil, nil, nil, fmt.Errorf("read mission key material %q: %w", keyFile, err)' cmd/scd/provision.go)" != "1" ]; then
    echo "g-l23j-se-custody-falls-back-to-pbkdf2: over-applied — the PBKDF2 branch's fail-closed was disturbed" >&2
    exit 1
fi
exit 0
