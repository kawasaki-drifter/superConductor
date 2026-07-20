#!/usr/bin/env sh
# MUTANT (G-VSUB-c, second form) — the ungroundable report line is SILENTLY BLANKED instead of surfaced
# as UNKNOWN. In AssembleReport (services/agent/report.go) `Text: Unknown` becomes `Text: ""`: the line's
# hole is passed off as an empty line rather than the honest UNKNOWN sentinel (docs/00 §2 — deleting/
# emptying the line hides a hole; UNKNOWN is the one string that admits it). This is the "dropped, not
# UNKNOWN" variant the CONTRACT §Mutants names alongside the drafted-prose variant.
#
# G-VSUB-c observes the EFFECT (∃ report line literally `UNKNOWN`) and goes RED: the ungroundable line
# came back blank, so no UNKNOWN line exists. services/agent STILL BUILDS (only a string literal changed;
# `Unknown` remains a legal unused package const) — the gate catches the hidden hole by the wire.
set -eu

perl -pi -e 's#Text: Unknown,#Text: "",#' services/agent/report.go

# Verify against CODE: the ungroundable line must now be blank, and the UNKNOWN sentinel gone.
if ! grep -qF 'Text: "",' services/agent/report.go; then
    echo "gvsub-c-unknown-blanked: mutation did not apply — line not blanked" >&2
    exit 1
fi
if grep -qF 'Text: Unknown,' services/agent/report.go; then
    echo "gvsub-c-unknown-blanked: original 'Text: Unknown,' still present" >&2
    exit 1
fi
exit 0
