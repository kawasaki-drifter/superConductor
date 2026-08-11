#!/usr/bin/env sh
# MUTANT (G-REC-e, ARM 2 ALONE) — the operator is TOLD and the surfaces keep serving the forgery.
#
# The writer detects the tamper and writes the full verdict to `.run/scd.log`, in the operator's own words,
# naming the record. What it does not do is make it the appliance's STATE: `recordFault` stays nil, so
# `recordBacked` keeps admitting /v1/transparency and /v1/worthalook, which keep answering 200 with the
# attacker's row until the next reboot.
#
# WHY THIS MUTANT EXISTS SEPARATELY FROM grec-e-the-verdict-reaches-only-the-client. That one removes the
# publish entirely and reds arms 2 and 3 together, so it certifies the pair and neither one alone. G-REC-e
# makes TWO assertions about what "published" means — the surfaces stop serving it as fact, AND the
# operator's only channel carries it — and N perturbable clauses need N mutants. This one leaves arm 3
# satisfied and attacks arm 2 alone.
#
# WHY A REAL PERSON SHIPS IT, AND IT IS THE COMMONEST SHAPE IN THIS TREE (the same one
# grec-c-the-verifiers-error-is-swallowed reproduces one seam over): a verdict computed on the write path
# can be wrong — 24REC-P7 is OPEN and says so — and taking every surface and every verb down on a
# possibly-wrong verdict, mid-answer, on a box with no terminal, is a real cost. "Log it loudly, let the
# operator decide" is the reasonable-sounding move that leaves the audit surfaces serving a fabricated entry
# as fact. A logged verdict is a verdict the operator must be watching for; a refused surface is one they
# cannot miss.
#
# The log line is deliberately the fix's own sentence, `%v`-carrying the same error, so arm 3's phrase set is
# satisfied by TEXT THAT IS REALLY THERE rather than by luck — the RED below can then only be arm 2's.
#
# EXPECTED RED: arm 2 only. Arm 1 stays green (nothing is published as state, so nothing false is), arm 3
# stays green (the line is there), and the failure names the surfaces exactly.
#
# RE-ANCHORED 2026-08-11 (r89) — the WRITER constant was reworded at `cfe47287` (H-b88-1 §2, the site the
# ruling did NOT name) and this script's whole-text anchor stopped matching. Anchor is now the call's
# detector-naming prefix plus `, err)`. The mutation is unchanged, and so is its replacement log line: it
# still carries `RECORD DOES NOT ATTEST` and the writer's own words, so arm 3 stays satisfied by text that
# is really there and the RED can only be arm 2's.
set -eu
f=cmd/scd/main.go

for probe in \
    'if err != nil && errors.Is(err, knowledge.ErrRecordUnattested) {' \
    's.publishRecordFault("the appliance'\''s own WRITER ' \
    'func (s *server) publishRecordFault(detected string, err error) {'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "grec-e-the-verdict-is-logged-but-never-published: expected exactly one occurrence of" >&2
        echo "    '${probe}' in ${f}; found ${n}. recordEnvelope has been reshaped — re-author this mutant." >&2
        exit 1
    fi
done

# The publish becomes a log line. Same detection, same discrimination, same sentence to the operator — only
# `recordFault` is never set.
perl -0pi -e '
  my $old = qr/\t\ts\.publishRecordFault\("the appliance.s own WRITER .*?, err\)\n/s;
  my $new = "\t\t// SOFTENED (24REC-P7): the write-path verdict is REPORTED, not published as state — a verdict\n"
          . "\t\t// that can be wrong must not take every surface and every verb down mid-answer.\n"
          . "\t\tlog.Printf(\"scd: RECORD DOES NOT ATTEST — the appliance\x27s own WRITER refused to extend the \"+\n"
          . "\t\t\t\"record: rows moved behind the append-only surface after the last attestation, and the \"+\n"
          . "\t\t\t\"write path detected it (24REC-P8): %v\", err)\n";
  s/$old/$new/;
' "${f}"

if grep -q 's.publishRecordFault("the appliance' "${f}"; then
    echo "grec-e-the-verdict-is-logged-but-never-published: the WRITER's publish is still there — the" >&2
    echo "    substitution did not apply, and an unapplied mutant that reports success is docs/04 #3." >&2
    exit 1
fi
if ! grep -q 'the appliance.s own WRITER refused to extend the ' "${f}"; then
    echo "grec-e-the-verdict-is-logged-but-never-published: the replacement log line is NOT there. Arm 3" >&2
    echo "    would then red as well, and this mutant is supposed to red arm 2 ALONE." >&2
    exit 1
fi
if ! grep -q 'func (s \*server) publishRecordFault(detected string, err error) {' "${f}"; then
    echo "grec-e-the-verdict-is-logged-but-never-published: publishRecordFault was removed; attestRecord" >&2
    echo "    calls it and G-REC-c reads its effect." >&2
    exit 1
fi
if ! grep -q 'if err != nil && errors.Is(err, knowledge.ErrRecordUnattested) {' "${f}"; then
    echo "grec-e-the-verdict-is-logged-but-never-published: the DISCRIMINATION was removed. It must stay:" >&2
    echo "    arm 1 must remain green so this mutant's RED attributes to arm 2." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "grec-e-the-verdict-is-logged-but-never-published: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the writer's verdict is logged in full and never becomes the appliance's state"
exit 0
