#!/usr/bin/env sh
# MUTANT (G-EV1-a) — CONTRACT.md §2's second half: "a `script` path in a resolved entry that does not
# exist under `--root`, or is not readable/executable, is also `REFUSED unregistered <id>` (a registry
# entry pointing at nothing is not a registration)." Disables that check so a registered id whose
# script is missing falls through instead of being refused for it.
#
# Note: this deliberately does NOT target the id-match half (`[ -n "${matched_obj}" ] || refused
# unregistered ...`) — TestGEV1_UnregisteredIDRefused's fixture registry is genuinely empty, so
# disabling that line alone is vacuous: script_rel then resolves empty, script_abs resolves to just
# --root, and THIS SAME existence check still refuses it "unregistered" by coincidence (verified by
# hand: the gate stayed green). TestGEV1_ScriptMissingRefused is the test whose fixture actually
# isolates this half — verified by hand (direct edit + go test) before this file was written: with
# this check disabled, that test gets REFUSED not-resident (EV3's downstream check) instead of
# REFUSED unregistered.
set -eu

name="g-ev1-a-missing-script-not-checked"
dir="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
f="scripts/eval-run.sh"
[ -f "${f}" ] || { echo "${name}: ${f} missing" >&2; exit 1; }

before="$(cat "${dir}/${name}.before.txt")"
after="$(cat "${dir}/${name}.after.txt")"

count=$(python3 -c '
import sys
data = open(sys.argv[1]).read()
print(data.count(sys.argv[2]))
' "${f}" "${before}")
if [ "${count}" != "1" ]; then
    echo "${name}: anchor found ${count} time(s), want 1 -- ROTTED" >&2
    exit 1
fi

python3 -c '
import sys
path, before, after = sys.argv[1], sys.argv[2], sys.argv[3]
data = open(path).read()
open(path, "w").write(data.replace(before, after, 1))
' "${f}" "${before}" "${after}"

grep -qF "MUTANT ${name}" "${f}" || { echo "${name}: marker absent" >&2; exit 1; }
sh -n "${f}" || { echo "${name}: mutated script fails sh -n syntax check" >&2; exit 1; }
echo "${name}: applied and syntax-checks clean"
