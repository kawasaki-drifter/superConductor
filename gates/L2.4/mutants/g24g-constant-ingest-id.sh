#!/usr/bin/env sh
# g24g-constant-ingest-id — stamps a CONSTANT ingest id instead of a per-run uuid4. The id is still non-empty,
# so a check that only asserted "id is present" would stay green — but it no longer names WHICH provisioning
# run admitted a chunk (docs/02 L2.4 field 3), so the corpus cannot distinguish runs. This is the "populated
# but carries no information" antipattern (docs/04 #15) at the ingest-identity field.
#
# It deletes exactly the property g24g's INGEST anti-vacuous half guards (two independent runs carry DIFFERENT
# ids) and nothing adjacent:
#   - IngestIdentity             goes RED   — run 1 and run 2 both stamp the constant → id1 == id2.
#   - LocatorPointsInsideSource  stays GREEN — locators are untouched.
# "Would this be a real bug someone could ship?" — yes; a build-time literal or a `"unknown"` default is the
# obvious degradation of a run identity nobody exercises across two runs.
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = "    ingest_id = uuid.uuid4().hex"
new = '    ingest_id = "00000000000000000000000000000000"  # MUTANT g24g-constant-ingest-id: same id every run'
if old not in s:
    raise SystemExit("g24g-constant-ingest-id: ingest_id assignment not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g24g-constant-ingest-id' not in r or 'uuid.uuid4().hex' in r:
    raise SystemExit("g24g-constant-ingest-id: mutation did not apply cleanly")
PY
