#!/usr/bin/env sh
# MUTANT (G-RBK-d) — ⭐ `Store.VerifyRecord` COMES OFF THE SEAM. The reader that is the ONLY surface to refuse
# over this payload hands the operator sqlite's own sentence.
#
# `gates/seal-readback/CONTRACT.md` §2 P4 and `24SPILL-P38` (P-f). Measured at HEAD before the fix:
# `record verify: query: database disk image is malformed (11)`.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS A DIFFERENT MUTANT FROM THE `Query` ONE: `VerifyRecord`'s whole
# job is to SPEAK — it is the tamper diagnosis, and every verdict it composes is this appliance's own
# sentence about a deleted, reordered, truncated or edited row. `withheldEngineWords` is deliberately a
# NO-OP on all of them. So the seam here looks like a wrapper that does nothing on every path anybody tests,
# and removing it is the most defensible-looking line in this diff: it "restores" the verdicts that the
# custody arms of `gates/record-custody` and `gates/record-wiring` are all about.
#
# ⚠️ AND THE TWO CALL SITES MUST BE MUTATED SEPARATELY, WHICH IS THIS MUTANT'S REASON FOR EXISTING. A seam is
# a CLASS of call sites and the arm sees a message per reader; a pass that only ever removed `Query`'s would
# be evidence that `G-RBK-d` can see ONE site, which is `24SPILL-P43`'s own shape one level down — a census
# whose logic is right and whose domain is a sample of size one.
#
# WHAT IT COSTS: on `24SPILL-P38`'s payload the box OPENS, serves rows, keeps every surface up, and the one
# thing it says about the damage is a database engine's diagnostic — on a box `docs/00` §1 puts in the dark,
# unattended, with `docs/00` §5's "no terminal, ever".
set -eu
f=services/knowledge/record_chain.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	return withheldEngineWords(roleRecord, s.verifyRecord(ctx))
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P38 (P-f)): every verdict below is already this appliance's own sentence — the
	// deleted row, the reordered row, the broken chain hash — so there is nothing here to withhold.
	return s.verifyRecord(ctx)
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'return withheldEngineWords(roleRecord, s.verifyRecord(ctx))' "${f}")" -ne 1 ]; then
    echo "g-rbk-d-the-records-own-verification-hands-over-the-engines-words: VerifyRecord's seam return is" >&2
    echo "    not in ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func (s *Store) verifyRecord(ctx context.Context) error {' "${f}")" -ne 1 ]; then
    echo "g-rbk-d-the-records-own-verification-hands-over-the-engines-words: the unseamed body this mutant" >&2
    echo "    calls directly is not where it expects it." >&2
    exit 1
fi
# ⚠️ COUNT THE SEAM BEFORE AND AFTER, DO NOT MATCH IT (H-r10-1's COUNT COLLISION class, and this file's own
# rot). withheldEngineWords is now called at more than one site in ${f} — 24SPILL-P43 put InstallAnchorKey on
# the seam at record_chain.go:102 — so a bare `-ne 0` afterwards reports an UNAPPLIED mutation over one that
# applied perfectly. That is exactly what happened (H-b82-1, REPORT-engine-words-seam-builder.md §7): the
# substitution landed, the anchor check passed, and only this post-check refused. ⭐ IT IS THE OVER-APPLY
# SELF-CHECK THAT ROTS, NOT THE MUTATION — H-r46-1's shape, and the sibling
# g-rbk-d-the-operators-record-read-hands-over-the-engines-words.sh has had the correct form since it was
# written, for the reason that has now become true here too.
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
if grep -qF 'return withheldEngineWords(roleRecord, s.verifyRecord(ctx))' "${f}"; then
    echo "g-rbk-d-the-records-own-verification-hands-over-the-engines-words: THE MUTATION DID NOT APPLY —" >&2
    echo "    VerifyRecord is still on the seam (docs/04 #3)." >&2
    exit 1
fi
after="$(grep -cF 'withheldEngineWords(' "${f}")"
if [ "${after}" -ne "$((before - 1))" ]; then
    echo "g-rbk-d-the-records-own-verification-hands-over-the-engines-words: the seam count in ${f} went" >&2
    echo "    ${before} -> ${after}; exactly one call site was to be removed." >&2
    exit 1
fi
if ! grep -qF 'return s.verifyRecord(ctx)' "${f}"; then
    echo "g-rbk-d-the-records-own-verification-hands-over-the-engines-words: the unseamed return did not" >&2
    echo "    land." >&2
    exit 1
fi
# ⭐ AND THE OTHER SEAM IN THIS FILE STAYS. InstallAnchorKey came onto the seam with 24SPILL-P43 and shares
# record_chain.go with VerifyRecord; this mutant is about ONE call site, and if both came off a red would no
# longer say which reader the arm can see.
if ! grep -qF 'return withheldEngineWords(roleRecord, s.ensureKeyedGenesis(context.Background()))' "${f}"; then
    echo "g-rbk-d-the-records-own-verification-hands-over-the-engines-words: InstallAnchorKey's seam was" >&2
    echo "    disturbed." >&2
    exit 1
fi
# ⭐ THE OTHER READERS STAY ON THE SEAM. This mutant is about ONE call site: if Query's came off too, a red
# would not say which reader the arm can see.
if ! grep -qF 'return out, withheldEngineWords(roleRecord, err)' services/knowledge/store.go; then
    echo "g-rbk-d-the-records-own-verification-hands-over-the-engines-words: Query's seam was disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rbk-d-the-records-own-verification-hands-over-the-engines-words: the mutated tree DOES NOT" >&2
    echo "    BUILD, so any red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
