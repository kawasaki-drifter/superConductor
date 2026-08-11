#!/usr/bin/env sh
# MUTANT (G-RFT-d2) — THE WALK THAT WOULD NOT START, AND THE WALK THAT DIED HALFWAY, STOP BEING READS.
#
# The OTHER two plumbing returns of `walkChainFrom`: `query` (the statement would not open a cursor at all)
# and `iterate` (`rows.Err()` after the loop). These are where a b-tree page the storage engine will not
# follow arrives — the failure G-RFT-d2 manufactures with TWO BYTES on a page header and NO SQL AT ALL.
#
# THE STORY. It is the same tidy-the-wrapper edit as the d1 mutant, applied to the pair of returns a
# refactor most naturally treats as one thing: `query` and `iterate` are the "the rows did not come" arms,
# they are three lines apart in reading order, and collapsing them into a shared `wrapWalkErr` helper — or
# just deleting a wrapper whose `Error()` is its cause's, which changes no text anywhere — is a plausible
# afternoon's cleanup. `gofmt` and `go vet` are clean and no operator sentence moves.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. G-RFT-d2 drives EVERY table-leaf page of the store image,
# overwrites its cell count with 0xFFF0, and asks the product's own boot verifier through the product's own
# door. At HEAD every graded page publishes. Under this mutation the appliance still refuses — so it did
# learn something about the record — and the refusal no longer carries the one frozen discriminator, so
# `recordFault` is never set, the operator's five recordBacked surfaces stay up, and on the page where the
# audit surface's own reader still answers, it hands the rows back AS FACT.
#
# ⚠️ IT REDS d2 AND LEAVES d1 GREEN — MEASURED at acceptance. d1's cells reach `scan`, never these two. With
# `g-rft-d1-a-row-the-reader-cannot-scan-stops-being-a-read` this pair is what CERTIFIES CONTRACT.md §8.2's
# claim that the two arms are two BRANCHES of one reader rather than two dressings of one branch — and so
# it is what certifies that §8.3's first cheapest green ("make the integer-cell scan error a verdict") is
# genuinely refused. Neither mutant alone shows it, and a single mutant that removed all three marks would
# show it LESS, because it reds both and attributes to neither.
#
# ⚠️ IT MUST NOT TOUCH `scan`. Named individually below rather than counted, so a legitimate new reader
# joining the package does not rot this self-check.
#
# Verified against CODE: both anchors are RETURN EXPRESSIONS, checked present-then-absent and the bare forms
# checked present. No comment is consulted.
set -eu
f=services/knowledge/record_chain.go

aq='return chainWalk{}, readFailed(fmt.Errorf("query: %w", err))'
ai='return chainWalk{}, readFailed(fmt.Errorf("iterate: %w", rerr))'
bq='return chainWalk{}, fmt.Errorf("query: %w", err)'
bi='return chainWalk{}, fmt.Errorf("iterate: %w", rerr)'

if [ "$(grep -cF "${aq}" "${f}")" -ne 1 ]; then
    echo "g-rft-d2-the-walk-that-would-not-start-stops-being-a-read: walkChainFrom's QUERY return is not" >&2
    echo "    in ${f} in the shape this mutant rewrites. Re-author." >&2
    exit 1
fi
if [ "$(grep -cF "${ai}" "${f}")" -ne 1 ]; then
    echo "g-rft-d2-the-walk-that-would-not-start-stops-being-a-read: walkChainFrom's ITERATE return is not" >&2
    echo "    in ${f} in the shape this mutant rewrites. Re-author." >&2
    exit 1
fi
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("scan: %w", serr))' "${f}")" -ne 1 ]; then
    echo "g-rft-d2-the-walk-that-would-not-start-stops-being-a-read: walkChainFrom's SCAN return is not" >&2
    echo "    marked in the shape this mutant asserts it leaves alone. Re-author." >&2
    exit 1
fi

perl -0pi -e 's/return chainWalk\{\}, readFailed\(fmt\.Errorf\("query: %w", err\)\)/return chainWalk{}, fmt.Errorf("query: %w", err)/' "${f}"
perl -0pi -e 's/return chainWalk\{\}, readFailed\(fmt\.Errorf\("iterate: %w", rerr\)\)/return chainWalk{}, fmt.Errorf("iterate: %w", rerr)/' "${f}"

if grep -qF "${aq}" "${f}"; then
    echo "g-rft-d2-the-walk-that-would-not-start-stops-being-a-read: the marked QUERY return survived." >&2
    exit 1
fi
if grep -qF "${ai}" "${f}"; then
    echo "g-rft-d2-the-walk-that-would-not-start-stops-being-a-read: the marked ITERATE return survived." >&2
    exit 1
fi
if [ "$(grep -cF "${bq}" "${f}")" -ne 1 ]; then
    echo "g-rft-d2-the-walk-that-would-not-start-stops-being-a-read: the unmarked QUERY form is not there" >&2
    echo "    either — the edit landed somewhere unintended." >&2
    exit 1
fi
if [ "$(grep -cF "${bi}" "${f}")" -ne 1 ]; then
    echo "g-rft-d2-the-walk-that-would-not-start-stops-being-a-read: the unmarked ITERATE form is not there" >&2
    echo "    either — the edit landed somewhere unintended." >&2
    exit 1
fi
# THE SCAN BRANCH MUST STILL BE MARKED, or the RED cannot attribute and d1 would red alongside d2.
if [ "$(grep -cF 'return chainWalk{}, readFailed(fmt.Errorf("scan: %w", serr))' "${f}")" -ne 1 ]; then
    echo "g-rft-d2-the-walk-that-would-not-start-stops-being-a-read: the SCAN return lost its mark too." >&2
    echo "    This mutant must delete the OTHER branch, or the pair certifies nothing about §8.2." >&2
    exit 1
fi
exit 0
