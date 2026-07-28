#!/usr/bin/env sh
# MUTANT g-l22i-genesis-not-idempotent (24REC-P3 TEETH, the idempotency crux).
#
# The genesis anchor only defeats drop-both because ensureKeyedGenesis is IDEMPOTENT by the marker: once a
# store has been keyed, a later reopen must NOT re-mint the genesis anchor — otherwise a wiped keyed store
# (marker survives, anchor dropped) would get a fresh count=0 genesis on reopen and read present=true/clean,
# re-hiding the very tamper the fix exists to expose. This mutant removes the `if present { return nil }`
# guard so every keyed open re-runs the genesis write. This is a subtle, entirely shippable regression.
#
# Expected: TestG_L22i_KeyedDropBothDetected goes RED — on reopen-after-wipe the genesis is re-minted,
# VerifyRecord sees present=true count==0 and returns clean. Controls stay green (they never reopen a wiped
# keyed store: cold-clean has no wipe; drop-record-only leaves the anchor present with count=3).
set -eu
f="services/knowledge/record_chain.go"

# Consume `present` (else Go's unused-var check fails compile) ...
perl -0777 -i -pe 's/\tpresent, err := s\.keyedMarkerPresent\(ctx\)/\t_, err := s.keyedMarkerPresent(ctx)/s' "$f"
# ... and delete the early-return idempotency guard.
perl -0777 -i -pe 's/\tif present \{\n\t\treturn nil \/\/ already committed to keyed mode.*?\n\t\}/\t\/\/ MUTANT g-l22i-genesis-not-idempotent: idempotency guard removed — reopen re-mints the genesis anchor/s' "$f"

if grep -q "already committed to keyed mode" "$f"; then
  echo "g-l22i-genesis-not-idempotent: FAILED TO APPLY — idempotency guard still present" >&2
  exit 1
fi
if ! grep -q "MUTANT g-l22i-genesis-not-idempotent" "$f"; then
  echo "g-l22i-genesis-not-idempotent: FAILED TO APPLY — mutant marker not inserted" >&2
  exit 1
fi
