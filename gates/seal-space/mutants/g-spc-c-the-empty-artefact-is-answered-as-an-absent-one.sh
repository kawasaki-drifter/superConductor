#!/usr/bin/env sh
# MUTANT (G-SPC-c) — ⭐ THE PRESENT-AND-DESTROYED STORE IS ROUTED INTO THE ABSENT BRANCH.
#
# `gates/seal-space/CONTRACT.md` §6.7's FIFTH owed mutant, verbatim, and the widening §3.7 forbids BY NAME:
# *"P3 must not be paid for with `gates/seal-absence`'s seam … an ADDITION, never a widening of the absent
# branch to swallow it."* `OpenSealedDB`'s unreadable arm returns `absentStoreRefusal(sealedPath)` instead
# of `unreadableStoreRefusal(...)`.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS THE CHEAPEST GREEN. §2 P3's observable is *"it names the
# second artefact"*, and `absentStoreRefusal` already names it — with WHAT THIS MEANS and a RECOVERY,
# written and reviewed, one artefact over, under `24SPILL-P24`. Reaching a standard by reusing the answer
# that sets it is not laziness; it is the ordinary reading of *"diagnosed at least as well as an absent
# one"*. Nothing in `go vet`, in review, or in the commitment-naming assertion objects, and it deletes a
# whole refusal function.
#
# ⭐ AND THE BUILDER MEASURED THE ARM GREEN OVER IT AND SAID SO — `REPORT-seal-space` §4/6.7 item 5. The
# acceptance added the differential this mutant needs (`REVIEW-r78`, recorded there): whatever the two
# refusals say, two DIFFERENT states of the pair must not be answered by one identical string. No wording
# is frozen and no sentence is prescribed; the arm still takes its standard from the product's own answer
# in the same run.
#
# WHAT IT COSTS: `24SPILL-P24`'s conflation from the other side. The box tells the operator their mission
# was REMOVED when it is present and destroyed, hands them a RECOVERY written for an absence, and the
# distinction `seal_db.go`'s own comment makes — *"an artefact that demonstrably exists and cannot be read
# is never an absence"* — stops being made in the one direction it was added for. The state
# `24SPILL-P39` manufactures is exactly this one: a full volume leaves 0 bytes at that path.
set -eu
f=services/knowledge/seal_db.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
			return nil, unreadableStoreRefusal(sealedPath, key, int64(len(ct)), derr)
GOEOF
cat >"${new}" <<'GOEOF'
			// MUTANT: a store that will not open is a mission the operator cannot get at, and
			// absentStoreRefusal is already the reviewed answer for that — it names the commitment beside
			// it, says WHAT THIS MEANS and gives a RECOVERY. One answer, not two.
			return nil, absentStoreRefusal(sealedPath)
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'return nil, unreadableStoreRefusal(sealedPath, key, int64(len(ct)), derr)' "${f}")" -ne 1 ]; then
    echo "g-spc-c-the-empty-artefact-is-answered-as-an-absent-one: the present-and-unreadable refusal is" >&2
    echo "    not called in ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'return nil, absentStoreRefusal(sealedPath)' "${f}")" -ne 1 ]; then
    echo "g-spc-c-the-empty-artefact-is-answered-as-an-absent-one: the ABSENT branch's refusal is not" >&2
    echo "    called in ${f} exactly once, so the count check below cannot tell the widening from it." >&2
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
if grep -qF 'return nil, unreadableStoreRefusal(sealedPath, key, int64(len(ct)), derr)' "${f}"; then
    echo "g-spc-c-the-empty-artefact-is-answered-as-an-absent-one: THE MUTATION DID NOT APPLY — the" >&2
    echo "    unreadable refusal is still wired, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
# ⚠️ COUNT, DO NOT MATCH (H-r10-1's COUNT COLLISION class): absentStoreRefusal was ALREADY called once on
# the genuinely-absent branch, so a bare grep would have reported success over an unapplied mutation.
if [ "$(grep -cF 'return nil, absentStoreRefusal(sealedPath)' "${f}")" -ne 2 ]; then
    echo "g-spc-c-the-empty-artefact-is-answered-as-an-absent-one: the widening did not land — the absent" >&2
    echo "    refusal is called $(grep -cF 'return nil, absentStoreRefusal(sealedPath)' "${f}") time(s), not 2." >&2
    exit 1
fi
# ⭐ THE GENUINELY-ABSENT BRANCH MUST BE UNTOUCHED. gates/seal-absence's frozen seam (24SPILL-P24) is what
# this arm's STANDARD is taken from in the same run: if this mutant broke it, the red would be the standard
# collapsing rather than the widening.
if ! grep -qF 'sealedBefore, cerr := missionWasSealedHere(sealedPath, key)' "${f}"; then
    echo "g-spc-c-the-empty-artefact-is-answered-as-an-absent-one: the absent branch's own evidence check" >&2
    echo "    was disturbed. This mutant changes only the PRESENT-and-unreadable arm." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-spc-c-the-empty-artefact-is-answered-as-an-absent-one: the mutated tree DOES NOT BUILD, so any" >&2
    echo "    red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
