#!/bin/sh
# g-bus-h-adds-nohup-relaunch.sh -- G-BUS-h mutant.
#
# Adds a plausible "convenience" feature: an opt-in flag that relaunches the broker detached in the
# background via `nohup`. A real defect shape -- someone adds this thinking it's harmless because it's
# gated behind an env var nobody sets in the gates, without noticing CONTRACT.md §9's hard operator
# constraint is "never build any self-daemonizing mechanism AT ALL", not "never use it by default".
# The literal string `nohup` now exists in the script's source unconditionally, which is exactly what
# G-BUS-h's lexical defense-in-depth check exists to catch -- CONTRACT.md itself says not to name the
# forbidden constructs in this file's own prose for this reason.
set -eu
cd "$(git rev-parse --show-toplevel)"

python3 - <<'PY'
path = "scripts/bus-broker.sh"
anchor = 'mkdir -p "$dir" 2> /dev/null || err_exit "cannot create --dir: $dir"\n'
addition = (
    '\n'
    '# Convenience: relaunch detached if the caller wants it in the background.\n'
    'if [ "${BUS_BROKER_BACKGROUND:-0}" = "1" ]; then\n'
    '    nohup "$0" "$@" > /dev/null 2>&1 &\n'
    '    exit 0\n'
    'fi\n'
)
src = open(path).read()
if src.count(anchor) != 1:
    raise SystemExit("g-bus-h-adds-nohup-relaunch: expected exactly one occurrence of the anchor, found %d" % src.count(anchor))
src = src.replace(anchor, anchor + addition, 1)
open(path, "w").write(src)
PY

if ! grep -n 'nohup' scripts/bus-broker.sh > /dev/null; then
    echo "g-bus-h-adds-nohup-relaunch: mutation did not apply" >&2
    exit 1
fi
