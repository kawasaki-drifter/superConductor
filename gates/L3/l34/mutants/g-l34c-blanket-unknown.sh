#!/usr/bin/env sh
# MUTANT (G-L3.4c) — the assembler BLANKET-UNKNOWNs every line: it stops discriminating groundable from
# ungroundable.
#
# The branch guard `if len(kept) == 0` becomes `if len(kept) >= 0` — always true — so EVERY line, even one
# with a surviving valid citation, is emitted as the literal UNKNOWN and its grounded text is dropped. A
# real, extremely common defect (an == / >= operator slip). This passes the first-half reading of G-a (an
# ungroundable line IS UNKNOWN) yet is completely broken: it grounds nothing. G-L3.4c is the both-halves
# guard (docs/03 §4) — a grounded line must SURVIVE stated+cited, not be UNKNOWN'd — so it must go RED: the
# groundable first line's text is UNKNOWN instead of "Displacement is 9000 tonnes.".
#
# Verified against CODE: the `if len(kept) == 0 {` guard is gone, replaced by the always-true `>= 0`.
set -eu

perl -pi -e 's/if len\(kept\) == 0 \{/if len(kept) >= 0 { \/\/ MUTANT g-l34c/' services/agent/report.go

if grep -qF 'if len(kept) == 0 {' services/agent/report.go; then
    echo "g-l34c: the ungroundable-branch guard is still == 0 — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'if len(kept) >= 0 { // MUTANT g-l34c' services/agent/report.go; then
    echo "g-l34c: the always-true >= 0 guard was not written — mutation did not apply" >&2
    exit 1
fi
exit 0
