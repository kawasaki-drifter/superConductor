#!/usr/bin/env bash
# P4 measurement pipeline -- dispatched detached per operator directive, 2026-09-17.
# Before-arm: 589d8c862 (worktree /private/tmp/p4-measure/before-arm)
# After-arm:  667bc7e16 (main tree, /Users/dave/code/ai-root/superConductor)
# Only ingestion/ingest.py differs between the two commits (confirmed: 1 file changed in 667bc7e16) --
# so scd itself is built ONCE from the after-arm and reused to serve BOTH arms' stores; only the store.db
# each arm ingests differs.
set -uo pipefail

MAIN=/Users/dave/code/ai-root/superConductor
BEFORE=/private/tmp/p4-measure/before-arm
CORPUS=/Users/dave/code/ai-root/corpus-deploy-flat
VENV=/private/tmp/claude-501/-Users-dave-code-ai-root-superConductor/23cf3c44-0bc7-4ac5-bd1f-a7744c7c4dd7/scratchpad/docling-diag/venv
export SC_DOCLING_ARTIFACTS=/private/tmp/claude-501/-Users-dave-code-ai-root-superConductor/23cf3c44-0bc7-4ac5-bd1f-a7744c7c4dd7/scratchpad/docling-models
export SCD_PYTHON="${VENV}/bin/python"
export SC_OLLAMA_ENDPOINT="http://127.0.0.1:11434/v1"
export SC_GUARD_MODEL="llama-guard3:1b"

OUT=/private/tmp/p4-measure
LOG="${OUT}/pipeline.log"
log() { printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "${LOG}"; }

mkdir -p "${OUT}/before-run" "${OUT}/after-run"

log "=== STEP 0: build scd once (after-arm HEAD, shared by both arms -- only ingest.py differs) ==="
cd "${MAIN}"
go build -o "${OUT}/scd" ./cmd/scd 2>&1 | tee -a "${LOG}" || { log "FATAL: scd build failed"; exit 1; }
go build -o "${OUT}/goldrun" ./eval/cmd/goldrun 2>&1 | tee -a "${LOG}" || { log "FATAL: goldrun build failed"; exit 1; }

log "=== STEP 0b: provision loadout once (shared -- reason model/tier unaffected by ingest) ==="
bash scripts/provision-loadout.sh olmo3-instruct:7b reason T1 gguf reason > "${OUT}/loadout.json" 2> "${OUT}/provision.err"
if [ ! -s "${OUT}/loadout.json" ]; then log "FATAL: loadout provisioning failed"; cat "${OUT}/provision.err" | tee -a "${LOG}"; exit 1; fi
log "loadout OK: ${OUT}/loadout.json"

run_arm() {
  local name="$1"
  local root="$2"
  local rundir="${OUT}/${name}-run"
  log "=== ${name}-arm: ingest (root=${root}) -> ${rundir}/store.db ==="
  mkdir -p "${rundir}"
  local t0=$(date +%s)
  bash "${root}/scripts/ingest.sh" "${CORPUS}" "${rundir}/store.db" > "${rundir}/ingest.log" 2>&1
  local rc=$?
  local t1=$(date +%s)
  if [ "${rc}" -ne 0 ]; then
    log "FATAL: ${name}-arm ingest FAILED (rc=${rc}, $((t1-t0))s) -- see ${rundir}/ingest.log"
    tail -30 "${rundir}/ingest.log" | tee -a "${LOG}"
    return 1
  fi
  log "${name}-arm ingest OK ($((t1-t0))s): $(tail -1 "${rundir}/ingest.log")"

  log "=== ${name}-arm: launch scd (run-dir=${rundir}) ==="
  SC_LOADOUT="${OUT}/loadout.json" "${OUT}/scd" --run-dir "${rundir}" > "${rundir}/scd.log" 2>&1 &
  local pid=$!
  echo "${pid}" > "${rundir}/pid"
  local waited=0
  while [ ! -s "${rundir}/address" ] || [ ! -s "${rundir}/token" ]; do
    if ! kill -0 "${pid}" 2>/dev/null; then
      log "FATAL: ${name}-arm scd exited during boot -- see ${rundir}/scd.log"; tail -30 "${rundir}/scd.log" | tee -a "${LOG}"; return 1
    fi
    sleep 1; waited=$((waited+1))
    if [ "${waited}" -gt 60 ]; then log "FATAL: ${name}-arm scd never came up after 60s"; return 1; fi
  done
  log "${name}-arm scd up (pid ${pid}, ${waited}s to serve) -- $(cat "${rundir}/address")"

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

run_arm "before" "${BEFORE}" || log "before-arm FAILED -- continuing to after-arm anyway for partial data"
run_arm "after" "${MAIN}" || log "after-arm FAILED"

log "=== PIPELINE COMPLETE ==="
log "before results: ${OUT}/before-arm-results.json"
log "after  results: ${OUT}/after-arm-results.json"
echo "DONE" > "${OUT}/PIPELINE_DONE"
