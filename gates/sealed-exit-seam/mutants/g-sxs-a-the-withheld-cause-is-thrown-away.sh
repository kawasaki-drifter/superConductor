#!/usr/bin/env sh
# MUTANT (G-SXS-a, §2 Q5) — 🚨 THE APPLIANCE WITHHOLDS THE ENGINE'S DIAGNOSIS AND THROWS IT AWAY.
# `engineWordsWithheld.Unwrap` returns nil. Every rendered sentence is unchanged, every call site is
# unchanged, the seam still fires — and the cause is gone, so `errors.Is`/`errors.As` can no longer reach it
# and the appliance has LOST the one fact it was supposed to be keeping for itself.
#
# `docs/00` §3: the system reports its own truth to itself even when it does not print it. `CONTRACT` §3.3:
# *"An appliance that hides the engine's diagnosis from the operator AND throws it away has not withheld it,
# it has LOST it."*
#
# ⭐ THIS IS THE MUTANT THIS UNIT'S Q5 WAS WRITTEN AGAINST, BEFORE THE FIX EXISTED, BECAUSE THE SAME
# MUTATION WAS MEASURED TO BE INVISIBLE ONE UNIT AGO. `REVIEW-r82` §3: with `Unwrap() error { return nil }`,
# ALL THREE ORIGINAL ARMS of `gates/engine-words-seam` STAYED GREEN — a seam that renders correctly is
# indistinguishable, from outside, from one that renders correctly and discards its cause, unless an arm
# asks. That is why `G-SXS-a` counts a firing as *rendering-without ∧ cause-behind* rather than as
# *rendering-without* alone.
#
# WHY A REAL PERSON SHIPS THIS: `Unwrap` returning the cause is what makes the withheld error transparent to
# `errors.Is`, and "transparent" is exactly what a security reviewer objects to — *"we go to the trouble of
# not printing the engine's words and then hand them to anything that unwraps."* Dropping the link is a
# one-word change that makes the type look MORE sealed, not less.
#
# ⚠️ AND IT IS THE OPPOSITE DIRECTION FROM `g-sxs-a-the-boot-comes-off-the-seam`. That one puts the engine's
# words back on the operator's channel; this one takes them off the machine's. Neither substitutes for the
# other, and one arm grades both.
set -eu
f=services/knowledge/engine_words.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
func (e *engineWordsWithheld) Unwrap() error { return e.cause }
GOEOF
cat >"${new}" <<'GOEOF'
// MUTANT (CONTRACT §2 Q5, §3.3): the cause is kept in the struct and no longer reachable. "Withholding"
// taken to its logical end — nothing that unwraps this error can get at the engine's words either.
func (e *engineWordsWithheld) Unwrap() error { return nil }
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'func (e *engineWordsWithheld) Unwrap() error { return e.cause }' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-withheld-cause-is-thrown-away: Unwrap is not in ${f} exactly once in its one-line" >&2
    echo "    form. Re-author this mutant against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func (e *engineWordsWithheld) Error() string { return e.sentence }' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-withheld-cause-is-thrown-away: Error() is not where this mutant expects it, so the" >&2
    echo "    claim that the RENDERING is untouched cannot be made." >&2
    exit 1
fi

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
if grep -qF 'func (e *engineWordsWithheld) Unwrap() error { return e.cause }' "${f}"; then
    echo "g-sxs-a-the-withheld-cause-is-thrown-away: THE MUTATION DID NOT APPLY — Unwrap still returns the" >&2
    echo "    cause (docs/04 #3)." >&2
    exit 1
fi
if ! grep -qF 'func (e *engineWordsWithheld) Unwrap() error { return nil }' "${f}"; then
    echo "g-sxs-a-the-withheld-cause-is-thrown-away: the nil-returning Unwrap is not in ${f}." >&2
    exit 1
fi
if [ "$(grep -cF 'func (e *engineWordsWithheld) Error() string { return e.sentence }' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-withheld-cause-is-thrown-away: Error() was disturbed. This mutant's whole claim is" >&2
    echo "    that the operator-facing RENDERING is byte-for-byte unchanged." >&2
    exit 1
fi
