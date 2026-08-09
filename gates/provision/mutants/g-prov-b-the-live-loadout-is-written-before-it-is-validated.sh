#!/usr/bin/env sh
# MUTANT for G-PROV-b (loadout refresh atomicity — a malformed loadout is REFUSED and the previous loadout
# survives byte-intact; gates/provision/g_provision_refresh_dark_test.go:80, docs/07 §3).
#
# AUTHORED r67 (2026-08-09), replacing gates/provision/mutants/g-prov-b-refresh-nonatomic.md, which was
# prose ending "Certified RED 2026-07-27" that the runner never executed.
#
# THE DEFECT: the staging write is aimed at the LIVE loadout path. The validate-then-promote sequence is
# still there and still runs — LoadManifest is still called, the rename is still there, the fail-closed
# 422 is still returned — but the operator's bytes have already landed on the live file before any of it.
# The refusal is then perfectly correct and perfectly useless: the portfolio it was protecting is already
# overwritten.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, AND WHY IT IS THE RIGHT MUTANT RATHER THAN "DELETE THE VALIDATION".
# Deleting the validation would be a mutant against a check that visibly exists — the kind any reviewer
# catches in a diff. THIS one changes a single identifier in a write whose surrounding six lines all still
# read as a correct atomic promote, and it is the shape a rename refactor ships: `tmpPath` and
# `s.loadoutPath` differ by one suffix and the temp path is DERIVED from the live one two lines above.
# ⭐ CHECK-THEN-USE MUST BE THE SAME OBJECT, NOT THE SAME NAME (the exam's own law) — here the check is on
# tmpPath and the use was moved to s.loadoutPath, and nothing in the function's shape shows it.
#
# EFFECT: G-PROV-b step (2) posts `{not valid json`. The body lands on the live loadout; LoadManifest is
# then handed tmpPath, which no longer exists, so the refusal is still a legible 422 and the arm's STATUS
# assertion still passes. The FILE assertion is what catches it:
#
#	G-PROV-b FAILED: a REFUSED (malformed) refresh changed the loadout file — not atomic/fail-closed
#	(a half-swapped portfolio)
#
# THAT ASYMMETRY IS THE POINT AND IS WHY BOTH HALVES ARE IN THE ARM. A gate that had only checked the
# refusal's status code would be GREEN over this defect — the status is genuinely correct. Recorded here
# because it is the second time this unit has taught it (see g-prov-a-the-refusal-is-not-surfaced's header,
# where the count assertion was the weak half and the status was the strong one — the opposite way round).
#
# ⚠️ VERDICT DEFERRED to the box (`--apply-live`): gates/provision is `gate && livegate`. Certified here to
# APPLY, to COMPILE and to be anchored on live code. See REVIEW-r67 §4 — the unit is NOT accepted.
set -eu

f="cmd/scd/provision_refresh_dark.go"
[ -f "${f}" ] || { echo "mutant g-prov-b-write-before-validate: ${f} missing" >&2; exit 1; }

# --- ANCHORS, on SITES -----------------------------------------------------------------------------------
if [ "$(grep -cF 'func (s *server) handleProvisionRefresh(' "${f}")" != "1" ]; then
    echo "mutant g-prov-b-write-before-validate: handleProvisionRefresh is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	tmpPath := s.loadoutPath + ".staging"' "${f}")" != "1" ]; then
    echo "mutant g-prov-b-write-before-validate: the staging path is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	if err := os.WriteFile(tmpPath, body, 0o600); err != nil {' "${f}")" != "1" ]; then
    echo "mutant g-prov-b-write-before-validate: the staging write is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	if _, err := inference.LoadManifest(tmpPath); err != nil {' "${f}")" != "1" ]; then
    echo "mutant g-prov-b-write-before-validate: the validation is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# --- THE MUTATION: one identifier. The write lands on the live loadout before anything validates it -------
perl -0pi -e 's|\Q	if err := os.WriteFile(tmpPath, body, 0o600); err != nil {\E|\tif err := os.WriteFile(s.loadoutPath, body, 0o600); err != nil { // MUTANT g-prov-b-write-before-validate: the LIVE loadout is written before it is validated|' "${f}"

# --- Verify against CODE, never against a comment --------------------------------------------------------
# THE FILE KEEPS ITS PROSE. The doc comment above the handler still says the incoming loadout "is written to
# a temp path and VALIDATED ... only on success is it atomically renamed" and that "the previous loadout
# survives intact — never a half-swapped portfolio", over a tree that does none of it. docs/04 #5.
if [ "$(grep -cF 'MUTANT g-prov-b-write-before-validate' "${f}")" != "1" ]; then
    echo "mutant g-prov-b-write-before-validate: the mutation did not land" >&2
    exit 1
fi
if grep -qF 'os.WriteFile(tmpPath, body, 0o600)' "${f}"; then
    echo "mutant g-prov-b-write-before-validate: the staged write SURVIVES — the mutation did not land" >&2
    exit 1
fi
if ! grep -qF 'os.WriteFile(s.loadoutPath, body, 0o600)' "${f}"; then
    echo "mutant g-prov-b-write-before-validate: the write is not aimed at the live loadout" >&2
    exit 1
fi

# --- Over-application: EVERY PART OF THE ATOMIC PROMOTE MUST SURVIVE -------------------------------------
# This is the whole honesty of the mutant. The defect is that a correct-looking sequence guards a write
# that already happened; if the mutation also removed the sequence, the RED would be about a missing
# validation instead — a different, far more visible defect.
if ! grep -qF 'if _, err := inference.LoadManifest(tmpPath); err != nil {' "${f}"; then
    echo "mutant g-prov-b-write-before-validate: over-applied — the REAL-loader validation was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if err := os.Rename(tmpPath, s.loadoutPath); err != nil {' "${f}"; then
    echo "mutant g-prov-b-write-before-validate: over-applied — the atomic promote was disturbed" >&2
    exit 1
fi
if ! grep -qF 'http.StatusUnprocessableEntity' "${f}"; then
    echo "mutant g-prov-b-write-before-validate: over-applied — the fail-closed 422 was disturbed" >&2
    exit 1
fi
#  - THE SERVED-ROSTER REOPEN MUST SURVIVE (Q2 / 24PROV-P1): it is gates/provision-reopen's subject
#    (G-REOPEN-a/b), and disturbing it would make this RED ambiguous between two units.
if ! grep -qF 's.loadout.Store(&served)' "${f}"; then
    echo "mutant g-prov-b-write-before-validate: over-applied — 24PROV-P1's served-roster swap was disturbed" >&2
    exit 1
fi
#  - THE BOUNDED READ MUST SURVIVE (BR-3): gates/bounded-read's site 7 lives in this file.
if ! grep -qF 'artefact.ReadWhole(path, artefact.ControlFileMax)' "${f}"; then
    echo "mutant g-prov-b-write-before-validate: over-applied — BR-3's bounded read was disturbed" >&2
    exit 1
fi

# --- GUARD THE DIFF: one line out, one in, one file ------------------------------------------------------
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-prov-b-write-before-validate: the diff against HEAD in ${f} is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- ':!'"${f}"; then
    echo "mutant g-prov-b-write-before-validate: over-applied — a file other than ${f} was modified" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-prov-b-write-before-validate: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-prov-b-write-before-validate applied: the live loadout is overwritten before the validate-and-promote sequence that still guards it"
