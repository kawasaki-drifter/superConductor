#!/usr/bin/env sh
# MUTANT for G-HJ-b (CONTRACT.md §5 / §6 row 2). THE OTHER HALF.
#
# THE DEFECT: the multi-name refusal is deleted OUTRIGHT. This is the CHEAPEST GREEN for G-HJ-a and it
# restores 24STAGE-P4 (HIGH, prover pass 39, MEASURED on an unmodified product): ShredStagingDir returns
# <nil>, the OPERATOR's file OUTSIDE the staging dir is overwritten with random bytes through a hard link
# that is not path-contained, Gone is (true,<nil>), and /v1/operator/zeroize answers 200 {"zeroized":true}
# over it — on every zeroize AND at every boot.
#
# ⚠️ IT TAKES TWO SITES, AND THAT IS A MEASUREMENT THIS SCRIPT EXISTS TO CARRY, NOT AN INCONVENIENCE.
# The first version of this mutant deleted containmentRefusal's arm ALONE — the one CONTRACT §6 row 2
# names, and the only one either the row or the contract mentions — and **G-HJ-b STAYED GREEN**:
#
#   Destroy() err = "…/staging/corpus-b.txt: is a regular file with 2 names (hard links), so these bytes
#   are reachable from somewhere this destruction is not scoped to — it was NOT overwritten and NOT
#   removed…"   ·   Gone()=false        [seal_db.go:502, descriptorRefusal — NOT staging_shred.go:461]
#
# THE RULE IS ENFORCED TWICE, INDEPENDENTLY: once by the TRAVERSAL (containmentRefusal, on the count the
# walk established) and once at the DESCRIPTOR THE OVERWRITE IS ABOUT TO WRITE (descriptorRefusal, on the
# fstat, after the open). 24SPILL-P19's fix did not relax the second — it made it unreachable for the case
# it legalised, by REMOVING the surplus names first so the object genuinely has one name by the time the
# overwrite happens (stagingScan.surplusNames, "THE ORDER"). So a one-site deletion leaves the product
# still correct in every respect G-HJ-b asserts, and G-HJ-b is RIGHT to stay green over it.
#
# That is why this mutant deletes both. It is still one shippable regression and not a contrivance: an
# author taking the cheapest green for G-HJ-a would find their first deletion did not work and go looking
# for the second, which is exactly the path this script walks.
#
# WHY THIS MUTANT IS THE POINT OF THE UNIT. `24SPILL-P19`'s remedy is a DISCRIMINATION, not a deletion,
# and a unit whose arms all fail in the same direction cannot tell one from the other. So the two mutants
# on this seam must land on DIFFERENT arms:
#
#   g-hj-a (the census discharge deleted) -> G-HJ-a RED, G-HJ-b GREEN
#   g-hj-b (the refusal deleted)          -> G-HJ-b RED, G-HJ-a GREEN
#
# If either reds both arms, the pair is measuring one direction twice and CONTRACT §5 is not asserted.
#
# THE FORM OF EACH DELETION IS A UNIVERSALLY-FALSE GUARD RATHER THAN A CUT BODY, because cutting either
# body leaves an identifier declared and not used and the mutation would not COMPILE — a mutant that does
# not build is evidence of nothing, and this project has already paid for that once (24SPILL-P21 M2).
# `e.names >= 1` and `names < 1` are the same statement in the two directions: a name count is never 0
# for an entry that was just stat'd, so the first always returns nil and the second never refuses.
#
# EFFECT (claimed, and MEASURED — see REVIEW-r61): G-HJ-b RED. G-STG-j in gates/zeroize-staging owns the
# same refusal on the same tree and reds too, which CONTRACT §6 row 2 predicts. G-HJ-a stays GREEN.
set -e
f="services/knowledge/staging_shred.go"
g="services/knowledge/seal_db.go"
if [ ! -f "$f" ]; then echo "mutant g-hj-b: $f missing" >&2; exit 1; fi
if [ ! -f "$g" ]; then echo "mutant g-hj-b: $g missing" >&2; exit 1; fi

# --- SITE 1: the TRAVERSAL's refusal (containmentRefusal). ---
if ! grep -qF 'func containmentRefusal(root string, e classifiedEntry, foundInRoot uint64, censusComplete bool) error {' "$f"; then
  echo "mutant g-hj-b: containmentRefusal's signature has moved — ROTTED, re-author" >&2; exit 1
fi
if ! grep -qF 'if e.names <= 1 {' "$f"; then
  echo "mutant g-hj-b: site-1 anchor absent — ROTTED, re-author" >&2; exit 1
fi
perl -0pi -e 's/\tif e\.names <= 1 \{\n\t\treturn nil\n\t\}\n/\tif e.names >= 1 \{ \/\/ MUTANT g-hj-b site 1: the traversal never refuses a multi-named file (always true)\n\t\treturn nil\n\t\}\n/' "$f"
if ! grep -qF 'MUTANT g-hj-b site 1' "$f"; then
  echo "mutant g-hj-b: site-1 marker absent after mutation" >&2; exit 1
fi
if grep -qF 'if e.names <= 1 {' "$f"; then
  echo "mutant g-hj-b: site-1 guard STILL PRESENT after the mutation — it applied nothing" >&2; exit 1
fi

# --- SITE 2: the DESCRIPTOR's refusal (descriptorRefusal), which is what caught the one-site version. ---
if ! grep -qF 'func descriptorRefusal(path string, fi os.FileInfo) error {' "$g"; then
  echo "mutant g-hj-b: descriptorRefusal's signature has moved — ROTTED, re-author" >&2; exit 1
fi
if ! grep -qF 'if names > 1 {' "$g"; then
  echo "mutant g-hj-b: site-2 anchor absent — ROTTED, re-author" >&2; exit 1
fi
perl -0pi -e 's/\tif names > 1 \{\n/\tif names < 1 \{ \/\/ MUTANT g-hj-b site 2: the descriptor never refuses a multi-named file (never true)\n/' "$g"
if ! grep -qF 'MUTANT g-hj-b site 2' "$g"; then
  echo "mutant g-hj-b: site-2 marker absent after mutation" >&2; exit 1
fi
if grep -qF 'if names > 1 {' "$g"; then
  echo "mutant g-hj-b: site-2 guard STILL PRESENT after the mutation — it applied nothing" >&2; exit 1
fi
exit 0
