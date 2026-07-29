#!/usr/bin/env sh
# MUTANT for G-STG-c (the half's operator-facing NAME is frozen verbatim).
#
# THE DEFECT: the half is renamed to something that reads fine in the source and tells the operator
# nothing at the confirm boundary. The name is not decoration — it is what appears in the 500 body when
# this half survives, and it is the only thing distinguishing WHICH copy of the mission is still on the
# box. "provisioned staging corpus" and "working plaintext" have different remedies: one is a file on
# durable storage the operator can go and destroy, the other is a RAM scratch that dies with the process.
# An operator told the wrong one looks in the wrong place, and the copy that survived stays there.
#
# EFFECT: the half's Name is not the frozen string -> G-STG-c RED.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-c2: $f missing" >&2; exit 1; }

anchor='		Name:    "provisioned staging corpus",'
if ! grep -qF "${anchor}" "$f"; then
    echo "mutant g-stg-c2: the half's Name not found — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		Name:    "provisioned staging corpus",\E#\t\tName:    "staging", // MUTANT g-stg-c2: the operator cannot tell WHICH copy of the mission survived#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-c2' "$f" || { echo "mutant g-stg-c2: marker not present after mutation" >&2; exit 1; }
# The frozen string survives in the doc comment above the field, deliberately and honestly. What must be
# gone is the live CODE that sets it — the g-reopen-d rot is precisely a mutation that landed in a comment
# quoting the call site and reported success, so this check is written against non-comment lines only.
live="$(grep -F 'provisioned staging corpus' "$f" | grep -v '^[[:space:]]*//' || true)"
if [ -n "${live}" ]; then
    echo "mutant g-stg-c2: the frozen name is still set in live code — the mutation did not land:" >&2
    echo "${live}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-c2: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-c2 applied: the fourth half is misnamed"
