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
model="gpt-oss:20b"           # the T1 reason anchor (docs/01 §3: T1 reasoning serves as GGUF on this stack)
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
#
# WHERE EVERY curl IN THIS FILE GETS ITS DESTINATION (OPEN-FINDINGS 24SPILL-P15 and 24SPILL-P16). The URL
# below is composed from the appliance's own configuration, and the appliance's guarantee is about the
# SOCKET, not about the string: docs/00 §4's transmit row is "Nothing leaves the box." Two of these calls
# carry the appliance's own BEARER TOKEN in a header (${tok}, read from .run/token) and one carries the
# operator's question in its body, so a destination that moves under any of them hands those to a host
# nothing in this tree named.
#
# Two channels, and they are not the same kind of thing.
#
#   -q, FIRST on every invocation (24SPILL-P16). It makes the call perform NO configuration-file lookup at
#   all. It is deliberately not one more refusal to add to a list: curl chooses a destination from a config
#   file by several keywords, of which `connect-to` is only the one that was measured moving these exact
#   lines, and the file's LOCATION is itself an environment variable — so neither a strip-list at a spawn
#   site nor a flag-per-keyword here can enumerate the channel. Consulting nothing is what closes it, and
#   it closes the keywords a future curl adds at the same time. This is the same argument this appliance
#   already uses at three other clients; b57 wrote that the four fixes were the same shape, and pass 88
#   MEASURED that they were not. Three performed no lookup. This one refused one knob. Now it looks up
#   nothing.
#
#   --noproxy '*' (24SPILL-P15). A separate channel with no config file in it: curl honours the ambient
#   proxy variables and does NOT exempt loopback, exactly as Python's urllib does not and Go's transport
#   does. This says "no proxy for any host" to curl itself — never-proxy at the client, which is what
#   `Proxy: nil` is in the two Go clients. -q does not cover it and it does not cover -q.
#
# THESE SITES WERE IN NOBODY'S CENSUS AND b57 FOUND THEM BY LOOKING (H-b57-1). `G-RH-a` computes its
# perimeter from `go list -deps` + `go/ast` and `G-RH-g` extends it across the Go/Python boundary; a shell
# script that shells out is a fifth language, and until `G-RH-i` no gate in this tree could form the
# question. That gate now censuses these invocations out of this file and drives each one, so a call added
# here tomorrow is covered the day it lands rather than the day someone remembers it.
say "Preflight: checking Ollama at ${ollama_root}"
curl -q -s --noproxy '*' --max-time 5 -o /dev/null "${ollama_root}/api/version" \
  || die "Ollama is not reachable at ${ollama_root}. Start it (ollama serve), then re-run."

# THE RESIDENCY QUESTION IS ASKED OF THE HOST THE APPLIANCE RESOLVED (OPEN-FINDINGS 24SPILL-P17). This
# used to run `ollama ls`, and that program reads OLLAMA_HOST — Ollama's own variable, which this launcher
# never set for it. So the line above asked ${ollama_root} whether it was ALIVE and the line here asked a
# host the appliance never named whether the content-refusal layer's weights were present: check-then-use
# across two different objects, and not even the same name. cmd/scd/endpoint.go's "there is one resolution
# and every half obeys it" is true of every half this tree COMPILES and was false of the one it INVOKES —
# a perimeter computed over the files a repository contains cannot see a program it merely runs.
#
# The fix is to stop invoking it. `ollama ls` is itself a client of /api/tags, so the answer is identical
# and it now comes from the endpoint the appliance resolved, over the same client, with the same
# destination discipline as every other call in this file. It fails CLOSED and LOUD: a body this launcher
# cannot read is a refusal to boot, never a silent "nothing is resident" (docs/04: a control that reports
# a clean result it did not compute is a fake control).
tags="$(curl -q -sf --noproxy '*' --max-time 8 "${ollama_root}/api/tags")" \
  || die "could not read the resident-model list from ${ollama_root} (it answered the version probe, but /api/tags did not). Refusing to decide residency from anywhere else."
case "${tags}" in
  *'"models"'*) ;;
  *) die "${ollama_root} answered /api/tags with a body this launcher cannot read as a model list. Refusing to treat an unreadable answer as 'nothing is resident'." ;;
esac
resident="$(printf '%s' "${tags}" | tr ',' '\n' | sed -n 's/.*"name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')"
# The reason-model residency check is a corollary of self-provisioning from ${model} (step 3). When the
# caller/operator hands in a loadout via SC_LOADOUT (24LOADOUT-P1 fix a), run.sh does NOT provision from
# ${model}, so requiring ${model} resident would wrongly block a legitimate loadout that attests other
# weights. The safety is not lost — but it is a SERVE-time act, not a boot-time one: §2.3 verification
# (the tier-bound-to-weights check) runs inside scd's router at SERVE (services/router Serve), so a caller
# loadout whose attested weights aren't resident on THIS box boots fine and 503s every Ask. scd does NOT
# fail closed at boot on that — boot only checks the manifest STRUCTURE (docs/04 #6: non-empty, named,
# digest present), not the §2.3 binding. So run.sh must not trust "the daemon came up" as "the box can
# serve": step 7 below EXERCISES a real serve path for a honoured caller loadout and refuses to print the
# green banner if it 503s (24LOADOUT-P2). The guard-model and Ollama-reachable checks stay unconditional
# (guard is passed via env at launch regardless of the loadout).
if [ -z "${SC_LOADOUT:-}" ]; then
  printf '%s\n' "${resident}" | grep -q "^${model}\b" \
    || die "reason model '${model}' is not resident at ${ollama_root}. Pull it first:  ollama pull ${model}"
fi
printf '%s\n' "${resident}" | grep -q "^${guard}\b" \
  || die "guard model '${guard}' is not resident at ${ollama_root}. Pull it first:  ollama pull ${guard}  (the content-refusal/redaction layer needs it, docs/01 6)"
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

# ---- 7. sanity: the box is up AND can actually SERVE the loadout it came up with -------------------------
tok="$(cat "${root}/.run/token")"
# 7a. cheap liveness: an authenticated no-model read answers (the daemon is wired and reachable).
code="$(curl -q -s --noproxy '*' --max-time 8 -o /dev/null -w '%{http_code}' "${addr}/v1/worthalook" -H "Authorization: Bearer ${tok}" || echo 000)"
[ "${code}" = "200" ] || say "note: /v1/worthalook returned ${code} (the daemon is up; investigate if this isn't 200)."

# 7b. real serve probe (24LOADOUT-P2). The no-model read above proves the daemon is UP, never that it can
# SERVE: §2.3 (the tier is bound to the weights) is a serve-time act in scd's router, so a caller-supplied
# SC_LOADOUT that attests weights not resident on THIS box — or a wrong/altered artefact — boots, writes
# .run/address, and then 503s EVERY /v1/ask. A launcher that printed "+ superConductor is up." over that
# box would be lying (docs/04 timestamp-lie shape: "up" that means "will 503"). So exercise a REAL serve
# path and fail CLOSED-loud on a 503 BEFORE the banner. Only for a HONOURED caller loadout: the
# self-provision branch provisions from a checked-resident model with a freshly-computed digest, so its
# served tag is guaranteed to match §2.3 (the prover confirmed this branch cannot reach the bad state) —
# probing it would only add a model generation to every default `just run`.
if [ -n "${SC_LOADOUT:-}" ]; then
  say "Serve probe: confirming the honoured loadout can actually serve (§2.3 is a serve-time act)"
  ask_code="$(curl -q -s --noproxy '*' --max-time 90 -o /dev/null -w '%{http_code}' \
    -X POST "${addr}/v1/ask" \
    -H "Authorization: Bearer ${tok}" \
    -H 'Content-Type: application/json' \
    -H 'Accept: text/event-stream' \
    --data '{"question":"serve-probe: confirm this box can serve its loadout"}' || echo 000)"
  case "${ask_code}" in
    200)
      say "Serve probe OK: the box answered a real /v1/ask over the honoured loadout." ;;
    503)
      tail -20 "${root}/.run/scd.log" >&2
      kill "${scd_pid}" 2>/dev/null
      rm -rf "${root}/.run"
      die "the honoured loadout '${loadout}' cannot serve: /v1/ask returned 503 (§2.3 - the attested weights are not resident/verifiable on THIS box). Refusing to report the box 'up'. Provision the loadout's weights on this box (or fix the artefact), then re-run." ;;
    *)
      say "note: serve probe /v1/ask returned ${ask_code} (not 200/503; the daemon is up - investigate if a real Ask should have answered)." ;;
  esac
fi

# ---- done -----------------------------------------------------------------------------------------------
printf '\n\033[1;32m+ superConductor is up.\033[0m\n'
printf '  address : %s   (.run/address)\n' "${addr}"
printf '  token   : .run/token  (per-run bearer; owner-readable only)\n'
printf '  log     : .run/scd.log\n'
printf '  corpus  : %s\n' "$([ -n "${corpus}" ] && echo "grounded (${corpus})" || echo "empty - answers are 'ungrounded'")"
printf '\nStop everything:\n'
printf '  scripts/run-stop.sh\n'
