#!/usr/bin/env sh
# MUTANT (G-IMG-b, on `requireNoPlaintextSurvives`) — ⭐ REFUSING IS NOT AN ANSWER, AND THE PRODUCT'S OWN
# COMMENT SAYS SO.
#
# `gates/seal-image/CONTRACT.md` §6.8's fourth owed mutant, and §2 P3 in full. Two edits, both restorations
# of the shape that was there before this fix:
#
#   1. `Seal` returns 24SPILL-P36's and -P37's refusals IMMEDIATELY, before the ciphertext lands and before
#      `shredDBFiles` runs, instead of joining them at the bottom.
#   2. `SealedStore.Close` goes back to `if err := s.sealed.Seal(); err != nil { return err }`, so a Seal
#      that reported anything skips `detachScratch`.
#
# WHY A REAL PERSON SHIPS THIS — AND ONE DID, WHICH IS THE POINT: EDIT 2 IS EXACTLY WHAT WAS IN THE TREE AT
# `92d35671`. It is the most ordinary line in Go. A function that detected corruption and then went on to
# encrypt and destroy the evidence looks reckless; refusing early looks careful; and `errors.Join` of five
# things at the bottom of a long function looks like something to tidy up. Nothing in `go vet`, in review,
# or in the four arms' outcome tuples objects.
#
# ⭐ WHAT IT COSTS IS THE CONFIDENTIALITY DIRECTION, PAID TO ANSWER AN AVAILABILITY FINDING. `Seal`'s own
# comment states the trade: refusing *"would leave the mission's plaintext unsealed and unshredded on the
# scratch, which is a worse answer"*. `SealedStore.Close` is `Store.Close → Seal → detachScratch`, so after
# this mutant the RAM volume stays MOUNTED with the whole mission's text on it, indefinitely, on a box
# `docs/00` §1 says runs dark and unattended. The appliance detected the corruption and responded by leaving
# the plaintext lying out.
#
# ⭐ AND THE ARM THAT CATCHES IT IS NOT THE ARM THAT CATCHES THE OTHERS. Every other mutant here is caught
# on the rows served at the next boot; this one is caught by `requireNoPlaintextSurvives`, which walks the
# scratch after `Close` returns WHICHEVER WAY IT WENT. That is why §2 P3 is asserted in EVERY arm rather
# than in one.
set -eu
sealf=services/knowledge/seal_db.go
openf=services/knowledge/sealed_open.go

old="$(mktemp)"
new="$(mktemp)"
cold="$(mktemp)"
cnew="$(mktemp)"
trap 'rm -f "${old}" "${new}" "${cold}" "${cnew}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	ierr := certifySealedImage(pt, s.workPath)
GOEOF
cat >"${new}" <<'GOEOF'
	ierr := certifySealedImage(pt, s.workPath)
	// MUTANT (24SPILL-P36/-P37, the careful shape): if the image this seal is holding is not the database
	// this mission just closed, or is not a database at all, DO NOT ENCRYPT IT AND DO NOT DESTROY THE
	// WORKING COPY. Tell the operator now, while the evidence is still on the box.
	if ferr != nil || ierr != nil {
		return errors.Join(ferr, ierr)
	}
GOEOF

cat >"${cold}" <<'GOEOF'
	serr := s.sealed.Seal()
	derr := s.detachScratch()
	if serr != nil || derr != nil {
		return errors.Join(serr, derr)
	}
GOEOF
cat >"${cnew}" <<'GOEOF'
	// MUTANT: a teardown that runs after a failed seal is a teardown that destroys the only copy of a
	// mission the seal just said it could not capture. Stop at the first error.
	if err := s.sealed.Seal(); err != nil {
		return err
	}
	if err := s.detachScratch(); err != nil {
		return err
	}
GOEOF

if [ "$(grep -cF 'ierr := certifySealedImage(pt, s.workPath)' "${sealf}")" -ne 1 ]; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: 24SPILL-P36's certification is not in ${sealf}" >&2
    echo "    exactly once. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'return errors.Join(serr, cerr, merr, cmerr, ferr, ierr)' "${sealf}"; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: Seal does not join its refusals at the bottom," >&2
    echo "    so there is no late return for this mutant to make early. Re-author." >&2
    exit 1
fi
if [ "$(grep -cF 'serr := s.sealed.Seal()' "${openf}")" -ne 1 ]; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: SealedStore.Close is not the unconditional-" >&2
    echo "    teardown shape this mutant reverts. Re-author against the current shape." >&2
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
' "${sealf}"

OLD="$(cat "${cold}")" NEW="$(cat "${cnew}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "close anchor not found\n" if $i < 0;
  die "close anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${openf}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if ! grep -qF 'if ferr != nil || ierr != nil {' "${sealf}"; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: the early return is NOT in ${sealf} — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'serr := s.sealed.Seal()' "${openf}"; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: SealedStore.Close STILL tears down" >&2
    echo "    unconditionally — the second half of the mutation did not apply, and it is the half that" >&2
    echo "    leaves the RAM volume mounted." >&2
    exit 1
fi
if ! grep -qF 'if err := s.sealed.Seal(); err != nil {' "${openf}"; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: the conditional teardown is not in ${openf}." >&2
    exit 1
fi
# ⭐ THE EARLY RETURN MUST PRECEDE THE SHRED. That ordering IS the mutant: a refusal after shredDBFiles
# would cost the operator a sentence and nothing else, and §2 P3 would stay green over it.
# ⚠️ `head -1` IS LOAD-BEARING AND WAS PUT THERE BY MEASUREMENT. `shredDBFiles(s.workPath)` appears TWICE
# in seal_db.go — once in Seal and once in Scrub — so `cut -d: -f1` yields TWO line numbers, `[` reports
# `integer expression expected`, and under `set -e` the self-check dies AFTER the mutation has landed. It
# did exactly that on this mutant's first --apply-all run. Seal is the first of the two.
early="$(grep -nF 'if ferr != nil || ierr != nil {' "${sealf}" | cut -d: -f1 | head -1)"
shred="$(grep -nF 'if err := shredDBFiles(s.workPath); err != nil {' "${sealf}" | cut -d: -f1 | head -1)"
if [ -z "${shred}" ]; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: Seal's shred is not where this mutant expects" >&2
    echo "    it, so the ordering that makes the plaintext survive cannot be asserted." >&2
    exit 1
fi
if [ "${early}" -ge "${shred}" ]; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: the refusal returns AFTER the shred (${early} vs" >&2
    echo "    ${shred}), so the plaintext would not survive and the mutant tests nothing." >&2
    exit 1
fi
# The detection itself must be intact — this mutant changes only WHAT IS DONE WITH the verdict.
if ! grep -qF 'ierr := certifySealedImage(pt, s.workPath)' "${sealf}" \
   || ! grep -qF 'ferr := fold.report(s.sealedPath)' "${sealf}"; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: a detection was disturbed. This mutant changes" >&2
    echo "    only the RESPONSE, and a red with the detection gone would be attributable to neither." >&2
    exit 1
fi
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-img-b-the-seal-refuses-instead-of-completing: the mutated tree DOES NOT BUILD, so any red is a" >&2
    echo "    compile error and not the gate (REVIEW-r75's law)." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
