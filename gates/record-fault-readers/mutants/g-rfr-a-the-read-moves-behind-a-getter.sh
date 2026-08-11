#!/usr/bin/env sh
# MUTANT (G-RFR-a, THE ONE-HOP CLOSURE) — the read is lifted into a getter, so the function that composes
# the operator's sentence no longer mentions the state at all.
#
# WHAT IT CERTIFIES. CONTRACT.md §6 exists because of REVIEW-r83's law arriving on this axis: a census keyed
# on a NAME goes quiet the moment the name moves one frame away. Lift `s.recordFault.Load()` into
# `func (s *server) recordFaultReason() *string` and a census over direct mentions sees ONE reader — the
# getter, which composes nothing — while the sentence the operator receives lives on untouched in a function
# the census no longer knows reads anything. So the arm adds ONE HOP: a direct reader whose result can carry
# TEXT makes its callers composers too. Nothing else in this unit exercises that code; without this mutant
# the hop is an unexecuted claim in a contract.
#
# WHAT THE ARM MUST DO HERE, PRECISELY. After the lift there are two functions in the census: the getter
# (a direct reader, ungraded — it is not in `rfrReaders`) and `recordBacked` (reached VIA the hop, and still
# graded, so G-RFR-b keeps driving the surfaces that show the sentence). The RED must name the getter and
# must NOT report `recordBacked` as missing — if the hop failed, the arm would instead say G-RFR-b grades a
# function that no longer reads the state, which is a different sentence about a different defect.
#
# WHY A REAL PERSON SHIPS IT — AND WHY IT IS NOT MERELY A REFACTOR. `recordBacked` composes a five-line
# sentence inside a handler closure. The tidy-up is obvious and someone will do it, and CONTRACT.md §5.6
# refuses it as a green for exactly this reason. Note what the refactor DOES to the exam: the composition
# is now reachable from anywhere, the census's subject has become a getter that says nothing, and the next
# reader can compose whatever it likes around a `*string` with no arm in the tree looking at it. The
# builder recorded the same thing from the other side (REPORT-24REC-P12 §2): a `recordFaultText()` helper
# is refused BY THE EXAM, not by restraint — this is the arm that refuses it.
#
# ANCHOR: `if fault := s.recordFault.Load(); fault != nil {` — the read, which is code, and `func main() {`
# for the insertion point. Prose-free (REVIEW-r89's law).
#
# EXPECTED RED: G-RFR-a — "1 function(s) READ the record fault and compose around it … recordFaultReason".
set -eu
f=cmd/scd/main.go

for probe in \
    'func main() {' \
    '		if fault := s.recordFault.Load(); fault != nil {'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rfr-a-the-read-moves-behind-a-getter: expected exactly one occurrence of '${probe}'" >&2
        echo "    in ${f}; found ${n}. Re-author this mutant against the current shape of the read." >&2
        exit 1
    fi
done
if grep -qF -- 'recordFaultReason' "${f}"; then
    echo "g-rfr-a-the-read-moves-behind-a-getter: ${f} already contains recordFaultReason, so this mutant" >&2
    echo "    cannot tell its own insertion from the product's. Re-author it under another name." >&2
    exit 1
fi

perl -0pi -e '
  my $getter = "// recordFaultReason hands on the appliance published record verdict, so the sentence its\n"
             . "// readers compose can be written in one place.\n"
             . "func (s *server) recordFaultReason() *string {\n"
             . "\treturn s.recordFault.Load()\n"
             . "}\n"
             . "\n";
  s/^func main\(\) \{/$getter . "func main() {"/me;
  s/\t\tif fault := s\.recordFault\.Load\(\); fault != nil \{/"\t\tif fault := s.recordFaultReason(); fault != nil {"/e;
' "${f}"

# VERIFY AGAINST CODE, both halves: the getter exists AND the composer no longer reads the state directly.
# Checking only the first would leave two direct readers and certify a different mutant than this one.
if ! grep -qF -- 'func (s *server) recordFaultReason() *string {' "${f}"; then
    echo "g-rfr-a-the-read-moves-behind-a-getter: the getter was NOT inserted." >&2
    exit 1
fi
if ! grep -qF -- '		if fault := s.recordFaultReason(); fault != nil {' "${f}"; then
    echo "g-rfr-a-the-read-moves-behind-a-getter: recordBacked still reads the state directly — the lift" >&2
    echo "    did not happen, so the one-hop closure is not what is being exercised." >&2
    exit 1
fi
n="$(grep -cF -- 's.recordFault.Load()' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rfr-a-the-read-moves-behind-a-getter: expected exactly ONE direct read after the lift (the" >&2
    echo "    getter's); found ${n}." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rfr-a-the-read-moves-behind-a-getter: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the read is behind a getter and the composer mentions the state nowhere"
exit 0
