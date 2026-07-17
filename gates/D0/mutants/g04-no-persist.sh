#!/usr/bin/env sh
# MUTANT (G0.4d) — never write the ledger, so `exercised` dies with the process.
# Then the ledger is a liveness probe, not a ledger — and someone hand-writes the
# status document again by Thursday.
set -e
perl -0pi -e 's/\tr\.exercised\[name\] = true\n\tr\.persist\(\)/\tr.exercised[name] = true/' core/capability/capability.go
exit 0
