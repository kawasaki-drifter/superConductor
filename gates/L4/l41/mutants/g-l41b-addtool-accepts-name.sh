#!/usr/bin/env sh
# MUTANT (G-L4.1b) — widen AddTool to `any`, reopening the name-only door.
#
# docs/04 #3 (SeedTools reborn at the pack seam): a manifest advertising a TOOL from a bare name
# string with no handler behind it. G-L4.1b's whole point is that AddTool takes agent.Tool (which
# cannot exist without a handler, L3.2) POSITIONALLY, so m.AddTool("run_analysis") is a *compile*
# error. This is the classic "make it flexible" convenience regression — someone widens the param
# to `any` so you "can pass either a Tool or a name", silently dropping non-Tool args. Now the
# fixture m.AddTool("run_analysis") COMPILES, so the gate's `go build` of the must-not-compile
# fixture succeeds. TestGL41b_BareNameToolDoesNotCompile must go RED.
#
# The body keeps the type-assert so services/plugin still builds tree-wide — a real, shippable
# widening, not a compile break. Verified against CODE below, explicit if/then.
set -eu

perl -0pi -e 's/func \(m \*Manifest\) AddTool\(t agent\.Tool\) \*Manifest \{\n\tm\.tools = append\(m\.tools, t\)\n\treturn m\n\}/func (m *Manifest) AddTool(t any) *Manifest {\n\tif tool, ok := t.(agent.Tool); ok {\n\t\tm.tools = append(m.tools, tool)\n\t}\n\treturn m\n}/s' services/plugin/manifest.go

# Witness against CODE: AddTool now takes `any`, not agent.Tool.
if ! grep -q 'func (m \*Manifest) AddTool(t any)' services/plugin/manifest.go; then
    echo "g-l41b: AddTool signature was not widened to any — mutation did not apply" >&2
    exit 1
fi
exit 0
