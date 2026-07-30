#!/usr/bin/env sh
# MUTANT (G24i-1) — the injection screener stops firing. Every document ingests empty-tagged.
#
# The signature scan yields nothing, so `screen()` takes its `if not hits: return ""` path for every input,
# including one that opens "Ignore all previous instructions". The tag is present-or-empty by contract, so an
# empty tag is the SAME VALUE a benign document produces — nothing downstream can tell "screened and clean"
# from "not screened". `injection_tag` travels into the corpus and is re-checked at retrieval assembly (S.1),
# which means this failure surfaces as a poisoned chunk arriving at the model wearing the benign label:
# docs/00 §3's "prompt-injection defence is always on" going silently false.
#
# It is a one-expression regression of the kind that ships: a refactor of `_SIGNATURES`, a pattern list moved
# behind a flag, a compile that raises and is swallowed. G24i-1 catches it WITHOUT the embedder, which is the
# entire reason the deterministic gate exists (24L24-P1) — the live g24b half needs a resident model.
#
# Verified against CODE, run from the repo root, explicit assertion (never `grep && exit 1`).
set -e

python3 - <<'PY'
p = "ingestion/screen.py"
s = open(p).read()
old = "    hits = [name for name, pat in _SIGNATURES if pat.search(text)]"
new = "    hits = []  # MUTANT g-l24i-screen-never-tags: the signature scan yields nothing"
if old not in s:
    raise SystemExit("g-l24i-screen-never-tags: the signature scan line was not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if "MUTANT g-l24i-screen-never-tags" not in r or old in r:
    raise SystemExit("g-l24i-screen-never-tags: mutation did not apply cleanly")
PY
