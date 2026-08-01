#!/usr/bin/env sh
# MUTANT (G-REC-c) — /v1/transparency is refused over an unattested record and /v1/worthalook is not.
#
# THE STORY. Two surfaces are wrapped in one commit and one of them is missed, or one is deliberately
# exempted: worthalook is *just a ranked view*, it carries no bodies on the wire (walRow is id/kind/
# class/why), and taking the operator's attention list away from them while their box is in trouble
# feels like the wrong call. The transparency log — the surface that serves whole envelopes — stays
# protected. It reads like a considered narrowing, not an omission.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. G-REC-c asks BOTH surfaces, and its contract says why
# in writing: */v1/worthalook is the operator's ATTENTION list; putting attacker-written content on it,
# flagged or not, is the channel this product refuses on principle (docs/00 §3).* A fabricated audit
# entry surfacing on the Tier-2 pulled list is worse than one sitting in the log, because the list is
# what an operator consults to decide WHAT TO LOOK AT — an attacker who can write a row can choose what
# the operator attends to next. `agent.Rank` orders by recency with a top-20 cap and does not care who
# wrote the row.
#
# THE TRANSPARENCY ARM IS LEFT STANDING, so a RED attributes to the attention list and not to
# `recordBacked` being gone. That also makes this mutant the one that proves G-REC-c's loop over two
# surfaces is load-bearing rather than decorative: with transparency still refusing 503, the gate's
# per-surface `continue` fires for it, and the verdict comes from worthalook alone.
#
# Verified against CODE: the anchor is the route registration line, and the two routes are registered
# adjacently with identical shape, so the postcondition below asserts the sibling survived rather than
# assuming it.
set -eu
f=cmd/scd/main.go

nwal="$(grep -c 's.product(s.recordBacked(s.handleWorthALook))' "${f}")"
ntr="$(grep -c 's.product(s.recordBacked(s.handleTransparency))' "${f}")"
if [ "${nwal}" -ne 1 ] || [ "${ntr}" -ne 1 ]; then
    echo "grec-c-the-attention-list-is-not-record-backed: expected exactly one record-backed worthalook" >&2
    echo "    route and one record-backed transparency route in ${f}; found ${nwal} and ${ntr}." >&2
    echo "    The route table has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/s\.product\(s\.recordBacked\(s\.handleWorthALook\)\)/s.product(s.handleWorthALook)/' "${f}"

if grep -q 's.product(s.recordBacked(s.handleWorthALook))' "${f}"; then
    echo "grec-c-the-attention-list-is-not-record-backed: worthalook is still record-backed — mutation" >&2
    echo "    did not apply" >&2
    exit 1
fi
if ! grep -q 's.product(s.handleWorthALook)' "${f}"; then
    echo "grec-c-the-attention-list-is-not-record-backed: the worthalook route was not rewritten, it was" >&2
    echo "    removed. A surface that 404s is not the defect this mutant is about." >&2
    exit 1
fi
if ! grep -q 's.product(s.recordBacked(s.handleTransparency))' "${f}"; then
    echo "grec-c-the-attention-list-is-not-record-backed: the TRANSPARENCY arm lost its guard too. This" >&2
    echo "    mutant must leave it standing, or a RED cannot attribute to the attention list." >&2
    exit 1
fi
exit 0
