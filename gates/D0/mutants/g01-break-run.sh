#!/usr/bin/env sh
# MUTANT (G0.1) — `just run` no longer serves.
#
# A previous build had NO WAY TO RUN IT FOR SIX WEEKS and nobody noticed: every proof launched
# binaries inside a test and tore them down. This makes run.sh a no-op, so the stack never
# comes up, /v1/status never answers, and G0.1 must go red.
#
# FIXED AT ACCEPTANCE (twice). The first version used `perl -0pi`: -0 slurps the file as one
# record, so $. is always 1, the `if $. == 2` guard never fired, and the mutant changed nothing
# while reporting success. A mutant that does not mutate is a name pointing at nothing
# (docs/04 #3) — precisely what G0.3c exists to catch, and it caught this.
#
# The SECOND version verified with `grep -qx 'exit 0'`, which would pass without the mutation
# if run.sh ever gained an `exit 0` line anywhere. A verify that can pass without the thing it
# verifies is the vacuity this whole directory hunts. Now anchored to the exact line.
set -eu

perl -pi -e 'print "exit 0\n" if $. == 2 && !$done++' scripts/run.sh

# The mutation is line 2, exactly. Nothing else counts as having applied it.
if [ "$(sed -n '2p' scripts/run.sh)" != "exit 0" ]; then
    echo "g01-break-run: mutation did not apply at line 2" >&2
    exit 1
fi
exit 0
