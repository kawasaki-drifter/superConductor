#!/usr/bin/env sh
# MUTANT (G-RFT-c1) — the tamper verdict is still detected, still logged, still worded exactly as it is
# today, and STOPS BECOMING THE APPLIANCE'S PUBLISHED STATE.
#
# ⭐ THIS IS 24REC-P8's OWN DEFECT, REPRODUCED. That finding was graded HIGH and its law is in this
# project's memory as *A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED*. It is exactly the class docs/04
# names: the mechanism is present, reachable and correct, and its result reaches nobody who can act.
#
# THE STORY. `publishRecordFault` does two things in four lines — stores the reason, and logs it. Somebody
# reworking the operator's log line, or moving `recordFault` behind an accessor, or "simplifying" a
# function whose name says publish and whose body reads like a logger, drops the Store and keeps the
# Printf. The operator's log is IDENTICAL afterwards, byte for byte, including the word REFUSED in the
# sentence — so the one channel a human reads still says the surfaces are refused while they are being
# served. Both detectors still call it. Every unit test that asserts a verdict is detected still passes.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. G-RFT-c1 is the arm that says *a record this gate
# genuinely tampered, present at boot, makes /v1/transparency and /v1/worthalook REFUSE* — the half without
# which "the surfaces stay up" (c2) is satisfied by never publishing at all. Under this mutation the box
# boots over a record with a row deleted behind the append-only surface and serves it 200 as fact.
#
# ⚠️ IT DOES NOT TOUCH THE DISCRIMINATION. `attestRecord`'s `errors.Is` guard, `recordEnvelope`'s guard and
# `unattested` are all untouched, so G-RFT-a stays green under it and the RED attributes to the PUBLICATION
# HOP and not to the classification. That separation is the whole reason CONTRACT.md §4 splits a from c.
#
# Verified against CODE: the anchor is the STATEMENT `s.recordFault.Store(&reason)`, which appears exactly
# once in the file. `reason` is kept live by `_ = reason` so the mutation compiles and so the deletion is
# of the PUBLICATION and not of the computation.
set -eu
f=cmd/scd/main.go

before="$(grep -c 's.recordFault.Store(&reason)' "${f}")"
if [ "${before}" -ne 1 ]; then
    echo "g-rft-c1-the-verdict-reaches-the-log-and-nobody-else: expected exactly one publication statement" >&2
    echo "                                                     in ${f}; found ${before}. publishRecordFault" >&2
    echo "                                                     has been reshaped — re-author." >&2
    exit 1
fi
if [ "$(grep -c 'log.Printf("scd: RECORD DOES NOT ATTEST' "${f}")" -ne 1 ]; then
    echo "g-rft-c1-the-verdict-reaches-the-log-and-nobody-else: the operator log line this mutant must" >&2
    echo "                                                     LEAVE STANDING is not there. Without it the" >&2
    echo "                                                     RED cannot attribute to the publication." >&2
    exit 1
fi
if [ "$(grep -c 'errors.Is(err, knowledge.ErrRecordUnattested)' "${f}")" -ne 2 ]; then
    echo "g-rft-c1-the-verdict-reaches-the-log-and-nobody-else: expected both detectors' sentinel guards to" >&2
    echo "                                                     be present and untouched by this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\ts\.recordFault\.Store\(&reason\)\n/\t_ = reason \/\/ MUTANT (g-rft-c1): computed, logged, never published\n/' "${f}"

if grep -q 's.recordFault.Store(&reason)' "${f}"; then
    echo "g-rft-c1-the-verdict-reaches-the-log-and-nobody-else: the publication survived — mutation did" >&2
    echo "                                                     not apply." >&2
    exit 1
fi
if ! grep -q 'MUTANT (g-rft-c1): computed, logged, never published' "${f}"; then
    echo "g-rft-c1-the-verdict-reaches-the-log-and-nobody-else: the replacement is not there either — the" >&2
    echo "                                                     edit landed somewhere unintended." >&2
    exit 1
fi
if [ "$(grep -c 'log.Printf("scd: RECORD DOES NOT ATTEST' "${f}")" -ne 1 ]; then
    echo "g-rft-c1-the-verdict-reaches-the-log-and-nobody-else: the log line was removed too. This mutant" >&2
    echo "                                                     must leave it standing." >&2
    exit 1
fi
if [ "$(grep -c 'errors.Is(err, knowledge.ErrRecordUnattested)' "${f}")" -ne 2 ]; then
    echo "g-rft-c1-the-verdict-reaches-the-log-and-nobody-else: a sentinel guard moved. This mutant must" >&2
    echo "                                                     leave the DISCRIMINATION alone, or the RED" >&2
    echo "                                                     cannot attribute to the publication hop." >&2
    exit 1
fi
exit 0
