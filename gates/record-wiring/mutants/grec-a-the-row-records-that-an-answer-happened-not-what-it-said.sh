#!/usr/bin/env sh
# MUTANT (G-REC-a2) — the record keeps the answer's PROVENANCE and drops its CONTENT.
#
# THE STORY. Someone reads `envelope.Envelope.Body` on the audit path and sees the whole answer sitting
# in the trail: every claim, verbatim, forever, on a box whose record is append-only and cannot be
# redacted. Size, retention, or a screening instinct — pick any of the three — and the audit row becomes
# a note instead of the answer. The envelope still goes through `envelope.New`; it keeps its id, its
# time, its kind, its class and its producer. It is a real row about a real answer.
#
# AND EVERY OTHER ARM OF THIS GATE STAYS GREEN, WHICH IS THE POINT. The count is right (a1). The kinds
# are right (a3). The docs/07 §4 shape is intact, id non-empty, time non-zero (a4). worthalook still
# surfaces entries with an id and a why (a5). A row COUNT cannot see this, and `H-b44-1` believed a row
# count plus kind/class/producer was all a gate could have — which is precisely why a2 exists and why
# this mutant is the one that proves a2 is load-bearing rather than decorative.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. a2's own failure text names this defect: *"a row
# minted beside the answer rather than the answer itself"*. `docs/01` calls the record *what the system
# has done*; a trail that records THAT an answer happened but not WHAT IT SAID cannot answer *"have I
# asked this before"*, cannot show an operator what the box told them, and cannot be diffed against a
# screenful. It is an audit trail of timestamps.
#
# Verified against CODE: the anchor is the CALL FORM in streamAnswer. `ans.Envelope` appears as an
# argument to `record` exactly once in the tree; the report arm's is `rep.Envelope` and is deliberately
# untouched, so a RED attributes to the ASK path's content and not to the recorder existing.
set -eu
f=cmd/scd/verbs.go

nans="$(grep -c 'record(r.Context(), ans.Envelope)' "${f}")"
if [ "${nans}" -ne 1 ]; then
    echo "grec-a-the-row-records-that-an-answer-happened-not-what-it-said: expected exactly one" >&2
    echo "    answer-record call in ${f}, found ${nans}. streamAnswer has been reshaped — re-author." >&2
    exit 1
fi

perl -0pi -e 's/\tif err := record\(r\.Context\(\), ans\.Envelope\); err != nil \{/\tauditRow := ans.Envelope\n\tauditRow.Body = []byte("answer served; body omitted from the audit trail")\n\tif err := record(r.Context(), auditRow); err != nil {/' "${f}"

if grep -q 'record(r.Context(), ans.Envelope)' "${f}"; then
    echo "grec-a-the-row-records-that-an-answer-happened-not-what-it-said: the served envelope is still" >&2
    echo "    the recorded envelope — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'auditRow.Body = \[\]byte(' "${f}"; then
    echo "grec-a-the-row-records-that-an-answer-happened-not-what-it-said: the body-stripping line was" >&2
    echo "    not written. A negative-only self-check is satisfied by the product merely MOVING." >&2
    exit 1
fi
if ! grep -q 'record(r.Context(), rep.Envelope)' "${f}"; then
    echo "grec-a-the-row-records-that-an-answer-happened-not-what-it-said: the REPORT arm was disturbed." >&2
    echo "    This mutant must leave it standing, or a RED cannot attribute to the answer's content." >&2
    exit 1
fi
exit 0
