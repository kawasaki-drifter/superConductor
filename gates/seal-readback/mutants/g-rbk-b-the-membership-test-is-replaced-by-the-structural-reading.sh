#!/usr/bin/env sh
# MUTANT (G-RBK-b) — ⭐ THE SWAP. The whole-image reading REPLACES `24SPILL-P36`'s membership test instead of
# being ADDED to it.
#
# `gates/seal-readback/CONTRACT.md` §2 P3 and `24SPILL-P38` (P-b), by name: *"a fix that swaps one statement
# for another closes this row and reopens something."* `parseCertify` keeps `certifyImageReadsOut` and drops
# `certifyImageDeclaresTheMission`.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS THE CHEAPEST GREEN FOR `G-RBK-a`: `PRAGMA quick_check` is a
# STRICTLY STRONGER-LOOKING question than `SELECT type, name FROM sqlite_schema`. It walks every page, it
# validates the schema pages on the way past, and it subsumes the parse. Deleting a narrow check that a
# broader one appears to contain is the ordinary reading of this diff, it removes a function and a package
# variable, and it makes the seal measurably faster on the honest path.
#
# 🚨 AND IT IS WRONG BECAUSE THE DETECTORS DO NOT NEST — measured, not reasoned (prover pass 106; the
# builder's dry pass; and the gate's own fixture, which asks `quick_check` over the planted image before it
# grades anything). ⭐ `DROP TABLE record` LEAVES A DATABASE `quick_check` ANSWERS `"ok"` OVER: a database
# with the appliance's audit trail deleted is a perfectly valid database. The membership test is the only
# statement in the product that sees it at the seal.
#
# WHAT IT COSTS: `24SPILL-P36`'s other half, silently. The seal reports the shutdown CLEAN over an image with
# `record` gone, `24SPILL-P25`'s custody refuses the next boot, and the operator holds an authentic artefact
# that will not open with nothing said at the time about what happened to it.
set -eu
f=services/knowledge/seal_image.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if derr := certifyImageDeclaresTheMission(db); derr != nil {
		return derr
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P38 (P-b)): quick_check walks every page of the image, including the schema pages,
	// so it subsumes the sqlite_schema read below — one statement, over the whole file, instead of two.
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'if derr := certifyImageDeclaresTheMission(db); derr != nil {' "${f}")" -ne 1 ]; then
    echo "g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading: 24SPILL-P36's membership" >&2
    echo "    reading is not called in ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'return certifyImageReadsOut(db)' "${f}"; then
    echo "g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading: the whole-image reading is not" >&2
    echo "    wired, so this would be a DELETION of both readings rather than a SWAP." >&2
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
if grep -qF 'if derr := certifyImageDeclaresTheMission(db); derr != nil {' "${f}"; then
    echo "g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading: THE MUTATION DID NOT APPLY —" >&2
    echo "    the membership reading is still called, and an unapplied mutant reporting success is" >&2
    echo "    docs/04 #3." >&2
    exit 1
fi
# ⭐ THIS IS A SWAP AND NOT A DELETION. The whole-image reading must still be the statement the seal makes,
# or a red here would be G-RBK-a's property arriving under G-RBK-b's name.
if ! grep -qF 'return certifyImageReadsOut(db)' "${f}"; then
    echo "g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading: the whole-image reading is no" >&2
    echo "    longer wired either, so this is a deletion of both and not the swap it claims to be." >&2
    exit 1
fi
if ! grep -qF 'PRAGMA quick_check' "${f}"; then
    echo "g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading: the structural statement is" >&2
    echo "    gone from ${f}." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading: the mutated tree DOES NOT" >&2
    echo "    BUILD, so any red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
