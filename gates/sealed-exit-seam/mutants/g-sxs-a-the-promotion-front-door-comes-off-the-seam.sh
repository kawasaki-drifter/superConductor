#!/usr/bin/env sh
# MUTANT (G-SXS-a) — 🚨 THE PROMOTION FRONT DOOR COMES OFF THE SEAM, AND THE BOOT KEEPS ITS OWN.
# `SealedStore.ReopenCorpus` loses the one line inside its teardown defer and hands whoever promoted a corpus
# `knowledge: reopen: carry record across reopen: carry record: read source anchor: database disk image is
# malformed (11)`.
#
# ⭐ THIS IS THE HALF `CONTRACT` §6.3 PUT ON THE BUILDER'S REPORT BY NAME: *"A fix that seams the boot and not
# `ReopenCorpus` leaves the front door leaking."* `ReopenCorpus` is `RULING-H1-SCOPE` (a) BY NAME — the
# poisoned provisioning artefact promoted through the front door, `cmd/scd/main.go:490` — so this is the exit
# with the adjudicated in-scope reach, and prover 113 measured its refusal carrying this sentence.
#
# WHY A REAL PERSON SHIPS THIS: `24SPILL-P47`'s row names the boot as the headline. Fix the headline, watch
# the gate, and this line looks like a second copy of a fix you already made one screen up — especially since
# `OpenSealed` is `ReopenCorpus`'s own opener, so "the boot is seamed" reads as "the mission's opens are
# seamed". It is not: the promotion runs on an ALREADY-OPEN mission and never goes back through `OpenSealed`.
#
# ⚠️ AND IT LEAVES THE RECOVER, THE SHRED AND THE JOIN EXACTLY WHERE THEY ARE, so `24COST-P1`'s unwinding
# report and the surviving-plaintext warning are untouched and the defer still reads as fully populated.
#
# WHAT IT COSTS: the one exit an operator reaches while holding an artefact they just supplied answers them
# with a database engine's error code, having just told them nothing is wrong with their question.
set -eu
f=services/knowledge/sealed_open.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
		err = withheldEngineWords(roleMission, err)

		serr := ShredCorpusFile(plaintextCorpusPath)
GOEOF
cat >"${new}" <<'GOEOF'
		// MUTANT (24SPILL-P47 / CONTRACT §2 Q1, §6.3): the promotion front door's seam is gone. OpenSealed
		// one screen down keeps its own, so every OPEN of this mission is still seamed.
		serr := ShredCorpusFile(plaintextCorpusPath)
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF '		err = withheldEngineWords(roleMission, err)' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-promotion-front-door-comes-off-the-seam: ReopenCorpus's seam line is not in ${f}" >&2
    echo "    exactly once. Re-author this mutant against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'defer func() { err = withheldEngineWords(roleMission, err) }()' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-promotion-front-door-comes-off-the-seam: OpenSealed's seam defer is not in ${f}" >&2
    echo "    exactly once, so this mutant cannot claim to leave the BOOT seamed." >&2
    exit 1
fi
if [ "$(grep -cF 'if r := recover(); r != nil {' "${f}")" -lt 1 ]; then
    echo "g-sxs-a-the-promotion-front-door-comes-off-the-seam: the recover limb this seam sits after is not" >&2
    echo "    in ${f}; the placement claim cannot be made." >&2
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
if grep -qF '		err = withheldEngineWords(roleMission, err)' "${f}"; then
    echo "g-sxs-a-the-promotion-front-door-comes-off-the-seam: THE MUTATION DID NOT APPLY — ReopenCorpus's" >&2
    echo "    seam line is still in ${f} (docs/04 #3)." >&2
    exit 1
fi
if ! grep -qF 'MUTANT (24SPILL-P47 / CONTRACT §2 Q1, §6.3)' "${f}"; then
    echo "g-sxs-a-the-promotion-front-door-comes-off-the-seam: the replacement text is not in ${f}." >&2
    exit 1
fi
if [ "$(grep -cF 'defer func() { err = withheldEngineWords(roleMission, err) }()' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-promotion-front-door-comes-off-the-seam: OpenSealed's seam was disturbed. This mutant" >&2
    echo "    removes ONE call site and its whole claim is that the BOOT is untouched." >&2
    exit 1
fi
if ! grep -qF 'serr := ShredCorpusFile(plaintextCorpusPath)' "${f}"; then
    echo "g-sxs-a-the-promotion-front-door-comes-off-the-seam: the shred that follows the seam is gone; this" >&2
    echo "    mutation was supposed to remove the seam alone." >&2
    exit 1
fi
