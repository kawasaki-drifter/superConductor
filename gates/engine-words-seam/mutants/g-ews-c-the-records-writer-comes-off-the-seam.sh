#!/usr/bin/env sh
# MUTANT (G-EWS-c) — ⭐ THE FINDING ITSELF, RESTORED: `Store.Append`, the record's PRODUCTION WRITER, comes
# off the `withheldEngineWords` seam and hands the operator sqlite's own sentence.
#
# `gates/engine-words-seam/CONTRACT.md` §2 P1/P2/P6, `OPEN-FINDINGS` `24SPILL-P43` (P-a), `docs/00` §5
# verbatim: "no terminal, ever. Not in the recovery UI, NOT IN AN ERROR MESSAGE, not as a stack trace leaking
# through a failure path." Measured by prover pass 110 at HEAD before the fix, at BOTH damage sites:
#
#	knowledge: refusing to append "p110" to the record: record anchor read: database disk image is malformed (11)
#	knowledge: refusing to append "p110" to the record: record tail: database disk image is malformed (11)
#
# ⭐ AND IT IS GRADED THROUGH `G-EWS-c`, THE ARM THAT IS NOT A MODEL. This mutation reds `-a`, `-c` and `-d`
# alike; it is pinned to `-c` deliberately, because `-c` is the only arm that reaches `Append` the way an
# appliance in the field does — a mission provisioned through `ReopenCorpus`, written through `Append`, sealed
# by the product's own `Close`, and met on the NEXT BOOT through `OpenSealed`. `-a` drives `*Store` directly
# and CONTRACT §2 P6 says of itself that that is a MODEL of the delivery. A red here is the delivery.
#
# WHY A REAL PERSON SHIPS THIS: `24SPILL-P38`'s fix put the three READERS on the seam and stopped, and that
# was shipped, gated and accepted — the writer was off it for an entire unit's lifetime and nine mutants did
# not notice. The seam looks like a reader's concern. `Append` is where the box writes down what it did.
#
# WHAT IT COSTS: `cmd/scd/main.go:133`-`:140` returns this error UNCHANGED to the client on `/v1/ask`,
# `/v1/report` and `/v1/compute` — and `record_anchor` is ONE page that EVERY append rewrites, the record's
# tail is the page EVERY append inserts into. Those are exactly the two pages in flight when a scratch write
# fails, which needs no adversary, no mission key and no DEK. ⚠️ AND THE SEAL DOES NOT STAND BETWEEN THE
# OPERATOR AND IT: `Append` runs while the mission is LIVE, hours before any `Close`.
set -eu
f=services/knowledge/store.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	return withheldEngineWords(roleRecord, s.appendEnvelope(ctx, e))
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P43 (P-a)): the seam is engine_words.go's answer for the READERS of a damaged image.
	// The writer composes its own sentences and every one of them is this appliance's already.
	return s.appendEnvelope(ctx, e)
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'return withheldEngineWords(roleRecord, s.appendEnvelope(ctx, e))' "${f}")" -ne 1 ]; then
    echo "g-ews-c-the-records-writer-comes-off-the-seam: Append's seam return is not in ${f} exactly" >&2
    echo "    once. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func (s *Store) appendEnvelope(ctx context.Context, e envelope.Envelope) error {' "${f}")" -ne 1 ]; then
    echo "g-ews-c-the-records-writer-comes-off-the-seam: the unseamed body this mutant calls directly is" >&2
    echo "    not where it expects it." >&2
    exit 1
fi
# ⚠️ COUNT THE SEAM BEFORE AND AFTER, DO NOT MATCH IT (H-r10-1's COUNT COLLISION class, and H-b82-1's rot
# one directory over). withheldEngineWords is called at FOUR sites in store.go — Close, Append, Query,
# Retrieve — so a bare grep afterwards reports success over an unapplied mutation.
before="$(grep -cF 'withheldEngineWords(' "${f}")"

OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
if grep -qF 'return withheldEngineWords(roleRecord, s.appendEnvelope(ctx, e))' "${f}"; then
    echo "g-ews-c-the-records-writer-comes-off-the-seam: THE MUTATION DID NOT APPLY — Append is still on" >&2
    echo "    the seam (docs/04 #3)." >&2
    exit 1
fi
after="$(grep -cF 'withheldEngineWords(' "${f}")"
if [ "${after}" -ne "$((before - 1))" ]; then
    echo "g-ews-c-the-records-writer-comes-off-the-seam: the seam count in ${f} went ${before} -> ${after};" >&2
    echo "    exactly one call site was to be removed." >&2
    exit 1
fi
if ! grep -qF 'return s.appendEnvelope(ctx, e)' "${f}"; then
    echo "g-ews-c-the-records-writer-comes-off-the-seam: the unseamed return did not land." >&2
    exit 1
fi
# ⭐ THE READERS STAY ON THE SEAM. This mutant is about ONE call site — the WRITER. If Query's or Retrieve's
# came off too, a red would not say which entry point the arm can see, which is 24SPILL-P43's own shape.
if ! grep -qF 'return out, withheldEngineWords(roleRecord, err)' "${f}"; then
    echo "g-ews-c-the-records-writer-comes-off-the-seam: Query's seam was disturbed." >&2
    exit 1
fi
if ! grep -qF 'return out, withheldEngineWords(roleCorpus, err)' "${f}"; then
    echo "g-ews-c-the-records-writer-comes-off-the-seam: Retrieve's seam was disturbed." >&2
    exit 1
fi
if ! grep -qF 'return withheldEngineWords(roleRecord, s.db.Close())' "${f}"; then
    echo "g-ews-c-the-records-writer-comes-off-the-seam: Close's seam was disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-ews-c-the-records-writer-comes-off-the-seam: the mutated tree DOES NOT BUILD, so any red is a" >&2
    echo "    compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
