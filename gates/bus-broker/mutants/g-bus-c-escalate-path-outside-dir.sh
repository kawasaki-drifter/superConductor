#!/bin/sh
# g-bus-c-escalate-path-outside-dir.sh -- G-BUS-c mutant.
#
# CONTRACT.md §5 notes the confinement mechanism this unit chose is STRUCTURAL (a whole-tree diff),
# not a hook rule or an explicit allow-list check inside bus-broker.sh -- there is no "is this path
# under --dir" guard in the script to remove. The closest real analogue to "removing/narrowing the
# write-confinement logic" is a wrong path computation: the four output paths (to_boss/from_boss/
# escalate/lockdir) ARE the confinement, by construction, because they are the only paths the script
# ever writes to. This mutant reproduces exactly the kind of defect that would slip through code
# review -- a stray "../" in one path join, escaping --dir by one level (writing into the parent of
# the mailbox, e.g. ops/ instead of ops/bus/) while the other three paths stay correct. A real
# refactor typo, not theatre.
#
# SCOPE: only the two escalation-shaped G-BUS-c subtests exercise the escalate path, so this mutant
# certifies exactly TestGBUSc_EscalationRunTouchesOnlyItsOwnMailbox and
# TestGBUSc_MalformedLineRunStillConfined (measured -- --apply-all flagged the broader "TestGBUSc"
# pattern as NOT CERTIFIED for the RULE-routed and idle subtests, which this mutation never touches).
# See g-bus-c2-stray-heartbeat-file.sh for the mutant that reddens those two instead.
set -eu
cd "$(git rev-parse --show-toplevel)"

python3 - <<'PY'
path = "scripts/bus-broker.sh"
old = 'escalate="$dir/escalate-to-dave.md"\n'
new = 'escalate="$dir/../escalate-to-dave.md"\n'
src = open(path).read()
if src.count(old) != 1:
    raise SystemExit("g-bus-c-escalate-path-outside-dir: expected exactly one occurrence of the anchor, found %d" % src.count(old))
open(path, "w").write(src.replace(old, new, 1))
PY

grep -n 'escalate="\$dir/\.\./escalate-to-dave.md"' scripts/bus-broker.sh > /dev/null \
    || { echo "g-bus-c-escalate-path-outside-dir: mutation did not apply" >&2; exit 1; }
