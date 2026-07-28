#!/usr/bin/env sh
# MUTANT g-l22i-no-anchor-crosscheck (24REC-P3 drop-record-only CONTROL — proves it non-vacuous).
#
# The drop-record-only control asserts that on a KEYED store, dropping ONLY the record table (the anchor
# SURVIVES with count=N) is still caught by the surviving authenticated anchor's N-vs-0 mismatch — the
# 24REC-P2 present-anchor cross-check, re-asserted on the keyed path so a drop-both fix cannot "green" the
# teeth by weakening it. This mutant removes that present-branch cross-check (count and tail), which is the
# thing the control observes.
#
# Expected: TestG_L22i_KeyedDropRecordOnlyDetected goes RED (surviving anchor no longer consulted). The
# teeth stay green (drop-both is decided in the earlier `!present` branch, unaffected) and cold-clean stays
# green (count==anchorCount==0 was already passing that check).
set -eu
f="services/knowledge/record_chain.go"

perl -0777 -i -pe 's/\ttail := prev .*?\treturn nil\n\}\n\nfunc short/\t_ = prev\n\t_ = anchorCount\n\t_ = anchorTail\n\treturn nil \/\/ MUTANT g-l22i-no-anchor-crosscheck: present-anchor count\/tail cross-check removed\n}\n\nfunc short/s' "$f"

if grep -q "anchor attests %d row(s) but only %d present" "$f"; then
  echo "g-l22i-no-anchor-crosscheck: FAILED TO APPLY — present-anchor cross-check still present" >&2
  exit 1
fi
if ! grep -q "MUTANT g-l22i-no-anchor-crosscheck" "$f"; then
  echo "g-l22i-no-anchor-crosscheck: FAILED TO APPLY — mutant marker not inserted" >&2
  exit 1
fi
