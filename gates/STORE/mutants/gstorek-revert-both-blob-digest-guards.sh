#!/usr/bin/env sh
# MUTANT (G-STOREk) — revert BOTH 24SEC-2 guards, restoring the measured pre-fix primitive: a manifest
# naming a traversing layer digest sends the store's presence stat and its content hash OUTSIDE the
# store root, and the refusal prints the outside file's sha256 to the operator.
#
# MEASURED at the parent commit (prover pass 49, and reproduced by this gate when it was authored):
# layer digest `sha256:../../../../OUTSIDE/operator-secret.txt` → Available==true, Resolve carried the
# traversing string as a BlobRef, and VerifyArtefact returned *"named blob content mismatch: file
# hashes to sha256:ca1f20a7…"* — a read primitive PLUS a content oracle.
#
# WHY IT REVERTS BOTH, exactly as gstorei-revert-traversal-guard does at the sibling site: the two
# guards are defence in depth, so the mutant that reproduces the FINDING must remove the finding's
# whole remediation. It deletes (1) blobPath's containment refusal and (2) both validateDigest call
# sites. Signatures are unchanged, validateDigest stays defined, `strings`/`os`/`fmt` stay used
# elsewhere in the file — it reds by EFFECT, not by compile (docs/04 #3).
#
# THE ATTRIBUTION, MEASURED AND RECORDED RATHER THAN ASSUMED (OPEN-FINDINGS 24SEC-4, REVIEWER lane,
# prover pass 58; REVIEW-24SEC-2-accept.md §4). This mutant's RED attributes to the SHAPE half. The
# containment half is STRICTLY DOMINATED — the prover swept every 1-, 2- and 3-token concatenation of
# a 24-token adversarial alphabet and measured 88 shape-ACCEPTED, of which containment REFUSED 0 — and
# deleting containment ALONE leaves this gate, every other gate in the tree, and `just gates` byte
# identical. There is therefore NO containment-only mutant in this directory and its absence is a
# recorded decision, not an oversight: it would be VACUOUS, and a vacuous mutant is SILENT (it never
# appears in a MISSING line; only --verify-applies sees it at all). The property that makes it vacuous
# — the shape rule admits nothing containment would refuse — is not left as a comment: G-STOREm gates
# it, and gstorem-widen-the-shape-rule-to-a-sharded-path reds G-STOREm the moment it stops being true.
set -eu

f=services/inference/ollama_store.go

# (1) blobPath's containment refusal.
perl -0pi -e 's/\tif !strings\.HasPrefix\(path, blobsDir\+string\(os\.PathSeparator\)\) \{\n\t\treturn "", fmt\.Errorf\("inference: refusing blob digest %q: derived path %q escapes the store\x27s blob directory %q", digest, path, blobsDir\)\n\t\}\n//' "$f"

# (2) The config-digest shape call site.
perl -0pi -e 's/\t\tif err := validateDigest\(m\.Config\.Digest\); err != nil \{\n\t\t\treturn nil, nil, fmt\.Errorf\("inference: Ollama manifest for %q: %w", tag, err\)\n\t\t\}\n//' "$f"

# (3) The per-layer shape call site.
perl -0pi -e 's/\t\tif err := validateDigest\(l\.Digest\); err != nil \{\n\t\t\treturn nil, nil, fmt\.Errorf\("inference: Ollama manifest for %q: %w", tag, err\)\n\t\t\}\n//' "$f"

# Verify against CODE (docs/04 #5), each of the three separately — a mutation that half-applies must
# be LOUD. A no-op deletion (which (1) is, by measurement) is exactly the kind that rots invisibly, so
# it gets its own assertion rather than riding on the others.
if grep -q "escapes the store's blob directory" "$f"; then
    echo "gstorek: blobPath's containment refusal is still present — mutation (1) did not apply" >&2
    exit 1
fi
if grep -q 'if err := validateDigest(m.Config.Digest)' "$f"; then
    echo "gstorek: the config-digest shape check is still called — mutation (2) did not apply" >&2
    exit 1
fi
if grep -q 'if err := validateDigest(l.Digest)' "$f"; then
    echo "gstorek: the per-layer shape check is still called — mutation (3) did not apply" >&2
    exit 1
fi
# The derivation itself must SURVIVE — this mutant restores the pre-fix primitive, it does not delete
# the function. If the join is gone the gate would red for the wrong reason.
if ! grep -q 'strings.Replace(digest, ":", "-", 1)' "$f"; then
    echo "gstorek: over-applied — the digest→path derivation itself is gone, so a RED would not be" >&2
    echo "         the 24SEC-2 escape" >&2
    exit 1
fi
exit 0
