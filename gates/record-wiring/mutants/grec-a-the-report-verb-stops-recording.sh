#!/usr/bin/env sh
# MUTANT (G-REC-a) — the writer is wired into ASK and COMPUTE and not into REPORT.
#
# THE STORY, AND IT IS THE ORDINARY ONE. The recorder lands verb by verb. Ask goes first because it is
# the verb everyone drives; compute follows because its own comment argues the ordering; report is the
# quiet one and the block never gets written — or it gets written and then lost in a rebase of
# streamReport, which is the function that changed most in the 24REDACT rounds. Nothing about the result
# looks wrong: /v1/report still screens, still streams, still emits its one authoritative envelope, and
# /v1/transparency is not empty, so every surface an operator or a shape gate looks at is populated.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. G-REC-a3's own failure text names this defect:
# "a writer wired into one verb and not the others records half of what the appliance did, and the half
# it omits is invisible on the operator's own audit surface." docs/01 names BOTH — *every question,
# answer, citation set, computation and report*. An audit trail missing every report is not a partial
# audit trail; it is one that cannot be told apart from an appliance that was never asked for a report.
#
# THE ASK ARM IS DELIBERATELY LEFT STANDING. That is what makes a RED here attribute to the report verb
# rather than to "the recorder is gone" — the same construction gates/L2.2's two provenance-arm mutants
# use. A mutant that removed both would be indistinguishable from the original 24REC-P4 finding.
#
# Verified against CODE, not against comments: the anchor is the CALL FORM `record(r.Context(),
# rep.Envelope)` — the paren is what makes it code, and `rep.Envelope` appears nowhere else as an
# argument to `record`. The comment above the block is matched as a SHAPE so that rewording it does not
# rot this mutant.
set -eu
f=cmd/scd/verbs.go

nrep="$(grep -c 'record(r.Context(), rep.Envelope)' "${f}")"
nans="$(grep -c 'record(r.Context(), ans.Envelope)' "${f}")"
if [ "${nrep}" -ne 1 ] || [ "${nans}" -ne 1 ]; then
    echo "grec-a-the-report-verb-stops-recording: expected exactly one report-record call and one" >&2
    echo "                                        answer-record call in ${f}; found ${nrep} and ${nans}." >&2
    echo "                                        The verb engine has been reshaped — re-author." >&2
    exit 1
fi

perl -0pi -e 's/\t(?:\/\/[^\n]*\n\t)*if err := record\(r\.Context\(\), rep\.Envelope\); err != nil \{\n(?:[^\n]*\n)*?\t\}\n\n//' "${f}"

if grep -q 'record(r.Context(), rep.Envelope)' "${f}"; then
    echo "grec-a-the-report-verb-stops-recording: the report's record call survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'record(r.Context(), ans.Envelope)' "${f}"; then
    echo "grec-a-the-report-verb-stops-recording: the ASK arm was removed too. This mutant must leave it" >&2
    echo "                                        standing, or a RED cannot attribute to the report verb." >&2
    exit 1
fi
exit 0
