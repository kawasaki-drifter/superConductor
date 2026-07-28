#!/usr/bin/env sh
# MUTANT (G-Q4-a) — the dead instruction moves into the header block, which `scripts/run.sh --help`
# PRINTS. Measured, not assumed: `:46` is `sed -n '2,30p' "$0" | sed 's/^# \{0,1\}//'`, so lines 2-30 of
# the file ARE the help text. A `#` in column 1 does not make a line a comment here; it makes it the
# script's documented user interface with a one-character prefix.
#
# This is the most likely place for the SAME defect to come back. The builder deleted the banner copy and
# recorded (REPORT-Q4-runsh-banner.md F-Q4-1) that the identical claim survives at `:6` — "one comment
# character away". A developer moving a stale instruction from the banner into the header is doing
# ordinary tidying, and the result is still printed at every `run.sh --help`.
#
# G-Q4-a must go RED.
set -eu

perl -pi -e "s{^#   Usage:}{#   Launch the operator app:\n#     cd app \&\& ./scd-ui\n#\n#   Usage:}" scripts/run.sh

# Verify by EFFECT, not by reading the file back: the assertion is that the script SHOWS this to a human.
if ! bash scripts/run.sh --help 2>/dev/null | grep -qF 'cd app && ./scd-ui'; then
    echo "gq4a-help-header-cd: mutation did not apply — run.sh --help does not print the instruction" >&2
    exit 1
fi
if [ -d app ]; then
    echo "gq4a-help-header-cd: app/ EXISTS — this mutant is not a defect on this tree" >&2
    exit 1
fi
exit 0
