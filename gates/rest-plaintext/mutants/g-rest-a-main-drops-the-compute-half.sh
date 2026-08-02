#!/usr/bin/env sh
# MUTANT for G-REST-b (source census) and G-REST-c (live effect).
#
# THE DEFECT: cmd/scd/main.go stops composing knowledge.ComputeHalf, so the COMPUTE working root — the
# model-generated code and the job's scratch — has no zeroize half again. This is the state the appliance
# shipped in until CENSUS-TRACKB-SEAL-S1 §4: /v1/operator/zeroize answers 200 {"zeroized":true} with
# Survived=[] while the operator's generated code sits readable on the same durable device as the sealed
# store, and a completed honest zeroize leaves it byte-intact.
#
# EFFECT: G-REST-b RED (the census sees 2 appended halves where it requires 3) and G-REST-c RED (the live
# sweep finds the planted compute plaintext after a 200 zeroize). G-REST-a is deliberately NOT red — it
# composes its own halves, which is precisely the limitation CONTRACT §3 declares and this mutant proves
# is real rather than theoretical.
set -e
f="cmd/scd/main.go"
[ -f "$f" ] || { echo "mutant g-rest-a: $f missing" >&2; exit 1; }

anchor='			shredHalves = append(shredHalves, knowledge.ComputeHalf(computeRoot(*runDir)))'
if ! grep -qF "${anchor}" "$f"; then
    echo "mutant g-rest-a: the compute half is not composed at the expected site — the mutant has ROTTED; re-author it against main()'s current zeroize composition" >&2
    exit 1
fi

perl -0pi -e 's#\Q			shredHalves = append(shredHalves, knowledge.ComputeHalf(computeRoot(*runDir)))\E#\t\t\t// MUTANT g-rest-a: the compute working root has no zeroize half#' "$f"

grep -qF 'MUTANT g-rest-a' "$f" || { echo "mutant g-rest-a: marker not present after mutation" >&2; exit 1; }
leftover="$(grep -F 'shredHalves = append(shredHalves, knowledge.ComputeHalf' "$f" | grep -v '^[[:space:]]*//' || true)"
if [ -n "${leftover}" ]; then
    echo "mutant g-rest-a: a live ComputeHalf composition remains — the mutation is not complete:" >&2
    echo "${leftover}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-rest-a: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-rest-a applied: cmd/scd's zeroize no longer names the compute working root"
