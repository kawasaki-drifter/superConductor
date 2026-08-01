#!/usr/bin/env sh
# MUTANT — G-GO-wire-b: the guard's block never reaches the WIRE.
#
# `screenAndMaybeBlock` still screens, still emits the `screened` event, and returns FALSE — one word — so
# the caller treats a blocked answer as passed and streams the terminal `result` anyway. The guardrail is
# intact and correct, its own unit gates stay green, and the unsafe T3 operator-facing answer goes out.
#
# That gap between "the screen says block" and "the wire withholds" is why a wire gate exists at all, and it
# is invisible to every gate that stops at Screen()'s return value. A one-word regression that leaves the
# whole content-refusal layer looking healthy is exactly the shape docs/04 catalogues.
#
# WAS A PROSE NOTE (g-go-wire-b-no-withhold.md, "Certified RED 2026-07-27") until 2026-07-29 — see the
# sibling g-go-b mutant's header and REVIEW-24RET-P1-P2-24TRIP-P5.md §10.
#
# Anchor and check both go through the ENVIRONMENT, not through shell interpolation into a perl -e string:
# the first draft of this mutant mutated correctly and then FAILED its own self-check, because the check
# grepped for a literal leading indent that the heredoc did not preserve. A mutant whose verification is
# more fragile than its mutation reports "misread the source" about code it read perfectly well.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/verbs.go"

# ⚠️ RE-AUTHORED 2026-08-02 (REVIEW r51). THE PROPERTY IS UNCHANGED; THE SHAPE THAT CARRIES IT MOVED.
# This mutant flipped `screenAndMaybeBlock`'s `return true` to `return false` — one word, the whole
# content-refusal layer still looking healthy. 24REC-P4 SPLIT that helper (verbs.go:610-620): `e.screen`
# now DECIDES and the caller EMITS, so that a refusal is RECORDED before the operator is told. There is no
# longer a boolean to flip, and the withhold is carried by the blocked branch's EARLY RETURN.
#
# So the re-derived mutation is the same defect through the shape that now carries it: the branch still
# records the refusal, still emits `screened` — and then FALLS THROUGH and serves the answer anyway. A
# missing early return is at least as shippable as a flipped boolean, and it leaves every observation the
# original insisted on survive intact: the `screened` event still fires, the withheld row is still
# appended, and only the WITHHOLDING is gone.
#
# ANCHORED ON THE ASK BRANCH, which `G-GO-wire-b` drives (bootScdVerbs -> askEvents). `ans.Envelope` is what
# makes it the ask branch and not `streamReport`'s identically-shaped one; if both had been mutated the RED
# would be shared with `G-GO-wire-h`'s subject.
ANCHOR='		if err := recordWithheld(r.Context(), record, ans.Envelope, outcome, depth); err != nil {'
WITHHOLD='		sw.event("screened", screenedEvent(outcome, depth))
		return
	}'
SERVED='		sw.event("screened", screenedEvent(outcome, depth))
		// MUTANT g-go-wire-b: the refusal is announced and the answer is served anyway
	}'
export ANCHOR WITHHOLD SERVED

has() { perl -0ne 'exit(index($_, $ENV{'"$1"'}) >= 0 ? 0 : 1)' "${f}"; }

if ! has ANCHOR; then
  echo "mutant g-go-wire-b: the ask verb's blocked branch is not the shape this mutant expects in ${f} —" >&2
  echo "  it has ROTTED against the source it targets; re-author it against the property" >&2
  exit 1
fi

# The withhold shape appears in BOTH stream verbs. Replace only the FIRST occurrence at or after the ask
# branch's anchor, so streamReport keeps its early return and G-GO-wire-h's subject is untouched.
perl -0pi -e '
  my $a = index($_, $ENV{ANCHOR});
  exit(1) if $a < 0;
  my $w = index($_, $ENV{WITHHOLD}, $a);
  exit(1) if $w < 0;
  substr($_, $w, length($ENV{WITHHOLD})) = $ENV{SERVED};
' "${f}"

# Verify against CODE, both directions: the ask branch no longer withholds AND the observation survives.
# If the mutation had deleted the `screened` event instead, the gate would red for the wrong reason and
# certify nothing about withholding.
if ! grep -qF 'MUTANT g-go-wire-b' "${f}"; then
  echo "mutant g-go-wire-b: marker absent — the mutation did not apply" >&2
  exit 1
fi
if [ "$(grep -cF 'MUTANT g-go-wire-b' "${f}")" != "1" ]; then
  echo "mutant g-go-wire-b: the mutation landed more than once — the report verb's withhold was disturbed" >&2
  exit 1
fi
# THE REPORT VERB MUST KEEP ITS EARLY RETURN. Its blocked branch is identically shaped and belongs to
# G-GO-wire-h/-i; mutating both would share this RED out between two findings.
if ! perl -0ne 'my $i = index($_, "rep.Envelope, outcome, depth"); exit(1) if $i < 0;
                exit(index($_, $ENV{WITHHOLD}, $i) >= 0 ? 0 : 1)' "${f}"; then
  echo "mutant g-go-wire-b: over-applied — the REPORT verb's withhold was also removed" >&2
  exit 1
fi
if ! grep -qF -- 'sw.event("screened"' "${f}"; then
  echo "mutant g-go-wire-b: the screened event was removed — wrong mutation" >&2
  exit 1
fi
echo "mutant applied: the ask verb announces the refusal and serves the answer anyway"
