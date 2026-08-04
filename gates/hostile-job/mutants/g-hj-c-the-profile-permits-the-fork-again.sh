#!/usr/bin/env sh
# MUTANT for G-HJ-c (OPEN-FINDINGS 24SPILL-P20, CONTRACT.md §4 / §6 row 3).
#
# THE DEFECT: `(allow process-fork)` is put back into the Seatbelt profile. THE FIX FOR 24SPILL-P20 IS AN
# ABSENCE — the clause was REMOVED from buildProfile — so the mutation that deletes it is an ADDITION, and
# that is why this one is worth writing rather than assuming: a fix whose whole substance is a missing line
# is the easiest kind for a later author to undo, under a comment as reasonable as the one that was there
# before ("the job must run: exec the interpreter, FORK THREADS, look up services…" — which is not what
# process-fork governs, and nothing had asked whether the interpreter needs it).
#
# WHAT IT RESTORES, MEASURED (prover pass 93): the job forks, setsid()s out of the process group killGroup
# kills, closes the stdio cmd.Wait() is draining, and the parent exits. Run returns outcome=ok inside its
# wall, the caller's destruction walks a CLEAN tree and returns <nil>, Gone() is truthfully true — and then
# the detached process writes mission-derived plaintext back at a name with no destroyer left scheduled.
# compute.go's honest "plaintext SURVIVED its destruction" log never fires, because nothing survived the
# destruction: the write happened after it.
#
#   ⭐ A DESTRUCTION THAT REPORTS SUCCESS OVER AN EMPTY TREE HAS ANSWERED A QUESTION ABOUT ONE INSTANT.
#
# ANTI-VACUITY, AND IT IS WHY THIS MUTANT IS NOT THEATRE. G-HJ-c PASSES AT HEAD **BY REFUSAL** — it takes
# the "the profile denied the detach" branch and returns in about a second, never reaching the second look.
# So without this mutant the arm's entire load-bearing half (the destruction, the 9 s wait, the re-walk)
# has never executed on this box, and a gate whose assertions have never run is a gate certified by
# nothing. Under the mutant the arm goes down the OTHER branch and the second look is what reds it.
#
# EFFECT (claimed, and MEASURED — see REVIEW-r61): G-HJ-c RED at the second look (files under a run root
# a destruction had already reported clean, carrying the marker), and the arm takes ~20 s rather than ~1 s,
# which is itself the evidence that the branch under test finally ran.
set -e
f="services/sandbox/sandbox.go"
if [ ! -f "$f" ]; then echo "mutant g-hj-c: $f missing" >&2; exit 1; fi
if ! grep -qF 'b.WriteString("(allow process-exec*)\n")' "$f"; then
  echo "mutant g-hj-c: anchor absent — ROTTED, re-author" >&2; exit 1
fi
if grep -qF 'b.WriteString("(allow process-fork)\n")' "$f"; then
  echo "mutant g-hj-c: the profile ALREADY permits process-fork — 24SPILL-P20's fix is not at HEAD, so this mutation would mutate nothing" >&2; exit 1
fi
perl -0pi -e 's/\tb\.WriteString\("\(allow process-exec\*\)\\n"\)\n/\tb.WriteString("(allow process-exec*)\\n")\n\tb.WriteString("(allow process-fork)\\n") \/\/ MUTANT g-hj-c: the run can start something that outlives it again (24SPILL-P20 reverted)\n/' "$f"
if ! grep -qF 'MUTANT g-hj-c' "$f"; then
  echo "mutant g-hj-c: marker absent after mutation" >&2; exit 1
fi
if ! grep -qF 'b.WriteString("(allow process-fork)\n")' "$f"; then
  echo "mutant g-hj-c: the fork clause was not written into the profile — it applied nothing" >&2; exit 1
fi
exit 0
