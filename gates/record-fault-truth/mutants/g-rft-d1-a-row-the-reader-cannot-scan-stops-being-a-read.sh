#!/usr/bin/env sh
# MUTANT (G-RFT-d1) — A ROW OF THE RECORD THE READER CANNOT SCAN STOPS BEING A READ.
#
# `walkChainFrom` has FIVE returns and only three of them are plumbing: `query` (the walk would not start),
# `scan` (a stored cell is not the thing the schema declares) and `iterate`. The other two are VERDICTS —
# what the walk FOUND. 24REC-P11's fix marks the three and not the two, and this mutant deletes the mark on
# `scan` alone.
#
# THE STORY, AND IT IS A REAL SHIP. `readFailed` is a wrapper whose `Error()` is its cause's, so removing it
# changes NO OPERATOR TEXT, no log line, no test message, and `gofmt`/`go vet` are clean. It reads like the
# tidying of a redundant wrapper — "the error already says `scan:`, what is this for?" — and `intCell`'s own
# doc records that this exact site has been misjudged TWICE before, in the same direction. What it actually
# does: `UPDATE record SET time_unix_ns='not-a-number'` on ONE cell, behind triggers a tamperer has already
# dropped, and the appliance goes back to refusing without saying anything about the record. Both audit
# surfaces then serve the whole unattestable trail 200 AS FACT.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. G-RFT-d1's domain is MEASURED — every (table, column) of
# every table whose contents change when the product's own writer appends one envelope — and `record.
# time_unix_ns` is the cell in it that reaches this branch. Under this mutation that cell reads `not-pub ✗`
# at BOTH detectors and d1 fails naming it; the ANTI-VACUITY clauses are untouched, so the red is the
# property and not an INCONCLUSIVE.
#
# ⚠️ IT REDS d1 AND LEAVES d2 GREEN — MEASURED, at acceptance, and that is the point of the pair. d2's two
# bytes on a b-tree page arrive at `query`/`iterate`, never at `scan`, so CONTRACT.md §8.2's claim that the
# two arms are two BRANCHES OF THE READER and not two dressings of one is certified by this mutant and
# `g-rft-d2-the-walk-that-would-not-start-stops-being-a-read` together. Neither alone shows it.
#
# ⚠️ IT MUST NOT TOUCH THE SIBLING SITES. They are named individually below rather than counted, so a
# legitimate NEW reader joining the package does not rot this self-check (the zeroize-shred rot class,
# REVIEW-r84: repair by the property, never by the number).
#
# Verified against CODE: the anchor is the RETURN EXPRESSION, and the check is that the wrapper is gone from
# it and that the bare form is there instead. No comment is consulted.
set -eu
f=services/knowledge/record_chain.go

anchor='return chainWalk{}, readFailed(fmt.Errorf("scan: %w", serr))'
bare='return chainWalk{}, fmt.Errorf("scan: %w", serr)'

if [ "$(grep -cF "${anchor}" "${f}")" -ne 1 ]; then
    echo "g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read: walkChainFrom's SCAN return is not in" >&2
    echo "    ${f} in the shape this mutant rewrites (expected exactly 1 occurrence of" >&2
    echo "    '${anchor}'). The mark has moved or the wrapper has been renamed. Re-author." >&2
    exit 1
fi
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("query: %w", err))' "${f}")" -ne 1 ]; then
    echo "g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read: walkChainFrom's QUERY return is not" >&2
    echo "    marked in the shape this mutant asserts it leaves alone. Re-author." >&2
    exit 1
fi
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("iterate: %w", rerr))' "${f}")" -ne 1 ]; then
    echo "g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read: walkChainFrom's ITERATE return is not" >&2
    echo "    marked in the shape this mutant asserts it leaves alone. Re-author." >&2
    exit 1
fi

perl -0pi -e 's/return chainWalk\{\}, readFailed\(fmt\.Errorf\("scan: %w", serr\)\)/return chainWalk{}, fmt.Errorf("scan: %w", serr)/' "${f}"

if grep -qF "${anchor}" "${f}"; then
    echo "g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read: the marked SCAN return survived —" >&2
    echo "    the mutation did not apply." >&2
    exit 1
fi
if [ "$(grep -cF "${bare}" "${f}")" -ne 1 ]; then
    echo "g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read: the UNMARKED form is not there either" >&2
    echo "    (found $(grep -cF "${bare}" "${f}"), expected 1) — the edit landed somewhere unintended." >&2
    exit 1
fi
# THE SIBLINGS MUST STILL BE MARKED, or the RED cannot attribute to the scan branch and this mutant would
# be indistinguishable from "the mark is gone from the walk".
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("query: %w", err))' "${f}")" -ne 1 ]; then
    echo "g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read: the QUERY return lost its mark too." >&2
    echo "    This mutant must delete ONE branch, or d2 reds for the wrong reason." >&2
    exit 1
fi
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("iterate: %w", rerr))' "${f}")" -ne 1 ]; then
    echo "g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read: the ITERATE return lost its mark too." >&2
    exit 1
fi
exit 0
