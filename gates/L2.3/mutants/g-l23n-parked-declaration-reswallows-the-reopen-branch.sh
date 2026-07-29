#!/usr/bin/env sh
# MUTANT (G-L23n, declaration half) — THE PARKED SENTENCE GOES BACK TO NAMING THE FUNCTION INSTEAD OF THE
# BRANCH.
#
# The tripwire's unreachable declaration is reverted to "residency check inside the persistent key LOADER"
# — the exact wording 24SEAL-P4's own remediation shipped. Nothing else changes: the gate still runs, the
# `obs` line still counts it, `just tripwire` still exits 0 and still prints its green line.
#
# This is not a hypothetical either. It is the sentence that MADE 24SEAL-P5: `LoadOrCreatePersistentKey`
# has two branches, its post-create check is genuinely unobservable off the signed bundle, and naming the
# FUNCTION parked both — so the reachable half, the one every restart of a provisioned mission takes and
# the one with no residency check at all, was written out of the enumeration of what nobody was looking
# at. A hole that is merely undiscovered gets found; a hole documented as impossible to close is a signpost
# pointing away from it. The whole never-fired-versus-working distinction (docs/06) rests on these
# sentences being true, and prose is the one part of this exam with no compiler.
#
# It is also the mutant that found the reviewer's own error: under G-L23n's FIRST draft this mutation
# stayed GREEN, because half (a) only examined lines that also carried the word UNREACHABLE and the
# nine-line parked block carries that word on a different line from the qualifier. The check that existed
# to catch a declaration saying nothing was itself saying nothing. Fixed at acceptance and recorded in
# REVIEW-24SEAL-P5-accept.md §3.
#
# G-L23n must go RED.
set -eu

# The justfile, not a gate file: the recipe is the product's own operator-facing text and lives outside
# gates/, so this mutant is permitted to touch it (scripts/mutants.sh refuses a mutant that edits the gate
# dir of the unit it certifies).
#
# The `.` between the two quoted spans matches the apostrophe in "LoadOrCreatePersistentKey's": a single
# quote cannot appear inside this single-quoted perl program, and splitting the anchor around it keeps the
# rest of the sentence literal rather than reaching for a shell variable — a shell-interpolated ${var}
# inside a perl one-liner is how a previous round's mutation silently matched nothing.
perl -0pi -e 's#\Qpost-create residency check on LoadOrCreatePersistentKey\E.\Qs MINT branch ALONE. NARROWED AGAIN\E#residency check inside the persistent key LOADER. NARROWED#' \
    justfile

# Verify against CODE — here, against the recipe text itself, which IS the thing under test.
if grep -qF "post-create residency check" justfile; then
    echo "g-l23n-parked-declaration-reswallows-the-reopen-branch: mutation did not apply — the declaration still qualifies the branch" >&2
    exit 1
fi
if ! grep -qF "residency check inside the persistent key LOADER" justfile; then
    echo "g-l23n-parked-declaration-reswallows-the-reopen-branch: mutation did not apply — the sweeping wording is not present" >&2
    exit 1
fi

# Over-application: the OBSERVATION must survive untouched. If the `obs` line went too, half (b) would red
# and this mutant would be certifying the wrong half of the gate — and it would also red G0.10 and G-L23k,
# which is a mutant certifying three gates by breaking one file.
if ! grep -qF "seal-persistent-loader-fails-closed" justfile; then
    echo "g-l23n-parked-declaration-reswallows-the-reopen-branch: over-applied — the G-L23n obs line was disturbed" >&2
    exit 1
fi
if ! grep -qF "seal-persistent-fails-closed" justfile; then
    echo "g-l23n-parked-declaration-reswallows-the-reopen-branch: over-applied — the G-L23m obs line was disturbed" >&2
    exit 1
fi
exit 0
