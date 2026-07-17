#!/usr/bin/env sh
# MUTANT (G0.4a) — Status() reports Exercised for everything.
# The most seductive bug in the ledger: a status that flatters the build.
set -e
perl -0pi -e 's/if r\.exercised\[n\] \{\n\t\t\tout\[n\] = Exercised\n\t\t\} else \{\n\t\t\tout\[n\] = NeverFired\n\t\t\}/out[n] = Exercised/' core/capability/capability.go
grep -q 'out\[n\] = NeverFired' core/capability/capability.go && exit 1 || exit 0
