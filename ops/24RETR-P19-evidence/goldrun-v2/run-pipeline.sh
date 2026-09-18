#!/usr/bin/env bash
# PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row
# 24RETR-P19 measurement pipeline -- two-arm ingest+goldrun via the REAL production path
# (/v1/provision/ingest), mirroring /private/tmp/p4-measure/run-pipeline-v2.sh exactly.
# Before-arm: 667bc7e16 (main HEAD, pre-this-docket -- the P4-fixed ingestion baseline).
# After-arm:  the fix branch's working tree (Fix A + Fix B).
set -uo pipefail

MAIN=/Users/dave/code/ai-root/superConductor
CORPUS=/Users/dave/code/ai-root/corpus-deploy-flat
OUT=/private/tmp/p19-measure
LOADOUT="${OUT}/loadout-full.json"
LOG="${OUT}/pipeline.log"
log() { printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "${LOG}"; }

run_arm() {
  local name="$1"
  local scdbin="$2"
  local rundir="${OUT}/${name}-run"
  rm -rf "${rundir}"
  mkdir -p "${rundir}/staging"

  log "=== ${name}-arm: launch scd (${scdbin}, run-dir=${rundir}) ==="
  SC_LOADOUT="${LOADOUT}" "${scdbin}" --run-dir "${rundir}" --provision-staging-dir "${rundir}/staging" \
    > "${rundir}/scd.log" 2>&1 &
  local pid=$!
  echo "${pid}" > "${rundir}/pid"
  local waited=0
  while [ ! -s "${rundir}/address" ] || [ ! -s "${rundir}/token" ]; do
    if ! kill -0 "${pid}" 2>/dev/null; then
      log "FATAL: ${name}-arm scd exited during boot -- see ${rundir}/scd.log"; tail -40 "${rundir}/scd.log" | tee -a "${LOG}"; return 1
    fi
    sleep 1; waited=$((waited+1))
    [ "${waited}" -gt 60 ] && { log "FATAL: ${name}-arm scd never came up after 60s"; return 1; }
  done
  local addr; addr="$(cat "${rundir}/address")"
  local tok; tok="$(cat "${rundir}/token")"
  log "${name}-arm scd up (pid ${pid}, ${waited}s) -- ${addr}"

  log "=== ${name}-arm: POST /v1/provision/ingest (corpus_dir=${CORPUS}) -- real production path, may run ~78min ==="
  local t0=$(date +%s)
  local httpcode
  httpcode="$(curl -q -s --noproxy '*' --max-time 0 -o "${rundir}/provision-ingest-response.json" -w '%{http_code}' \
    -X POST "${addr}/v1/provision/ingest" \
    -H "Authorization: Bearer ${tok}" -H 'Content-Type: application/json' \
    --data "{\"corpus_dir\":\"${CORPUS}\"}")"
  local t1=$(date +%s)
  log "${name}-arm provision/ingest HTTP ${httpcode} ($((t1-t0))s / $(( (t1-t0)/60 ))min)"
  cat "${rundir}/provision-ingest-response.json" | tee -a "${LOG}"
  echo "" | tee -a "${LOG}"
  if [ "${httpcode}" != "200" ]; then
    log "FATAL: ${name}-arm provision/ingest did not return 200 -- see ${rundir}/scd.log tail:"
    tail -40 "${rundir}/scd.log" | tee -a "${LOG}"
    kill -TERM "${pid}" 2>/dev/null
    return 1
  fi

  log "=== ${name}-arm: goldrun (779 positive+negative questions, 2 inference excluded from aggregate) ==="
  t0=$(date +%s)
  "${OUT}/goldrun" -questions "${MAIN}/eval/goldset/questions.json" -rundir "${rundir}" \
    -timeout 120s -out "${OUT}/${name}-arm-results.json" > "${rundir}/goldrun.log" 2>&1
  local grc=$?
  t1=$(date +%s)
  log "${name}-arm goldrun done (rc=${grc}, $((t1-t0))s / $(( (t1-t0)/60 ))min) -- tail:"
  tail -15 "${rundir}/goldrun.log" | tee -a "${LOG}"

  log "=== ${name}-arm: stop scd, wait for confirmed exit ==="
  kill -TERM "${pid}" 2>/dev/null
  local stopwait=0
  while kill -0 "${pid}" 2>/dev/null; do sleep 1; stopwait=$((stopwait+1)); [ "${stopwait}" -gt 30 ] && { kill -9 "${pid}" 2>/dev/null; break; }; done
  log "${name}-arm scd exited (${stopwait}s)"
  return 0
}

run_arm "before" "${OUT}/scd-before" || log "before-arm FAILED -- continuing to after-arm anyway for partial data"
run_arm "after" "${OUT}/scd-after" || log "after-arm FAILED"

log "=== PIPELINE COMPLETE ==="
echo "DONE" > "${OUT}/PIPELINE_DONE"
