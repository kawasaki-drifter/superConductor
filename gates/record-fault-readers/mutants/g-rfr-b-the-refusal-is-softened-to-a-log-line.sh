#!/usr/bin/env sh
# MUTANT (G-RFR-b, ITS SECOND CONTROL ALONE) — the reader still READS the fault, and the surface serves
# anyway. The verdict becomes a log line and the operator's client gets 200.
#
# WHAT IT CERTIFIES. G-RFR-b's whole subject is the sentence a REFUSAL carries, so the arm asserts that each
# member of the published set reaches the reader AS A REFUSAL (503) before it grades a word of it. Without
# that control the arm is satisfiable by a box that never refuses at all: there would be no 503 body, the
# two members would produce identical 200s, and an arm that only forbade phrases would have nothing to read
# and nothing to complain about. This mutant is what makes that control mean something.
#
# WHY THE CENSUS MUST STAY GREEN, AND WHY THE READ IS DELIBERATELY LEFT IN. `recordFault` is still loaded and
# still consumed, so G-RFR-a's census is untouched and reports `recordBacked  READS it  graded by G-RFR-b`
# exactly as it does on the clean tree. The RED is therefore attributable to G-RFR-b's control and not to
# the quantifier arm — a mutant that reds both certifies the pair, not either half (REVIEW-r88's law).
#
# WHY A REAL PERSON SHIPS IT. This is the softening `gates/record-wiring`'s grec-d names on the other
# detector and it is the most sympathetic bug in this file: 24REC-Q1 — what a record fault should COST — is
# an OPEN OPERATOR QUESTION, and "we refuse five surfaces, including the three verbs, until reboot" is a
# heavy answer nobody has ratified. A builder who reads that row and decides the honest interim is to TELL
# rather than REFUSE has softened a detector's consequence to a warning while every arm that reads the
# sentence still reads a perfectly-worded one. `recordBacked`'s own doc says why it is wrong — *a detector
# whose error is swallowed is worth exactly what a detector with no caller is worth* (24REC-P5's ACT half).
#
# ANCHOR: the function signature plus the `http.Error(…, http.StatusServiceUnavailable)` + `return` SHAPE.
# Structure, not prose (REVIEW-r89): the composed sentence may be reworded to any length and this still
# lands. `http.StatusServiceUnavailable` occurs exactly once in the file, which is what makes the post-check
# below able to prove the refusal is gone rather than merely moved.
#
# EXPECTED RED: G-RFR-b — "member %q did not reach %s as a refusal (got 200)".
set -eu
f=cmd/scd/main.go

for probe in \
    'func (s *server) recordBacked(h http.HandlerFunc) http.HandlerFunc {' \
    'http.StatusServiceUnavailable)' \
    's.recordFault.Load()'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rfr-b-the-refusal-is-softened-to-a-log-line: expected exactly one occurrence of" >&2
        echo "    '${probe}' in ${f}; found ${n}. The refusal has been reshaped — re-author this mutant." >&2
        exit 1
    fi
done

# The 503 becomes a log line. `fault` and `r` stay used, so nothing here is a compile-error mutation.
perl -0pi -e '
  my $new = "\t\t\t// 24REC-Q1 has not been answered: refusing five surfaces until the box is rebooted is a\n"
          . "\t\t\t// cost nobody ratified. Tell the operator instead of standing in their way.\n"
          . "\t\t\tlog.Printf(\"scd: serving %s while the record has not come back attested: %s\", r.URL.Path, *fault)\n";
  # SCOPED TO recordBacked BY ITS SIGNATURE. `\t\t\thttp.Error(w, ` occurs TWICE in this file (the other
  # is the 401), so an unscoped non-greedy match would begin at whichever came first and swallow every
  # line between it and the 503. The signature occurs once and the match must start there.
  s/(func \(s \*server\) recordBacked\(h http\.HandlerFunc\) http\.HandlerFunc \{.*?)\t\t\thttp\.Error\(w, .*?http\.StatusServiceUnavailable\)\n\t\t\treturn\n/$1$new/s;
' "${f}"

if grep -qF -- 'http.StatusServiceUnavailable' "${f}"; then
    echo "g-rfr-b-the-refusal-is-softened-to-a-log-line: the 503 is still there — the substitution did not" >&2
    echo "    apply, and an unapplied mutant that reports success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF -- 'log.Printf("scd: serving %s while the record has not come back attested: %s", r.URL.Path, *fault)' "${f}"; then
    echo "g-rfr-b-the-refusal-is-softened-to-a-log-line: the log line was NOT inserted." >&2
    exit 1
fi
if ! grep -qF -- 's.recordFault.Load()' "${f}"; then
    echo "g-rfr-b-the-refusal-is-softened-to-a-log-line: the READ of the fault is gone. It must stay:" >&2
    echo "    G-RFR-a's census must remain green so this RED attributes to G-RFR-b's refusal control" >&2
    echo "    alone, not to the quantifier arm." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rfr-b-the-refusal-is-softened-to-a-log-line: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the record fault is logged and the surface serves"
exit 0
