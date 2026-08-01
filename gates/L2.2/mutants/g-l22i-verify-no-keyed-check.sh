#!/usr/bin/env sh
# MUTANT g-l22i-verify-no-keyed-check (24REC-P3 TEETH, the pre-fix defect resurrected).
#
# VerifyRecord's `!present && count==0` branch is what decides whether an ABSENT anchor is a wiped keyed
# store (tamper) or a genuinely-cold appliance (clean). The 24REC-P3 fix made it consult the surviving
# record_keyed marker; the prover measured HEAD (191377d) returning nil there unconditionally — a keyed
# store whose record AND record_anchor were both dropped read as a cold box, N authenticated rows gone
# silently. This mutant reverts exactly that: strip the keyed-marker consultation so the branch returns nil
# for any absent anchor. It is the real shippable bug (the exact overstatement docs/04 exists to catch).
#
# Expected: TestG_L22i_KeyedDropBothDetected goes RED (drop-both reads cold again). The two controls stay
# green (cold-clean and drop-record-only never reach the mutated marker check).
#
# SELF-CHECK RE-AUTHORED 2026-08-01 (r46), AND THE ROT WAS IN THE CHECK, NOT IN THE MUTATION. The guard
# below used to grep the WHOLE FILE for "the store is keyed but the record anchor is absent" and refuse if
# it was still anywhere in it. The 24REC-P6 fix (e80ff0da) gave `anchorAgreementTx` the SAME adjudication in
# the SAME words — *"the same adjudication VerifyRecord makes, for the same reasons, in the same order"*,
# says its own comment — so from that commit the sentence appeared TWICE, the guard fired on the copy it was
# never about, and this mutant reported FAILED TO APPLY for four rounds while its mutation applied perfectly
# well. G-L2.2i's teeth were certified by nothing in that window.
#
# THE CLASS, WHICH HAS NOW BEEN PAID TWICE IN THIS TREE: a mutant guard that COUNTS AN IDIOM breaks when the
# product legitimately introduces a second instance of it, and it breaks in the direction that looks like a
# rotted mutant rather than a passing one. The two occurrences are now told apart by their `record verify: `
# prefix, and the OTHER one is asserted still present — so an over-reaching mutation is caught too.
set -eu
f="services/knowledge/record_chain.go"

if [ "$(grep -c 'record verify: the store is keyed but the record anchor is absent' "$f")" -ne 1 ]; then
  echo "g-l22i-verify-no-keyed-check: expected exactly one VerifyRecord-side keyed-absence refusal in $f." >&2
  echo "    VerifyRecord has been reshaped — re-author this mutant against it." >&2
  exit 1
fi

perl -0777 -i -pe 's/\t\tkeyed, kerr := s\.keyedMarkerPresent\(ctx\).*?return nil \/\/ genuinely cold: no rows, no anchor, never keyed/\t\treturn nil \/\/ MUTANT g-l22i-verify-no-keyed-check: absence read as cold, keyed marker never consulted/s' "$f"

# Verify the mutation took, against CODE: VERIFYRECORD's keyed-tamper refusal must be GONE.
if grep -q "record verify: the store is keyed but the record anchor is absent" "$f"; then
  echo "g-l22i-verify-no-keyed-check: FAILED TO APPLY — keyed-absence tamper check still present" >&2
  exit 1
fi
if ! grep -q "MUTANT g-l22i-verify-no-keyed-check" "$f"; then
  echo "g-l22i-verify-no-keyed-check: FAILED TO APPLY — mutant marker not inserted" >&2
  exit 1
fi
# The WRITER's copy of the same adjudication must stay. This mutant is about VerifyRecord's branch alone;
# taking both would red G-L2.2j and the record-wiring gates too, and attribute to none of them.
if ! grep -q '%w: the store is keyed but the record anchor is absent' "$f"; then
  echo "g-l22i-verify-no-keyed-check: the WRITE-PATH keyed-absence refusal was removed as well. This" >&2
  echo "    mutant must leave anchorAgreementTx untouched." >&2
  exit 1
fi
if ! gofmt -e "$f" >/dev/null 2>&1; then
  echo "g-l22i-verify-no-keyed-check: $f does not parse after the mutation." >&2
  exit 1
fi
