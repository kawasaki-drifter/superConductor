#!/usr/bin/env sh
# MUTANT for G-REOPEN-e (a corpus reopen does not destroy the append-only record).
# Regresses carryRecord to a no-op — the exact prover pass-16 (24PROV-P2) defect resurrected. The reopen
# swaps the working DB to the freshly-ingested corpus (corpus tables only), and with the record no longer
# carried it reads as a COLD appliance: N authenticated rows before, 0 after, VerifyRecord=nil. This is
# the wiped==cold case 24REC-P2's anchor exists to defeat, reached through the product reopen route.
# EFFECT: after the reopen the served record is empty -> G-REOPEN-e must go RED.
# (This is also 24TRIP-P3's demonstration: with G-REOPEN-e in the just tripwire subset, this same
#  regression reds the per-round tripwire, not just an acceptance sweep.)
set -e
f="services/knowledge/record_chain.go"
[ -f "$f" ] || { echo "mutant e: $f missing" >&2; exit 1; }
grep -qF 'func carryRecord(ctx context.Context, dst, src *Store) error {' "$f" || { echo "mutant e: carryRecord signature not found" >&2; exit 1; }

perl -0pi -e 's/(func carryRecord\(ctx context\.Context, dst, src \*Store\) error \{\n)/$1\treturn nil \/\/ MUTANT g-reopen-e: carryRecord is a no-op — record NOT carried across the corpus reopen (24PROV-P2 wipe)\n/' "$f"

# Verify against CODE: the early return was inserted immediately inside carryRecord's body.
grep -qF 'MUTANT g-reopen-e' "$f" || { echo "mutant e: marker not present after mutation" >&2; exit 1; }
perl -0ne 'exit(1) unless /func carryRecord\(ctx context\.Context, dst, src \*Store\) error \{\n\treturn nil \/\/ MUTANT g-reopen-e/' "$f" || { echo "mutant e: early-return not the first statement of carryRecord" >&2; exit 1; }
echo "mutant e applied: carryRecord short-circuits to a no-op"
