#!/usr/bin/env sh
# MUTANT (G-STOREm) — widen the digest shape rule for a SHARDED blob layout, which is the exact
# future round OPEN-FINDINGS 24SEC-4 names as the exposed one.
#
# THE DEFECT, AND IT IS A REAL ONE SOMEONE COULD SHIP: content-addressed stores commonly shard blobs
# by a hex prefix — `blobs/sha256-ab/cdef…` — and Ollama's own layout is one format decision away from
# it. A round adding that support widens validateDigest's hex predicate to admit the separator (and
# the `.` a multihash suffix would bring). The widening is a two-token diff in isHex and it looks like
# a format feature, not like a security change. What it actually does is hand a manifest-supplied
# string the ability to leave the blob directory again: `sha256:aa/../../../ff` is now, character for
# character, a valid digest.
#
# WHY THE APPLIANCE MAY STILL BE SAFE AFTER IT, AND WHY THAT IS THE POINT: blobPath's containment
# guard is written for precisely this round and it does refuse the escape. So this mutation is NOT
# expected to reproduce 24SEC-2's read primitive — the store fails closed. What it destroys is the
# PROPERTY that licensed this directory to omit a containment-only mutant: shape strictly dominates
# containment (MEASURED at the 24SEC-2 acceptance — 88 shape-accepted, 0 containment-refused; deleting
# containment alone left `just gates` byte-identical). After this mutation the containment guard is
# LIVE, a containment-only mutant is no longer vacuous, and the CONTRACT's recorded ceiling is stale.
# G-STOREm is the gate that notices, and this mutant is what proves it can.
#
# ATTRIBUTION, MEASURED not assumed: this mutation reds G-STOREm ALONE. Every escaping digest in
# G-STOREk's and G-STOREl's fixtures carries a NON-HEX character (`etc`, `hosts`, `OUTSIDE`,
# `not-a-digest`, `operator-secret`), so the widened rule still refuses all of them and both gates stay
# green — deliberately, so this RED attributes to the dominance property and to nothing else
# (REVIEW-f-r13-1: leave the sibling observers standing so the RED attributes).
#
# It reds by EFFECT — the corpus entry `sha256:aa/../../../ff` becomes ADMITTED and its derivation
# leaves <root>/blobs — not by compile: isHex keeps its signature, its callers, and its use.
set -eu

f=services/inference/ollama_store.go

# Precondition against CODE, not against a comment (docs/04 #5): the hex predicate must be where this
# mutant expects it, exactly once. isAlphanumeric has a near-identical switch, so an unanchored match
# would silently mutate the ALGORITHM rule instead — a mutation that applies, passes a lazy grep and
# certifies nothing (gstorei's first-match trap, REPORT-24SEC-2-builder.md §5b, one file over).
hexcase="$(printf '\t\tcase r >= '"'"'0'"'"' && r <= '"'"'9'"'"', r >= '"'"'a'"'"' && r <= '"'"'f'"'"', r >= '"'"'A'"'"' && r <= '"'"'F'"'"':')"
if [ "$(grep -cxF "${hexcase}" "${f}")" != "1" ]; then
    echo "gstorem: isHex's accepting case is not where this mutant expects it -- it has ROTTED" >&2
    echo "         against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e "s{\t\tcase r >= '0' && r <= '9', r >= 'a' && r <= 'f', r >= 'A' && r <= 'F':\n}{\t\tcase r >= '0' && r <= '9', r >= 'a' && r <= 'f', r >= 'A' && r <= 'F', r == '/', r == '.': // MUTANT gstorem-widen-the-shape-rule-to-a-sharded-path: sharded blob layout, blobs/sha256-ab/cd...\n}" "${f}"

# Verify against CODE that the widening landed IN isHex and NOT in isAlphanumeric.
if ! grep -q "r == '/', r == '.':" "${f}"; then
    echo "gstorem: the shape rule was not widened — mutation did not apply" >&2
    exit 1
fi
if ! sed -n '/^func isHex(/,/^}/p' "${f}" | grep -q "r == '/', r == '.':"; then
    echo "gstorem: the widening landed somewhere other than isHex — mutation mis-applied" >&2
    exit 1
fi
if sed -n '/^func isAlphanumeric(/,/^}/p' "${f}" | grep -q "r == '/'"; then
    echo "gstorem: the widening hit isAlphanumeric (the ALGORITHM rule) — mutation mis-applied; a RED" >&2
    echo "         would not be the dominance property" >&2
    exit 1
fi

# AND THE SIBLING GUARD MUST SURVIVE — this mutant's whole claim is that the appliance stays safe
# while the BOOKKEEPING expires. If containment were disturbed too, the RED would be 24SEC-2's escape
# and would belong to G-STOREk.
if ! grep -q "escapes the store's blob directory" "${f}"; then
    echo "gstorem: over-applied — blobPath's containment guard was disturbed" >&2
    exit 1
fi
exit 0
