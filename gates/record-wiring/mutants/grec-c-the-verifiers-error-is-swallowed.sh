#!/usr/bin/env sh
# MUTANT (G-REC-c) — the appliance calls the verifier, LOGS the tamper, and serves the forgery anyway.
#
# THE STORY, AND IT IS THE COMMONEST SHAPE IN THIS WHOLE TREE. Someone decides a boot-time verdict should
# not be allowed to take five surfaces down — an operator with a broken record still needs their box, and
# `main()` already reasoned exactly that way once for the boot sweep (*"it converts a leak into an
# appliance that can never come up"*). So the refusal is softened to a log line. The verifier still runs
# on every boot and every store swap. The log still says RECORD DOES NOT ATTEST, in full, with the chain
# break named. `just tripwire` still reads green. Nothing is dead code and nothing was deleted by mistake.
#
# WHY IT IS THIS MUTATION AND NOT A DELETED CALL. Deleting the `attestRecord` call would red G-REC-b as
# well, because the symbol would leave the shipped binary — one defect reddening two gates, which
# attributes to neither. This one leaves `VerifyRecord` reachable from `main` and G-REC-b GREEN, so the
# RED is G-REC-c's alone and it means precisely what G-REC-c is for: *a production path calls VerifyRecord
# AND ACTS ON ITS ERROR* (24REC-P5 fix property 1). A detector whose error is swallowed is worth exactly
# what a detector with no caller is worth, which is what four rounds of 24REC work found out the long way.
#
# THE ATTESTING ARM IS LEFT STANDING. `s.recordFault.Store(nil)` on the success path is untouched, so the
# mutation is the ACT half and nothing else — and a green record still clears the fault, which is what
# keeps this a fault-handling defect rather than a broken boot.
#
# Verified against CODE: both deleted lines are inside `attestRecord`'s `err != nil` branch, matched by
# their exact statement forms. `log.Printf` is deliberately preserved and still consumes `err`, so the
# mutated function compiles with no unused variable — a mutation that fails to build is a mutation that
# was never measured.
set -eu
f=cmd/scd/main.go

nst="$(grep -c 's.recordFault.Store(&reason)' "${f}")"
nnil="$(grep -c 's.recordFault.Store(nil)' "${f}")"
nvr="$(grep -c 'st.VerifyRecord(ctx)' "${f}")"
if [ "${nst}" -ne 1 ] || [ "${nnil}" -ne 1 ] || [ "${nvr}" -ne 1 ]; then
    echo "grec-c-the-verifiers-error-is-swallowed: expected exactly one fault-publish, one fault-clear and" >&2
    echo "    one VerifyRecord call in ${f}; found ${nst}, ${nnil}, ${nvr}. attestRecord has been" >&2
    echo "    reshaped — re-author this mutant against it." >&2
    exit 1
fi

perl -0pi -e 's/\t\treason := err\.Error\(\)\n\t\ts\.recordFault\.Store\(&reason\)\n//' "${f}"

if grep -q 's.recordFault.Store(&reason)' "${f}"; then
    echo "grec-c-the-verifiers-error-is-swallowed: the fault is still published — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'st.VerifyRecord(ctx)' "${f}"; then
    echo "grec-c-the-verifiers-error-is-swallowed: the VerifyRecord CALL was removed. This mutant must" >&2
    echo "    leave it standing: a deleted call is G-REC-b's question and reds two gates for one defect." >&2
    exit 1
fi
if ! grep -q 's.recordFault.Store(nil)' "${f}"; then
    echo "grec-c-the-verifiers-error-is-swallowed: the ATTESTING arm was removed too. This mutant must" >&2
    echo "    leave it standing, or the RED cannot attribute to the error path." >&2
    exit 1
fi
exit 0
