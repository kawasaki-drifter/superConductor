#!/bin/sh
# lineage.sh — THE MODEL-LINEAGE CENSUS. Enforces the full-lineage rule (docs/00 §3 + the §6 row of
# 2026-09-19; first recorded as the 24RETR-P21 provenance correction, commit a037e62a3).
#
#   sh scripts/lineage.sh --check [--live] [--root <dir>]
#
# THE PROPERTY, one sentence: a model of excluded lineage (Chinese-origin backbone OR distillation
# teacher, anywhere in the ancestry) is never BOUND — not as a loadout `ollama_tag`, not as a
# provisioning/export model NAME, not as a tooling default, not (under --live) as weights resident on
# this box — while remaining freely MENTIONABLE as prose, comment, exclusion rationale, or hostile
# fixture.
#
# WHAT IS A BINDING. A non-comment line in a *.sh / *.py / *.go file, or an `"ollama_tag"` / `"model"`
# key line in a *.json file. Comments and *.md prose are NOT bindings: this tree legitimately carries
# the excluded names as exclusion rationale (ingestion/export_reranker_onnx.py header), attack
# narrative (services/router/router.go), and ledger history. A census that reds the rule's own
# rationale teaches the tree to delete the rationale.
#
# TWO EXEMPTION ZONES, BOTH NARROW, NAMED IN THE SUMMARY:
#   gates/           — hostile-model fixtures (the ollama-cp attack, the ZERO fixture) are the rule
#                      BEING TESTED, not the rule being broken.
#   ops/*-evidence/  — frozen evidence of executed runs. Editing evidence to green a census would
#                      falsify the record; the a037e62a3 correction already downgraded those results
#                      to diagnostic-only. The zone is read-only history, never licence for new runs —
#                      new tooling lands outside it and is judged.
#
# THE FAMILY LIST IS THE CONTROL, and it is deliberately FAMILY-level, not tag-level: a checkpoint of
# any nationality distilled from an excluded teacher is excluded lineage (mxbai-rerank-v2 and the
# published BGE rerankers were dropped for exactly this — ingestion/export_reranker_onnx.py). The list
# grows by one line here; it never shrinks without a docs/00 §6 row. This script excludes ITSELF from
# the walk — it carries the list.
#
# EXIT: 0 no violations · 1 one or more violations · 2 the census CANNOT ANSWER. On 2 it prints
# `LINEAGE: CANNOT ANSWER — <reason>` and NO summary line, because a summary is a claim the census ran.
set -u

self=$(basename -- "$0")
self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
default_root=$(CDPATH= cd -- "${self_dir}/.." && pwd)

# Excluded families, case-insensitive ERE. Written to match ollama tags and HF names alike.
DENY='qwen|deepseek|chatglm|glm-?[0-9]|kimi|minicpm|internlm|baichuan|hunyuan|ernie|pangu|skywork|yi[-:][0-9]|bge-|gte-'

mode=""
live=0
root=""

cannot() {
    printf 'LINEAGE: CANNOT ANSWER — %s\n' "$1"
    exit 2
}

while [ $# -gt 0 ]; do
    case "$1" in
    --check) mode="check"; shift ;;
    --live) live=1; shift ;;
    --root)
        if [ $# -lt 2 ]; then cannot "--root needs a directory"; fi
        root="$2"; shift 2 ;;
    -h | --help)
        printf 'usage: sh scripts/lineage.sh --check [--live] [--root <dir>]\n'
        printf '  the model-lineage census (docs/00 §3, ruled 2026-09-19)\n'
        exit 0 ;;
    *) cannot "unknown argument \`$1\` — usage: sh scripts/lineage.sh --check [--live] [--root <dir>]" ;;
    esac
done

if [ "${mode}" != "check" ]; then
    cannot "no mode given — usage: sh scripts/lineage.sh --check [--live] [--root <dir>]"
fi
if [ -z "${root}" ]; then root="${default_root}"; fi
if [ ! -d "${root}" ]; then cannot "the root \`${root}\` is not a directory"; fi
root=$(CDPATH= cd -- "${root}" && pwd)

LC_ALL=C
export LC_ALL

nfiles=0
njsonbind=0
ntaglines=0

walk=$(mktemp) || cannot "mktemp failed"
hits=$(mktemp) || cannot "mktemp failed"
viol=$(mktemp) || cannot "mktemp failed"
trap 'rm -f "$walk" "$hits" "$viol"' EXIT

# The walk. gates/ and ops/*-evidence/ are the exemption zones; .git/vendor/build and the parked tree
# are not source; archive/ is history. *.md is prose everywhere and never walked.
find "${root}" \
    \( -name .git -o -name vendor -o -name build -o -name node_modules -o -name .wip-parked \
    -o -name archive -o -name gates -o -path '*-evidence' \) -prune -o \
    -type f \( -name '*.json' -o -name '*.sh' -o -name '*.py' -o -name '*.go' \) \
    ! -name "${self}" -print > "${walk}"

while IFS= read -r path; do
    nfiles=$((nfiles + 1))
    rel=${path#"${root}"/}
    case "${path}" in
    *.json)
        grep -nEi '"(ollama_tag|model)"[[:space:]]*:' "${path}" > "${hits}" 2>/dev/null
        rc=$?
        # grep: 0 = matched, 1 = no match (both an answer); >1 = it could not read the file.
        if [ "${rc}" -gt 1 ]; then cannot "grep failed (exit ${rc}) reading ${rel}"; fi
        while IFS= read -r m; do
            njsonbind=$((njsonbind + 1))
            case "${m}" in *ollama_tag*) ntaglines=$((ntaglines + 1)) ;; esac
            if printf '%s\n' "${m}" | grep -qEi "${DENY}"; then
                printf 'BOUND-JSON %s:%s\n' "${rel}" "${m%%:*}" >> "${viol}"
            fi
        done < "${hits}"
        ;;
    *)
        grep -nEi "${DENY}" "${path}" > "${hits}" 2>/dev/null
        rc=$?
        if [ "${rc}" -gt 1 ]; then cannot "grep failed (exit ${rc}) reading ${rel}"; fi
        while IFS= read -r m; do
            ln=${m%%:*}
            body=${m#*:}
            lead=$(printf '%s' "${body}" | sed 's/^[[:space:]]*//')
            case "${lead}" in
            '#'* | '//'*) : ;; # a comment is a mention, not a binding
            *) printf 'BOUND-CODE %s:%s\n' "${rel}" "${ln}" >> "${viol}" ;;
            esac
        done < "${hits}"
        ;;
    esac
done < "${walk}"

# --live judges the box itself: weights resident in the local ollama registry are one `ollama run`
# from being a binding, whatever the tree says. Static `--check` stays deterministic for post-commit.
if [ "${live}" -eq 1 ]; then
    command -v ollama > /dev/null 2>&1 || cannot "--live asked but no \`ollama\` on PATH — absence of the runtime is not evidence of absence of the weights"
    ollama list 2> /dev/null | awk 'NR > 1 { print $1 }' > "${hits}" || cannot "\`ollama list\` failed"
    while IFS= read -r tag; do
        if printf '%s\n' "${tag}" | grep -qEi "${DENY}"; then
            printf 'LIVE-WEIGHTS %s — resident in the local ollama registry\n' "${tag}" >> "${viol}"
        fi
    done < "${hits}"
fi

# ANTI-VACUITY FLOORS. A walk that never reached a loadout reports success over nothing — the loadout
# is the file this census exists for.
if [ "${ntaglines}" -lt 1 ]; then
    cannot "no \`ollama_tag\` binding line was scanned anywhere under this root — the census is not reaching the loadout, and an empty input set reports success forever"
fi
if [ "${nfiles}" -lt 25 ]; then
    cannot "only ${nfiles} file(s) walked, floor 25 — the walk is not reaching the tree"
fi

nviol=0
if [ -s "${viol}" ]; then
    sort -u "${viol}"
    nviol=$(sort -u "${viol}" | wc -l | tr -d ' ')
fi

# The exemptions are PRINTED. An exemption nobody sees becomes permanent.
printf 'LINEAGE: exempt: gates/ (hostile fixtures) · ops/*-evidence/ (frozen evidence) · *.md + comments (prose is not a binding)\n'
printf 'LINEAGE: files=%d json-bindings=%d violations=%d\n' "${nfiles}" "${njsonbind}" "${nviol}"

if [ "${nviol}" -gt 0 ]; then exit 1; fi
exit 0
