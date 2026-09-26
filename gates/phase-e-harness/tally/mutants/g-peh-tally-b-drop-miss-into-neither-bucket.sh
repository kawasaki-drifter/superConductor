#!/usr/bin/env sh
# MUTANT for G-PEH-tally-b (24RETR-P21 Phase E harness, gates/phase-e-harness/CONTRACT.md §2).
#
# Deletes BOTH bucket increments from the miss branch, so a miss is still recorded in r.Misses (and still
# excluded from r.Correct) but lands in NEITHER FalseRefused NOR FalseAccepted — the "conflated with plain
# incorrect" failure mode named in the task: a miss that silently vanishes from both named buckets instead of
# being counted as one or the other. Overall accuracy would still look right; the false-refused/false-
# accepted breakdown the go/no-go verdict is actually computed from would silently undercount.
set -eu

target=eval/phase2/gradelib/gradelib.go
[ -f "${target}" ] || { echo "g-peh-tally-b: ${target} missing" >&2; exit 1; }

if [ "$(grep -cF 'r.FalseRefused++' "${target}")" != "1" ] || [ "$(grep -cF 'r.FalseAccepted++' "${target}")" != "1" ]; then
    echo "g-peh-tally-b: the counter increments are not where this mutant expects them — ROTTED" >&2
    exit 1
fi

perl -0777 -pi -e 's/\t\t\tif wantAccept \{\n\t\t\t\tr\.FalseRefused\+\+\n\t\t\t\} else \{\n\t\t\t\tr\.FalseAccepted\+\+\n\t\t\t\}\n//s' "${target}"

# --- Verify against CODE, never against a comment ---------------------------------------------------------
if grep -qF 'r.FalseRefused++' "${target}"; then
    echo "g-peh-tally-b: r.FalseRefused++ SURVIVES — mutation did not land" >&2
    exit 1
fi
if grep -qF 'r.FalseAccepted++' "${target}"; then
    echo "g-peh-tally-b: r.FalseAccepted++ SURVIVES — mutation did not land" >&2
    exit 1
fi

# --- Over-application guard: the miss must still be RECORDED (Misses append) and still EXCLUDED from
# Correct -- this mutant removes ONLY the two bucket increments, nothing about whether a miss is detected.
if ! grep -qF 'r.Misses = append(r.Misses,' "${target}"; then
    echo "g-peh-tally-b: over-applied — the Misses recording was disturbed" >&2
    exit 1
fi
if ! grep -qF 'r.Correct++' "${target}"; then
    echo "g-peh-tally-b: over-applied — the Correct++ path was disturbed" >&2
    exit 1
fi
if ! grep -qF 'verdict := "reject"' "${target}"; then
    echo "g-peh-tally-b: over-applied — the miss-branch verdict string was disturbed" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- ':!'"${target}"; then
    echo "g-peh-tally-b: over-applied — a file other than ${target} was modified" >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${target}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
if [ "${added}" != "0" ]; then
    echo "g-peh-tally-b: expected 0 added lines (pure deletion), got +${added}:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ "${removed}" -lt 5 ]; then
    echo "g-peh-tally-b: expected the whole 5-line if/else increment block removed, got -${removed} — under-applied:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build -o /dev/null ./eval/phase2/gradelib/ 2>&1); then
    echo "g-peh-tally-b: mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-peh-tally-b applied: false-refused/false-accepted increments removed entirely — a miss is recorded but lands in neither named bucket"
