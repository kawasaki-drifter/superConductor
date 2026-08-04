#!/usr/bin/env sh
# MUTANT for G-HJ-e's CONTROLS arm (CONTRACT.md §3.6, "Controls — clean, symlink-dangling,
# hardlink-inside — must ALSO end Destroy()=nil, Gone()=true, or the denial arms are vacuous").
#
# THE DEFECT: a DANGLING symlink — one whose target does not exist — is refused instead of pruned. This is
# 24SPILL-P23's own defect class applied to the one shape the denial arms do not carry, and it is the most
# plausible wrong ship of the P22/P23 fix, not an invented one: the branch immediately below it refuses an
# UNRESOLVABLE target on the reasoning that it "cannot be told apart from a link leading out". A later
# author narrowing that argument by one case — "a target that is NOT THERE cannot be told apart from one
# that WAS there and led out" — lands exactly this. The harm is 24SPILL-P23 verbatim: stagingPlaintextGone
# answers (false, err) for any refusal, so one `os.symlink(x, y)` at a name that was later removed — the
# stock idiom of any job that writes through a temporary link — is a PERMANENT HTTP 500 on
# /v1/operator/zeroize for the life of the box, with no mission plaintext at stake and no terminal to
# clear it with (docs/00 §5).
#
# WHY IT TARGETS THIS ARM AND NOT G-HJ-e ITSELF. The controls exist to calibrate: they are the reason a
# PASS on the four denial arms is a discrimination rather than a tautology, and what would break them is
# an ORDINARY owned tree that stops coming back clean. Of the three control shapes, DANGLING is the one
# no other arm in the tree carries — CLEAN's clearing is asserted by half the zeroize suite, and HLINK is
# G-HJ-a's own subject — so it is the only one whose mutation lands here and nowhere else. Mutating CLEAN
# instead would red every arm in four units and certify nothing about this one.
#
# EFFECT (claimed, and MEASURED — see REVIEW-r61): G-HJ-e CONTROLS RED at the DANGLING sub-case
# (Destroy() refuses, Gone()=false). G-HJ-e's four denial arms stay GREEN — none of them plants a dangling
# link — which is what makes this a mutant for the controls and not a second copy of g-hj-e.
set -e
f="services/knowledge/staging_shred.go"
if [ ! -f "$f" ]; then echo "mutant g-hj-e-controls: $f missing" >&2; exit 1; fi
if ! grep -qF 'case errors.Is(err, fs.ErrNotExist):' "$f"; then
  echo "mutant g-hj-e-controls: anchor absent — ROTTED, re-author" >&2; exit 1
fi
if ! grep -qF '// Dangling. There is nothing behind it, so the entry is all there is.' "$f"; then
  echo "mutant g-hj-e-controls: the dangling branch's comment has moved — ROTTED, re-author" >&2; exit 1
fi
perl -0pi -e 's/\t\t\/\/ Dangling\. There is nothing behind it, so the entry is all there is\.\n\t\tsc\.prunable = append\(sc\.prunable, e\)\n/\t\t\/\/ MUTANT g-hj-e-controls: a dangling link is REFUSED instead of pruned — an ordinary owned tree\n\t\t\/\/ never comes back clean and every future zeroize is a standing 500 (24SPILL-P23 restored).\n\t\tsc.refusals = append(sc.refusals, fmt.Errorf("%s: MUTANT g-hj-e-controls: dangling symlink refused not pruned", p))\n/' "$f"
if ! grep -qF 'MUTANT g-hj-e-controls' "$f"; then
  echo "mutant g-hj-e-controls: marker absent after mutation" >&2; exit 1
fi
if grep -qF '// Dangling. There is nothing behind it, so the entry is all there is.' "$f"; then
  echo "mutant g-hj-e-controls: the dangling branch is UNCHANGED after the mutation — it applied nothing" >&2; exit 1
fi
exit 0
