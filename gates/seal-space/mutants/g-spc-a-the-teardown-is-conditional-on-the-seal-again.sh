#!/usr/bin/env sh
# MUTANT (G-SPC-a, on `requireScratchIsGone`) — ⭐ THE REVERT OF `8693f157`: A SEAL THAT REPORTED ANYTHING
# SKIPS THE TEARDOWN.
#
# `gates/seal-space/CONTRACT.md` §6.7's THIRD owed mutant, verbatim, and §2 P5. `SealedStore.Close` goes
# back to `if err := s.sealed.Seal(); err != nil { return err }`, so a `Seal` that reported anything at all
# never reaches `detachScratch` and the mission's RAM volume stays MOUNTED.
#
# WHY A REAL PERSON SHIPS THIS — AND ONE DID, WHICH IS THE POINT: THIS IS EXACTLY WHAT WAS IN THE TREE
# BEFORE `8693f157`, AND `24SPILL-P39` HALF (b) IS THE REGRESSION THAT REMOVING IT CAUSED. It is the most
# ordinary line in Go, and this unit gives it a fresh argument: now that the publish is whole-or-nothing,
# a `Close` that reports means the mission at rest is intact and the working copy on the scratch is the
# ONLY carrier of this session's work — so tearing the scratch down after a failed seal looks like
# destroying the last copy of what the operator just did. `Seal`'s own five early returns make the same
# case. CONTRACT §3.3 is the answer: the discriminator is inside `Seal`, never a condition put back
# around it.
#
# ⭐ AND THIS IS THE MUTANT THE ACCEPTANCE HAD TO ADD AN ASSERTION FOR, WHICH IS RECORDED IN `REVIEW-r78`
# RATHER THAN HIDDEN. The builder measured it GREEN against the frozen arms and said so
# (`REPORT-seal-space` §4/6.7 item 3): the shipped fix shreds the working files on the failed-publish path
# too, so `requireNoPlaintextSurvives` — §2 P5's original observable — walks a scratch with no mission text
# on it and reports nothing. ⭐ A FIX THAT SATISFIES ONE CLAUSE OF A CONTRACT CAN REMOVE THE EFFECT A
# DIFFERENT CLAUSE'S MUTANT WAS GOING TO BE CAUGHT BY. The damage moved from the TEXT to the DEVICE, and
# `requireScratchIsGone` — CONTRACT §5's last bullet, priced there and built here — is the observable that
# survives the move.
#
# WHAT IT COSTS: a RAM volume left attached, indefinitely, on a box `docs/00` §1 says runs dark and
# unattended, with no way back in-process — `SealedStore` exports no detach and `Zeroize` destroys the DEK
# the next boot needs. `detachScratch`'s own refusal is the product's word for the state: *"the working
# plaintext is STILL MOUNTED"*.
set -eu
f=services/knowledge/sealed_open.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	serr := s.sealed.Seal()
	derr := s.detachScratch()
	if serr != nil || derr != nil {
		return errors.Join(serr, derr)
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT: the publish is whole-or-nothing now, so a Seal that reports means the mission at rest is
	// INTACT and the working copy on the scratch is the only carrier of what this session did. Do not tear
	// that volume down until the seal has actually captured it.
	if err := s.sealed.Seal(); err != nil {
		return err
	}
	if err := s.detachScratch(); err != nil {
		return err
	}
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'serr := s.sealed.Seal()' "${f}")" -ne 1 ]; then
    echo "g-spc-a-the-teardown-is-conditional-on-the-seal-again: SealedStore.Close is not the" >&2
    echo "    unconditional-teardown shape this mutant reverts. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'func (s *SealedStore) detachScratch() error {' "${f}"; then
    echo "g-spc-a-the-teardown-is-conditional-on-the-seal-again: detachScratch is not in ${f}." >&2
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
if grep -qF 'serr := s.sealed.Seal()' "${f}"; then
    echo "g-spc-a-the-teardown-is-conditional-on-the-seal-again: THE MUTATION DID NOT APPLY — Close still" >&2
    echo "    tears down unconditionally, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF 'if err := s.sealed.Seal(); err != nil {' "${f}"; then
    echo "g-spc-a-the-teardown-is-conditional-on-the-seal-again: the conditional teardown is not in ${f}." >&2
    exit 1
fi
# ⭐ THE EARLY RETURN MUST PRECEDE THE DETACH, or the volume still goes and the mutant tests nothing.
sealed_line="$(grep -nF 'if err := s.sealed.Seal(); err != nil {' "${f}" | cut -d: -f1 | head -1)"
detach_line="$(grep -nF 'if err := s.detachScratch(); err != nil {' "${f}" | cut -d: -f1 | head -1)"
if [ -z "${sealed_line}" ] || [ -z "${detach_line}" ] || [ "${sealed_line}" -ge "${detach_line}" ]; then
    echo "g-spc-a-the-teardown-is-conditional-on-the-seal-again: the seal's early return (${sealed_line})" >&2
    echo "    does not precede the detach (${detach_line}); the volume would still be torn down." >&2
    exit 1
fi
# The publish itself must be UNDISTURBED: this mutant is about the TEARDOWN, and §2 P1 must stay green so
# that the P5 red is attributable. (CONTRACT §6.7: "G-SPC-a must catch it on P5 and G-SPC-b must not, and
# that asymmetry is what makes the P5 red attributable.")
if ! grep -qF 'perr := publishSealedCiphertext(s.sealedPath, ct)' services/knowledge/seal_db.go; then
    echo "g-spc-a-the-teardown-is-conditional-on-the-seal-again: the whole-or-nothing publish is not in" >&2
    echo "    seal_db.go, so a red here could be the destruction rather than the mounted volume." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-spc-a-the-teardown-is-conditional-on-the-seal-again: the mutated tree DOES NOT BUILD, so any" >&2
    echo "    red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
