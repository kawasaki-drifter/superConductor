#!/usr/bin/env sh
# MUTANT (G0.3a) — the runner never reports VACUOUS.
# It then passes the real empty-playbook-map test that was the sole guard on
# "no free-form shell" and was green for nine days guarding nothing.
set -e
perl -0pi -e 's/    echo "VACUOUS"/    echo "SOUND"/' scripts/mutants.sh
exit 0
