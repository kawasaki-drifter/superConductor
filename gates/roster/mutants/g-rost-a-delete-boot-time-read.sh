#!/usr/bin/env sh
# MUTANT for G-ROST-a (a box booted directly with a valid SC_LOADOUT serves a non-empty roster on the
# FIRST request, no provision/refresh call made).
#
# THE DEFECT: deletes the boot-time SC_LOADOUT read entirely — exactly the regression 24ROSTER-P1 named
# and the fix closed. s.loadout is left at the unconditional empty Manifest() stored one line above, so a
# box that is actively routing every /v1/ask through a provisioned loadout (verbs_prod.go reads the same
# env var) goes back to honestly-looking-but-factually-wrong: GET /v1/roster serves [] for a provisioned
# box. This is not an adjacent change — it is the literal thing the gate exists to catch.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/main.go"

# NOTE: "if loadoutPath := os.Getenv(\"SC_LOADOUT\")..." is NOT a unique anchor — activateEntail and
# activateRerank (same file) open with the identical single-line guard for an unrelated purpose. The
# check below keys on the boot-time block's own unique log text instead, so it cannot false-positive
# against those other call sites.
unique='could not populate served roster at boot'
if ! grep -qF "${unique}" "${f}"; then
  echo "mutant g-rost-a-delete-boot-time-read: boot-time SC_LOADOUT read not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/\tif loadoutPath := os\.Getenv\("SC_LOADOUT"\); loadoutPath != "" \{\n\t\tif served, lerr := rosterManifestFromLoadout\(loadoutPath\); lerr == nil \{\n\t\t\ts\.loadout\.Store\(&served\)\n\t\t\} else \{\n\t\t\tlog\.Printf\("scd: SC_LOADOUT=%s set but could not populate served roster at boot: %v", loadoutPath, lerr\)\n\t\t\}\n\t\}\n//' "${f}"

# Verify against CODE: the boot-time read's own unique log line must be gone, and the file must still
# build Go syntax (checked by the gate's own `go build` inside buildScd — this script only checks text).
if grep -qF "${unique}" "${f}"; then
  echo "mutant g-rost-a-delete-boot-time-read: the boot-time SC_LOADOUT read is still present — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: cmd/scd/main.go's boot-time SC_LOADOUT read is deleted; s.loadout stays the empty Manifest()"
