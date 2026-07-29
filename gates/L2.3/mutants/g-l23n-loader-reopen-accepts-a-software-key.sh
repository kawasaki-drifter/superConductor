#!/usr/bin/env sh
# MUTANT (G-L23n) — 24SEAL-P5 RESTORED: THE LOADER CHECKS RESIDENCY WHEN IT MINTS A KEY AND NOT WHEN IT
# REOPENS ONE.
#
# `LoadOrCreatePersistentKey`'s FIND branch loses its Secure-Enclave residency refusal and goes back to
# `return &PersistentKey{k}, nil` with nothing between. The CREATE branch twelve lines below keeps its
# identical check — the asymmetry IS the defect, and restoring it is what this mutant restores.
#
# It is not a hypothetical bug: it is the state this repo shipped in until `77b35c0`, and it survived four
# separate mechanisms (REVIEW-24SEAL-P5 / gates/L2.3/g_l23n_persistent_loader_test.go enumerates them).
# What it costs, MEASURED by the prover at `86fc62a`: plant a permanent SOFTWARE P-256 key under the
# product's own tag and access group — unbundled, no identity, no entitlement, no network — and the
# shipping reopen path hands back the attacker's chosen DEK with err=nil. A software key is EXPORTABLE (96
# bytes of private key came out of the planted one), so `DeletePersistentKey` shreds NOTHING and docs/00 §3
# line 24 — "destroying the key destroys the data — mathematically, not physically" — is void for that
# mission while the box reports SE custody throughout. The find query constrains class, tag, key type and
# access group but NOT kSecAttrTokenID, so an Enclave key and a software key under one tag are the same key
# to it. No adversary need arrive first: the create-time check protects only the FIRST boot, so a key of
# the wrong kind that ever lands under that tag is accepted by every later reopen, silently and forever.
#
# G-L23n must go RED.
set -eu

# The two branches' refusals are BYTE-IDENTICAL apart from indentation (find: inside `if k := ...`, so 2
# tabs; create: function level, 1 tab), so the anchor carries the tab depth and the find branch's own
# trailing `return &PersistentKey{k}, nil`. Tabs sit OUTSIDE \Q…\E — \t is not an escape inside a quoted
# span. `#` is the s/// delimiter: Go braces inside \Q…\E unbalance perl's brace-delimited form.
perl -0pi -e 's#\t\t\Qif C.l23_is_se_resident(k) != 1 {\E\n\t\t\t\QC.l23_release(k)\E\n\t\t\t\Qreturn nil, ErrNotSEResident\E\n\t\t\}\n\t\t\Qreturn &PersistentKey{k}, nil\E#\t\treturn &PersistentKey{k}, nil#' \
    services/seal/seal_darwin.go

# --- Verification, POSITIONALLY. -----------------------------------------------------------------------
#
# NOT a file-wide `grep -c` and NOT a verbatim anchor on a call site. Both of those rotted this round on
# edits the reviewer's own instructions mandated (REPORT-24SEAL-P5 H-2 and H-3): a count of
# `l23_is_se_resident(k)` was 1 before this fix and is 2 after, and a mutant that counted it accused the
# code of a mutation that had applied perfectly. What is stable is WHICH BRANCH carries a check, so that
# is what is asserted: the region between the find query and the create call, and the region after it.
#
# The 30-line comment block above the deleted check still describes the refusal in detail and is left
# there ON PURPOSE — a self-check that read it would report success over a branch that no longer refuses
# (docs/04 #5; the reviewer's own mutant #5 was fooled exactly that way).
f="services/seal/seal_darwin.go"
find_ln="$(awk '/C\.l23_persist_find\(ctag, cgrp\)/{print NR; exit}' "${f}")"
create_ln="$(awk '/C\.l23_persist_create\(ctag, cgrp/{print NR; exit}' "${f}")"
if [ -z "${find_ln}" ] || [ -z "${create_ln}" ]; then
    echo "g-l23n-loader-reopen-accepts-a-software-key: cannot locate the loader's find/create calls — the" >&2
    echo "  function has been restructured and this mutant's positional guards no longer mean anything." >&2
    exit 1
fi
in_find="$(awk -v a="${find_ln}" -v b="${create_ln}" 'NR>a && NR<b && /C\.l23_is_se_resident\(k\)/{c++} END{print c+0}' "${f}")"
in_create="$(awk -v b="${create_ln}" 'NR>b && /C\.l23_is_se_resident\(k\)/{c++} END{print c+0}' "${f}")"

if [ "${in_find}" != "0" ]; then
    echo "g-l23n-loader-reopen-accepts-a-software-key: mutation did not apply — the loader's REOPEN branch" >&2
    echo "  still carries ${in_find} residency check(s) between the find query and the create call." >&2
    exit 1
fi
if [ "${in_create}" != "1" ]; then
    echo "g-l23n-loader-reopen-accepts-a-software-key: over-applied — the MINT branch's residency check" >&2
    echo "  (present since the beginning, and the half that is genuinely unobservable off the bundle)" >&2
    echo "  should still appear exactly once after the create call; found ${in_create}." >&2
    exit 1
fi
# The branch must still HAND BACK a key — a mutation that deleted the whole find branch would red G-L23n
# for the wrong reason (the loader would take the create path and fail with ErrNoEntitlement, which is
# G-L23j's subject, not this one).
if [ "$(grep -cF 'return &PersistentKey{k}, nil' "${f}")" != "2" ]; then
    echo "g-l23n-loader-reopen-accepts-a-software-key: over-applied — the find branch no longer returns a key" >&2
    exit 1
fi
# Nothing outside the loader may be touched: the ephemeral refusal (G-L23a) and the persistent WRAP
# refusal (G-L23m) are other gates' subjects. Presence, not count — a count is what rots.
if ! grep -qF 'C.l23_is_se_resident(e.k) != 1' "${f}"; then
    echo "g-l23n-loader-reopen-accepts-a-software-key: over-applied — the EPHEMERAL SealDEK refusal was disturbed" >&2
    exit 1
fi
if ! grep -qF 'C.l23_is_se_resident(p.k) != 1' "${f}"; then
    echo "g-l23n-loader-reopen-accepts-a-software-key: over-applied — SealDEKPersistent's refusal was disturbed" >&2
    exit 1
fi
exit 0
