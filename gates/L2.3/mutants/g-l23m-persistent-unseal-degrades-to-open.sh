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

# Verify against CODE, POSITIONALLY. The doc comment above the function still says "Fails closed on a
# tampered/foreign blob (ErrUnsealTamper)" and is deliberately left alone: a self-check that read the
# comment would report success over a gutted refusal (docs/04 #5 — it has happened in this repo).
#
# `grep -A1` off the PERSISTENT unwrap call (`p.k`) rather than a bare match on the replacement text: the
# mutation is only the mutation if it landed on the line following THAT call.
if ! grep -A1 -F 'C.l23_unwrap(p.k,' services/seal/seal_darwin.go | grep -qF 'return wrapped, nil'; then
    echo "g-l23m-persistent-unseal-degrades-to-open: mutation did not apply — UnsealDEKPersistent still fails closed" >&2
    exit 1
fi

# Over-application guard: the EPHEMERAL UnsealDEK's refusal must survive.
#
# ROT FIX 2026-07-29 (REVIEW-24SEAL-P5 §2). This guard used to be arithmetic over the whole file —
#     [ "$(grep -cF 'return nil, ErrUnsealTamper' services/seal/seal_darwin.go)" != "1" ]
# — and `REVIEW-24SEAL-P4.md` §3 item 2, written in the same document as this mutant, instructed the
# builder to add a zero-length refusal to BOTH unseal functions. The count went 2 -> 4, the post-mutation
# count went 1 -> 3, and the mutant aborted "over-applied" on a tree where nothing was over-applied. A
# guard that counts a string across a whole file is coupled to every future edit anywhere in that file
# rather than to the mutation it guards. This one now asserts the EPHEMERAL refusal is present WHERE IT
# LIVES — on the line after the `e.k` unwrap call — which is the thing the guard was always trying to say.
if ! grep -A1 -F 'C.l23_unwrap(e.k,' services/seal/seal_darwin.go | grep -qF 'return nil, ErrUnsealTamper'; then
    echo "g-l23m-persistent-unseal-degrades-to-open: over-applied — the EPHEMERAL UnsealDEK refusal was disturbed" >&2
    exit 1
fi
exit 0
