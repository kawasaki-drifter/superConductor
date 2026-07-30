#!/usr/bin/env sh
# MUTANT for G-STG-a (the staging dir is shredded, SIDECARS AND ALL — 24STAGE-P2).
#
# THE DEFECT: the traversal stops enumerating the directory and enumerates a LIST OF NAMES instead — the
# promoted corpus and the ingestion program's temp corpus, which is exactly the set CONTRACT.md §3's doc
# comment writes out in prose. It is the shippable, plausible version of this code: it is what "destroy
# the staging corpus" reads like to someone who has not been bitten yet, and it passes review.
#
# It is also 24STAGE-P2 verbatim one level down. The measured survivor of the bare `_ = os.Remove(tmpPath)`
# was corpus.db.staging-wal — 1330792 bytes, canary_hits=476, mode -rw-r--r--, on DURABLE storage, with the
# mission's paragraphs recoverable by `strings`. A name list is short by whatever the next filename turns
# out to be, and the sidecar is not debris beside the plaintext, it IS the plaintext.
#
# EFFECT: ShredStagingDir returns nil, and the canary is still readable in the four sidecars -> G-STG-a RED.
#
# RE-ANCHORED 2026-07-29 at the 24STAGE-P3 acceptance (reviewer; the builder found and diagnosed the rot in
# REPORT-24STAGE-P3-24SWEEP-P2-builder.md §4(a) and correctly refused to touch it, because it is under
# gates/). The old anchor was the flat slice `found = append(found, p)`. 24STAGE-P3's fix replaced the flat
# traversal with a CLASSIFYING one, so the append is now `sc.plaintext = append(sc.plaintext, entry)` inside a
# switch on the entry's mode. The MUTATION is unchanged and still encodes exactly the same shippable defect
# — a name list instead of the directory's extension — because the classification changed WHICH FIELD the
# regular files land in, not that they are enumerated by walking. This is anchor rot, not obsolescence.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-a: $f missing" >&2; exit 1; }

anchor='			sc.plaintext = append(sc.plaintext, entry)'
if ! grep -qxF "${anchor}" "$f"; then
    echo "mutant g-stg-a: the traversal's plaintext append not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q			sc.plaintext = append(sc.plaintext, entry)\E#\t\t\tif base := filepath.Base(p); base == "corpus.db" || base == "corpus.db.staging" { // MUTANT g-stg-a\n\t\t\t\tsc.plaintext = append(sc.plaintext, entry) // MUTANT g-stg-a: a NAME LIST, not the extension of the directory — no sidecar is named\n\t\t\t}#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-a' "$f" || { echo "mutant g-stg-a: marker not present after mutation" >&2; exit 1; }
grep -qF 'if base := filepath.Base(p); base == "corpus.db" || base == "corpus.db.staging" {' "$f" ||
    { echo "mutant g-stg-a: the name-list guard is not in the source — the mutation did not land" >&2; exit 1; }
# grep -x, an EXACT LINE match, not -F: the mutation's own replacement line is the SAME append one tab
# deeper, so it CONTAINS the anchor as a substring and a `grep -qF "${anchor}"` here reports "did not land"
# over a mutation that landed perfectly. Measured — this script failed its own check on its first run.
if grep -qxF "${anchor}" "$f"; then
    echo "mutant g-stg-a: an UNGUARDED append survives at the top level — the mutation did not land" >&2
    exit 1
fi
# The destruction must not reach the sidecars by any OTHER route either, or the mutant is theatre.
leftover="$(grep -nF 'shredClassified(sc.root,' "$f" | grep -v '^[[:space:]]*[0-9]*:[[:space:]]*//' || true)"
if [ "$(printf '%s\n' "${leftover}" | grep -c 'shredClassified(sc.root,')" -ne 1 ]; then
    echo "mutant g-stg-a: expected exactly one live shredClassified call site in $f, found:" >&2
    echo "${leftover}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-a: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-a applied: the staging traversal enumerates two NAMES, not the directory"
