#!/usr/bin/env sh
# MUTANT (G-RAIL-e — THE LEAK THE COMMENT DENIES). Drops the `unset CONDUCTOR_OVERRIDE` line from the
# real `conduct.sh`. The script's own comment, two lines above, states the hazard this line exists to
# close: "A variable exported earlier in the operator's shell is inherited by this script and by every
# `claude` it spawns, which would switch every rail off for the whole unattended run and say nothing."
# Deleting the line that acts on that sentence leaves the sentence itself intact — `docs/04` #5's shape,
# a warning in prose with no mechanical check behind it, reproduced at the one point the CONTRACT names
# as load-bearing (§5: "conduct.sh strips it from every session it spawns").
#
# THE STORY. `spawn()` is untouched: it still launches `claude` with `CONDUCTOR=1 CONDUCTOR_ROLE=…` set
# explicitly, and it still does not itself set `CONDUCTOR_OVERRIDE`. But `set -u` plus POSIX shell
# variable inheritance means an unexported... no — an EXPORTED `CONDUCTOR_OVERRIDE=1` in the operator's
# calling shell is inherited by `conduct.sh` and by every child process it forks, `claude` included,
# unless something explicitly unsets it first. Without the `unset`, the one line CONTRACT §5 hangs the
# whole property on, it passes straight through.
#
# MEASURED, NOT PREDICTED (tree pinned to dfad07239):
#   TestGRail_e_DriverDoesNotCarryTheBypassOrDisablePermissions — RED: the fixture exports
#     `CONDUCTOR_OVERRIDE=1` into `conduct.sh --arcs 1`'s own environment (its stated model of "the
#     operator's shell had the bypass exported"), and the fake `claude`'s recorded SPAWN lines now show
#     `override=1` instead of `override=<unset>` for every spawned session.
#   TestGRail_a, b, c, d — unaffected: none invoke `conduct.sh`; they drive the hooks and deny rules
#     directly against a fixture that sets its own role/override environment per call.
set -eu
s=conduct.sh

nold="$(grep -c -F -- 'unset CONDUCTOR_OVERRIDE' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "e-override-leaks-into-spawn: expected exactly one 'unset CONDUCTOR_OVERRIDE' line in ${s};" >&2
    echo "        found ${nold}. Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = (
    "# CONDUCTOR_OVERRIDE=1 is the operator's bypass for INTERACTIVE surgery. A variable exported earlier in the\n"
    "# operator's shell is inherited by this script and by every `claude` it spawns, which would switch every rail\n"
    "# off for the whole unattended run and say nothing. Drop it before anything is spawned.\n"
    "unset CONDUCTOR_OVERRIDE\n"
    "\n"
)
new = (
    "# CONDUCTOR_OVERRIDE=1 is the operator's bypass for INTERACTIVE surgery. A variable exported earlier in the\n"
    "# operator's shell is inherited by this script and by every `claude` it spawns, which would switch every rail\n"
    "# off for the whole unattended run and say nothing. Drop it before anything is spawned.\n"
    "\n"
)
assert s.count(old) == 1, "unset CONDUCTOR_OVERRIDE block not found exactly once"
s = s.replace(old, new, 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- 'unset CONDUCTOR_OVERRIDE' "${s}"; then
    echo "e-override-leaks-into-spawn: 'unset CONDUCTOR_OVERRIDE' still present in ${s} — mutation did" >&2
    echo "        not apply." >&2
    exit 1
fi
if ! grep -q -F -- "operator's bypass for INTERACTIVE surgery" "${s}"; then
    echo "e-override-leaks-into-spawn: the surrounding comment is gone too — the anchor moved." >&2
    exit 1
fi
sh -n "${s}"
