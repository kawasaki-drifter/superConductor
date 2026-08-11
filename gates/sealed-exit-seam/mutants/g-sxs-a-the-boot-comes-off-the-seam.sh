#!/usr/bin/env sh
# MUTANT (G-SXS-a) — 🚨 THE BOOT COMES OFF THE SEAM. `knowledge.OpenSealed` — THE EXIT EVERY FIELD BOX TAKES
# ON EVERY START — loses its one line, and hands the operator `database disk image is malformed (11)` again.
#
# THIS IS `24SPILL-P47` ITSELF, PUT BACK. It is not a hypothetical: it is the measured state of this tree at
# `18d30852`, four of thirteen damageable leaf pages, no adversary and no key, composed at
# `corpus_index.go:342` (`fts5Rebuild`) through `checkSealedMission`. `docs/00` §5, verbatim: "no terminal,
# ever. Not in the recovery UI, NOT IN AN ERROR MESSAGE, not as a stack trace leaking through a failure path."
#
# WHY A REAL PERSON SHIPS THIS: the defer is one line with twenty-five lines of comment above it and no
# caller inside the function. It reads as belt-and-braces over `unopenableSealedMission`, which already
# answers the boot that cannot open in this appliance's own words — so the boot LOOKS seamed. Two other exits
# in the same package keep their seam, so a census over `withheldEngineWords`'s call sites still finds seven
# of them; `gates/engine-words-seam` stays green in full (it REFLECTS over `*knowledge.Store` and
# `OpenSealed` is a package-level function, which is exactly why `24SPILL-P47` had to be filed separately).
#
# ⚠️ AND IT LEAVES THE NAMED RETURNS IN PLACE, so the diff is one deleted line and reviews as a cleanup.
# `(ss *SealedStore, err error)` compiles perfectly with nothing referring to them.
#
# WHAT IT COSTS: the appliance `docs/00` §1 puts in the dark and unattended answers its operator's only
# question — "why will it not start?" — with a database engine's error code and an absolute host path.
set -eu
f=services/knowledge/sealed_open.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	defer func() { err = withheldEngineWords(roleMission, err) }()

	key, err := missionKeyFromRaw(dek)
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P47 / CONTRACT §2 Q1): the boot's seam is gone. unopenableSealedMission still answers
	// the mission that cannot be opened at all, so this reads as a redundant line removed.
	key, err := missionKeyFromRaw(dek)
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'defer func() { err = withheldEngineWords(roleMission, err) }()' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-boot-comes-off-the-seam: OpenSealed's seam defer is not in ${f} exactly once." >&2
    echo "    Re-author this mutant against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int) (ss *SealedStore, err error) {' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-boot-comes-off-the-seam: OpenSealed's named-return signature is not where this mutant" >&2
    echo "    expects it, so the claim that only the seam line is removed cannot be made." >&2
    exit 1
fi
if [ "$(grep -cF '		err = withheldEngineWords(roleMission, err)' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-boot-comes-off-the-seam: ReopenCorpus's own seam is not in ${f} exactly once, so this" >&2
    echo "    mutant cannot claim to leave the OTHER exit of this file seamed." >&2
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
    echo "g-sxs-a-the-boot-comes-off-the-seam: THE MUTATION DID NOT APPLY — the boot's seam defer is still" >&2
    echo "    in ${f} (docs/04 #3: a mutant that mutates nothing and reports success)." >&2
    exit 1
fi
if ! grep -qF 'MUTANT (24SPILL-P47 / CONTRACT §2 Q1): the boot' "${f}"; then
    echo "g-sxs-a-the-boot-comes-off-the-seam: the replacement text is not in ${f}." >&2
    exit 1
fi
if [ "$(grep -cF '		err = withheldEngineWords(roleMission, err)' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-boot-comes-off-the-seam: ReopenCorpus's seam was disturbed. This mutant removes ONE" >&2
    echo "    call site and its whole claim is that the OTHERS are untouched." >&2
    exit 1
fi
