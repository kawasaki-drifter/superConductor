#!/usr/bin/env sh
# MUTANT (G-RBK-a) — ⭐ THE WHOLE-IMAGE READING IS DROPPED AND THE SEAL GOES BACK TO CERTIFYING THE TABLE OF
# CONTENTS.
#
# This is `OPEN-FINDINGS` `24SPILL-P38` ITSELF, reconstructed: `parseCertify` keeps `24SPILL-P36`'s
# `SELECT type, name FROM sqlite_schema` + membership test and stops there. `sqlite_schema` lives on the
# schema pages — 1 page in 61 on a 250 KB mission, 1 in 2 470 on a 10 MB one — so the certification covers
# 0.04 % of the pages of the class it was written for, and `24SPILL-P36`'s own sentence is unchanged for the
# rest. ⭐ THE SEAL LAUNDERS CORRUPTION INTO AUTHENTICITY.
#
# WHY A REAL PERSON SHIPS THIS: it is what shipped, for two rounds, past a gate unit (`gates/seal-image`)
# whose own arms are GREEN over this payload — because `G-IMG-b`'s act is a forged `sqlite_schema` row and
# the fix's reading is a `sqlite_schema` read, so the arm and the fix agree on which page matters
# (`24GROUND-P4`'s shape). Nothing in `go vet`, nothing in review, and every attestation in the artefact is
# minted correctly.
#
# WHAT IT COSTS: `Store.Close` => `<nil>`, `certifySealedImage` => `<nil>`, and at the next boot the record
# half serves a SHORT audit trail (57 of 60 rows) while `VerifyRecord` refuses, and the corpus half will not
# open at all. The seal said clean twice about a mission the appliance can never read again.
#
# ⚠️ THE MEMBERSHIP READING IS LEFT EXACTLY WHERE IT IS. This mutant deletes the SECOND statement only, so a
# red here is `G-RBK-a`'s own property and not `24SPILL-P36`'s regressing underneath it.
set -eu
f=services/knowledge/seal_image.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	return certifyImageReadsOut(db)
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P38): the image parses and it declares every table this mission's content lives in.
	// That is what "is this a database this product can open?" means, and the seal answers it.
	return nil
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'return certifyImageReadsOut(db)' "${f}")" -ne 1 ]; then
    echo "g-rbk-a-the-seal-certifies-the-table-of-contents-again: the whole-image reading is not called in" >&2
    echo "    ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'if derr := certifyImageDeclaresTheMission(db); derr != nil {' "${f}"; then
    echo "g-rbk-a-the-seal-certifies-the-table-of-contents-again: 24SPILL-P36's membership reading is not" >&2
    echo "    where this mutant expects it, so a red could be that regressing instead of this." >&2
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
if grep -qF 'return certifyImageReadsOut(db)' "${f}"; then
    echo "g-rbk-a-the-seal-certifies-the-table-of-contents-again: THE MUTATION DID NOT APPLY — the" >&2
    echo "    whole-image reading is still called, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
# ⭐ AND THE OTHER READING MUST STILL BE THERE. A mutant that took both would red G-RBK-b as well and the
# red would no longer be evidence about the DOMAIN of the certification (CONTRACT §2 P3).
if ! grep -qF 'if derr := certifyImageDeclaresTheMission(db); derr != nil {' "${f}"; then
    echo "g-rbk-a-the-seal-certifies-the-table-of-contents-again: the membership reading was disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rbk-a-the-seal-certifies-the-table-of-contents-again: the mutated tree DOES NOT BUILD, so any" >&2
    echo "    red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
