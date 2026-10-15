#!/usr/bin/env sh
# MUTANT for G-POST-dark-readback (network=="unknown" before any dark call; a SEPARATE, LATER
# GET /v1/posture after POST /v1/provision/dark reports "dark", and a THIRD read, later still, reports
# "dark" again — a PERSISTED fact, not an echo).
#
# THE DEFECT: deletes s.darkAcknowledged.Store(true) from handleProvisionDark. The dark POST still
# responds 200 with {"acknowledged":true} — CONTRACT.md's own named failure mode ("a fix that returns
# 'dark' directly in handleProvisionDark's own response body... but stores nothing") — but nothing is
# persisted on the server, so every SUBSEQUENT, SEPARATE GET /v1/posture still reads network=="unknown"
# forever. This is exactly the "echoed, not persisted" shape P9 exists to catch.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/provision_refresh_dark.go"

unique='	s.darkAcknowledged.Store(true)'
if ! grep -qF "${unique}" "${f}"; then
  echo "mutant g-post-dark-readback-not-persisted: s.darkAcknowledged.Store(true) not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -ni -e 'print unless /^\ts\.darkAcknowledged\.Store\(true\)$/' "${f}"

if grep -qF "${unique}" "${f}"; then
  echo "mutant g-post-dark-readback-not-persisted: s.darkAcknowledged.Store(true) is still present — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: handleProvisionDark no longer persists the dark acknowledgment; /v1/posture's network stays \"unknown\" forever"
