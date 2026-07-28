#!/usr/bin/env sh
# MUTANT (G-SRES-d, the FAIL-CLOSED-BEFORE-SIDE-EFFECTS clause) — the run dir is created as soon as it is
# known, before the target has been validated. Nothing else changes: the daemon still refuses, still names
# ErrNotBundled, still exits non-zero. It just leaves the directory behind.
#
# This is the natural order to write — the run dir is resolvable on its own (Resolve returns it populated
# even alongside ErrNotBundled), so "mkdir it while we have it" reads as tidy. What it produces is the
# half-swap this project already ratified against for a failed sealed reopen (24PROV-P3): an operator
# inspecting a box that has never once run finds ~/Library/Application Support/superConductor/run sitting
# there, which reads as a working install.
#
# G-SRES-d must go RED on its final assertion: the daemon refused, yet the app-support tree exists.
set -eu

perl -0pi -e 's#\QrawCmd := os.Getenv("SUPERD_TARGET_CMD")\E#_ = os.MkdirAll(c.runDir, 0o755)\n\n\trawCmd := os.Getenv("SUPERD_TARGET_CMD")#' \
    cmd/superd/main.go

# Verify against CODE: the premature mkdir must be present INSIDE loadConfig (i.e. before the target
# switch), and main's post-validation MkdirAll must still be there — we moved the side effect earlier,
# we did not delete the real one.
if ! grep -qF '_ = os.MkdirAll(c.runDir, 0o755)' cmd/superd/main.go; then
    echo "gsres-d-mkdir-before-validate: mutation did not apply — no premature MkdirAll found" >&2
    exit 1
fi
if ! grep -qF 'if err := os.MkdirAll(cfg.runDir, 0o755); err != nil {' cmd/superd/main.go; then
    echo "gsres-d-mkdir-before-validate: unexpected — main's validated MkdirAll is gone" >&2
    exit 1
fi
exit 0
