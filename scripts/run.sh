#!/usr/bin/env bash
# run.sh — bring up the superConductor appliance for the operator app, in ONE command.
#
# The sequence, honestly: preflight Ollama -> build scd -> provision a loadout from a RESIDENT model ->
# (optionally) ingest a corpus -> launch scd -> write .run/{address,token,pids} at the repo root, where the
# app discovers it by walking up (Wire.swift) or via SC_RUN_DIR.
#
# It fails CLOSED and LOUD: a missing model, a failed build, a failed provision, or a daemon that never comes
# up stops the script with a legible reason rather than launching a half-wired box (docs/04 appliance track:
# a launcher that leaks a broken state is a fake control). Nothing here fabricates a working box — if the
# corpus is empty, Ask still works but answers come back honestly `ungrounded`, never a fabricated citation.
#
#   Usage:
#     scripts/run.sh                          # provision the default T1 reason model, launch (no corpus)
#     scripts/run.sh --corpus <dir>           # also ingest <dir> as the grounded corpus, THEN launch
#     scripts/run.sh --model <ollama_tag>     # provision a different resident reason model
#     scripts/run.sh --guard <ollama_tag>     # use a different resident content-guard model
#
#   Env overrides honoured (passed straight to scd):
#     SC_OLLAMA_ENDPOINT   (default http://127.0.0.1:11434/v1)
#     SC_GUARD_MODEL       (default llama-guard3:1b)
#
# Stop it with: scripts/run-stop.sh  (kills the pids in .run/pids and removes .run/).

set -uo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "${root}"

# ---- defaults (overridable by flags) --------------------------------------------------------------------
model="olmo3-instruct:7b"     # the T1 reason anchor (docs/01 §3: T1 reasoning serves as GGUF on this stack)
guard="${SC_GUARD_MODEL:-llama-guard3:1b}"
engine="gguf"
corpus=""                     # empty => no ingest; Ask answers ungrounded (honest), never fabricated
ollama_base="${SC_OLLAMA_ENDPOINT:-http://127.0.0.1:11434/v1}"
ollama_root="${ollama_base%/v1}"   # native /api lives at the root, not under /v1

# ---- args -----------------------------------------------------------------------------------------------
while [ $# -gt 0 ]; do
  case "$1" in
    --corpus) corpus="${2:-}"; shift 2 ;;
    --model)  model="${2:-}";  shift 2 ;;
    --guard)  guard="${2:-}";  shift 2 ;;
    --engine) engine="${2:-}"; shift 2 ;;
    -h|--help)
      sed -n '2,30p' "$0" | sed 's/^# \{0,1\}//'
      exit 0 ;;
    *) echo "run.sh: unknown argument '$1' (see --help)" >&2; exit 2 ;;
  esac
done

say() { printf '\033[1;36m> %s\033[0m\n' "$*"; }
die() { printf '\033[1;31mx %s\033[0m\n' "$*" >&2; exit 1; }

# ---- 0. refuse to stomp a running instance --------------------------------------------------------------
if [ -f "${root}/.run/pids" ]; then
  while read -r p; do
    [ -n "${p}" ] || continue
    if kill -0 "${p}" 2>/dev/null; then
      die "an appliance is already running (pid ${p}). Stop it first: scripts/run-stop.sh"
    fi
  done < "${root}/.run/pids"
  rm -rf "${root}/.run"
fi

# ---- 1. preflight: Ollama up, models resident -----------------------------------------------------------
say "Preflight: checking Ollama at ${ollama_root}"
curl -s --max-time 5 -o /dev/null "${ollama_root}/api/version" \
  || die "Ollama is not reachable at ${ollama_root}. Start it (ollama serve), then re-run."

resident="$(ollama ls 2>/dev/null)"
# The reason-model residency check is a corollary of self-provisioning from ${model} (step 3). When the
# caller/operator hands in a loadout via SC_LOADOUT (24LOADOUT-P1 fix a), run.sh does NOT provision from
# ${model}, so requiring ${model} resident would wrongly block a legitimate loadout that attests other
# weights. scd still fails CLOSED at boot on a §2.3 digest mismatch if the served tag can't serve, so the
# safety is not lost — only moved to where the served tag is actually known. The guard-model and
# Ollama-reachable checks stay unconditional (guard is passed via env at launch regardless of the loadout).
if [ -z "${SC_LOADOUT:-}" ]; then
  printf '%s\n' "${resident}" | grep -q "^${model}\b" \
    || die "reason model '${model}' is not resident. Pull it first:  ollama pull ${model}"
fi
printf '%s\n' "${resident}" | grep -q "^${guard}\b" \
  || die "guard model '${guard}' is not resident. Pull it first:  ollama pull ${guard}  (the content-refusal/redaction layer needs it, docs/01 6)"
if [ -z "${SC_LOADOUT:-}" ]; then
  say "Ollama up; reason='${model}', guard='${guard}' both resident."
else
  say "Ollama up; guard='${guard}' resident (reason model comes from the caller-supplied SC_LOADOUT)."
fi

# ---- 2. build scd ---------------------------------------------------------------------------------------
# Boot seam (docs/08 §3, gates/verbs-substance CONTRACT D-1): honor ${SCD_BUILD_TAGS} so the SAME
# wiring boots the fixture-tagged daemon under the substance gate (SCD_BUILD_TAGS=gate → //go:build
# gate fixture ModelProvider + corpus) as ships in production. `just build`/`just run` never set this
# var, so a shippable binary cannot contain the fixture path — the NATSEC invariant holds mechanically.
# Regression guard: 867a6ea rewrote this script from scratch (believing it empty) and DROPPED the tag
# threading that 43cc749 had added, silently redding the substance gate. Restored here.
say "Building scd"
if [ -n "${SCD_BUILD_TAGS:-}" ]; then
  go build -tags "${SCD_BUILD_TAGS}" -o "${root}/.run.bin.scd" ./cmd/scd \
    || die "scd build failed (see the go output above)."
else
  go build -o "${root}/.run.bin.scd" ./cmd/scd \
    || die "scd build failed (see the go output above)."
fi
mkdir -p "${root}/.run"
mv "${root}/.run.bin.scd" "${root}/.run/scd"

# ---- 3. loadout: honour the caller's, else self-provision from the resident reason model ----------------
# 24LOADOUT-P1 fix (a): run.sh self-provisions ONLY when SC_LOADOUT is UNSET; otherwise it carries the
# caller/operator-supplied loadout THROUGH to scd verbatim, so the served tier is genuinely bound to the
# weights the caller attested (docs/00 §3). Pre-867a6ea scd inherited the caller's SC_LOADOUT; the 867a6ea
# rewrite dropped that pass-through (the 2nd casualty of the same rewrite that dropped SCD_BUILD_TAGS,
# restored 88413f0). Without this, `just run` overrode the caller loadout with its own olmo3 default, so
# every L1.3 swap/label livegate (gates/L1.3 bootRealStack) had its loadout thrown away — G1.3e red for the
# wrong reason, G1.3f green vacuously. G1.3j is the standing observer of this seam.
if [ -n "${SC_LOADOUT:-}" ]; then
  loadout="${SC_LOADOUT}"
  [ -s "${loadout}" ] || die "SC_LOADOUT is set to '${loadout}', but that file is missing or empty. Honouring a caller loadout requires it to exist."
  say "Honouring caller-supplied loadout: ${loadout} (self-provision skipped)"
else
  say "Provisioning loadout from '${model}'"
  loadout="${root}/.run/loadout.json"
  bash scripts/provision-loadout.sh "${model}" "reason" "T1" "${engine}" "reason" > "${loadout}" 2>"${root}/.run/provision.err" \
    || { cat "${root}/.run/provision.err" >&2; die "provisioning the loadout failed."; }
  [ -s "${loadout}" ] || die "provisioning produced an empty loadout."
  say "Loadout written: ${loadout}"
fi

# ---- 4. optional: ingest a corpus BEFORE launch (scd snapshots the corpus at boot) ----------------------
store="${root}/.run/store.db"
if [ -n "${corpus}" ]; then
  [ -d "${corpus}" ] || die "corpus '${corpus}' is not a directory."
  say "Ingesting corpus '${corpus}' -> ${store} (fail-closed)"
  bash scripts/ingest.sh "${corpus}" "${store}" \
    || die "ingest failed - no half-provenanced corpus was left. Fix the corpus and re-run."
  say "Corpus ingested; answers will be grounded + cited."
else
  say "No --corpus given: launching over an empty corpus. Ask works; answers return honestly 'ungrounded' (never a fabricated citation)."
fi

# ---- 5. launch scd --------------------------------------------------------------------------------------
say "Launching scd (run-dir ${root}/.run)"
SC_LOADOUT="${loadout}" \
SC_OLLAMA_ENDPOINT="${ollama_base}" \
SC_GUARD_MODEL="${guard}" \
  "${root}/.run/scd" --run-dir "${root}/.run" > "${root}/.run/scd.log" 2>&1 &
scd_pid=$!
echo "${scd_pid}" >> "${root}/.run/pids"

# ---- 6. wait for the wire (address + token), fail loud if it never comes up ------------------------------
say "Waiting for the appliance to come up"
addr=""
for _ in $(seq 1 50); do
  if [ -s "${root}/.run/address" ] && [ -s "${root}/.run/token" ]; then
    addr="$(cat "${root}/.run/address")"
    break
  fi
  if ! kill -0 "${scd_pid}" 2>/dev/null; then
    echo "--- scd.log ---" >&2; tail -20 "${root}/.run/scd.log" >&2
    die "scd exited during boot (pid ${scd_pid}). See .run/scd.log above."
  fi
  sleep 0.2
done
[ -n "${addr}" ] || { tail -20 "${root}/.run/scd.log" >&2; die "scd never wrote .run/address (see .run/scd.log)."; }

# ---- 7. sanity: an authenticated no-model read actually answers ------------------------------------------
tok="$(cat "${root}/.run/token")"
code="$(curl -s --max-time 8 -o /dev/null -w '%{http_code}' "${addr}/v1/worthalook" -H "Authorization: Bearer ${tok}" || echo 000)"
[ "${code}" = "200" ] || say "note: /v1/worthalook returned ${code} (the daemon is up; investigate if this isn't 200)."

# ---- done -----------------------------------------------------------------------------------------------
printf '\n\033[1;32m+ superConductor is up.\033[0m\n'
printf '  address : %s   (.run/address)\n' "${addr}"
printf '  token   : .run/token  (per-run bearer; owner-readable only)\n'
printf '  log     : .run/scd.log\n'
printf '  corpus  : %s\n' "$([ -n "${corpus}" ] && echo "grounded (${corpus})" || echo "empty - answers are 'ungrounded'")"
printf '\nLaunch the operator app (it discovers .run/ by climbing to the repo root):\n'
printf '  cd app && swift run\n'
printf '\nStop everything:\n'
printf '  scripts/run-stop.sh\n'
