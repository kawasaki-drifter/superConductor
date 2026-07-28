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
set -eu
f="services/knowledge/record_chain.go"

perl -0777 -i -pe 's/\t\tkeyed, kerr := s\.keyedMarkerPresent\(ctx\).*?return nil \/\/ genuinely cold: no rows, no anchor, never keyed/\t\treturn nil \/\/ MUTANT g-l22i-verify-no-keyed-check: absence read as cold, keyed marker never consulted/s' "$f"

# Verify the mutation took, against CODE: the keyed-tamper refusal string must be GONE and the marker present.
if grep -q "the store is keyed but the record anchor is absent" "$f"; then
  echo "g-l22i-verify-no-keyed-check: FAILED TO APPLY — keyed-absence tamper check still present" >&2
  exit 1
fi
if ! grep -q "MUTANT g-l22i-verify-no-keyed-check" "$f"; then
  echo "g-l22i-verify-no-keyed-check: FAILED TO APPLY — mutant marker not inserted" >&2
  exit 1
fi
