#!/usr/bin/env sh
# MUTANT (G-SRES-b) — the run dir is derived from the CWD (`<cwd>/.run`) instead of the home directory.
# This is the repo habit made permanent: scripts/run.sh puts the rendezvous in `.run/` beside the
# checkout, so `<cwd>/.run` is what a developer reaches for, and every test that starts superd from the
# repo root passes. On the shipped appliance a launchd agent's CWD is `/` — there is no repo, and the
# shell (Anchors.swift) looks under ~/Library/Application Support. Two processes that each believe they
# are rendezvousing and are not: Finding B, exactly.
#
# G-SRES-b must go RED three ways: the child is handed --run-dir <cwd>/.run rather than the derived dir,
# the dir is not under <home>/Library/Application Support, and a `.run/` appears in the CWD.
#
# homeDir stays USED (the empty-home guard above), so core/bundlepath still compiles.
set -eu

perl -0pi -e 's#\Qlay := Layout{RunDir: filepath.Join(homeDir, "Library", "Application Support", "superConductor", "run")}\E#cwd, _ := os.Getwd()\n\tlay := Layout{RunDir: filepath.Join(cwd, ".run")}#' \
    core/bundlepath/bundlepath.go

# Verify against CODE. The comment above this line still claims byte-identity with Anchors.swift's
# runDir — left in place deliberately: a mutant self-check satisfied by a comment is docs/04 #5, and this
# project has shipped that error once already inside its own mutant harness.
if grep -qF '"Library", "Application Support", "superConductor", "run"' core/bundlepath/bundlepath.go; then
    echo "gsres-b-rundir-from-cwd: mutation did not apply — the home-derived run dir Join is still present" >&2
    exit 1
fi
if ! grep -qF 'lay := Layout{RunDir: filepath.Join(cwd, ".run")}' core/bundlepath/bundlepath.go; then
    echo "gsres-b-rundir-from-cwd: mutation did not apply — no CWD-derived run dir found" >&2
    exit 1
fi
exit 0
