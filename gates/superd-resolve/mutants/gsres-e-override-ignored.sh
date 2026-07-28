#!/usr/bin/env sh
# MUTANT (G-SRES-e) — the SUPERD_TARGET_CMD override is ignored: superd always derives. This is the
# over-reading of Q3 that the queue entry explicitly guards against ("env vars become optional dev
# OVERRIDES", not "env vars are removed"): a builder told "superd derives its target from its own
# executable path" deletes the branch that reads the variable, and every gate that launches superd from a
# real bundle still passes.
#
# What it breaks is the entire dev path — scripts/run.sh and the whole gates/superd family drive superd by
# env from a plain build directory. A box that silently supervises something other than what it was TOLD
# to supervise is the same class of lie as one that guesses.
#
# G-SRES-e must go RED: SUPERD_TARGET_CMD names a planted worker that never starts, while the
# bundle-derived target runs instead.
set -eu

perl -0pi -e 's#\QrawCmd := os.Getenv("SUPERD_TARGET_CMD")\E#rawCmd := ""#' cmd/superd/main.go

# Verify against CODE: the env read must be gone, and the switch that consumes rawCmd must remain (we
# removed the INPUT, not the branch — if the branch went too, the mutant is testing the wrong thing).
if grep -qF 'os.Getenv("SUPERD_TARGET_CMD")' cmd/superd/main.go; then
    echo "gsres-e-override-ignored: mutation did not apply — SUPERD_TARGET_CMD is still read" >&2
    exit 1
fi
if ! grep -qF 'rawCmd := ""' cmd/superd/main.go; then
    echo "gsres-e-override-ignored: mutation did not apply — no hardwired empty rawCmd found" >&2
    exit 1
fi
if ! grep -qF 'strings.TrimSpace(rawCmd) != ""' cmd/superd/main.go; then
    echo "gsres-e-override-ignored: unexpected — the override branch itself is gone" >&2
    exit 1
fi
exit 0
