#!/bin/sh
# conduct-loop.sh — THE SEASON WRAPPER. Relaunches conduct.sh in bounded batches until one of three
# HONEST stops, so continuous operation never becomes unbounded operation:
#
#   sh conduct-loop.sh [--batch N] [--max-batches M] [--pause S] [--dry-run]
#
#   1. STOP        — ops/conductor/STOP exists (operator revocation; one touch, checked per arc
#                    inside conduct.sh and again here between batches; never auto-removed).
#   2. NO MOTION   — a full batch moved HEAD by zero commits: the queue has drained to parked-only,
#                    or the loop is idling. Either way the next move is an operator read, not another
#                    batch. This is the "only the UAT script is left" detector, kept dumb on purpose.
#   3. BROKEN      — conduct.sh exited nonzero (two consecutive failed arcs). Relaunching over a
#                    broken state is thrash; the wrapper refuses.
#
# The outer bound (--max-batches, default 14) exists so "continuous" is still finite by default;
# raising it is a deliberate act, not a drift. The wrapper adds NO intelligence — batch boundaries are
# checkpoints where drift cannot compound past an audit (docs/00 §6, 2026-09-19).
set -u
unset CONDUCTOR_OVERRIDE

self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "${self_dir}" || exit 2

BATCH=12; MAX_BATCHES=14; PAUSE=30; DRY=0
CDIR="ops/conductor"

while [ $# -gt 0 ]; do
    case "$1" in
    --batch) BATCH="$2"; shift 2 ;;
    --max-batches) MAX_BATCHES="$2"; shift 2 ;;
    --pause) PAUSE="$2"; shift 2 ;;
    --dry-run) DRY=1; shift ;;
    -h | --help)
        printf 'usage: sh conduct-loop.sh [--batch N] [--max-batches M] [--pause S] [--dry-run]\n'
        exit 0 ;;
    *) printf 'CONDUCT-LOOP: unknown argument `%s`\n' "$1"; exit 2 ;;
    esac
done
[ "${BATCH}" -ge 1 ] 2>/dev/null || { printf 'CONDUCT-LOOP: --batch N (>=1)\n'; exit 2; }
[ "${MAX_BATCHES}" -ge 1 ] 2>/dev/null || { printf 'CONDUCT-LOOP: --max-batches M (>=1)\n'; exit 2; }
[ -f conduct.sh ] || { printf 'CONDUCT-LOOP: conduct.sh not found beside me\n'; exit 2; }

digest_row() {
    d="${CDIR}/DIGEST-$(date +%Y%m%d).md"
    [ -f "${d}" ] && printf '| %s | — | wrapper | %s | %s |\n' "$(date +%H:%M)" "$1" "$2" >> "${d}"
}

n=1
while [ "${n}" -le "${MAX_BATCHES}" ]; do
    if [ -e "${CDIR}/STOP" ]; then
        printf 'CONDUCT-LOOP: STOP present — operator revocation. Halting before batch %s.\n' "${n}"
        exit 0
    fi
    before=$(git rev-parse HEAD)
    if [ "${DRY}" -eq 1 ]; then
        printf 'CONDUCT-LOOP[dry]: would run batch %s/%s (conduct.sh --arcs %s), pause %ss between\n' "${n}" "${MAX_BATCHES}" "${BATCH}" "${PAUSE}"
        sh conduct.sh --arcs "${BATCH}" --dry-run
        exit 0
    fi
    printf 'CONDUCT-LOOP: batch %s/%s (arcs per batch: %s)\n' "${n}" "${MAX_BATCHES}" "${BATCH}"
    sh conduct.sh --arcs "${BATCH}"
    rc=$?
    if [ "${rc}" -ne 0 ]; then
        digest_row "${rc}" "batch ${n} BROKEN — conduct.sh exit ${rc}, wrapper refuses to relaunch"
        printf 'CONDUCT-LOOP: conduct.sh exited %s — inspect %s/logs/. Not relaunching over a broken state.\n' "${rc}" "${CDIR}"
        exit "${rc}"
    fi
    if [ -e "${CDIR}/STOP" ]; then
        printf 'CONDUCT-LOOP: STOP appeared during batch %s — operator revocation. Halting.\n' "${n}"
        exit 0
    fi
    after=$(git rev-parse HEAD)
    if [ "${before}" = "${after}" ]; then
        awaiting=$(grep -c '^### D-' "${CDIR}/AWAITING-OPERATOR.md" 2>/dev/null || printf 0)
        digest_row 0 "batch ${n} NO MOTION — zero commits; queue drained or idling; awaiting-operator=${awaiting}"
        printf 'CONDUCT-LOOP: batch %s produced ZERO commits — queue drained to parked-only, or idling. Operator read needed (AWAITING-OPERATOR: %s item(s)). Halting.\n' "${n}" "${awaiting}"
        exit 0
    fi
    moved=$(git rev-list --count "${before}..${after}")
    digest_row 0 "batch ${n} complete — +${moved} commit(s)"
    n=$((n + 1))
    sleep "${PAUSE}"
done
printf 'CONDUCT-LOOP: outer bound reached (%s batches). Raising --max-batches is a deliberate act — do it with a fresh operator read.\n' "${MAX_BATCHES}"
exit 0
