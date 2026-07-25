#!/usr/bin/env sh
# g24g-frozen-timestamp — stamps a FROZEN literal admission time instead of this run's UTC wall-clock. The
# timestamp still parses as RFC3339, so a check that only asserted "it is a valid timestamp" would stay green
# — but it no longer names WHEN a chunk was admitted (docs/02 L2.4 field 3), so the corpus cannot say which
# run's window a chunk entered in. The "populated but carries no information" antipattern at the time field.
#
# It deletes exactly the property g24g's INGEST positive/in-window half guards (the stamp falls inside the
# run's wall-clock window) and nothing adjacent:
#   - IngestIdentity             goes RED   — 2020-01-01 is far outside the [before,after] window of the run.
#   - LocatorPointsInsideSource  stays GREEN — locators are untouched.
# "Would this be a real bug someone could ship?" — yes; a hardcoded date, or a stamp captured once at import
# and reused, is the obvious degradation a window check exists to catch.
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = '    ingest_time = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")'
new = '    ingest_time = "2020-01-01T00:00:00Z"  # MUTANT g24g-frozen-timestamp: constant admission time'
if old not in s:
    raise SystemExit("g24g-frozen-timestamp: ingest_time assignment not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g24g-frozen-timestamp' not in r or 'datetime.now(timezone.utc)' in r:
    raise SystemExit("g24g-frozen-timestamp: mutation did not apply cleanly")
PY
