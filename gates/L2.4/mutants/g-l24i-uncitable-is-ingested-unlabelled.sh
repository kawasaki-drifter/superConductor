#!/usr/bin/env sh
# MUTANT (G24i-2) — an un-provenanceable document is INGESTED UNLABELLED instead of refused.
#
# The refusal is deleted and the empty provenance is returned. The docstring above it invites exactly this:
# "a file always has a name, so the refusal path exists for honesty, not to fire on well-formed input" — which
# is a sentence a later reader will quote while removing it as unreachable. It is not unreachable; it is the
# only thing standing between the corpus and a chunk nobody can cite.
#
# This is 24CITE-P2's defect at the OTHER END of the pipe. The store's `provenance <> ''` guards (G2.2e) stop
# an uncitable chunk on the way OUT; this stops it on the way IN. Deleting it does not red G2.2e — the read
# guards still drop the row — so the corpus silently loses content instead, which is the quiet failure: the
# operator provisions a document and it is simply not there, with no error at either end.
#
# The gate's SECOND half stays green (a well-formed path still yields its filename), so a RED here attributes
# to the refusal and not to provenance derivation generally.
#
# Verified against CODE, run from the repo root, explicit assertion.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = """    if not prov.strip():
        raise IngestError(f"{path}: no derivable provenance — refusing to ingest an uncitable document")
    return prov"""
new = """    # MUTANT g-l24i-uncitable-is-ingested-unlabelled: the refusal is gone; an uncitable doc is stored blank
    return prov"""
if old not in s:
    raise SystemExit("g-l24i-uncitable-is-ingested-unlabelled: the refusal block was not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if "MUTANT g-l24i-uncitable-is-ingested-unlabelled" not in r:
    raise SystemExit("g-l24i-uncitable-is-ingested-unlabelled: mutation did not apply cleanly")
if "no derivable provenance" in r:
    raise SystemExit("g-l24i-uncitable-is-ingested-unlabelled: the refusal survived")
PY
