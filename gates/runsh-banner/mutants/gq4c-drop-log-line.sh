#!/usr/bin/env sh
# MUTANT (G-Q4-c) — ONE line of the banner goes: the developer is no longer told where the log is. This is
# the realistic version of the vacuous fix. Nobody deletes a whole banner; somebody tidies a line.
#
# It exists because acceptance measured G-Q4-c green under exactly this: the gate searched the whole
# file's emitter lines for `.run/scd.log`, and `:165`'s boot-failure `die` mentions it — so the banner
# could lose the line and the gate would credit an error path for it. The token being present SOMEWHERE
# is a proxy; the banner naming it is the effect. G-Q4-c is now anchored to the banner block.
#
# G-Q4-c must go RED.
set -eu

perl -ni -e 'print unless m{^printf .  log     : \.run/scd\.log}' scripts/run.sh

if grep -qF "printf '  log     :" scripts/run.sh; then
    echo "gq4c-drop-log-line: mutation did not apply — the banner still names the log" >&2
    exit 1
fi
# The banner itself must SURVIVE — otherwise this is the delete-banner mutant wearing another name, and
# it would certify nothing about the anchoring.
if ! grep -q 'superConductor is up' scripts/run.sh; then
    echo "gq4c-drop-log-line: too much was deleted — the banner is gone; wrong mutant" >&2
    exit 1
fi
# ...and the string must still be reachable elsewhere in the file's emitter lines, because that is the
# whole point: a file-wide search would still find it and stay green.
if ! grep -qE "^\s*die .*\.run/scd\.log" scripts/run.sh; then
    echo "gq4c-drop-log-line: no non-banner emitter mentions .run/scd.log — this mutant no longer" >&2
    echo "                    distinguishes a banner-anchored check from a file-wide one" >&2
    exit 1
fi
exit 0
