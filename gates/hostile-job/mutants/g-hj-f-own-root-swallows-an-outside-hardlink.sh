#!/usr/bin/env sh
# MUTANT for G-HJ-f (the bound; OPEN-FINDINGS 24SPILL-P22/P23 §5.5).
# THE DEFECT: the OPERATOR staging path is routed through the owned-root threat model — the one thing the
# fix forbids. If G-HJ-f is a real bound this reds it; if it stays green, G-HJ-f does not actually test the
# path A/B boundary and that is a finding about the gate, not the fix.
# EFFECT (claimed): G-HJ-f RED, and G-HJ-a / G-HJ-d NOT red (they run on the owned root, unaffected).
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-hj-f: $f missing" >&2; exit 1; }
grep -qF 'shredTree(dir, operatorSupplied)' "$f" || {
  echo "mutant g-hj-f: anchor absent — ROTTED, re-author" >&2; exit 1; }
perl -0pi -e 's/shredTree\(dir, operatorSupplied\)/shredTree(dir, applianceOwned) \/* MUTANT g-hj-f: path A given the owned-root power *\//' "$f"
grep -qF 'MUTANT g-hj-f' "$f" || { echo "mutant g-hj-f: marker absent after mutation" >&2; exit 1; }
