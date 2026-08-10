#!/usr/bin/env sh
# MUTANT (G-AA-b) — 24LOADOUT-P5 VERBATIM: THE TIER ON THE ANSWER IS THE TIER ON THE ROSTER ROW.
#
# This is the defect as filed, and it is the pre-fix product: an appliance that stamps the artefact's
# ROSTERED tier onto tokens whose producing artefact it established only as far as the producing party's
# own report of a manifest name. Measured by the prover at the production binary: HTTP 200, tokens from
# ARTEFACT-B, producer {"model":"ab-reason:7b","tier":"T1"}.
#
# ⭐ WHY A REAL PERSON SHIPS IT, AND WHY IT IS THE MOST PLAUSIBLE WRONG ANSWER IN THIS UNIT: the roster row
# IS signed, the manifest WAS hashed, and step (2) DID verify every blob on this appliance's own disk.
# Everything the appliance itself did was sound, so returning Model.Tier reads like reporting a fact rather
# than making a claim. The gap is one sentence wide and it is the whole finding — `docs/00` §3, "the tier is
# bound to the weights, not the name": a tier on a ROSTER ROW is a policy fact about an artefact, and a tier
# on an ANSWER says THESE TOKENS came from that artefact. AttestedTier's own comment is the argument, and
# this mutant is what happens when someone reads Session.Model.Tier and thinks it is the same sentence.
#
# ⚠️ IT IS NOT A DELETION. The check still runs, the binding still holds at both ends the product can reach,
# and nothing is skipped. What moves is the CLAIM — which is why AA-3 is written as a claim-restriction and
# why a mutant that removed the engine check would be testing something else.
#
# EXPECTED: G-AA-b RED (the LAUNDERED cell serves B's content under "tier":"T1"). G-AA-a stays GREEN (the
# clock is untouched) and G-AA-c stays GREEN (Session.Model.Digest still distinguishes the two artefacts).
set -eu
f=services/router/router.go

if [ "$(grep -cF 'func (s Session) AttestedTier() string {' "${f}")" -ne 1 ]; then
    echo "g-aa-b-the-rostered-tier-is-the-answers-tier: expected exactly one AttestedTier in ${f}." >&2
    echo "    Re-author against the current shape." >&2
    exit 1
fi
# THE PROPERTY BEING DESTROYED, ASSERTED FIRST: the shipped answer is the restricted claim. If AttestedTier
# already returns the roster tier, this mutant introduces nothing and its red would not be attributable.
if grep -A 3 -F 'func (s Session) AttestedTier() string {' "${f}" | grep -qF 'return string(s.Model.Tier)'; then
    echo "g-aa-b-the-rostered-tier-is-the-answers-tier: AttestedTier ALREADY returns the rostered tier, so" >&2
    echo "    24LOADOUT-P5 is live in this tree and this mutant is not what breaks it." >&2
    exit 1
fi

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
func (s Session) AttestedTier() string {
	return TierUnattested
}
GOEOF
cat >"${new}" <<'GOEOF'
func (s Session) AttestedTier() string {
	// MUTANT (24LOADOUT-P5): the manifest for this artefact was hashed on this appliance's own disk and
	// every blob it names was verified blob-deep before the Session existed, and the engine reported the
	// pinned manifest. The roster row this resolved to is signed and it states the tier. Report it.
	return string(s.Model.Tier)
}
GOEOF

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

# --- Verify against CODE, both halves --------------------------------------------------------------------
if ! grep -A 6 -F 'func (s Session) AttestedTier() string {' "${f}" | grep -qF 'return string(s.Model.Tier)'; then
    echo "g-aa-b-the-rostered-tier-is-the-answers-tier: AttestedTier does not return the rostered tier —" >&2
    echo "    the mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
# ⭐ AND THE RESTRICTED CLAIM MUST BE GONE, NOT MERELY JOINED. A function that returns TierUnattested on some
# path and Model.Tier on another has not shipped 24LOADOUT-P5; it has shipped a branch, which is a different
# defect and would red for a different reason.
if grep -A 6 -F 'func (s Session) AttestedTier() string {' "${f}" | grep -qF 'return TierUnattested'; then
    echo "g-aa-b-the-rostered-tier-is-the-answers-tier: AttestedTier can still answer TierUnattested, so" >&2
    echo "    the claim was not moved — it was made conditional, which is not this mutation." >&2
    exit 1
fi
# The constant must survive: this mutant moves the CLAIM, it does not delete the vocabulary, and a tree in
# which TierUnattested no longer exists is one where the compiler, not G-AA-b, produced the red.
if ! grep -qF 'TierUnattested = "unattested"' "${f}"; then
    echo "g-aa-b-the-rostered-tier-is-the-answers-tier: TierUnattested is gone from the tree. A red from a" >&2
    echo "    build failure is not a red from the gate." >&2
    exit 1
fi
# ⭐ AND THE TREE MUST STILL BUILD, ASSERTED BY THE COMPILER RATHER THAN BY READING. THIS CHECK IS HERE
# BECAUSE THE FIRST DRAFT OF THIS MUTANT DID NOT COMPILE (`return s.Model.Tier` — Model.Tier is a Tier, not a
# string) and all three arms went RED at 0.00s on `go build ./cmd/scd` failing. The unit fails CLOSED on a
# build failure, which is correct of it and useless as evidence: A RED FROM A BUILD FAILURE IS NOT A RED FROM
# THE GATE, and it would have been recorded as 3/3 with an attribution that was pure artefact.
# REVIEW-r75 §6, the reviewer's own error.
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-aa-b-the-rostered-tier-is-the-answers-tier: the mutated tree DOES NOT BUILD. Every arm of this" >&2
    echo "    unit fails closed on that, so the mutant would be graded RED having demonstrated nothing." >&2
    exit 1
fi
