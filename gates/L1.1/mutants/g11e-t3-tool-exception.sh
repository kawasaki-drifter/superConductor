#!/usr/bin/env sh
# MUTANT (G1.1e) — a T3 model may reach a NON-SANDBOXED tool.
#
# docs/01 §6: a T3 model never touches a non-sandboxed tool — no per-case exceptions. A tool call
# is where a model stops producing words and starts producing effects, and the damage is done at
# call time, so output screening is too late. This deletes the T3 boundary from MayUseTool, so it
# returns true for every (tier, tool) pair — the exact "add a trusted-tool exception" defect.
# TestG11e_T3NeverReachesANonSandboxedTool must go RED.
#
# The params go unused, which Go permits for function parameters — it compiles and ships.
# Verified against CODE: the T3 boundary is gone. Explicit if/then.
set -eu

perl -0pi -e 's/\tif e\.Tier == T3 && !toolSandboxed \{.*?\n\t\}\n//s' services/router/router.go

if grep -qE 'e\.Tier == T3 && !toolSandboxed' services/router/router.go; then
    echo "g11e: the T3 tool-reach boundary is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
