#!/usr/bin/env sh
# MUTANT (G24i-3) — dedup keeps ONE source name. The chunk cites the last document that contributed it.
#
# `_merge_provenance` stops accumulating and returns the incoming source. This is the 24L24-F1 defect exactly
# as it originally shipped (CLOSED HIGH): dedup collapses identical CONTENT to one chunk, which is correct,
# and then loses every contributing SOURCE but one, which is not — chunk↔provenance is many-to-many and the
# surviving name is decided by iteration order.
#
# It is the plausible edit, not a contrived one: "the chunk already has a provenance, overwrite it with the
# current document's" is what a straightforward writer does before anyone has thought about dedup. And it
# stays invisible on any corpus with no repeated paragraph, which is every corpus a developer tests on.
#
# The gate's idempotency assertion stays GREEN under it (returning the incoming source yields exactly one
# copy of a repeated name), so a RED here attributes to accumulation and not to the de-duplication half —
# the two are separate properties in one function and this mutant separates them.
#
# Verified against CODE, run from the repo root, explicit assertion.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = """    if incoming in existing.split(_PROVENANCE_SEP):
        return existing
    return existing + _PROVENANCE_SEP + incoming"""
new = """    # MUTANT g-l24i-dedup-keeps-only-the-newest-source: accumulation gone (24L24-F1 reintroduced)
    return incoming"""
if old not in s:
    raise SystemExit("g-l24i-dedup-keeps-only-the-newest-source: _merge_provenance body not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if "MUTANT g-l24i-dedup-keeps-only-the-newest-source" not in r:
    raise SystemExit("g-l24i-dedup-keeps-only-the-newest-source: mutation did not apply cleanly")
if "return existing + _PROVENANCE_SEP + incoming" in r:
    raise SystemExit("g-l24i-dedup-keeps-only-the-newest-source: the accumulation survived")
PY
