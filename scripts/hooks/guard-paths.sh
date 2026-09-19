#!/bin/sh
# guard-paths.sh — PreToolUse hook (Write|Edit|MultiEdit). Enforces, mechanically, three separations
# the method used to enforce by prompt discipline (docs/00 §6, 2026-09-19):
#   1. ops/*-evidence/ is frozen history — no session edits it, any role, any mode.
#   2. Conductor roles never hold the constitution pen (docs/00|02|03|04) — amendments are prepared
#      diffs plus a parked decision, exactly the 24l24 precedent (docs/02 was never builder-authorable).
#   3. The dual hand: builder and prover never write gates/**; adjudicator and auditor write only
#      markdown (they rule and report, they do not build).
# Exit 0 allows; exit 2 blocks and feeds the reason back to the session. CONDUCTOR_OVERRIDE=1 is the
# operator's own bypass for interactive surgery — it is never set by conduct.sh.
set -u
[ "${CONDUCTOR_OVERRIDE:-0}" = "1" ] && exit 0

payload=$(cat)
path=$(printf '%s' "${payload}" | python3 -c 'import sys,json
try:
    d=json.load(sys.stdin); print(d.get("tool_input",{}).get("file_path",""))
except Exception:
    print("")')
[ -z "${path}" ] && exit 0

case "${path}" in
*/ops/*-evidence/* | ops/*-evidence/*)
    printf 'BLOCKED by guard-paths: %s is frozen evidence. Editing evidence to green a check falsifies the record. File a finding instead.\n' "${path}" >&2
    exit 2 ;;
esac

if [ "${CONDUCTOR:-0}" != "1" ]; then
    exit 0
fi
role="${CONDUCTOR_ROLE:-unknown}"

case "${path}" in
*docs/00-PRODUCT.md | *docs/02-DELIVERABLES.md | *docs/03-METHOD.md | *docs/04-ANTIPATTERNS.md)
    printf 'BLOCKED by guard-paths: the constitution docs are operator-pen only under the delegation. Stage a prepared diff in ops/conductor/prepared-diffs/ and file a D-item (ADDENDUM section 2).\n' >&2
    exit 2 ;;
esac

case "${role}" in
builder | prover)
    case "${path}" in
    */gates/* | gates/*)
        printf 'BLOCKED by guard-paths: role %s never writes gates/** (the dual hand, docs/03). The reviewer lane owns the exam.\n' "${role}" >&2
        exit 2 ;;
    esac ;;
adjudicator | auditor)
    case "${path}" in
    *.md) : ;;
    *)
        printf 'BLOCKED by guard-paths: role %s writes rulings and reports (markdown only), never code or gates.\n' "${role}" >&2
        exit 2 ;;
    esac ;;
esac
exit 0
