#!/usr/bin/env sh
# MUTANT (G-RFR-a) — A SECOND READER OF THE FAULT IS ADDED, COMPOSES THE FALSE CLAIM, AND NO ARM GRADES IT.
#
# THIS IS THE PROPERTY, NOT THE SITE. 24REC-P12 is not "recordBacked's sentence was wrong"; it is that every
# enumeration in the 24REC arc was quantified over the PUBLISHERS of the state, so the constants its READERS
# compose were reachable by none of them. A fix that rewords one reader leaves the next one free to inherit
# the defect by default — and CONTRACT.md §5.1 names that as this unit's first refused green, because the arc
# has now fixed a sentence at the site in front of it three times (24REC-P8, 24REC-P10, H-b88-1).
#
# WHAT IS ADDED. A second method on *server that loads `recordFault` and composes an operator-facing line
# around it, carrying exactly the claim H-b88-1 corrected: that a verification ran and its answer was bad.
# It is the shape a diagnostics line takes. G-RFR-b never sees it — it drives the surfaces in `rfrReaders`,
# and this function is not there. Only the CENSUS can see it, which is the whole reason the census exists.
#
# WHY A REAL PERSON SHIPS IT. `docs/00` §5: the box has no terminal. Every round in this arc has ended with
# somebody wanting one more operator-visible sentence about the record — the log line, the SSE error, the
# 503 body, `/v1/status`. The next one is a one-line helper, written by reading the state's neighbours and
# copying the sentence that has been in this file the longest. The defect is not the wording; it is that
# nothing in the tree asks whether the new reader was graded.
#
# WHY THE FUNCTION IS UNCALLED, AND WHY THAT IS NOT A WEAKER MUTANT. G-RFR-a censuses what READS the state,
# not what runs — deliberately (its own comment: a reader wired only into a tagged build is still a reader).
# An uncalled composer is the exact state a half-finished diagnostics page is in when it is committed, and
# it must be caught THEN, not after somebody wires it to a route. Go compiles an unused method, so the
# appliance ships with it.
#
# ANCHOR: `func main() {` — the one structural landmark in this file no reword can move. Prose-free
# (REVIEW-r89's law).
#
# EXPECTED RED: G-RFR-a — "1 function(s) READ the record fault and compose around it, and NO ARM GRADES THE
# SENTENCE THEY COMPOSE: operatorRecordNote".
set -eu
f=cmd/scd/main.go

for probe in \
    'func main() {' \
    's.recordFault.Load()'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rfr-a-a-second-reader-inherits-the-defect: expected exactly one occurrence of '${probe}'" >&2
        echo "    in ${f}; found ${n}. Re-author this mutant against the current shape of the file." >&2
        exit 1
    fi
done
if grep -qF -- 'operatorRecordNote' "${f}"; then
    echo "g-rfr-a-a-second-reader-inherits-the-defect: ${f} already contains operatorRecordNote, so this" >&2
    echo "    mutant cannot tell its own insertion from the product's. Re-author it under another name." >&2
    exit 1
fi

perl -0pi -e '
  my $new = "// operatorRecordNote is one line about the record for the operator, on a box with no terminal.\n"
          . "func (s *server) operatorRecordNote() string {\n"
          . "\tif fault := s.recordFault.Load(); fault != nil {\n"
          . "\t\treturn \"the append-only record does not verify: \" + *fault\n"
          . "\t}\n"
          . "\treturn \"the append-only record attests\"\n"
          . "}\n"
          . "\n";
  s/^func main\(\) \{/$new . "func main() {"/me;
' "${f}"

# VERIFY AGAINST CODE. The declaration and the READ are both checked; the read is what the census keys on,
# and a mutant that inserted only a comment or only a signature would be a name pointing at nothing —
# docs/04 #3, the defect this whole mechanism was built to catch.
if ! grep -qF -- 'func (s *server) operatorRecordNote() string {' "${f}"; then
    echo "g-rfr-a-a-second-reader-inherits-the-defect: the second reader was NOT inserted." >&2
    exit 1
fi
n="$(grep -cF -- 's.recordFault.Load()' "${f}" || true)"
if [ "${n}" -ne 2 ]; then
    echo "g-rfr-a-a-second-reader-inherits-the-defect: expected TWO reads of the state after the mutation" >&2
    echo "    (recordBacked's and the inserted one); found ${n}. The census keys on the READ, so without" >&2
    echo "    it this mutant adds a function the arm is right to ignore." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rfr-a-a-second-reader-inherits-the-defect: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: a second reader composes the false claim and no arm grades it"
exit 0
