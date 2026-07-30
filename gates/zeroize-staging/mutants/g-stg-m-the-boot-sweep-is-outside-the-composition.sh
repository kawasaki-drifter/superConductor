#!/usr/bin/env sh
# MUTANT for G-STG-m (the boot sweep cannot stop the appliance coming up — 24STAGE-P5 obligation 9), on the
# SHIPPED BINARY, and it is the mutant that certifies the DECISION rather than the symptom.
#
# WHY THIS MUTANT AND NOT "restore the unbounded buffer", WHICH IS WHAT I WROTE FIRST AND MEASURED GREEN.
# I authored `g-stg-m-the-boot-sweep-kills-the-daemon` (window := size + the feasibility refusal disabled —
# 24STAGE-P5's cost defect restored verbatim) and the runner reported the gate STAYED GREEN. That is not a
# vacuous gate: it is the builder's D5 argument turning out to be exactly right, and now measured. With the
# boot sweep routed through `cryptoshred.Shred(knowledge.StagingHalf(...))`, obligation 5's recover CONTAINS
# the panic — the daemon comes up, the failure is reported, and the ordinary artefact beside the unprocessable
# one is still destroyed. The cost defect alone can no longer stop the appliance booting, so a mutant that
# only removes the cost fix cannot certify this gate. Recorded in REVIEW-24STAGE-P5-accept.md §4.
#
# SO THE THING THIS GATE ACTUALLY GUARDS is that the boot destruction runs INSIDE the composition that
# assembles the report. THE DEFECT: it does not. `main.go` calls `knowledge.ShredStagingDir` directly — which
# is HEAD~1, verbatim, and the builder's H-p5-8 says it is otherwise unobservable at the importable layer —
# and the destruction is unbounded again. Then a panic anywhere in the traversal unwinds through `main.main`:
# scd dies before the registry, before /v1/status, BEFORE IT BINDS, and under superd's launchd KeepAlive that
# is a PERMANENT CRASH LOOP with the mission plaintext still readable. Self-sustaining, because the one
# artefact that kills the process is the one the process would have had to destroy to stop killing itself.
#
# It is three lines in two files and ONE defect class — the boot path exactly as it stood at `bcce818`: the
# sweep outside the composition (D5), the window equal to the artefact (D1), and nothing refusing an overwrite
# the volume cannot carry out (D2). NO SUBSET OF THE THREE IS THIS DEFECT, and I measured that rather than
# reasoning about it: D1+D2 alone left the gate GREEN (the composition contains the panic), and D5+D1 alone
# left it GREEN too (the feasibility refusal fires before the allocator is reached). That is the whole content
# of obligation 9 — the contract chose a MECHANISM over the absence of the one bug we knew about, and the
# mechanism is what has to be removed for the appliance to stop coming up.
#
# EFFECT: the daemon never binds over a staging dir holding one sparse artefact, while an identical boot over
# an ordinary staging dir binds in ~2.4 s -> G-STG-m RED. Its control is what makes that a finding rather than
# an unfit host.
set -eu

m="cmd/scd/main.go"
s="services/knowledge/seal_db.go"
for f in "${m}" "${s}"; do
    [ -f "${f}" ] || { echo "mutant g-stg-m-outside-composition: ${f} missing" >&2; exit 1; }
done

n="$(grep -c 'if serr := cryptoshred.Shred(knowledge.StagingHalf(\*provisionStagingDir)); serr != nil {' "${m}")"
if [ "${n}" -ne 1 ]; then
    echo "mutant g-stg-m-outside-composition: expected exactly one boot-sweep call site in ${m}, found ${n} —" >&2
    echo "  the mutant has ROTTED; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'window := int64(shredWindowBytes)' "${s}")" != "1" ]; then
    echo "mutant g-stg-m-outside-composition: the fixed window is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF 'if need := fi.Size() - allocated; need > available {' "${s}")" != "1" ]; then
    echo "mutant g-stg-m-outside-composition: the feasibility refusal is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# (1) the boot destruction leaves the composition — HEAD~1's line
perl -0pi -e 's#\Q		if serr := cryptoshred.Shred(knowledge.StagingHalf(*provisionStagingDir)); serr != nil {\E#\t\tif serr := knowledge.ShredStagingDir(*provisionStagingDir); serr != nil { // MUTANT g-stg-m-outside-composition: the boot sweep is the one destruction outside the report#' "${m}"
# (2) ...the window is the artefact again
perl -0pi -e 's#\Q	window := int64(shredWindowBytes)\E\n\Q	if size < window {\E\n\Q		window = size\E\n\Q	}\E#\twindow := size // MUTANT g-stg-m-outside-composition: the window IS the artefact#' "${s}"
# (3) ...and nothing refuses an overwrite this volume could never carry out, so the allocator is reached
perl -0pi -e 's#\Q	if need := fi.Size() - allocated; need > available {\E#\tif need := fi.Size() - allocated; false \&\& need > available { // MUTANT g-stg-m-outside-composition: nothing is unprocessable#' "${s}"

# --- Verify against CODE, both halves -----------------------------------------------------------------
grep -qF 'MUTANT g-stg-m-outside-composition' "${m}" || { echo "mutant g-stg-m-outside-composition: marker absent from ${m}" >&2; exit 1; }
if [ "$(grep -cF 'MUTANT g-stg-m-outside-composition' "${s}")" != "2" ]; then
    echo "mutant g-stg-m-outside-composition: both halves of the mutation in ${s} must land; markers found:" >&2
    grep -nF 'MUTANT g-stg-m-outside-composition' "${s}" >&2 || true
    exit 1
fi
if ! grep -qF 'false && need > available' "${s}"; then
    echo "mutant g-stg-m-outside-composition: the feasibility refusal is still live — the allocator is never" >&2
    echo "  reached, so this mutation is not the defect it claims to be." >&2
    exit 1
fi
if grep -qF 'if serr := cryptoshred.Shred(knowledge.StagingHalf(*provisionStagingDir)); serr != nil {' "${m}"; then
    echo "mutant g-stg-m-outside-composition: the boot sweep still goes through the composition — half the" >&2
    echo "  mutation did not land." >&2
    exit 1
fi
if grep -qF 'window := int64(shredWindowBytes)' "${s}"; then
    echo "mutant g-stg-m-outside-composition: the fixed window SURVIVES — half the mutation did not land." >&2
    exit 1
fi

# Over-application. The sweep must still RUN (that is g-stg-e's subject), the report must still be printed
# when it fails (g-stg-m-fails-silently's), the fourth half's registration for /v1/operator/zeroize must be
# untouched, and the composition's own recover must be intact — this mutant takes the boot path OUT of that
# recover rather than deleting it.
if ! grep -qF 'knowledge.ShredStagingDir(*provisionStagingDir)' "${m}"; then
    echo "mutant g-stg-m-outside-composition: over-applied — the sweep itself was removed (that is g-stg-e)" >&2
    exit 1
fi
if ! grep -qF 'BOOT SWEEP FAILED (24STAGE-P1)' "${m}"; then
    echo "mutant g-stg-m-outside-composition: over-applied — the failure report was removed (that is g-stg-m-fails-silently)" >&2
    exit 1
fi
if ! grep -qF 'shredHalves = append(shredHalves, knowledge.StagingHalf(*provisionStagingDir))' "${m}"; then
    echo "mutant g-stg-m-outside-composition: over-applied — the fourth half's registration was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- core/cryptoshred/)" ]; then
    echo "mutant g-stg-m-outside-composition: over-applied — the composition's recover was modified" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/knowledge/staging_shred.go)" ]; then
    echo "mutant g-stg-m-outside-composition: over-applied — the traversal's bounds were modified" >&2
    exit 1
fi

# GUARD THE DIFF, per file: one line replaced in main.go, the four-line window clamp replaced by one in seal_db.
dm="$(git diff -U0 HEAD -- "${m}")"
if [ "$(printf '%s\n' "${dm}" | grep -c '^-[^-]' || true)" != "1" ] || [ "$(printf '%s\n' "${dm}" | grep -c '^+[^+]' || true)" != "1" ]; then
    echo "mutant g-stg-m-outside-composition: the mutation's diff in ${m} is not -1/+1:" >&2
    printf '%s\n' "${dm}" >&2
    exit 1
fi
ds="$(git diff -U0 HEAD -- "${s}")"
if [ "$(printf '%s\n' "${ds}" | grep -c '^-[^-]' || true)" != "5" ] || [ "$(printf '%s\n' "${ds}" | grep -c '^+[^+]' || true)" != "2" ]; then
    echo "mutant g-stg-m-outside-composition: the mutation's diff in ${s} is not -5/+2:" >&2
    printf '%s\n' "${ds}" >&2
    exit 1
fi

if ! buildout=$(go build -tags gate ./cmd/scd/ 2>&1); then
    echo "mutant g-stg-m-outside-composition: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-m-outside-composition applied: the boot destruction is outside the report and can die again"
