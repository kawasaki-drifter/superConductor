#!/usr/bin/env sh
# MUTANT for G-HJ-a (OPEN-FINDINGS 24SPILL-P19, CONTRACT.md §3 / §6 row 1).
#
# THE DEFECT: the ownership distinction is deleted. `24SPILL-P19`'s remedy is a CENSUS — if the traversal
# accounted for as many names inside the root as the object has, every name is inside and the object is
# destroyed. Delete that discharge and containmentRefusal is back to refusing EVERY multi-named regular
# file, which is the state prover pass 93 measured: a job gives its own output a second name with one
# allowed `os.link`, and all three destroyers (per-run cleanup, boot sweep, zeroize compute half) refuse
# it — the mission plaintext verbatim on the durable volume and every future /v1/operator/zeroize a
# standing HTTP 500 the operator has no terminal to clear (docs/00 §5).
#
# IT IS A DELETION, NOT A REWRITE, because that is the shape a revert takes: the four lines go and the
# function still compiles (`censusComplete` and `foundInRoot` are both still read by the tally below), so
# nothing about the mutation announces itself to a compiler.
#
# EFFECT (claimed, and MEASURED — see REVIEW-r61): G-HJ-a RED (A1 — Destroy() refuses; the arm's first
# assertion, which at HEAD causes the second). G-HJ-d and G-HJ-e's HLINK control also red, because they
# stand on the same discharge; that is correct and is not a widening — CONTRACT §6 requires only that
# G-HJ-b does NOT red, which is the whole of §5's discrimination, and it does not: the staging path wants
# this refusal and still gets it.
set -e
f="services/knowledge/staging_shred.go"
if [ ! -f "$f" ]; then echo "mutant g-hj-a: $f missing" >&2; exit 1; fi
if ! grep -qF 'if censusComplete && foundInRoot == e.names {' "$f"; then
  echo "mutant g-hj-a: anchor absent — ROTTED, re-author" >&2; exit 1
fi
perl -0pi -e 's/\tif censusComplete && foundInRoot == e\.names \{\n\t\t\/\/ Every name this object has is inside the root this destruction is scoped to\. See above\.\n\t\treturn nil\n\t\}\n/\t\/\/ MUTANT g-hj-a: the census discharge is DELETED — every multi-named regular file is refused again,\n\t\/\/ which is 24SPILL-P19 reverted (a job makes its own output permanently indestructible).\n/' "$f"
if ! grep -qF 'MUTANT g-hj-a' "$f"; then
  echo "mutant g-hj-a: marker absent after mutation" >&2; exit 1
fi
if grep -qF 'if censusComplete && foundInRoot == e.names {' "$f"; then
  echo "mutant g-hj-a: the discharge is STILL PRESENT after the mutation — it applied nothing" >&2; exit 1
fi
exit 0
