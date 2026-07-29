#!/usr/bin/env sh
# MUTANT (G-L23m) — THE SHIPPING UNWRAP PATH DEGRADES TO OPEN.
#
# `UnsealDEKPersistent` stops failing closed: when the ECIES unwrap fails, instead of ErrUnsealTamper it
# hands the caller the blob it could not authenticate. gates/L2.3/CONTRACT.md "Forbidden" names exactly
# this — "any unseal path that returns plaintext for a tampered/foreign blob" — and G-L23c proved it closed
# on the EPHEMERAL family, which the linker prunes from the product.
#
# It is a bug someone could plausibly ship, and it is the direction that fails SILENTLY: the store reopens,
# serves, and reports itself sealed, under material that never authenticated. (The opposite mutation —
# refuse everything — is loud: nothing can ever be reopened. That direction is NOT caught by G-L23m and the
# gate says so in its own header rather than leaving the reader to assume it is.)
#
# MEASURED by the prover as M2 (pass 32) against the 24SEAL-P2 remediation: 113 bytes returned with
# err=<nil>, while `go test -tags gate ./gates/L2.3/` reported `ok 5.235s`. The round declared this family
# unobservable, so nothing looked.
#
# G-L23m must go RED.
set -eu

# Anchored on `p.k`: the EPHEMERAL UnsealDEK carries a byte-identical `return nil, ErrUnsealTamper` and an
# unanchored match would mutate that one instead. `#` is the s/// delimiter — Go braces inside \Q…\E
# unbalance perl's brace-delimited form.
perl -0pi -e 's#\Qif C.l23_unwrap(p.k, unsafe.Pointer(&wrapped[0]), C.int(len(wrapped)), &out, &n) != 0 {\E\n\s*\Qreturn nil, ErrUnsealTamper\E#if C.l23_unwrap(p.k, unsafe.Pointer(\&wrapped[0]), C.int(len(wrapped)), \&out, \&n) != 0 {\n\t\treturn wrapped, nil#' \
    services/seal/seal_darwin.go

# Verify against CODE. The doc comment above the function still says "Fails closed on a tampered/foreign
# blob (ErrUnsealTamper)" and is deliberately left alone: a self-check that read the comment would report
# success over a gutted refusal (docs/04 #5 — it has happened in this repo).
if ! grep -qF 'return wrapped, nil' services/seal/seal_darwin.go; then
    echo "g-l23m-persistent-unseal-degrades-to-open: mutation did not apply — UnsealDEKPersistent still fails closed" >&2
    exit 1
fi

# Over-application guard: the EPHEMERAL UnsealDEK's refusal must survive. After the mutation exactly one
# `return nil, ErrUnsealTamper` remains in the file, and it is the ephemeral one.
if [ "$(grep -cF 'return nil, ErrUnsealTamper' services/seal/seal_darwin.go)" != "1" ]; then
    echo "g-l23m-persistent-unseal-degrades-to-open: over-applied — the EPHEMERAL UnsealDEK refusal was disturbed" >&2
    exit 1
fi
exit 0
