#!/usr/bin/env sh
# MUTANT (G-REC-f) — THE AMORTISATION IS TRUSTED WITHOUT ITS EVIDENCE. The writer still walks; it just never
# asks whether anybody else has written the file since it last walked.
#
# `chainAgreementTx` skips the rows it has already walked when the prefix is valid AND `PRAGMA data_version`
# says nothing else has touched the file. Delete the second half of that condition — `if prefix.valid {` —
# and the writer skips straight past a row edited underneath it by a second connection. It walks, it
# recomputes hashes, it refuses everything it ever refused on a FRESH store or a first append after boot;
# the only thing it stops seeing is a tamper applied to rows THIS PROCESS has already appended, which is
# precisely the live scenario and precisely 24REC-P9.
#
# WHY THIS MUTANT IS THE ONE THAT MATTERS, AND THE BUILDER SAID SO FIRST (REPORT-24REC-P9, "For the mutant
# pass"): deleting the walk's CALL is the obvious mutation and it certifies that the check exists. This one
# certifies the BOUND. The fix's whole cost answer is that the walk is skippable over a verified prefix, and
# that rests entirely on one pragma reading being compared against another taken on the SAME PINNED
# CONNECTION. If G-REC-f cannot see this line go, the gate certifies the check and not the bound, and the
# amortisation is correct today by accident rather than gated.
#
# WHY A REAL PERSON SHIPS IT. It is a one-line simplification that reads as a tautology — *we already
# recorded that we walked these rows; re-reading a pragma to confirm our own bookkeeping is a round-trip per
# append* — it deletes a dependency on a `modernc.org/sqlite` behaviour nothing in gates/ names (H-b48-4),
# and it leaves every other gate in the tree green: the record is append-only through the product, so in
# every test that does not tamper from a SECOND connection the two branches are indistinguishable.
#
# EXPECTED RED: arm 2, and arm 2 alone. Arm 1 is untouched; arm 3 reboots, and a fresh process has no
# prefix, so the boot verifier is unaffected either way.
set -eu
f=services/knowledge/record_chain.go
g=services/knowledge/store.go

for probe in \
    'if dataVersionRead && prefix.valid && prefix.dataVersion == dataVersion {' \
    'afterSeq, prev = prefix.through, prefix.tail' \
    'if _, err := walkChainFrom(ctx, tx, afterSeq, prev); err != nil {'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "grec-f-the-verified-prefix-is-trusted-unconditionally: expected exactly one occurrence of" >&2
        echo "    '${probe}' in ${f}; found ${n}. chainAgreementTx has been reshaped — re-author this" >&2
        echo "    mutant against it rather than letting it apply to something else." >&2
        exit 1
    fi
done

# The prefix must still be ESTABLISHED by a successful append, or this mutation is a no-op: with
# prefix.valid never true, both branches walk from genesis and nothing changes. That is the shape of a
# mutant that mutates nothing and reports success (docs/04 #3), so it is checked rather than assumed.
n="$(grep -cF -- 's.attested = attestedPrefix{valid: true' "${g}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "grec-f-the-verified-prefix-is-trusted-unconditionally: Store.Append no longer establishes a" >&2
    echo "    verified prefix (found ${n} occurrences in ${g}), so trusting it unconditionally changes" >&2
    echo "    NOTHING and this mutant would be theatre. Re-author." >&2
    exit 1
fi

perl -0pi -e '
  my $old = qr/\tif dataVersionRead && prefix\.valid && prefix\.dataVersion == dataVersion \{\n/;
  my $new = "\t\/\/ The pragma read is a round-trip per append to confirm our own bookkeeping: if we recorded that\n"
          . "\t\/\/ we walked these rows, we walked them.\n"
          . "\tif prefix.valid {\n";
  s/$old/$new/;
' "${f}"

if grep -q 'prefix.dataVersion == dataVersion' "${f}"; then
    echo "grec-f-the-verified-prefix-is-trusted-unconditionally: the data_version comparison is STILL there —" >&2
    echo "    the substitution did not apply, and an unapplied mutant that reports success is docs/04 #3." >&2
    exit 1
fi
if ! grep -q '	if prefix.valid {' "${f}"; then
    echo "grec-f-the-verified-prefix-is-trusted-unconditionally: the unconditional form was NOT inserted —" >&2
    echo "    the skip branch is now unreachable, which would red for 'the writer walks everything', the" >&2
    echo "    opposite of the defect being measured." >&2
    exit 1
fi
if ! grep -q 'if _, err := walkChainFrom(ctx, tx, afterSeq, prev); err != nil {' "${f}"; then
    echo "grec-f-the-verified-prefix-is-trusted-unconditionally: the writer's WALK was removed too. It must" >&2
    echo "    stay — this mutant is about the bound on the walk, not about its existence, and that is" >&2
    echo "    grec-f-the-write-path-stops-asking-the-chain-question's job." >&2
    exit 1
fi
if ! grep -q 'walkChainFrom(ctx, s.db, 0, genesisPrevHash)' "${f}"; then
    echo "grec-f-the-verified-prefix-is-trusted-unconditionally: VerifyRecord no longer walks from genesis," >&2
    echo "    so arm 3's premise is gone. Re-author." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "grec-f-the-verified-prefix-is-trusted-unconditionally: ${f} does not parse after the mutation." >&2
    exit 1
fi
if ! go build ./services/knowledge/ >/dev/null 2>&1; then
    echo "grec-f-the-verified-prefix-is-trusted-unconditionally: services/knowledge does not BUILD after the" >&2
    echo "    mutation. A compile error reds every gate that imports the package, for a reason that is not" >&2
    echo "    this property." >&2
    exit 1
fi
echo "mutant applied: the writer trusts its verified prefix without the data_version evidence"
exit 0
