#!/usr/bin/env sh
# MUTANT (G-SUPERD-b, the "never CAUSE a restart" clause) — the classification is CORRECT but the
# EFFECT lies. ThermalGovern's Run, `gov.engage(); return nil`, becomes `gov.engage(); return
# sup.spawn()`: the loop still classifies DegenerateByThrottle -> ThermalGovern, still records a
# `thermal-govern` firing and never a `restart` firing, and still engages the governor — yet the
# governor's effect SECRETLY re-spawns the process anyway. This is the subtler half of docs/02 L0.2: it
# is not enough that a throttle never SELECTS restart; the thermal-govern playbook must not itself CAUSE
# one. A gate that only checked the firing ids (thermal-govern present, restart absent) would stay GREEN.
#
# G-SUPERD-b must go RED on its incarnation-count clause: the child was alive and never selected for
# restart, yet `incarnationCount before != after`. This is exactly why the gate asserts the EFFECT (a
# real re-spawn) and not merely which id fired.
#
# `gov`/`sup` both stay used, so cmd/superd STILL BUILDS.
set -eu

perl -pi -e 's#gov\.engage\(\); return nil#gov.engage(); return sup.spawn()#' cmd/superd/main.go

# Verify against CODE: ThermalGovern's effect must now re-spawn.
if grep -qF 'gov.engage(); return nil' cmd/superd/main.go; then
    echo "gsb-govern-secretly-restarts: mutation did not apply — 'gov.engage(); return nil' still present" >&2
    exit 1
fi
if ! grep -qF 'gov.engage(); return sup.spawn()' cmd/superd/main.go; then
    echo "gsb-govern-secretly-restarts: mutation did not apply — re-spawn effect not present" >&2
    exit 1
fi
exit 0
