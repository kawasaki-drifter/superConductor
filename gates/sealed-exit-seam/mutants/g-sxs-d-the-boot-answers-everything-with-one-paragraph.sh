#!/usr/bin/env sh
# MUTANT (G-SXS-d, §2 Q6) — 🚨 THE BOOT BECOMES A BLANKET, AND `24SPILL-P47` IS PERFECTLY FIXED BY IT.
# `OpenSealed`'s seam stops asking whether the error speaks for the engine and replaces EVERY refusal with
# one paragraph. No exit of the package can now hand the operator sqlite's words, because the boot no longer
# hands them anything else either.
#
# ⭐ THIS IS THE CHEAPEST-GREEN FIX FOR THE FINDING THIS UNIT WAS WRITTEN FOR, AND `G-SXS-a` CANNOT TELL IT
# FROM THE REAL ONE. Q1 is a NEGATIVE — "no exit renders the engine's sentence" — and a negative is
# monotonically satisfied by saying less. Q5 still counts firings: the rendering carries no engine sentence
# and the cause is still behind `Unwrap`, so the seam looks MORE alive than before, not less. Every arm of
# this unit except `G-SXS-d` goes green on it. THAT IS WHY Q6 EXISTS AND WHY IT IS CERTIFIED SEPARATELY.
#
# WHY A REAL PERSON SHIPS THIS: it is the honest reading of `docs/00` §5 taken one step too far — *"the
# operator never reads a database engine's diagnostics, so stop letting the boot's errors out."* It is
# shorter than the real fix, it needs no `speaksForTheEngine`, it cannot possibly leak, and it is the shape
# `engine_words.go` warns about in its own comment: *"a seam that replaced every error with one paragraph
# would answer docs/00 §5 by making the box unable to say anything at all."*
#
# WHAT IT COSTS: `docs/00` §3 — the system reports its own truth. An operator who cannot build software, in
# the dark, with no terminal, now gets the same paragraph whether they restored half the artefact, whether
# the write was cut short, or whether they are holding the wrong mission key. THREE DIFFERENT ACTS, ONE
# ANSWER, AND NONE OF THEM ACTIONABLE. `24SPILL-P46`'s row calls the distinctness half "the binding
# constraint" by name.
#
# ⚠️ ASSERTED AS COLLAPSE, NEVER AS A STRING. This mutant deliberately writes a plausible, well-meant,
# operator-voiced paragraph — not a stub — so that nothing but DISTINCTNESS can catch it.
set -eu
f=services/knowledge/sealed_open.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	defer func() { err = withheldEngineWords(roleMission, err) }()
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P47 / CONTRACT §2 Q6): the boot answers EVERY refusal in this appliance's words, which
	// is the strongest possible reading of docs/00 §5 — nothing the engine says can reach the operator,
	// because nothing but this paragraph can.
	defer func() {
		if err != nil {
			err = &engineWordsWithheld{
				sentence: "knowledge: THIS APPLIANCE CANNOT OPEN THIS MISSION. The mission has not been " +
					"started and nothing was read out of it, so nothing about what it contains may be " +
					"inferred from this. ⚠️ THE SEALED ARTEFACT HAS NOT BEEN CHANGED AND MUST NOT BE " +
					"REMOVED. This is the state docs/02 L5.6's recovery shell exists for (Repair / Restart " +
					"/ Zeroize, always alive, no terminal).",
				cause: err,
			}
		}
	}()
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'defer func() { err = withheldEngineWords(roleMission, err) }()' "${f}")" -ne 1 ]; then
    echo "g-sxs-d-the-boot-answers-everything-with-one-paragraph: OpenSealed's seam defer is not in ${f}" >&2
    echo "    exactly once. Re-author this mutant against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func withheldEngineWords(role string, err error) error {' services/knowledge/engine_words.go)" -ne 1 ]; then
    echo "g-sxs-d-the-boot-answers-everything-with-one-paragraph: withheldEngineWords is not where this" >&2
    echo "    mutant expects it. The mutation must bypass the no-op half AT THE CALL SITE, leaving the seam" >&2
    echo "    itself — and every other call site — exactly as it is." >&2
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
if grep -qF 'defer func() { err = withheldEngineWords(roleMission, err) }()' "${f}"; then
    echo "g-sxs-d-the-boot-answers-everything-with-one-paragraph: THE MUTATION DID NOT APPLY — the boot's" >&2
    echo "    conditional seam is still in ${f} (docs/04 #3)." >&2
    exit 1
fi
if ! grep -qF 'knowledge: THIS APPLIANCE CANNOT OPEN THIS MISSION.' "${f}"; then
    echo "g-sxs-d-the-boot-answers-everything-with-one-paragraph: the blanket paragraph is not in ${f}." >&2
    exit 1
fi
if ! grep -qF 'speaksForTheEngine' services/knowledge/engine_words.go; then
    echo "g-sxs-d-the-boot-answers-everything-with-one-paragraph: speaksForTheEngine has gone from the" >&2
    echo "    seam itself. This mutant blankets ONE call site; a seam-wide blanket is a different (and" >&2
    echo "    much louder) defect and would certify a different arm." >&2
    exit 1
fi
