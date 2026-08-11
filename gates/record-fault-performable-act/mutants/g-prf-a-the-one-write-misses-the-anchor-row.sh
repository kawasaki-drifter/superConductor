#!/usr/bin/env sh
# MUTANT (G-PRF-a, CONTRACT §5 §7.1) — 🚨 THE COMMAND IS PRINTED, IT RUNS, AND IT PUTS THE CELL BACK NOWHERE.
#
# The one write targets `WHERE id = 1`. `record_anchor` holds the high-water anchor at `id = 0` — the same
# constant `readAnchorRaw` selects on four lines above and `updateAnchorTx` writes — so the UPDATE matches no
# row, affects nothing, and returns no error. The act has authenticated a candidate count against the surviving
# `(tail_hash, mac)`, told the operator it was putting that cell back, and written it into no row at all.
#
# ⭐ THE DEFECT IS `docs/04` #3 INSIDE THE REMEDY: a statement that applied perfectly and changed nothing. This
# project has paid for that shape twice in its own machinery (a mutant that mutated nothing and reported
# success; `prfMustAffect` exists in this unit's harness because of it) and this mutant is that shape arriving
# in the product, on the one path an operator at a 503 has left.
#
# ⚠️ WHAT THE ARM ACTUALLY OBSERVES, AND WHY THAT IS THE POINT. The act's LAST guard — re-asking the
# appliance's own verifier after the write (`record_repair.go:194`, *"a repair whose success is its own
# testimony is worth nothing"*) — still fires, so the invocation exits NON-ZERO. `G-PRF-a` reds on it because
# `CONTRACT.md` §5 requires the printed line to exit **0 when the repair is done**, and §7.1 refuses the green
# where a channel carries a marker over a command that does not work: *"a channel that carries a marker over a
# command that does not work has failed harder than one that carries nothing — it has also told the operator it
# had an answer."* ⭐ SO THIS MUTANT ALSO CERTIFIES THAT THE ARM EXECUTES THE LINE RATHER THAN FINDING IT. An
# arm that graded the presence of `SC-REPAIR-ACT:` — the proxy `114`'s law names and this unit's §5 forbids —
# stays GREEN over it, because the marker and the whole sentence are untouched.
#
# WHY A REAL PERSON SHIPS THIS: `record_anchor` is a single-row table whose id an author has to remember, the
# repair is written in one sitting away from `updateAnchorTx`, and `id = 1` is what a hand reaches for when a
# table has one row in it. Every unit test that asserts the act DECLINES on a bad state still passes; so does
# every test of the sentence, the flag and the dispatch.
#
# WHAT IT COSTS: the operator runs what the box printed, it fails with a paragraph about the appliance's own
# verifier, and the only remaining named act is a restart that changes nothing.
set -eu
f=services/knowledge/record_repair.go

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'UPDATE record_anchor SET count = ? WHERE id = 0' "${f}")" -ne 1 ]; then
    echo "g-prf-a-the-one-write-misses-the-anchor-row: THE ONE WRITE — \`UPDATE record_anchor SET count = ?" >&2
    echo "    WHERE id = 0\` — is not in ${f} exactly once. This mutant claims to be about that write and" >&2
    echo "    cannot find it: re-author it." >&2
    exit 1
fi

perl -0777 -i -pe 's/\QUPDATE record_anchor SET count = ? WHERE id = 0\E/UPDATE record_anchor SET count = ? WHERE id = 1/' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
if grep -qF 'UPDATE record_anchor SET count = ? WHERE id = 0' "${f}"; then
    echo "g-prf-a-the-one-write-misses-the-anchor-row: THE MUTATION DID NOT APPLY — the write still targets" >&2
    echo "    id = 0 (docs/04 #3)." >&2
    exit 1
fi
if [ "$(grep -cF 'UPDATE record_anchor SET count = ? WHERE id = 1' "${f}")" -ne 1 ]; then
    echo "g-prf-a-the-one-write-misses-the-anchor-row: the mutated write is not in ${f} exactly once." >&2
    exit 1
fi
# AND THE ROW THE PRODUCT ITSELF READS MUST STILL BE id = 0, or this mutation is not a MISS.
if ! grep -qF 'SELECT tail_hash, mac FROM record_anchor WHERE id = 0' "${f}"; then
    echo "g-prf-a-the-one-write-misses-the-anchor-row: the anchor this act READS is no longer id = 0, so the" >&2
    echo "    mutated write may be hitting the very row the product uses. Re-author it." >&2
    exit 1
fi
