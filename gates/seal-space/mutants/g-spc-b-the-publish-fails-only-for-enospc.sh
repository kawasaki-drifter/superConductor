#!/usr/bin/env sh
# MUTANT (G-SPC-b) — ⭐ THE DISCRIMINATOR WRITTEN AS AN ERROR CLASS INSTEAD OF "THE WRITE DID NOT HAPPEN".
#
# `gates/seal-space/CONTRACT.md` §6.7's FIRST owed mutant — *"the fix's discriminator written as
# `errors.Is(err, syscall.ENOSPC)` instead of 'the write did not happen'. This is the one that matters, it
# is the shape a competent builder writes first"* — and §5's fourth bullet, which predicted it by name:
# *"if the fix is written against `syscall.ENOSPC` rather than against 'the write did not happen', it will
# pass this unit and fail in the field."*
#
# ⚠️ THE CONTRACT NAMED THE WRONG ARM AND THE ACCEPTANCE FIXED IT. §6.7 says *"`G-SPC-a` must catch it
# (drive it with the immutable artefact `G-SPC-b` already uses, which is EPERM)"* — two arms in one
# sentence, and `G-SPC-a` does not own the immutable artefact. The guard is `G-SPC-b`, whose whole failing
# write IS EPERM, and it catches it. Recorded in `REVIEW-r78`; the property is not words.
#
# ⚠️ AND IT IS NOT THE SHAPE THE BUILDER PROBED. `REPORT-seal-space` §4/6.7 item 1 read this mutant as a
# free-space PREDICTION taken before `os.WriteFile` and measured, correctly, that no arm here can red it —
# both of this unit's failure modes are ones a statfs predicts right. That is a true and separate finding
# and it stands. This is the contract's LITERAL reading: the publish is left whole-or-nothing and it is the
# VERDICT that is filtered by error class.
#
# WHY A REAL PERSON SHIPS THIS. `24SPILL-P39` is a finding about a FULL VOLUME. Every sentence in the row,
# in the contract and in the fix's own comment says "no space left on device". Narrowing the report to the
# condition the finding was raised about looks like precision, and it removes a whole class of shutdown
# noise: a rename that lost a race with a concurrent boot, a directory that vanished, a transient EIO — an
# appliance that exits 3 and prints a wall of text over any of those is the false-accusation half of
# `24SPILL-P40` arriving on the other volume, which is a live MED finding in this same unit.
#
# ⭐ WHAT IT COSTS IS EVERY FAILING WRITE THAT IS NOT ENOSPC — AND THE MISSION IS NOT DESTROYED, WHICH IS
# WHY ONLY THE DELIVERY ARM CAN SEE IT. The publish is still whole-or-nothing, so the previous seal is
# intact and `G-SPC-a`'s P1 holds. What is lost is the operator being told: an immutable artefact, a
# read-only remount, a full quota, a disk with a bad block — the seal does not happen, `Close()` returns
# `<nil>`, and the box exits 0 saying nothing. `docs/00` §3, *"The system reports its own truth"*, and it is
# `24SPILL-P39`'s own silence restored through a two-line filter.
set -eu
f=services/knowledge/seal_db.go

iold="$(mktemp)"
inew="$(mktemp)"
old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${iold}" "${inew}" "${old}" "${new}"' EXIT INT TERM

# (A) the import the class check needs.
cat >"${iold}" <<'GOEOF'
	"os"
	"path/filepath"
GOEOF
cat >"${inew}" <<'GOEOF'
	"os"
	"path/filepath"
	"syscall"
GOEOF

# (B) the filter itself, on the value the whole shutdown verdict is taken from.
cat >"${old}" <<'GOEOF'
	perr := publishSealedCiphertext(s.sealedPath, ct)
	if perr != nil {
GOEOF
cat >"${new}" <<'GOEOF'
	perr := publishSealedCiphertext(s.sealedPath, ct)
	// MUTANT: 24SPILL-P39 is a finding about a volume with no room left. Report THAT, and do not turn every
	// transient publish hiccup — a lost rename race, a vanished directory, a momentary EIO — into a wall of
	// text and a non-zero exit at a shutdown that has otherwise gone fine.
	if perr != nil && !errors.Is(perr, syscall.ENOSPC) {
		perr = nil
	}
	if perr != nil {
GOEOF

# --- Verify the anchors are the CODE this mutant is about ---------------------------------------------
if [ "$(grep -cF 'perr := publishSealedCiphertext(s.sealedPath, ct)' "${f}")" -ne 1 ]; then
    echo "g-spc-b-the-publish-fails-only-for-enospc: Seal does not take its publish verdict in one place in" >&2
    echo "    ${f}. Re-author against the current shape." >&2
    exit 1
fi
if grep -qF '"syscall"' "${f}"; then
    echo "g-spc-b-the-publish-fails-only-for-enospc: ${f} already imports syscall, so edit (A) would" >&2
    echo "    duplicate it. Re-author." >&2
    exit 1
fi
if ! grep -qF 'return errors.Join(perr, serr, ierr)' "${f}"; then
    echo "g-spc-b-the-publish-fails-only-for-enospc: Seal no longer reports the publish failure through" >&2
    echo "    perr, so filtering perr would not suppress the verdict. Re-author." >&2
    exit 1
fi

apply() {
    OLD="$(cat "$1")" NEW="$(cat "$2")" perl -0e '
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
    ' "$3"
}
apply "${iold}" "${inew}" "${f}"
apply "${old}" "${new}" "${f}"

# --- Verify against CODE, both halves -----------------------------------------------------------------
if ! grep -qF '"syscall"' "${f}"; then
    echo "g-spc-b-the-publish-fails-only-for-enospc: edit (A) DID NOT APPLY — syscall is not imported." >&2
    exit 1
fi
if ! grep -qF 'if perr != nil && !errors.Is(perr, syscall.ENOSPC) {' "${f}"; then
    echo "g-spc-b-the-publish-fails-only-for-enospc: edit (B) DID NOT APPLY — the class filter is not in" >&2
    echo "    ${f}, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
# ⭐ THE PUBLISH ITSELF MUST BE UNTOUCHED. This mutant changes only what is DONE WITH the verdict; a red
# with the whole-or-nothing publish disturbed would be attributable to neither.
if ! grep -qF 'if err := os.Rename(tmpName, sealedPath); err != nil {' "${f}" \
   || ! grep -qF 'tmp, err := os.CreateTemp(dir, filepath.Base(sealedPath)+".tmp-*")' "${f}"; then
    echo "g-spc-b-the-publish-fails-only-for-enospc: the whole-or-nothing publish was disturbed. This" >&2
    echo "    mutant leaves the mission SAFE and removes only the REPORT." >&2
    exit 1
fi
# And the filter must sit ABOVE the wrapping, or it suppresses nothing.
filt="$(grep -nF 'if perr != nil && !errors.Is(perr, syscall.ENOSPC) {' "${f}" | cut -d: -f1 | head -1)"
join="$(grep -nF 'return errors.Join(perr, serr, ierr)' "${f}" | cut -d: -f1 | head -1)"
if [ -z "${filt}" ] || [ -z "${join}" ] || [ "${filt}" -ge "${join}" ]; then
    echo "g-spc-b-the-publish-fails-only-for-enospc: the filter (${filt}) does not precede the joined" >&2
    echo "    return (${join}), so it suppresses nothing and the mutant tests nothing." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-spc-b-the-publish-fails-only-for-enospc: the mutated tree DOES NOT BUILD, so any red is a" >&2
    echo "    compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
