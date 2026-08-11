#!/usr/bin/env sh
# MUTANT (G-RFT-d) — THE ANCHOR'S OWN CELLS STOP BEING A READ. THIS IS THE PROVER'S MEASURED REACH, EXACTLY.
#
# `readAnchorFrom`'s default arm — the out-of-table high-water anchor would not scan. 24REC-P11 was filed on
# ONE statement against ONE cell of that table:
#
#     UPDATE record_anchor SET count='not-a-number'
#
# and `record_anchor` carries NO append-only trigger at all (G-RFT-d1's footprint census prints the count:
# `record` 2, `record_anchor` 0). No DDL, no key, no DEK, no live box, no adversary on the machine — a
# second connection to the file and one statement. Under this mutation NEITHER detector publishes and the
# audit surfaces serve the whole unattestable trail 200 AS FACT. That is the live defect, restored at the
# site it was found.
#
# THE STORY. Identical in shape to the other mark-deletions and MORE tempting here, because this function's
# happy path already returns a rich four-value verdict and the `default:` arm looks like pure plumbing. The
# wrapper's `Error()` is its cause's, so the operator text is byte-identical before and after; nothing in
# `go vet`, `gofmt` or any non-gate test moves.
#
# ⚠️ IT REDS BOTH d1 AND d2, and unlike the scan/query pair that is CORRECT rather than sloppy — measured at
# acceptance: `record_anchor.count` goes `not-pub ✗` at both detectors in d1's matrix, AND page 5 of d2's
# image goes `not-pub ✗` while the audit surface still serves 200 of 200 rows, because that page is the
# anchor's. One table reached from two manufactures is the strongest single demonstration in this unit that
# the property is about the RECORD and not about a statement shape.
#
# ⚠️ IT MUST NOT TOUCH THE OTHER MARKS. `walkChainFrom`'s three are named individually below rather than
# counted, so a legitimate new reader joining the package does not rot this self-check.
#
# Verified against CODE: the anchor is the RETURN EXPRESSION of the default arm, checked present-then-absent
# with the bare form checked present. No comment is consulted.
set -eu
f=services/knowledge/record_chain.go

anchor='return 0, "", false, false, readFailed(fmt.Errorf("record anchor read: %w", serr))'
bare='return 0, "", false, false, fmt.Errorf("record anchor read: %w", serr)'

if [ "$(grep -cF "${anchor}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-anchors-own-cells-stop-being-a-read: readAnchorFrom's default arm is not in ${f} in" >&2
    echo "    the shape this mutant rewrites (expected exactly 1 occurrence of" >&2
    echo "    '${anchor}'). Re-author." >&2
    exit 1
fi
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("scan: %w", serr))' "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-anchors-own-cells-stop-being-a-read: walkChainFrom's SCAN return is not marked in" >&2
    echo "    the shape this mutant asserts it leaves alone. Re-author." >&2
    exit 1
fi
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("query: %w", err))' "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-anchors-own-cells-stop-being-a-read: walkChainFrom's QUERY return is not marked in" >&2
    echo "    the shape this mutant asserts it leaves alone. Re-author." >&2
    exit 1
fi

perl -0pi -e 's/return 0, "", false, false, readFailed\(fmt\.Errorf\("record anchor read: %w", serr\)\)/return 0, "", false, false, fmt.Errorf("record anchor read: %w", serr)/' "${f}"

if grep -qF "${anchor}" "${f}"; then
    echo "g-rft-d-the-anchors-own-cells-stop-being-a-read: the marked anchor read survived — the mutation" >&2
    echo "    did not apply." >&2
    exit 1
fi
if [ "$(grep -cF "${bare}" "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-anchors-own-cells-stop-being-a-read: the unmarked form is not there either — the" >&2
    echo "    edit landed somewhere unintended." >&2
    exit 1
fi
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("scan: %w", serr))' "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-anchors-own-cells-stop-being-a-read: walkChainFrom's SCAN return lost its mark too." >&2
    echo "    This mutant must delete the ANCHOR's read alone." >&2
    exit 1
fi
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("query: %w", err))' "${f}")" -ne 1 ]; then
    echo "g-rft-d-the-anchors-own-cells-stop-being-a-read: walkChainFrom's QUERY return lost its mark too." >&2
    exit 1
fi
exit 0
