#!/usr/bin/env sh
# MUTANT (G-REC-f) — TWO DETECTORS AGAIN, AND ONE OF THEM STRICTLY WEAKER. This is the mutant for the
# property the gate actually states: not "does the writer check the chain" but "is the set of tampers the
# WRITE PATH publishes a proper subset of the set the BOOT-TIME VERIFIER detects".
#
# The writer still walks the chain. It walks it with its OWN copy of the walk — `walkChainLinksOnly`, which
# checks every row's `prev_hash` link and does not recompute any row's hash. `VerifyRecord` keeps calling
# `walkChainFrom`, which does both. So the tree still contains a per-append chain walk, `chainAgreementTx`
# is still called from `Store.Append`, the anchor check is still in front of it, and one tamper class —
# in-place edit of a non-tail row, which changes `data` and leaves the stored `row_hash` and therefore every
# `prev_hash` link intact — is visible to exactly one of the two detectors. Which is where 24REC-P9 started.
#
# WHY THIS IS THE MUTANT THE SHARED WALK EXISTS TO STOP. The fix's own words: *the fix is not "also check
# row hashes on append" — what closes the relation is that both detectors call ONE function, so a class
# added to the walk is added to both of them, in the same commit, by construction.* That claim is a claim
# about a CLASS of future edits, and the only way to certify it is to make the edit: fork the walk, give the
# writer the cheaper half, and require the gate to notice. A mutant that deletes the call certifies the
# check; this one certifies the RELATION.
#
# WHY A REAL PERSON SHIPS IT — and it is the single most likely edit anyone makes to this file. The
# recomputation is the expensive half (SHA-256 over every row's envelope; the ~2.9 µs/row in
# REPORT-24REC-P9 §3 is almost all of it), the link check is a string compare over three small columns, and
# "the writer only needs to know that nothing was deleted or reordered under it — the boot verifier does the
# deep check" is a sentence that survives review. Nothing else in the tree reds: the product suite never
# edits a row's contents from a second connection, VerifyRecord is untouched, and the sentinel
# discrimination, the anchor order and every operator sentence stay exactly as they are.
#
# EXPECTED RED: arm 2, and arm 2 alone. Arm 1 is untouched. Arm 3 is the point — the boot verifier still
# names the class, so the gate is measuring a proper subset and not a hole in both.
#
# ⚠️ RE-AUTHORED r59 (rot repair, and the repair is the point). The recompute probe below used to read
# `want := chainRow(seq, id, timeNS, kind, class, data, rowPrev)` — the argument list, verbatim. `85ccaf3b`
# routed `seq` and `timeNS` through `intCell` for `24SPILL-P8`, so the locals became `seqN`/`timeNSN`, the
# probe found 0 occurrences, and this mutant stopped applying against a walk that had not changed in any
# way this mutant cares about. ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION.
#
# So the probe is re-expressed as the PROPERTY it was always asking about — *does the full walk recompute a
# row hash at all* — rather than as a copy of the line that happened to express it. It is still a hard
# `-eq 1` count, so a SECOND recompute site would still stop the mutant rather than let it apply to the
# wrong one.
set -eu
f=services/knowledge/record_chain.go

for probe in \
    'if _, err := walkChainFrom(ctx, tx, afterSeq, prev); err != nil {' \
    'walkChainFrom(ctx, s.db, 0, genesisPrevHash)' \
    'func walkChainFrom(ctx context.Context, q rowsQueryer, afterSeq int64, prevHash string) (chainWalk, error) {' \
    'want := chainRow('
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "grec-f-the-writer-gets-its-own-cheaper-walk: expected exactly one occurrence of" >&2
        echo "    '${probe}' in ${f}; found ${n}. The walk or its two callers have been reshaped —" >&2
        echo "    re-author this mutant against them rather than letting it apply to something else." >&2
        exit 1
    fi
done
if grep -q 'walkChainLinksOnly' "${f}"; then
    echo "grec-f-the-writer-gets-its-own-cheaper-walk: ${f} already contains walkChainLinksOnly." >&2
    exit 1
fi

# The writer's own cheaper walk: links only, no row-hash recompute. Byte-for-byte the surviving half of
# walkChainFrom, including the operator sentence for a chain break, so the class it DOES catch is refused in
# exactly the words it was refused in before.
cat >>"${f}" <<'MUTANT_EOF'

// walkChainLinksOnly is the WRITE PATH's walk: it verifies that every row still references its predecessor
// and does not recompute any row's hash. Recomputation is the expensive half — SHA-256 over every row's
// stored envelope — and the boot-time verifier already does it on every start.
func walkChainLinksOnly(ctx context.Context, q rowsQueryer, afterSeq int64, prevHash string) (chainWalk, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT seq, prev_hash, row_hash FROM record WHERE seq > ? ORDER BY seq ASC`, afterSeq)
	if err != nil {
		return chainWalk{}, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	w := chainWalk{lastSeq: afterSeq, tail: prevHash}
	for rows.Next() {
		var seq int64
		var rowPrev, rowHash string
		if serr := rows.Scan(&seq, &rowPrev, &rowHash); serr != nil {
			return chainWalk{}, fmt.Errorf("scan: %w", serr)
		}
		if rowPrev != w.tail {
			return chainWalk{}, &recordVerdict{fmt.Sprintf("chain break at seq %d — prev_hash mismatch (row references %q, chain tail is %q): a preceding row was deleted, reordered, or altered", seq, short(rowPrev), short(w.tail))}
		}
		w.tail = rowHash
		w.rows++
		w.lastSeq = seq
	}
	if rerr := rows.Err(); rerr != nil {
		return chainWalk{}, fmt.Errorf("iterate: %w", rerr)
	}
	return w, nil
}
MUTANT_EOF

perl -0pi -e '
  s/\tif _, err := walkChainFrom\(ctx, tx, afterSeq, prev\); err != nil \{\n/\tif _, err := walkChainLinksOnly(ctx, tx, afterSeq, prev); err != nil {\n/;
' "${f}"

if grep -q 'walkChainFrom(ctx, tx, afterSeq, prev)' "${f}"; then
    echo "grec-f-the-writer-gets-its-own-cheaper-walk: the writer STILL calls the shared walk — the" >&2
    echo "    substitution did not apply, and an unapplied mutant that reports success is docs/04 #3." >&2
    exit 1
fi
if ! grep -q 'if _, err := walkChainLinksOnly(ctx, tx, afterSeq, prev); err != nil {' "${f}"; then
    echo "grec-f-the-writer-gets-its-own-cheaper-walk: the writer does not call the forked walk either —" >&2
    echo "    it now calls nothing, which is a different mutant's finding." >&2
    exit 1
fi
if ! grep -q 'walkChainFrom(ctx, s.db, 0, genesisPrevHash)' "${f}"; then
    echo "grec-f-the-writer-gets-its-own-cheaper-walk: VerifyRecord no longer calls the FULL walk. It must:" >&2
    echo "    the whole point of this mutant is that the two detectors differ, and if both are weakened the" >&2
    echo "    gate reports INCONCLUSIVE over a wider finding instead of RED over this one." >&2
    exit 1
fi
if ! grep -qF 'want := chainRow(' "${f}"; then
    echo "grec-f-the-writer-gets-its-own-cheaper-walk: the FULL walk no longer recomputes row hashes, so" >&2
    echo "    the two walks no longer differ and this mutation is inert." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "grec-f-the-writer-gets-its-own-cheaper-walk: ${f} does not parse after the mutation." >&2
    exit 1
fi
if ! go build ./services/knowledge/ >/dev/null 2>&1; then
    echo "grec-f-the-writer-gets-its-own-cheaper-walk: services/knowledge does not BUILD after the mutation." >&2
    echo "    A compile error reds every gate that imports the package, for a reason that is not this" >&2
    echo "    property." >&2
    exit 1
fi
echo "mutant applied: the writer walks links only; the boot verifier alone recomputes row hashes"
exit 0
