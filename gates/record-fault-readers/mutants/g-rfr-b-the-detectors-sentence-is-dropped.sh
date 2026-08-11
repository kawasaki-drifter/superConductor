#!/usr/bin/env sh
# MUTANT (G-RFR-b, ITS ISOLATION) — the reader stops printing the detector's sentence, so the 503 is a
# CONSTANT and nothing in it varies with the member.
#
# WHAT IT CERTIFIES. G-RFR-b isolates the reader's constants as *the part that does not vary with the
# member* — the longest common prefix and suffix of two responses driven with two different members. That
# instrument has a precondition: the two responses must DIFFER. If they do not, "the constants" are the
# whole body, the vocabulary would be applied to text that includes the finding, and — worse — an appliance
# that has stopped saying anything member-specific would be graded as though it still did. The arm asserts
# that precondition and routes it (to gates/record-fault-truth G-RFT-a, whose property it actually is).
# This mutant is the reason that assertion is not decoration.
#
# ⭐ AND IT IS THE ONE HALF OF THE DELETION FAMILY THIS UNIT CAN SEE. Deleting the part the arm GRADES (the
# reader's own constant) leaves it green — MEASURED by the builder, REPORT-24REC-P12 §4 HOLE 2, and carried
# as CONTRACT.md §8.5. Deleting the part the arm does NOT grade (the detector's sentence, which is what
# makes the isolation possible) reds it here. The asymmetry is a property of the instrument and it is
# recorded rather than papered over.
#
# WHY A REAL PERSON SHIPS IT. `*fault` is `err.Error()` from services/knowledge — engine text on an operator
# surface, which is a live standing concern in this repository (24SPILL-P43's engine-words seam, 24SPILL-P46
# on the SENTENCE axis: a cold boot has been measured putting `(14)` and an absolute host path in front of an
# operator). Someone closing that family looks at a 503 that interpolates a raw SQLite-flavoured diagnostic
# and replaces it with a clean summary. The refusal still happens, the wording is still true of every member
# — and the operator has lost the only sentence that told them WHICH state they are in, which is precisely
# what this appliance's own constant now promises them ("the detector's own sentence follows, and IT is what
# says WHICH").
#
# ANCHOR: `*fault+`, the single interpolation point — structure, not prose (REVIEW-r89).
#
# EXPECTED RED: G-RFR-b — "answered BYTE-IDENTICALLY … this arm cannot separate the reader's constants from
# the publisher's sentence".
set -eu
f=cmd/scd/main.go

for probe in \
    'func (s *server) recordBacked(h http.HandlerFunc) http.HandlerFunc {' \
    '				*fault+'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rfr-b-the-detectors-sentence-is-dropped: expected exactly one occurrence of '${probe}'" >&2
        echo "    in ${f}; found ${n}. The reader has been reshaped — re-author this mutant." >&2
        exit 1
    fi
done

# The interpolation becomes a constant. The replacement text is deliberately free of CONTRACT.md §4's
# vocabulary — it is TRUE of every member — so the RED can only be the isolation's precondition failing.
perl -0pi -e '
  s/\t\t\t\t\*fault\+/"\t\t\t\t\"the record has not come back attested\"+"/e;
' "${f}"

if grep -qF -- '				*fault+' "${f}"; then
    echo "g-rfr-b-the-detectors-sentence-is-dropped: the detector's sentence is still interpolated — the" >&2
    echo "    substitution did not apply. An unapplied mutant that reports success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF -- '"the record has not come back attested"+' "${f}"; then
    echo "g-rfr-b-the-detectors-sentence-is-dropped: the constant replacement was NOT inserted." >&2
    exit 1
fi
if ! grep -qF -- 'http.StatusServiceUnavailable)' "${f}"; then
    echo "g-rfr-b-the-detectors-sentence-is-dropped: the refusal itself is gone. It must stay — otherwise" >&2
    echo "    the RED is the arm's 503 control and not its isolation." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rfr-b-the-detectors-sentence-is-dropped: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: every member of the published set now gets the same sentence, byte for byte"
exit 0
