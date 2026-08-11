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
# RE-AUTHORED 2026-08-01 (r46). IT HAD ROTTED, SILENTLY, AND G-REC-c WAS CERTIFIED BY NOTHING AT HEAD.
# The mutation used to delete `reason := err.Error()` + `s.recordFault.Store(&reason)` from inside
# attestRecord's `err != nil` branch. The 24REC-P8 fix (112712a1) lifted exactly those two lines OUT of
# attestRecord into the new `publishRecordFault`, so the branch now calls that helper instead: the old
# probe still counted ONE `s.recordFault.Store(&reason)` in the file (it had simply moved down a function)
# while the two-tab-indented pattern matched nothing. The mutant refused to apply and said so, which is
# the one thing that went right; the fix's own round never re-ran the pass. A mutant's mutation is A COPY
# OF A PRODUCT LINE, and only `--verify-applies` can see when the original has moved out from under it.
#
# THE RE-AUTHORED MUTATION IS THE SAME DEFECT AT THE SAME SEAM: attestRecord still calls VerifyRecord,
# still gets the error, still writes the whole verdict to the operator's log — and no longer publishes it
# as state. It mutates the CALL in attestRecord rather than the helper's body, and that choice is
# load-bearing: gutting `publishRecordFault` would take the WRITER's publish down with it and red G-REC-e
# for a reason that is not G-REC-c's.
#
# IT ALSO REDS G-REC-d, and that is honest rather than sloppy: G-REC-d's assertion is what the NEXT BOOT
# serves, and the next boot's verdict is precisely what this mutation stops publishing. Both reds are the
# same property — the boot-time verdict must become state — which is not the case the "one mutation, two
# gates" rule is about (that rule guards against a RED sourced in a DIFFERENT property, as deleting the
# VerifyRecord call would be: it would red G-REC-b's linker census too).
#
# Verified against CODE: the replaced call is matched inside attestRecord's `err != nil` branch; `log.Printf`
# still consumes `err`, so the mutated function compiles with no unused variable — a mutation that fails to
# build is a mutation that was never measured.
#
# RE-ANCHORED 2026-08-11 (r89). IT ROTTED AGAIN, at `cfe47287` (H-b88-1's reword), and was caught by the
# builder's own `--apply-all` rather than by anything in the loop. THE ANCHOR IS THE BUG, NOT THE REWORD:
# this mutant was matching the CONSTANT'S ENTIRE TEXT, and that constant is `24REC`'s most-edited sentence —
# three rewords in four rounds (24REC-P8, P11, H-b88-1), each of which rotted this script. The mutation this
# script performs does not depend on a single word of that text; it depends only on WHICH CALL SITE it is.
# So the anchor is now the call's DETECTOR-NAMING PREFIX plus its `, err)` terminator, non-greedy. The two
# publish sites are distinguished by exactly that prefix (`"the BOOT-TIME verifier ` vs `"the appliance's own
# WRITER `), the pre-check requires exactly ONE of them, and the post-checks below still verify the mutation
# took, that the sibling publish and the VerifyRecord call and the attesting arm all survive, and that the
# file still parses — so a widened anchor cannot silently swallow more than the call it names.
# ⚠️ This is not a weakening: the mutation applied is byte-for-byte the one r46 authored. What changed is
# what the script is allowed to be surprised by.
set -eu
f=cmd/scd/main.go

nst="$(grep -c 's.publishRecordFault("the BOOT-TIME verifier ' "${f}")"
nnil="$(grep -c 's.recordFault.Store(nil)' "${f}")"
nvr="$(grep -c 'st.VerifyRecord(ctx)' "${f}")"
if [ "${nst}" -ne 1 ] || [ "${nnil}" -ne 1 ] || [ "${nvr}" -ne 1 ]; then
    echo "grec-c-the-verifiers-error-is-swallowed: expected exactly one BOOT-TIME fault publish, one" >&2
    echo "    fault-clear and one VerifyRecord call in ${f}; found ${nst}, ${nnil}, ${nvr}. attestRecord" >&2
    echo "    has been reshaped — re-author this mutant against it." >&2
    exit 1
fi

# The boot-time verdict becomes a log line and nothing else.
perl -0pi -e '
  my $old = qr/\t\ts\.publishRecordFault\("the BOOT-TIME verifier .*?, err\)\n/s;
  my $new = "\t\t// An operator with a broken record still needs their box: the verdict is REPORTED and the\n"
          . "\t\t// appliance keeps serving. main() already reasoned this way once for the boot sweep.\n"
          . "\t\tlog.Printf(\"scd: RECORD DOES NOT ATTEST (24REC-P5) — the boot-time verifier walked the \"+\n"
          . "\t\t\t\"append-only record and it does not verify: %v\", err)\n";
  s/$old/$new/;
' "${f}"

if grep -q 's.publishRecordFault("the BOOT-TIME verifier' "${f}"; then
    echo "grec-c-the-verifiers-error-is-swallowed: the fault is still published — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'the boot-time verifier walked the ' "${f}"; then
    echo "grec-c-the-verifiers-error-is-swallowed: the replacement log line is NOT there. The verdict must" >&2
    echo "    still reach the operator's log, or the RED means 'the appliance went quiet' rather than 'the" >&2
    echo "    appliance served the forgery anyway'." >&2
    exit 1
fi
if ! grep -q 's.publishRecordFault("the appliance' "${f}"; then
    echo "grec-c-the-verifiers-error-is-swallowed: the WRITER's publish was removed too. This mutant must" >&2
    echo "    leave it standing: it is G-REC-e's property, not G-REC-c's." >&2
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
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "grec-c-the-verifiers-error-is-swallowed: ${f} does not parse after the mutation." >&2
    exit 1
fi
exit 0
