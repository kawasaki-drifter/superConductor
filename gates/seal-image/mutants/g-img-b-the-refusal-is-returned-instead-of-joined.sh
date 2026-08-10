#!/usr/bin/env sh
# MUTANT (G-IMG-b) — 🚨 THE SEAL REFUSES BEFORE IT PUBLISHES. ⭐ A SEAL THAT REFUSES BEFORE IT SHREDS HAS
# ANSWERED AN AVAILABILITY FINDING BY OPENING A CONFIDENTIALITY ONE.
#
# `gates/seal-readback/CONTRACT.md` §3.4 and §6.7's fifth owed mutant; `gates/seal-image` §2 P3. `Seal`
# returns the certification's refusal at the moment it is computed instead of joining it at the bottom —
# so the ciphertext is never written, the plaintext is never shredded, and the commitment is never
# published.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS THE MOST INVITED EDIT IN THIS FILE: *"do not encrypt an image
# we have just refused to certify"* is the obvious reading of a check, it is three lines, and every
# certification anybody has ever written works that way. `seal_db.go`'s own comment says the fix is one line
# away from it at all times. It looks like fail-closed discipline.
#
# ⭐ AND WHAT IT ACTUALLY DOES IS LEAVE THE MISSION'S PLAINTEXT ON THE SCRATCH AND THE PREVIOUS ARTEFACT
# STANDING IN THE FIELD, which is why the refusal is joined AFTER the mission has been made safe. Every
# failure `Seal` reports is a thing the operator must be told at the time, and every one of them is reported
# after the ciphertext has landed, the plaintext has been shredded and the commitment has been published.
#
# ⚠️ MEASURED, AND THE MEASUREMENT CORRECTED THE CONTRACT THAT OWED THIS MUTANT. `gates/seal-readback`
# §6.7 predicted *"`G-RBK-d` must fail as VACUOUS"*: it does NOT — the seal's own refusal is a non-empty
# operator-facing sentence, so `seen > 0` and the arm passes. THE WHOLE OF `gates/seal-readback` STAYS GREEN
# UNDER THIS MUTATION (all four arms, measured at r80). What reds is `gates/seal-image`: `G-IMG-b` on the
# property, and `G-IMG-d`'s positive control alongside it, because a seal that never publishes leaves the
# next boot opening the PREVIOUS artefact. Recorded in `REVIEW-seal-readback-accept.md` §4.
set -eu
f=services/knowledge/seal_db.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	ierr := certifySealedImage(pt, s.workPath)
GOEOF
cat >"${new}" <<'GOEOF'
	ierr := certifySealedImage(pt, s.workPath)
	// MUTANT (gates/seal-image §2 P3, gates/seal-readback §3.4): an image this appliance has just refused
	// to certify is not an image it should encrypt and publish as this mission's artefact at rest.
	if ierr != nil {
		return ierr
	}
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'ierr := certifySealedImage(pt, s.workPath)' "${f}")" -ne 1 ]; then
    echo "g-img-b-the-refusal-is-returned-instead-of-joined: the certification is not called in ${f}" >&2
    echo "    exactly once. Re-author against the current shape." >&2
    exit 1
fi
# ⭐ AND THE JOIN THIS MUTANT DEFEATS MUST BE THERE TO DEFEAT. If ierr stopped being joined at the bottom,
# a red would be that absence and not this early return.
if ! grep -qF 'return errors.Join(serr, cerr, merr, cmerr, ferr, ierr)' "${f}"; then
    echo "g-img-b-the-refusal-is-returned-instead-of-joined: Seal's frozen join order is not where this" >&2
    echo "    mutant expects it (gates/seal-readback §3.4). Re-author against the current shape." >&2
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
if ! grep -qF 'if ierr != nil {' "${f}"; then
    echo "g-img-b-the-refusal-is-returned-instead-of-joined: THE MUTATION DID NOT APPLY — the early return" >&2
    echo "    is not in ${f} (docs/04 #3)." >&2
    exit 1
fi
# ⚠️ COUNT, DO NOT MATCH: the early return's own `return ierr` must be the ONLY new exit. A second one
# would mean this landed somewhere it was not aimed.
if [ "$(grep -cF 'return ierr' "${f}")" -ne 1 ]; then
    echo "g-img-b-the-refusal-is-returned-instead-of-joined: the early return appears" >&2
    echo "    $(grep -cF 'return ierr' "${f}") time(s), not 1." >&2
    exit 1
fi
# ⭐ EVERYTHING BELOW THE EARLY RETURN IS UNTOUCHED, and that is what makes the red about the ORDER. The
# certification still runs, still on the BYTES, and its refusal is still composed at the bottom for every
# path that reaches it — only the path changed.
if ! grep -qF 'return errors.Join(serr, cerr, merr, cmerr, ferr, ierr)' "${f}"; then
    echo "g-img-b-the-refusal-is-returned-instead-of-joined: over-applied — the join at the bottom was" >&2
    echo "    disturbed, so a red would be its absence and not the early return." >&2
    exit 1
fi
if ! grep -qF 'cerr := publishSealCommitment(s.sealedPath, s.key, next)' "${f}"; then
    echo "g-img-b-the-refusal-is-returned-instead-of-joined: over-applied — the commitment publish was" >&2
    echo "    disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-img-b-the-refusal-is-returned-instead-of-joined: the mutated tree DOES NOT BUILD, so any red" >&2
    echo "    is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
