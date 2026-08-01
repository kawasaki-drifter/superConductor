#!/usr/bin/env sh
# MUTANT (G-KSP-a) — 24SPILL-P4 AS IT SHIPPED: THE CALLER NAMES THE CHUNK, AND THE WITHHOLDING TYPE IS
# STILL SITTING RIGHT THERE UNDERNEATH IT.
#
# WHAT IT RESTORES. One line in `Retrieve`'s per-source loop, exactly as prover pass 81 measured it:
#
#     return nil, fmt.Errorf("knowledge: loading per-source locators for chunk %q: %w", out[i].ID, err)
#
# The identifier is composed into the message UNCONDITIONALLY — before anyone inspects the error, on a
# path whose whole job is citation, with `out[i].ID` in scope and a `%q` right there. `cmd/scd` logs the
# errors of this path whole (`verbs_prod.go:144`) and `cmd/superd` hands `cmd/scd` fd 1 and fd 2 pointing
# at `runDir/target.log`, so the string comes to rest in plaintext on the volume that carries the sealed
# store and OUTSIDE it. Crypto-shred destroys what is encrypted under the DEK; this is not, so a completed,
# honest zeroize leaves it byte-intact and a captured box yields it.
#
# ⚠️ THE MUTATION DELIBERATELY LEAVES THE ENTIRE FIX IN PLACE, AND THAT IS THE POINT — IT IS H-b51-4 MADE
# EXECUTABLE. `corpusReadError` still exists, `corpusReadFailure` still withholds, `chunkSources` still
# composes its own failures behind an `opaque.Ref`, and the inner error still renders as
# "[mission-derived value withheld (24SPILL-P1): … handle=…]". The builder's own hole says it plainly:
# what b51 built is a TYPED ERROR, NOT A WALL — `Chunk`'s identifiers are frozen `string`s, so the
# compiler does not carry this the way it carries `opaque.Ref`, and a contributor can still write `%q` of
# an id tomorrow. This mutant is that contributor. The resulting log line contains the withheld form AND
# the identity, side by side, which is precisely what makes the defect invisible to a reader who greps for
# the mechanism and finds it.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is not hypothetical — it is what this file contained until
# 2026-08-01, written by a builder who had just closed the same class two call sites away. The pressure is
# the ordinary one: an error that cannot say WHICH chunk it choked on is a genuine diagnostic cost, and the
# repair is one obvious line at the call site that already has the id.
#
# G-KSP-a must go RED, and on the PROPERTY: the control (the ordinary ask returns chunks carrying the
# fixture document's name) is untouched, and the anti-vacuity clause (some injected fault errors) is
# untouched — the same 11 of 16 faults error before and after.
set -eu

perl -0777 -i -pe 's/\t\tsrcs, err := s\.chunkSources\(ctx, out\[i\]\.ID\)\n\t\tif err != nil \{\n(?:\t\t\t\/\/[^\n]*\n)+\t\t\treturn nil, err\n\t\t\}/\t\tsrcs, err := s.chunkSources(ctx, out[i].ID)\n\t\tif err != nil {\n\t\t\t\/\/ MUTANT gksp-a: 24SPILL-P4 as it shipped — the caller names the chunk\n\t\t\treturn nil, fmt.Errorf("knowledge: loading per-source locators for chunk %q: %w", out[i].ID, err)\n\t\t}/' services/knowledge/store.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
# ⚠️ ASKED OF AN EXECUTABLE LINE, NOT OF THE FILE'S TEXT. `corpusReadError`'s doc comment QUOTES the line
# that shipped, so a plain grep for the shape is satisfied by the fix's own explanation of what it replaced
# — a comment answering a question about code (`docs/04` #5). The anchor is therefore a line that BEGINS
# with tabs and `return nil, fmt.Errorf(`, which a comment line cannot be. The sibling mutant's guard was
# measured failing this exact way this round; see REVIEW-r49.
if ! perl -0777 -ne 'exit(/^\t+return nil, fmt\.Errorf\("knowledge: loading per-source locators for chunk %q: %w", out\[i\]\.ID, err\)/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gksp-a-24spill-p4-as-it-shipped: mutation did not apply — the caller does not compose the chunk id" >&2
    exit 1
fi
# The bare re-raise must be GONE from that loop, or the mutation landed somewhere harmless.
if ! grep -qF '// MUTANT gksp-a: 24SPILL-P4 as it shipped' services/knowledge/store.go; then
    echo "gksp-a-24spill-p4-as-it-shipped: PARTIAL — the marker is absent, so the loop was not the thing edited" >&2
    exit 1
fi
# The WITHHOLDING MECHANISM MUST SURVIVE. The whole claim of this mutant is that the fix is intact and the
# identity reaches the durable channel anyway, one frame up. If the withholding had gone, a RED gate would
# be evidence for a different (and easier) proposition.
if ! grep -qF 'func corpusReadFailure(op, identity string, cause error) error' services/knowledge/store.go; then
    echo "gksp-a-24spill-p4-as-it-shipped: precondition broken — the withholding constructor is gone, so this" >&2
    echo "                                 mutant is no longer measuring what its name claims" >&2
    exit 1
fi
if ! grep -qF 'ref: opaque.Wrap(identity)' services/knowledge/store.go; then
    echo "gksp-a-24spill-p4-as-it-shipped: precondition broken — the read path's failure type no longer wraps" >&2
    echo "                                 the identity in core/opaque" >&2
    exit 1
fi
exit 0
