#!/usr/bin/env sh
# MUTANT (G-L02c, the other half) — the selector never restarts anything.
#
# G-L02b (throttle must not select Restart) is passed vacuously by a Select that returns
# ThermalGovern for EVERYTHING — it never restarts a throttle because it never restarts at all. This
# mutant IS that Select: the Down fall-through `return Restart` becomes `return ThermalGovern`. Now a
# genuinely crashed process (Down) is routed to the thermal governor and never restarted — the
# prohibition on restarting throttles has metastasised into a prohibition on restarting anything, and
# a dead service stays dead (§5.2: down ⇒ restart). G-L02c must go RED, which is what makes G-L02b's
# refusal mean something rather than being true by universal never-restart.
#
# Verified against CODE: Select's fall-through returns ThermalGovern, and no `return Restart` remains,
# explicit if/then.
set -eu

perl -0pi -e 's/\treturn Restart\n\}/\treturn ThermalGovern \/\/ MUTANT: never restarts\n}/' core/repair-broker/broker.go

if ! grep -qF 'return ThermalGovern // MUTANT: never restarts' core/repair-broker/broker.go; then
    echo "g-l02c: the Down fall-through was not redirected to ThermalGovern — mutation did not apply" >&2
    exit 1
fi
if grep -qE '^\treturn Restart$' core/repair-broker/broker.go; then
    echo "g-l02c: a bare 'return Restart' still remains in Select — mutation did not apply" >&2
    exit 1
fi
exit 0
