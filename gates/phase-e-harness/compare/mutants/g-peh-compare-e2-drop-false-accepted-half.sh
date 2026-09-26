#!/usr/bin/env sh
# MUTANT for G-PEH-compare-e (24RETR-P21 Phase E harness, gates/phase-e-harness/CONTRACT.md §3).
#
# Drops the false-accepted half of the SHIPS condition, so a student that improves false-refused but
# REGRESSES false-accepted (admits more wrong-value claims than the incumbent) still ships. Named directly
# in the task as the other axis a verdict mutant must catch — the campaign's whole safety framing
# ("cliff recovery AND wrong-value safety, threshold calibrated on the negatives") requires BOTH halves.
set -eu

target=eval/phase2/compare/main.go
[ -f "${target}" ] || { echo "g-peh-compare-e2: ${target} missing" >&2; exit 1; }

if [ "$(grep -cF 'if refusedDown && acceptedNotUp {' "${target}")" != "1" ]; then
    echo "g-peh-compare-e2: the verdict's AND condition is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

perl -i -pe 's/if refusedDown && acceptedNotUp \{/if refusedDown {/' "${target}"

if grep -qF 'if refusedDown && acceptedNotUp {' "${target}"; then
    echo "g-peh-compare-e2: the AND condition SURVIVES — mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'if refusedDown {' "${target}")" != "1" ]; then
    echo "g-peh-compare-e2: single-condition verdict not found after mutation — mutation did not land as expected" >&2
    exit 1
fi
# refusedDown/acceptedNotUp must both still be COMPUTED — this mutant drops only their use in the verdict
if [ "$(grep -cF 'refusedDown := stu.FalseRefusedRate < inc.FalseRefusedRate' "${target}")" != "1" ]; then
    echo "g-peh-compare-e2: over-applied — refusedDown's computation was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'acceptedNotUp := stu.FalseAcceptedRate <= inc.FalseAcceptedRate' "${target}")" != "1" ]; then
    echo "g-peh-compare-e2: over-applied — acceptedNotUp's computation was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build -o /dev/null ./eval/phase2/compare/ 2>&1); then
    echo "g-peh-compare-e2: mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
# acceptedNotUp becomes an unused-looking local only if Go actually flags it; it is still referenced in the
# "reason" branch below (!acceptedNotUp), so the tree compiles unchanged there — verified by the build step.
echo "g-peh-compare-e2 applied: false-accepted half dropped from the SHIPS condition — a student that regresses false-accepted still ships as long as false-refused improved"
