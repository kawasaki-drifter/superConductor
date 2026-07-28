#!/usr/bin/env sh
# MUTANT (G-Q4-c, the existence half) — `scripts/run-stop.sh` is retired exactly the way `app/` was in
# 35ccdca: the file goes, the instruction that names it stays. This is the defect Q4 exists for, aimed at
# the instruction the banner KEEPS rather than the one it dropped.
#
# It certifies the second assertion in G-Q4-c (the os.Stat), which the four-token text check cannot reach:
# without it, "the banner still says run-stop.sh" would be satisfied by a banner naming a file nobody can
# run — the same shape, one directory over.
#
# G-Q4-c must go RED.
set -eu

rm -f scripts/run-stop.sh

if [ -e scripts/run-stop.sh ]; then
    echo "gq4c-retire-runstop: mutation did not apply — scripts/run-stop.sh is still on disk" >&2
    exit 1
fi
# The banner must still NAME it — otherwise this mutant is testing the text check, not the existence one.
if ! grep -qF 'scripts/run-stop.sh' scripts/run.sh; then
    echo "gq4c-retire-runstop: run.sh no longer names scripts/run-stop.sh — wrong half under test" >&2
    exit 1
fi
exit 0
