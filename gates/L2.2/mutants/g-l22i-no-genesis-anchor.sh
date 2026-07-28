#!/usr/bin/env sh
# MUTANT g-l22i-no-genesis-anchor (24REC-P3 cold-clean CONTROL — proves it non-vacuous).
#
# The genesis anchor (count=0, MAC'd) written at keying is what lets a genuinely-cold keyed store read
# present=true and verify CLEAN — never-fired is a valid runtime state (docs/00 §3). Without it, a cold
# keyed store carries the marker but no anchor, so VerifyRecord's `!present && keyed` branch would refuse a
# freshly-provisioned box that never ran (a brick). This mutant removes the genesis-anchor write, keeping the
# marker. It is the over-broad wrong fix the cold-clean control exists to foreclose.
#
# Expected: TestG_L22i_ColdKeyedVerifiesClean goes RED (cold keyed store refused). The teeth stay green
# (drop-both still detected: marker present, anchor absent) and drop-record-only stays green (anchor present).
set -eu
f="services/knowledge/record_chain.go"

perl -0777 -i -pe 's/\tvar have int\b.*?return fmt\.Errorf\("keyed genesis: write genesis anchor: %w", err\)\n\t\t\}\n\t\}/\t\/\/ MUTANT g-l22i-no-genesis-anchor: genesis anchor write removed — cold keyed store carries marker but no anchor/s' "$f"

if grep -q "write genesis anchor" "$f"; then
  echo "g-l22i-no-genesis-anchor: FAILED TO APPLY — genesis anchor write still present" >&2
  exit 1
fi
if ! grep -q "MUTANT g-l22i-no-genesis-anchor" "$f"; then
  echo "g-l22i-no-genesis-anchor: FAILED TO APPLY — mutant marker not inserted" >&2
  exit 1
fi
