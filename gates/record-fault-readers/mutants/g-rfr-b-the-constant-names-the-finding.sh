#!/usr/bin/env sh
# MUTANT (G-RFR-b) — 24REC-P12 ITSELF, REPRODUCED: the reader's CONSTANT asserts a completed check with a
# bad answer, in front of a member for which no check completed.
#
# This is the defect the unit was opened for, put back through the smallest door it can come back through.
# `recordBacked` composes a per-call-site constant around a value whose published set is NOT constant, and
# the constant here claims *the append-only record does not verify* — a verification RAN and its answer was
# BAD. For 24REC-P11's third state (a cell the reader cannot scan) that is false in both particulars: no
# walk started and nothing was established about the trail. The sentence still lands on the operator's own
# client, on a box with no terminal, and the only act it goes on to name is destructive.
#
# WHY A REAL PERSON SHIPS IT. The 503's opening clause is the one place the appliance gets to say what is
# wrong in words an operator reads, and "does not verify" is what everything in this arc used to say — the
# internal prefix (`record verify:`, renamed at 24REC-P10), both publishers (reworded at H-b88-1,
# cfe47287), and this function itself for a whole round after the producer was corrected. Someone tightening
# a wordy refusal reaches for the shortest sentence that says the record is bad, and the shortest one is
# false of the member nobody was thinking about. That is not a hypothesis: it is what happened here, twice.
#
# WHERE IT LANDS IN THE INSTRUMENT. The inserted text does not vary with the member, so it lands in the
# longest common PREFIX of the two responses — the part CONTRACT.md §4 grades — and `does not verify` is
# the first phrase of §4's vocabulary.
#
# ANCHOR (REVIEW-r89's law: anchor the CALL SITE, not the sentence). The anchor is `*fault+` — the single
# point in this package where the detector's own sentence is interpolated into the reader's text. It is
# STRUCTURE, not prose: every reword of the surrounding constant leaves it standing, which is exactly the
# rot that cost three re-anchors at r89 when mutants matched the sentence instead of the site.
#
# EXPECTED RED: G-RFR-b, on the constant PREFIX, naming `does not verify`.
set -eu
f=cmd/scd/main.go

for probe in \
    'func (s *server) recordBacked(h http.HandlerFunc) http.HandlerFunc {' \
    '				*fault+'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rfr-b-the-constant-names-the-finding: expected exactly one occurrence of '${probe}'" >&2
        echo "    in ${f}; found ${n}. The reader has been reshaped — re-author this mutant against" >&2
        echo "    whatever interpolates the published fault now." >&2
        exit 1
    fi
done

# The FINDING claim goes in front of the detector's sentence, inside the constant.
perl -0pi -e '
  my $new = "\"the append-only record does not verify, so this surface is refused: \"+\n\t\t\t\t";
  s/\t\t\t\t\*fault\+/"\t\t\t\t" . $new . "*fault+"/e;
' "${f}"

# VERIFY AGAINST CODE. `does not verify` is already in this file THREE TIMES IN PROSE (recordBacked's own
# doc quotes the sentence it was corrected out of), so a grep for the phrase proves nothing at all. What is
# checked is the inserted CODE: a string literal terminated by Go's `+` operator.
if ! grep -qF -- '"the append-only record does not verify, so this surface is refused: "+' "${f}"; then
    echo "g-rfr-b-the-constant-names-the-finding: the finding claim was NOT inserted into the composed" >&2
    echo "    text. An unapplied mutant that reports success is docs/04 #3, inside the mechanism built" >&2
    echo "    to catch it." >&2
    exit 1
fi
if ! grep -qF -- '				*fault+' "${f}"; then
    echo "g-rfr-b-the-constant-names-the-finding: the detector's own sentence is no longer interpolated." >&2
    echo "    This mutant must add a false CONSTANT and leave the varying part alone — otherwise the RED" >&2
    echo "    is G-RFR-b's isolation failing, not its vocabulary biting." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rfr-b-the-constant-names-the-finding: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the reader's constant claims a verification ran and its answer was bad"
exit 0
