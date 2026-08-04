#!/usr/bin/env sh
# MUTANT for G-STG-c (the fourth half's observation is INDEPENDENT and can DISAGREE with its destruction).
#
# THE DEFECT: Gone is hard-wired to "gone". CONTRACT.md §3 names this as the cheapest way to green every
# other gate in the unit, and it is not hypothetical — it is 24ZERO-P3 one half over, where Zeroize
# returning nil left 7/7 GREEN over a readable mission. cryptoshred.Shred then finds no survivor however
# the destruction went, and /v1/operator/zeroize answers 200 {"zeroized":true} over mission plaintext on
# durable storage. That is the pass-37 measurement verbatim.
#
# EFFECT: Gone reports the staging dir empty while six canary-bearing artefacts are in it -> G-STG-c RED.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-c: $f missing" >&2; exit 1; }

# ⚠️ RE-AUTHORED r59 (rot repair), AND THE ROT IS INSTRUCTIVE. The mutation itself never broke. What broke
# was the over-apply self-check below, which read `if grep -qF 'stagingPlaintextGone(dir)'` — "the real
# observation is still wired in". TRACKB-SEAL Session 1 added a FIFTH half (`ComputeHalf`, the compute
# working root) that legitimately and correctly uses the same idiom, so after mutating the FOURTH half the
# grep still matched — the fifth one — and this mutant reported ROTTED over a mutation that had applied
# perfectly. ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION, and the repair is to MEASURE
# the property (which half did I change, and is exactly one changed?) rather than to loosen the grep.
#
# The anchor is now the half's own NAME, so a sixth half cannot make this mutant apply to the wrong one.
anchor='		Name:    "provisioned staging corpus",'
if ! grep -qF "${anchor}" "$f"; then
    echo "mutant g-stg-c: the fourth half (\"provisioned staging corpus\") is not in $f — the mutant has" >&2
    echo "                ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

before="$(grep -cF 'return stagingPlaintextGone(dir, operatorSupplied) },' "$f" || true)"

# Anchored INSIDE StagingHalf, by its Name line: only the fourth half's Gone is rewired.
perl -0pi -e 's#(Name:    "provisioned staging corpus",\n(?:.*\n)*?\t\tGone:    func\(\) \(bool, error\) \{ )return stagingPlaintextGone\(dir, operatorSupplied\)( \},)#${1}return true, nil${2} // MUTANT g-stg-c: the observation cannot disagree — it never looks#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-c' "$f" || { echo "mutant g-stg-c: marker not present after mutation" >&2; exit 1; }

# EXACTLY ONE half lost its observation, and it is the fourth. Counting rather than grepping for absence is
# what makes this survive the arrival of a sixth half — the edit that rotted the previous form.
after="$(grep -cF 'return stagingPlaintextGone(dir, operatorSupplied) },' "$f" || true)"
if [ "$((before - after))" -ne 1 ]; then
    echo "mutant g-stg-c: expected EXACTLY ONE half to lose its real observation; ${before} before," >&2
    echo "                ${after} after. Either the mutation missed, or it hit more than the fourth half." >&2
    exit 1
fi
if ! perl -0777 -ne 'exit(/Name:    "provisioned staging corpus",(?:.*\n)*?\t\tGone:    func\(\) \(bool, error\) \{ return true, nil \},/ ? 0 : 1)' "$f"; then
    echo "mutant g-stg-c: the observation that was unwired is NOT the fourth half's. The mutation landed on" >&2
    echo "                a different half, which is a different mutant's finding." >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-c: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-c applied: the fourth half's Gone answers 'gone' without looking"
