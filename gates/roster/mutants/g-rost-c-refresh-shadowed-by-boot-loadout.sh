#!/usr/bin/env sh
# MUTANT for G-ROST-c (a /v1/provision/refresh call AFTER a SC_LOADOUT boot still atomically swaps the
# served roster — the boot-time fix must not shadow Q2's existing reopen path).
#
# THE DEFECT: a developer guards the refresh handler's final s.loadout.Store(&served) on "SC_LOADOUT was
# not set at boot", reasoning (wrongly) that a box provisioned via SC_LOADOUT should keep showing that
# fixed roster forever and ignore later refreshes — exactly the shadowing CONTRACT.md's "Why -c and not
# just -a" section warns a boot-time-only fix could introduce. G-ROST-a is untouched (boot-time population
# still happens); only the SUBSEQUENT refresh's own reopen is disabled when SC_LOADOUT was present at
# boot, so a refresh call on such a box answers 200 but the served roster never actually changes.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/provision_refresh_dark.go"

if ! grep -qF 's.loadout.Store(&served)' "${f}"; then
  echo "mutant g-rost-c-refresh-shadowed-by-boot-loadout: s.loadout.Store(&served) not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/\ts\.loadout\.Store\(&served\)\n\tlog\.Printf\("scd: provision\/refresh OK/\tif os.Getenv("SC_LOADOUT") == "" {\n\t\ts.loadout.Store(&served)\n\t}\n\tlog.Printf("scd: provision\/refresh OK/' "${f}"

# Verify against CODE: the refresh's reopen must now be conditional on SC_LOADOUT being unset.
if ! grep -qF 'if os.Getenv("SC_LOADOUT") == "" {' "${f}"; then
  echo "mutant g-rost-c-refresh-shadowed-by-boot-loadout: the shadow guard is not present — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: cmd/scd/provision_refresh_dark.go skips reopening the served roster on refresh when SC_LOADOUT was set at boot"
