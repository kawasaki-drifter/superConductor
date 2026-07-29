#!/usr/bin/env sh
# MUTANT (G-L23m) — THE SHIPPING WRAP PATH ACCEPTS AN EXTRACTABLE SOFTWARE KEY.
#
# `SealDEKPersistent` loses its Secure-Enclave residency refusal. This is the v1 defect — the one L2.3
# exists for, the one G-L23a proved closed on the EPHEMERAL family — reappearing on the family the linker
# actually keeps in `cmd/scd` (OPEN-FINDINGS 24SEAL-P2 established the ephemeral twins are dead-code-
# eliminated from the product).
#
# It is a bug someone could plausibly ship: the residency check is three lines, it is the only thing in the
# function that can refuse, and deleting it makes provisioning "work" on every host the developer owns.
# What it costs: a software P-256 wrapping key is EXTRACTABLE, so DeletePersistentKey shreds nothing and
# docs/00 §3 line 24 — "The store is sealed under a Secure-Enclave-held key. Destroying the key destroys
# the data" — is void while the store still reports itself sealed. `-se-custody` is the shipping default
# (docs/00 §6), so this is the default path.
#
# MEASURED by the prover as M1 (pass 32) against the 24SEAL-P2 remediation: the wrap returns 113 bytes with
# err=<nil>, while `go test -tags gate ./gates/L2.3/` reported `ok` and `just tripwire` printed
# "deterministic subset GREEN". Nothing in the round could see it, because the round declared the family
# unobservable. G-L23m is what sees it.
#
# G-L23m must go RED.
set -eu

# `#` is the s/// delimiter: Go braces inside \Q…\E unbalance perl's brace-delimited form. Anchored on
# `p.k` — the identical three-line refusal appears in the EPHEMERAL SealDEK with `e.k` and in
# LoadOrCreatePersistentKey with a bare `k`, and an unanchored match would mutate the wrong one.
perl -0pi -e 's#\Qif C.l23_is_se_resident(p.k) != 1 {\E\n\s*\Qreturn nil, ErrNotSEResident\E\n\s*\}\n##' \
    services/seal/seal_darwin.go

# Verify against CODE, not the doc comment above the function — that comment still describes a refusal and
# is left in place ON PURPOSE (docs/04 #5: this repo has already had a self-check fooled by a comment).
if grep -qF 'l23_is_se_resident(p.k)' services/seal/seal_darwin.go; then
    echo "g-l23m-persistent-wrap-accepts-software-key: mutation did not apply — SealDEKPersistent still refuses a non-SE key" >&2
    exit 1
fi

# Over-application guards: this mutant certifies G-L23m, so it must touch nothing else. The EPHEMERAL
# refusal (G-L23a's subject) and LoadOrCreatePersistentKey's post-create check must both survive intact.
if [ "$(grep -cF 'l23_is_se_resident(e.k)' services/seal/seal_darwin.go)" != "1" ]; then
    echo "g-l23m-persistent-wrap-accepts-software-key: over-applied — the EPHEMERAL SealDEK refusal was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'l23_is_se_resident(k)' services/seal/seal_darwin.go)" != "1" ]; then
    echo "g-l23m-persistent-wrap-accepts-software-key: over-applied — LoadOrCreatePersistentKey's residency check was disturbed" >&2
    exit 1
fi
exit 0
