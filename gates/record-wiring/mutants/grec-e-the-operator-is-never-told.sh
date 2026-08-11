#!/usr/bin/env sh
# MUTANT (G-REC-e, ARM 3 ALONE) — the surfaces refuse and the operator's only channel says nothing.
#
# `recordFault` is set, so /v1/transparency and /v1/worthalook stop serving the attacker's row on the
# running box — arm 2 is satisfied in full. What is gone is the LINE. `.run/scd.log` gains nothing about the
# record; the only place the verdict is ever written in words is the SSE response to whichever client
# happened to be asking, and that client is gone.
#
# WHY THIS IS A REAL DEFECT AND NOT BOOKKEEPING. docs/00 §5: the box has no terminal, ever. An operator who
# finds /v1/transparency answering 503 has been told THAT the appliance refuses; the sentence that says
# WHICH tamper, WHICH count the anchor attests and WHICH detector spoke exists only in the log. The remedy
# differs by detector — the boot verifier means *the trail was already broken when I opened it*, the writer
# means *it broke while I was serving*, which is the difference between a bad restore and a live intruder —
# and publishRecordFault's own comment says exactly that. Without the line, the operator has a dead
# appliance and no way to ask why.
#
# WHY A REAL PERSON SHIPS IT. The sentence is already going somewhere: the verb streams it, and
# `recordBacked` puts the full stored reason in every 503 body. From inside recordEnvelope the log call
# looks like a third copy of a sentence two channels already carry — and unlike those two, nobody is
# obviously reading it. Deduplicating it is a tidy-up, not a decision, which is precisely why it needs a
# gate rather than a reviewer's memory.
#
# WHY IT IS SEPARATE FROM grec-e-the-verdict-reaches-only-the-client: that one reds arms 2 and 3 together
# and so certifies the pair, not either half. This one holds the state publish fixed and removes the
# operator's channel alone.
#
# The store is written INLINE rather than through publishRecordFault, so attestRecord's own log line is
# untouched — G-REC-c still reads a boot-time verdict in the log, and G-REC-e's own baseline control (which
# fatals if the log names a tamper before anything is tampered) still reads what it always read.
#
# EXPECTED RED: arm 3 only.
#
# RE-ANCHORED 2026-08-11 (r89), same reason and same shape as
# grec-c-the-verifiers-error-is-swallowed: it was matching the WRITER constant's whole text, that constant
# was reworded at `cfe47287` (H-b88-1), and the mutant refused to apply. The anchor is now the call's
# detector-naming PREFIX plus its `, err)` terminator; the pre-check still requires exactly one of each
# publish site and the post-checks still prove the substitution took. The mutation is unchanged.
set -eu
f=cmd/scd/main.go

for probe in \
    's.publishRecordFault("the appliance'\''s own WRITER ' \
    's.publishRecordFault("the BOOT-TIME verifier ' \
    'func (s *server) publishRecordFault(detected string, err error) {'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "grec-e-the-operator-is-never-told: expected exactly one occurrence of '${probe}'" >&2
        echo "    in ${f}; found ${n}. The publish has been reshaped — re-author this mutant." >&2
        exit 1
    fi
done

# The WRITER's publish becomes a state write with no words. The BOOT verifier's publish is untouched.
perl -0pi -e '
  my $old = qr/\t\ts\.publishRecordFault\("the appliance.s own WRITER .*?, err\)\n/s;
  my $new = "\t\t// The surfaces refuse, which is the part that protects the operator. The sentence itself\n"
          . "\t\t// already reaches the caller in the SSE error and every 503 body carries the stored reason,\n"
          . "\t\t// so a third copy in the log is noise.\n"
          . "\t\treason := err.Error()\n"
          . "\t\ts.recordFault.Store(&reason)\n";
  s/$old/$new/;
' "${f}"

if grep -q 's.publishRecordFault("the appliance' "${f}"; then
    echo "grec-e-the-operator-is-never-told: the WRITER's publish is still there — the substitution did" >&2
    echo "    not apply, and an unapplied mutant that reports success is docs/04 #3." >&2
    exit 1
fi
if ! grep -q '		s.recordFault.Store(&reason)' "${f}"; then
    echo "grec-e-the-operator-is-never-told: the inline fault store was NOT inserted. Arm 2 would then red" >&2
    echo "    too, and this mutant is supposed to red arm 3 ALONE." >&2
    exit 1
fi
if ! grep -q 's.publishRecordFault("the BOOT-TIME verifier' "${f}"; then
    echo "grec-e-the-operator-is-never-told: the BOOT-TIME publish was removed. It must stay: G-REC-c reads" >&2
    echo "    its log line, and G-REC-e's baseline control is read against an ordinary boot." >&2
    exit 1
fi
if ! grep -q 'scd: RECORD DOES NOT ATTEST' "${f}"; then
    echo "grec-e-the-operator-is-never-told: publishRecordFault's log line is gone entirely. This mutant" >&2
    echo "    must leave the BOOT path's words standing — otherwise the RED cannot attribute to the" >&2
    echo "    WRITER's channel." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "grec-e-the-operator-is-never-told: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the writer's verdict becomes state, and the operator's only channel is told nothing"
exit 0
