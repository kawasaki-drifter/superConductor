#!/usr/bin/env sh
# MUTANT (G-SXS-e) — 🚨 THE SEAM MOVES OFF `OpenSealed`'s EXIT AND ONTO THE ONE RETURN THE DAMAGE TAKES.
#
# ⭐ THE BUILDER'S OWED MUTANT (`CONTRACT` §6.4), MEASURED BY THE BUILDER AND RE-MEASURED AT THIS ACCEPTANCE:
# with this applied, `G-SXS-a`, `-b`, `-c` AND `-d` ARE ALL GREEN. The exits are a class — `G-SXS-b` parses
# them out of the package — but the RETURN PATHS INSIDE an exit are a sample of size one: `OpenSealed` has
# seven returns, and every one of the thirteen damaged pages this unit sweeps leaves through
# `checkSealedMission`'s. Seam that single return and Q1 is satisfied, Q5 still counts its firings with the
# cause reachable, Q6's three refusals are unchanged, Q3's schema floor is untouched.
#
# 🚨 WHY A REAL PERSON SHIPS IT: THIS FUNCTION ALREADY CONTAINS THAT SHAPE TWO SCREENS UP. `sealed_open.go`'s
# `Open` failure return was hand-seamed one return at a time by `24SPILL-P36`, and four more call sites in
# `store.go` and `seal_corpus.go` are wrappers on a return. So this diff reads as *"spell it the way the
# package already spells it"*: it is smaller, it needs no signature change, it keeps the role, it keeps the
# replacement semantics, it keeps `Unwrap` — and every census of the seam's call sites still counts it.
# ⚠️ WHAT IS GONE IS THE QUANTIFIER. *"Whatever exit this function takes"* degrades to *"this one exit"*, and
# that is `24COST-P1`'s law — a destruction enumerated per-exit is short by whichever exit is added next —
# which this function's own doc comment states in its own words about a different defer, forty lines down.
#
# ⚠️ IT LEAVES THE NAMED RETURNS IN PLACE. `(ss *SealedStore, err error)` compiles perfectly with nothing
# referring to them, so the build is clean and the signature does not move.
#
# WHAT IT COSTS: the six other returns of the boot every field box takes are unseamed again. Nothing leaks
# through them at this HEAD — their errors are appliance-worded today — which is a fact about how those five
# lines happen to be spelled this week and is held by nothing. It is precisely the fact a future edit changes
# without anyone noticing, and it is the whole argument for the defer.
set -eu
f=services/knowledge/sealed_open.go

old="$(mktemp)"
new="$(mktemp)"
old2="$(mktemp)"
new2="$(mktemp)"
trap 'rm -f "${old}" "${new}" "${old2}" "${new2}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	defer func() { err = withheldEngineWords(roleMission, err) }()

	key, err := missionKeyFromRaw(dek)
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (G-SXS-e / CONTRACT §2 Q7): the exit-wide registration is gone; the seam is spelled the way the
	// rest of this package spells it, on the return the damage actually takes.
	key, err := missionKeyFromRaw(dek)
GOEOF

cat >"${old2}" <<'GOEOF'
		return nil, errors.Join(err, cerr, serr, scratchErr)
GOEOF
cat >"${new2}" <<'GOEOF'
		return nil, withheldEngineWords(roleMission, errors.Join(err, cerr, serr, scratchErr))
GOEOF

# --- Verify the anchors are the CODE this mutant is about ---------------------------------------------
if [ "$(grep -cF 'defer func() { err = withheldEngineWords(roleMission, err) }()' "${f}")" -ne 1 ]; then
    echo "g-sxs-e-the-seam-is-a-return-and-not-the-exit: OpenSealed's exit-wide registration is not in" >&2
    echo "    ${f} exactly once. Re-author this mutant against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'return nil, errors.Join(err, cerr, serr, scratchErr)' "${f}")" -ne 1 ]; then
    echo "g-sxs-e-the-seam-is-a-return-and-not-the-exit: the checkSealedMission refusal's return is not in" >&2
    echo "    ${f} exactly once, so the claim that the seam lands on the ONE return the sweep reaches" >&2
    echo "    cannot be made." >&2
    exit 1
fi
if [ "$(grep -cF 'withheldEngineWords' "${f}")" -ne 3 ]; then
    echo "g-sxs-e-the-seam-is-a-return-and-not-the-exit: this file does not hold 3 mentions of the seam" >&2
    echo "    (two call sites and one paragraph of prose about the second). The count this mutant" >&2
    echo "    asserts afterwards would mean something else." >&2
    exit 1
fi

# ⚠️ THE TWO SUBSTITUTIONS ARE SPELLED OUT, NOT LOOPED. `for x in $list` is a no-op under one of the shells
# this repository's exam has already been bitten by (REVIEW-r82), and a substitution that silently did not run
# would leave a HALF-APPLIED mutant whose self-check below still passed on the half that did.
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

OLD="$(cat "${old2}")" NEW="$(cat "${new2}")" perl -0e '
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
if grep -qF 'defer func() { err = withheldEngineWords(roleMission, err) }()' "${f}"; then
    echo "g-sxs-e-the-seam-is-a-return-and-not-the-exit: THE MUTATION DID NOT APPLY — OpenSealed's" >&2
    echo "    exit-wide registration is still in ${f} (docs/04 #3: a mutant that mutates nothing and" >&2
    echo "    reports success)." >&2
    exit 1
fi
if ! grep -qF 'return nil, withheldEngineWords(roleMission, errors.Join(err, cerr, serr, scratchErr))' "${f}"; then
    echo "g-sxs-e-the-seam-is-a-return-and-not-the-exit: THE SEAM DID NOT LAND ON THE RETURN. This mutant's" >&2
    echo "    whole claim is that the seam is STILL THERE, at a call site, with the right role — just on one" >&2
    echo "    path instead of all of them. A version that merely deleted it would be a different mutant." >&2
    exit 1
fi
if [ "$(grep -cF 'withheldEngineWords' "${f}")" -ne 3 ]; then
    echo "g-sxs-e-the-seam-is-a-return-and-not-the-exit: the seam's mention count in ${f} changed. The" >&2
    echo "    mutation MOVES one call site and removes none, so this count must not move." >&2
    exit 1
fi
if [ "$(grep -cF '		err = withheldEngineWords(roleMission, err)' "${f}")" -ne 1 ]; then
    echo "g-sxs-e-the-seam-is-a-return-and-not-the-exit: the OTHER exit in this file was disturbed. This" >&2
    echo "    mutant changes ONE exit and its claim is that the others are untouched." >&2
    exit 1
fi
