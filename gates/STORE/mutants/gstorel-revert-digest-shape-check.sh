#!/usr/bin/env sh
# MUTANT (G-STOREl) — revert the SHAPE-at-source check so a manifest may name anything as a digest.
#
# 24SEC-2 (HIGH, prover pass 49, RUN not READ): `blobPath` joined a manifest-supplied digest onto
# <root>/blobs with no shape check and no containment check, and the digest comes from the manifest
# FILE's JSON — data the appliance READS, not a value it derived. The fix has TWO halves that fail
# differently; this reverts the first: validateDigest, called on every digest entering the blob set in
# loadManifest, where the manifest is already judged for zero-blob-ness (G-STOREf's site).
#
# WHAT IT DELETES, AND WHAT IT LEAVES: the two `validateDigest` CALL SITES only. validateDigest itself
# stays defined (an uncalled function is not a compile error), `fmt` stays used throughout, and the
# containment guard in blobPath is LEFT STANDING — this is the single-guard mutation, deliberately, so
# the RED is attributable to the shape half (REVIEW-f-r13-1: under defence in depth leave the sibling
# guard standing). It reds by EFFECT (a manifest naming `sha256:not-a-digest` parses and is carried),
# not by compile (docs/04 #3).
#
# MEASURED ATTRIBUTION, and it is NOT what this gate's authoring row predicted — recorded here rather
# than quietly (REVIEW-24SEC-2-accept.md §3). The row said this mutation "reds G-STOREl and leaves
# G-STOREk green by the sibling guard." It reds BOTH. G-STOREk's third arm (IDENTITY) observes
# `Resolve`, and Resolve never derives a path at all — it parses the manifest and returns the blob set
# — so there is nothing there for a containment guard to contain. Arm (3) is a SHAPE property living
# inside the gate labelled CONTAINMENT. The builder measured this before the reviewer did and was
# right (REPORT-24SEC-2-builder.md §3). The `.gate` names G-STOREl, which reds on all five of its
# malformed cases and reds for its OWN reason; the incidental G-STOREk red is recorded, not hidden.
set -eu

f=services/inference/ollama_store.go

# (1) The config-digest call site.
perl -0pi -e 's/\t\tif err := validateDigest\(m\.Config\.Digest\); err != nil \{\n\t\t\treturn nil, nil, fmt\.Errorf\("inference: Ollama manifest for %q: %w", tag, err\)\n\t\t\}\n//' "$f"

# (2) The per-layer call site.
perl -0pi -e 's/\t\tif err := validateDigest\(l\.Digest\); err != nil \{\n\t\t\treturn nil, nil, fmt\.Errorf\("inference: Ollama manifest for %q: %w", tag, err\)\n\t\t\}\n//' "$f"

# Verify against CODE (docs/04 #5): BOTH call sites must be gone. Comments are not evidence — grep the
# predicate itself, and grep for the CALL, not for the word "validateDigest" (its definition and its
# doc comment both survive this mutation and would satisfy a lazier pattern).
if grep -q 'if err := validateDigest(m.Config.Digest)' "$f"; then
    echo "gstorel: the config-digest shape check is still called — mutation (1) did not apply" >&2
    exit 1
fi
if grep -q 'if err := validateDigest(l.Digest)' "$f"; then
    echo "gstorel: the per-layer shape check is still called — mutation (2) did not apply" >&2
    exit 1
fi
# AND THE SIBLING GUARD MUST SURVIVE — the whole point of the split. If a future reshape lets this
# mutant take out containment too, the RED stops attributing and this mutant must be re-authored.
if ! grep -q "escapes the store's blob directory" "$f"; then
    echo "gstorel: over-applied — blobPath's containment guard was disturbed; this mutant must leave" >&2
    echo "         the sibling guard standing or its RED does not attribute to the shape half" >&2
    exit 1
fi
exit 0
