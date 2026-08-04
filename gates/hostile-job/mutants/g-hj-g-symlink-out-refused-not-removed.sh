#!/usr/bin/env sh
# MUTANT for G-HJ-g (the filesystem bound under remove-don't-refuse; 24SPILL-P23).
# THE DEFECT: a symlink pointing OUT of the owned root is refused (P23 denial) instead of having its link
# removed from inside — the tree never clears, Gone stays false. The canary is still not followed, so only
# the "tree clears" half of G-HJ-g reds, which is the correct discrimination.
# EFFECT: G-HJ-g RED. Anchored on the OBLIGATION-3 out-of-root branch (disambiguated by its comment).
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-hj-g: $f missing" >&2; exit 1; }
grep -qF 'outside is byte-identical.' "$f" || {
  echo "mutant g-hj-g: anchor comment absent — ROTTED, re-author" >&2; exit 1; }
perl -0pi -e 's/outside is byte-identical\.\n\t\tsc\.litter = append\(sc\.litter, e\)/outside is byte-identical.\n\t\tsc.refusals = append(sc.refusals, fmt.Errorf("%q: MUTANT g-hj-g: symlink-out refused not removed", e.path)) \/\/ was litter/' "$f"
grep -qF 'MUTANT g-hj-g' "$f" || { echo "mutant g-hj-g: marker absent after mutation" >&2; exit 1; }
