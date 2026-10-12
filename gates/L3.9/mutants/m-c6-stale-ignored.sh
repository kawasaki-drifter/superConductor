#!/usr/bin/env sh
# MUTANT (m-c6-stale-ignored) — Apply must refuse a file whose workspace bytes have drifted from
# the change-set's BaseDigest since the mirror was built ("stale"), independently per file, BEFORE
# writing anything for it.
#
# Delete the staleness check in Apply (services/codeagent/changeset.go) so a file is written
# regardless of whether its current workspace bytes match BaseDigest — CONTRACT.md §C6's Forbidden
# list: "an Apply that writes a file before checking ITS OWN digest."
# TestGL39C6a_StaleFileRefusedAndUntouched must go RED (the raced file is silently overwritten with
# the mirror's content instead of being refused and left alone).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c6-stale-ignored.sh   (gate, deterministic)
set -eu

target=services/codeagent/changeset.go
if [ ! -f "${target}" ]; then
    echo "m-c6-stale-ignored: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'if f.BaseDigest != "" {' "${target}")" != "1" ]; then
    echo "m-c6-stale-ignored: the staleness check is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		if f.BaseDigest != "" {
			if !exists || curDigest != f.BaseDigest {
				rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "stale"})
				continue
			}
		} else if exists {
			// base digest empty means "did not exist in the base snapshot" (a create) — if the
			// workspace now has a file there that the session never saw, that is also a race.
			rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "stale"})
			continue
		}'''
replacement = '''		_ = curDigest // MUTANT m-c6-stale-ignored: the staleness check is deleted entirely'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c6-stale-ignored: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c6-stale-ignored' "${target}" || { echo "m-c6-stale-ignored: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
