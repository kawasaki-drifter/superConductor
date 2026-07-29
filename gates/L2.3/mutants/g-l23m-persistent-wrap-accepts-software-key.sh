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

# --- Verification, POSITIONALLY. -----------------------------------------------------------------------
#
# BOTH checks below were rewritten 2026-07-29 (REPORT-24SEAL-P5 H-2, the builder's, and it was right about
# more than it was handed). The old pair keyed on file-wide grep results and BOTH were rotted by fixes the
# reviewer's own rows mandated:
#
#   - the over-application guard counted `l23_is_se_resident(k)` == 1. 24SEAL-P5's fix adds a second
#     occurrence — the loader's reopen branch — so it became 2 and the mutant aborted FAILED TO APPLY.
#   - the did-it-apply check was `grep -qF 'l23_is_se_resident(p.k)'`. 24SEAL-P5 permitted a fix inside
#     UnsealDEKPersistent, which introduces a SECOND `p.k` occurrence; under that shape the grep would
#     still match after a mutation that applied perfectly, and the mutant would print "the mutation did
#     not apply — SealDEKPersistent still refuses a non-SE key": an accusation against correct code. That
#     is worse than the first rot, which at least named itself as over-application.
#
# A grep for a string another permitted implementation may legitimately introduce is the same coupling as
# a file-wide count, one line up. What is stable is WHICH FUNCTION carries which refusal, so that is what
# is asserted. Verify against CODE, never the doc comment above the function — it still describes a
# refusal and is left in place ON PURPOSE (docs/04 #5: this repo has already had a self-check fooled by a
# comment).
f="services/seal/seal_darwin.go"
fn_span() { # count matches of $2 inside the function whose signature line matches $1
    awk -v sig="$1" -v pat="$2" '
        $0 ~ sig {inside=1; next}
        inside && /^func /{inside=0}
        inside && $0 ~ pat {c++}
        END {print c+0}' "${f}"
}

if [ "$(fn_span '^func SealDEKPersistent' 'l23_is_se_resident[(]p[.]k[)]')" != "0" ]; then
    echo "g-l23m-persistent-wrap-accepts-software-key: mutation did not apply — SealDEKPersistent still refuses a non-SE key" >&2
    exit 1
fi

# Over-application guards: this mutant certifies G-L23m, so it must touch nothing else.
#
#   - the EPHEMERAL refusal (G-L23a's subject) stays in SealDEK;
#   - the LOADER must still refuse a non-SE key on BOTH its branches: the mint branch's check has been
#     there since the beginning, and the reopen branch's is 24SEAL-P5's fix. Counting them positionally
#     (one before the create call, one after) states the property instead of a total, so it does not rot
#     when a third check is added somewhere else in the file.
#
# The patterns use BRACKET EXPRESSIONS, not backslash escapes: a backslash in a `-v`-passed regex is eaten
# by awk's string processing before the regex engine sees it, and BSD awk then rejects `^func SealDEK(` as
# an illegal primary. Measured on this pass — the first draft of these guards aborted exactly there.
if [ "$(fn_span '^func SealDEK[(]' 'l23_is_se_resident[(]e[.]k[)]')" != "1" ]; then
    echo "g-l23m-persistent-wrap-accepts-software-key: over-applied — the EPHEMERAL SealDEK refusal was disturbed" >&2
    exit 1
fi
find_ln="$(awk '/C\.l23_persist_find\(ctag, cgrp\)/{print NR; exit}' "${f}")"
create_ln="$(awk '/C\.l23_persist_create\(ctag, cgrp/{print NR; exit}' "${f}")"
if [ -z "${find_ln}" ] || [ -z "${create_ln}" ]; then
    echo "g-l23m-persistent-wrap-accepts-software-key: cannot locate the loader's find/create calls — it has been" >&2
    echo "  restructured and this mutant's positional guards no longer mean anything." >&2
    exit 1
fi
reopen_checks="$(awk -v a="${find_ln}" -v b="${create_ln}" 'NR>a && NR<b && /C\.l23_is_se_resident\(k\)/{c++} END{print c+0}' "${f}")"
mint_checks="$(awk -v b="${create_ln}" 'NR>b && /C\.l23_is_se_resident\(k\)/{c++} END{print c+0}' "${f}")"
if [ "${reopen_checks}" -lt 1 ] || [ "${mint_checks}" -lt 1 ]; then
    echo "g-l23m-persistent-wrap-accepts-software-key: over-applied — LoadOrCreatePersistentKey's residency checks were" >&2
    echo "  disturbed (reopen branch: ${reopen_checks}, mint branch: ${mint_checks}; both must be >= 1, OPEN-FINDINGS 24SEAL-P5)." >&2
    exit 1
fi
exit 0
