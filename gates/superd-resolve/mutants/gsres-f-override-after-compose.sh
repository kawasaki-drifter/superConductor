#!/usr/bin/env sh
# MUTANT (G-SRES-f) — the derived argv is used VERBATIM (`c.targetCmd = lay.Target`) instead of being
# composed against the run dir that actually won. Layout.Target was composed by Resolve against the
# DERIVED run dir, so with only SUPERD_RUN_DIR set, superd supervises out of the overridden dir while the
# child it spawned is told to use the derived one.
#
# This is the sharpest defect in the unit and the most natural line to write: Resolve already returns a
# ready-made argv, so using it is the obvious move — and it passes every gate here except (f), because
# every other configuration has the two dirs equal. It is Finding B re-created inside a single process:
# two halves that each believe they are rendezvousing and are not, under exactly the configuration a
# developer uses.
#
# G-SRES-f must go RED: the child's --run-dir is the derived dir, not SUPERD_RUN_DIR.
set -eu

perl -0pi -e 's#\Qc.targetCmd = bundlepath.Compose(lay.Target[0], c.runDir)\E#c.targetCmd = lay.Target#' \
    cmd/superd/main.go

# Verify against CODE. The comment block above this switch still explains at length why the run dir must
# be resolved BEFORE the target is composed — left in place on purpose (docs/04 #5): the property must be
# observed in the argv the child receives, never in the prose that claims it.
if grep -qF 'bundlepath.Compose(lay.Target[0], c.runDir)' cmd/superd/main.go; then
    echo "gsres-f-override-after-compose: mutation did not apply — the run-dir-aware Compose is still present" >&2
    exit 1
fi
if ! grep -qF 'c.targetCmd = lay.Target' cmd/superd/main.go; then
    echo "gsres-f-override-after-compose: mutation did not apply — no verbatim derived argv found" >&2
    exit 1
fi
exit 0
