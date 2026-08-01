#!/usr/bin/env sh
# MUTANT (G-REC-f) — THE 24REC-P9 DEFECT ITSELF, RESTORED. The write path stops asking the chain question;
# everything else in the fix stays exactly where it is.
#
# `walkChainFrom` is untouched, `chainAgreementTx` is untouched, `VerifyRecord` is untouched — the BOOT-TIME
# verifier still names this class in one precise sentence (arm 3 stays green, which is what makes arm 2's
# failure a SUBSET failure rather than a hole in both detectors). What goes is the writer's CALL: the prefix
# read, the `PRAGMA data_version` read that guards it, and the `chainAgreementTx` line in `Store.Append`.
# The writer is then back to comparing the anchor's count, the tail row_hash and MAX(seq) — none of which an
# in-place edit of a non-tail row moves.
#
# WHY A REAL PERSON SHIPS IT, AND THE ARGUMENT IS IN THIS REPOSITORY IN WRITING. b45 rejected a per-append
# chain walk ON COST and the builder re-measured that cost rather than re-arguing it (REPORT-24REC-P9 §3):
# the walk is linear at ~2.9 µs/row with no retention policy behind it, so an unconditional walk per append
# is O(n) per served answer growing without bound. Someone who reads that number, does not read the
# amortisation directly under it, and finds a p99 append regression on a big record deletes exactly these
# three fragments and can cite b45 while doing it. Every append onto an untampered record still works, the
# whole product suite stays green, `just tripwire` stays green, and the appliance still refuses the edited
# record at the next boot — on a box that may never reboot.
#
# EXPECTED RED: arm 2, and arm 2 alone. Arm 1 (the control) is untouched; arm 3 (the premise) reboots the
# same box and the verifier still refuses.
#
# Verified against CODE, not comments: each of the three fragments is matched on its statement text, all
# three are asserted GONE afterwards, the anchor check and VerifyRecord's own walk are asserted STILL THERE,
# and the package is asserted to still build — a compile error would red every gate in the tree for a reason
# that is not this property.
set -eu
f=services/knowledge/store.go

for probe in \
    'prefix := s.attested' \
    'dataVersion, dvErr := dataVersionOf(ctx, tx)' \
    'if err = s.chainAgreementTx(ctx, tx, prefix, dataVersion, dvErr == nil); err != nil {' \
    'attested, err := anchorAgreementTx(ctx, tx, s)'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "grec-f-the-write-path-stops-asking-the-chain-question: expected exactly one occurrence of" >&2
        echo "    '${probe}' in ${f}; found ${n}. Store.Append has been reshaped — re-author this mutant" >&2
        echo "    against it rather than letting it apply to something else." >&2
        exit 1
    fi
done

perl -0pi -e '
  # 1. the prefix the walk would have carried
  my $old1 = qr/\t\/\/ The prefix this append may skip re-walking.*?\n\tprefix := s\.attested\n/s;
  my $new1 = "\t// 24REC-P9 REVERTED ON COST (b45 rejected a per-append chain walk on exactly this ground): the\n"
           . "\t// write path no longer walks, so there is no prefix to carry. The invalidation below is left\n"
           . "\t// standing and is simply inert.\n";
  s/$old1/$new1/;
  # 2. the data_version reading that guarded it
  my $old2 = qr/\t\/\/ THE FIRST STATEMENT IN THE TRANSACTION.*?\n\tdataVersion, dvErr := dataVersionOf\(ctx, tx\)\n\n/s;
  s/$old2//;
  # 3. the call itself
  my $old3 = qr/\t\/\/ 24REC-P9: \.\.\.AND THAT THE CHAIN ITSELF STILL HOLDS\..*?\n\tif err = s\.chainAgreementTx\(ctx, tx, prefix, dataVersion, dvErr == nil\); err != nil \{\n\t\treturn fmt\.Errorf\("knowledge: refusing to append %q to the record: %w", e\.ID, err\)\n\t\}\n/s;
  my $new3 = "\t// The chain walk is the boot-time verifier'"'"'s job (VerifyRecord). Doing it again on every append\n"
           . "\t// costs a full re-read of the record per served answer.\n";
  s/$old3/$new3/;
' "${f}"

if grep -q 'chainAgreementTx' "${f}"; then
    echo "grec-f-the-write-path-stops-asking-the-chain-question: the writer STILL calls chainAgreementTx —" >&2
    echo "    the substitution did not apply, and an unapplied mutant that reports success is docs/04 #3." >&2
    exit 1
fi
if grep -q 'prefix := s.attested' "${f}" || grep -q 'dataVersion, dvErr := dataVersionOf' "${f}"; then
    echo "grec-f-the-write-path-stops-asking-the-chain-question: the prefix/data_version reads are still" >&2
    echo "    there; the mutation applied only in part and the package will not compile." >&2
    exit 1
fi
if ! grep -q 'attested, err := anchorAgreementTx(ctx, tx, s)' "${f}"; then
    echo "grec-f-the-write-path-stops-asking-the-chain-question: the ANCHOR check was removed too. It must" >&2
    echo "    stay: G-REC-d and G-REC-e read its refusal, and this mutant is about the OTHER detector's" >&2
    echo "    other half. Its removal would red arms this mutant is not asking about." >&2
    exit 1
fi
if ! grep -q 'walkChainFrom(ctx, s.db, 0, genesisPrevHash)' services/knowledge/record_chain.go; then
    echo "grec-f-the-write-path-stops-asking-the-chain-question: VerifyRecord no longer walks the chain, so" >&2
    echo "    arm 3's premise is gone and the gate would report INCONCLUSIVE (a wider finding) rather than" >&2
    echo "    this one. Re-author." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "grec-f-the-write-path-stops-asking-the-chain-question: ${f} does not parse after the mutation." >&2
    exit 1
fi
if ! go build ./services/knowledge/ >/dev/null 2>&1; then
    echo "grec-f-the-write-path-stops-asking-the-chain-question: services/knowledge does not BUILD after the" >&2
    echo "    mutation. A compile error reds every gate that imports the package, for a reason that is not" >&2
    echo "    this property — that is not a measurement of G-REC-f." >&2
    exit 1
fi
echo "mutant applied: the write path no longer asks whether the chain still holds (24REC-P9 restored)"
exit 0
