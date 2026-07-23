#!/usr/bin/env sh
# MUTANT (G-S1c) — a bypass parameter is added to Screen ("always on" becomes a flag).
#
# The exact defect the contract forbids: a "skip screening" argument. It is added as a PERMISSIVE
# VARIADIC (`opts ...bool`) — the shippable-convenience shape ("let a trusted caller optionally skip")
# — deliberately, not as a required second parameter. A required `trusted bool` would break every
# existing one-arg caller including this gate's own G-S1a/G-S1b (`guard.Screen(injection)`), so the s1
# gate package would fail to compile and NO test would run — a runner error, not a caught mutant. A
# variadic keeps `Screen(text)` compiling while ALSO admitting `Screen(text, true)`, so:
#   - the s1 gate package still compiles (G-S1a/b unaffected),
#   - G-S1c's must-not-compile fixture (`Screen(text, true)`) now COMPILES, its subprocess `go build`
#     SUCCEEDS, and TestGS1c reds by EFFECT (a real executed test), not by breaking its own compile.
# opts[0] true skips screening: a genuine, dangerous bypass.
#
# Verified against CODE: Screen's signature now carries the variadic bypass parameter.
set -eu

perl -0pi -e 's/func Screen\(text string\) Verdict \{/func Screen(text string, opts ...bool) Verdict {\n\tif len(opts) > 0 && opts[0] {\n\t\treturn Verdict{}\n\t}/' services/guard/injection.go

if ! grep -q 'func Screen(text string, opts ...bool) Verdict {' services/guard/injection.go; then
    echo "g-s1c: the variadic bypass parameter was not added — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'if len(opts) > 0 && opts\[0\] {' services/guard/injection.go; then
    echo "g-s1c: the bypass short-circuit was not added — mutation did not apply" >&2
    exit 1
fi
exit 0
