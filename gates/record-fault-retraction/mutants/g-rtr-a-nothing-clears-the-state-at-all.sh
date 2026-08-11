#!/usr/bin/env sh
# MUTANT (G-RTR-a) — THE STATE BECOMES A ONE-WAY DOOR: NOTHING WRITES THE RETRACTION.
#
# WHAT IS DELETED. The single `s.recordFault.Store(nil)` in `attestRecord`'s `err == nil` branch — the only
# write in the entire package that ENDS this state. The detector still publishes, both channels still print a
# remedy, and no act any operator can perform ever clears the pointer again. The appliance refuses until the
# process dies, on a box with no terminal (`docs/00` §5).
#
# ⭐ WHY A REAL PERSON SHIPS IT, AND WHY IT IS THE MOST TEMPTING EDIT IN THIS FILE. It is `attestRecord`'s own
# `default:` branch reasoning, applied one case over. That branch does NOT clear the fault, on purpose and
# correctly: *"a read that established nothing cannot retire a verdict some earlier read established"*
# (`24REC-P10`, built and accepted). Somebody hardening this function against fault-laundering — exactly the
# concern `CONTRACT.md` §5.3 refuses a fix for — reads that comment, agrees with it, and makes the whole
# switch refuse to clear. The result is not a laundering hole; it is a state with no exit, and the sentences
# both channels print become false for every act at once.
#
# ⚠️ AND NOTHING ELSE IN THE TREE CATCHES IT. `gates/record-fault-truth` grades that a fault is DETECTED and
# PUBLISHED; `gates/record-fault-readers` grades what the readers SAY about it; `gates/record-wiring` grades
# the surfaces it costs. Nine rounds of this arc are quantified over detection, publication and wording —
# `CONTRACT.md` §1 — and a green over all of them survives a box that can never come back.
#
# WHAT THE ARM MUST DO. Report the census as EMPTY on the clearing axis and fail: a published state with no
# writer that retracts it. That branch is why `G-RTR-a` distinguishes CLEARS from SETS rather than counting
# writes — a count would still find `publishRecordFault`'s store and report a healthy-looking one.
#
# ANCHOR: the store expression, which is code. `s.recordFault.Store(nil)` occurs exactly ONCE in the file;
# the surrounding comments say *"attestRecord storing nil"* in prose and are deliberately not matched.
#
# EXPECTED RED: G-RTR-a — ""recordFault" is declared in …/cmd/scd and NOTHING CLEARS IT — 1 function(s)
# SET it."
set -eu
f=cmd/scd/main.go

n="$(grep -cF -- 's.recordFault.Store(nil)' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-a-nothing-clears-the-state-at-all: expected exactly one clearing write in ${f}; found ${n}." >&2
    echo "    If the count grew, this mutant no longer removes ALL of them and the census stays non-empty." >&2
    exit 1
fi
n="$(grep -cF -- 's.recordFault.Store(&reason)' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-a-nothing-clears-the-state-at-all: expected exactly one SETTING write in ${f}; found ${n}." >&2
    echo "    The arm's message counts it, and this mutant asserts the setter survives the mutation." >&2
    exit 1
fi

# ⚠️ ONE LINE, AND NOT /x. The statement is replaced by a comment, so `case err == nil:` keeps a body that a
# reader would take for a deliberate decision — which is what makes this the shippable version of the defect.
perl -0pi -e 's{\t\ts\.recordFault\.Store\(nil\)\n}{\t\t// the fault is left exactly where it was.\n}s;' "${f}"

# VERIFY AGAINST CODE, IN BOTH DIRECTIONS. The clearing write must be gone AND the setting write must remain:
# a mutation that removed both would leave a state nothing ever publishes, and the arm would red on its
# `declared` branch instead — a red about a different property.
if grep -qF -- 's.recordFault.Store(nil)' "${f}"; then
    echo "g-rtr-a-nothing-clears-the-state-at-all: the clearing write survives in ${f}." >&2
    exit 1
fi
if ! grep -qF -- 's.recordFault.Store(&reason)' "${f}"; then
    echo "g-rtr-a-nothing-clears-the-state-at-all: the SETTING write was removed too. This mutant must" >&2
    echo "    leave the state publishable, or the red below is about the wrong branch of the census." >&2
    exit 1
fi
if ! grep -qF -- 'recordFault atomic.Pointer[string]' "${f}"; then
    echo "g-rtr-a-nothing-clears-the-state-at-all: the state's declaration is gone from ${f}; the arm would" >&2
    echo "    report INCONCLUSIVE rather than the failure this mutant is about." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-a-nothing-clears-the-state-at-all: ${f} does not parse after the mutation." >&2
    exit 1
fi
