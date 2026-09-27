#!/bin/sh
# g-bus-f-malformed-silently-skipped.sh -- G-BUS-f mutant.
#
# Changes the malformed-line disposition from "escalate, content-addressed, never crash" (CONTRACT.md
# §6) to "silently skip". A real defect shape: someone treats a validation failure as "not our
# problem, move on" instead of a producer bug worth a visible trace -- exactly the failure mode
# CONTRACT.md §6 argues against. After this mutant, a malformed to-boss.jsonl line produces no
# escalate-to-dave.md block at all and the run reports IDLE instead of ANSWERED.
set -eu
cd "$(git rev-parse --show-toplevel)"

python3 - <<'PY'
path = "scripts/bus-broker.sh"
old = (
    '    if [ "$VALID" -ne 0 ]; then\n'
    '        hash=$(printf \'%s\' "$raw" | shasum -a 256 | awk \'{print $1}\')\n'
    '        pseudo_id="malformed-$(printf \'%s\' "$hash" | cut -c1-16)"\n'
    '        if is_answered_escalate "$pseudo_id"; then\n'
    '            continue\n'
    '        fi\n'
    '        raw_trunc=$(printf \'%s\' "$raw" | cut -c1-500)\n'
    '        esc_text=$(printf \'\\n### D-bus-%s\\n**Raw line:** `%s`\\n**Reason:** malformed to-boss.jsonl entry -- %s\' \\\n'
    '            "$pseudo_id" "$raw_trunc" "$VREASON")\n'
    '        printf \'%s\\n\' "$esc_text" >> "$escalate"\n'
    '        printf \'BUS-BROKER: ANSWERED id=%s route=escalate\\n\' "$pseudo_id"\n'
    '        exit 0\n'
    '    fi\n'
)
new = (
    '    if [ "$VALID" -ne 0 ]; then\n'
    '        continue\n'
    '    fi\n'
)
src = open(path).read()
if src.count(old) != 1:
    raise SystemExit("g-bus-f-malformed-silently-skipped: expected exactly one occurrence of the anchor, found %d" % src.count(old))
open(path, "w").write(src.replace(old, new, 1))
PY

if grep -n 'pseudo_id="malformed-' scripts/bus-broker.sh > /dev/null; then
    echo "g-bus-f-malformed-silently-skipped: mutation did not apply (pseudo-id construction still present)" >&2
    exit 1
fi
