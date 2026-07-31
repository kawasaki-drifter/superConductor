#!/usr/bin/env sh
# MUTANT (G0.3g) — `id_evidence` goes back to returning COVERED on the FIRST id-matching mutant that
# applies, i.e. to asking `does SOME recorded mutant naming this gate still apply?`.
#
# OPEN-FINDINGS 24RUN-P5 (3), reproduced verbatim. THIS COST A WHOLE ROUND: at HEAD-of-round-16
# gates/D0's `g03b-missing-is-not-a-hard-stop` had rotted (a doc comment in the round's own REPORT commit
# defeated its census). `--verify-coverage gates/D0` printed the ROT line from the sweep and then
# `all gates in gates/D0 have a recorded mutant that still applies` IN THE SAME RUN, because G0.3b's
# OTHER mutant still applied. The rot never entered the MISSING set — and MISSING is the set this
# project's standing instruction says to diff between rounds. The round reported `0 rot`.
#
# A gate carries a second mutant precisely because the two observe DIFFERENT halves of its property (the
# four g03e* mutants written in this same acceptance are the case in point). An applying sibling
# certifies its own half and says nothing about the half whose mutant has rotted. H-p4-5 settled that a
# rotted mutant is RE-AUTHORED, not deleted, and MISSING is the only line that ever asks for that.
#
# RE-POINTED 2026-07-31 (r19 acceptance, `H-r19-1`). THE SCRIPT IS UNCHANGED; ONLY THE `.gate` MOVED.
# `24MUT-P10` took the id route out of the coverage decision on every unit that DECLARES a gate, so on the
# arm this mutant used to certify the mutation changes no verdict — measured GREEN, i.e. that arm had gone
# vacuous. The route where `id_evidence` still decides is the single-gate-file directory whose gate file
# declares NO gate: there is no gate name for the per-GATE rule to ask about, so `does EVERY id-family
# mutant still apply` is the whole of what can be known. Re-pointed at the arm that drives that route.
#
# Verified against CODE: eight-space indent, the whole one-line if/else in id_evidence's `*.sh` arm.
set -eu

before="$(grep -cF '        if [ "$?" -eq 0 ]; then ie_ok=1; else ie_bad=1; fi' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03g-first-hit-returns-covered: expected exactly 1 id-route applies check in" >&2
    echo "                                scripts/mutants.sh, found ${before}. id_evidence has been" >&2
    echo "                                reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/        if \[ "\$\?" -eq 0 \]; then ie_ok=1; else ie_bad=1; fi/        if [ "\$?" -eq 0 ]; then return 0; else ie_bad=1; fi # MUTANT g03g-first-hit-returns-covered/' scripts/mutants.sh

if ! grep -qF '        if [ "$?" -eq 0 ]; then return 0; else ie_bad=1; fi # MUTANT g03g-first-hit-returns-covered' scripts/mutants.sh; then
    echo "g03g-first-hit-returns-covered: the mutation did not land — id_evidence still records ie_ok" >&2
    echo "                                instead of returning on the first mutant that applies." >&2
    exit 1
fi
exit 0
