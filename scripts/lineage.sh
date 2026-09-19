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
# WHAT IS A BINDING. A non-comment line in a walked code/config file (*.sh *.py *.go *.swift *.plist
# *.yaml *.yml *.toml *.env, justfile, Makefile, Modelfile), or an `"ollama_tag"` / `"model"` key line
# in a *.json / *.jsonl file. Comments and *.md prose are NOT bindings: this tree legitimately carries
# the excluded names as exclusion rationale (ingestion/export_reranker_onnx.py header), attack
# narrative (services/router/router.go), and ledger history. A census that reds the rule's own
# rationale teaches the tree to delete the rationale. *.txt, *.md and every type not named here are NOT
# opened, and the census says so on a `LINEAGE: not walked:` line: a type skipped in silence is a
# certification of files it never read.
#
# EXEMPTION ZONES, EXACT PATH SHAPES (never a name at any depth), NAMED IN THE SUMMARY:
#   gates/           — hostile-model fixtures (the ollama-cp attack, the ZERO fixture) are the rule
#                      BEING TESTED, not the rule being broken. Root only.
#   ops/*-evidence/  — frozen evidence of executed runs, exactly `ops/<x>-evidence/` at the second
#                      path segment. Editing evidence to green a census would falsify the record; the
#                      a037e62a3 correction already downgraded those results to diagnostic-only. The
#                      zone is read-only history, never licence for new runs — new tooling lands
#                      outside it and is judged. It is exempt from the verdict but NOT from sight:
#                      `evidence-zone bindings: <n>` says how many of its files carry a binding.
#   vendor/ build/ node_modules/ archive/ .wip-parked/ — not source; root only.
#   .git             — any depth (a submodule's own .git is not source either).
#
# THE FAMILY LIST IS THE CONTROL, and it is deliberately FAMILY-level, not tag-level: a checkpoint of
# any nationality distilled from an excluded teacher is excluded lineage (mxbai-rerank-v2 and the
# published BGE rerankers were dropped for exactly this — ingestion/export_reranker_onnx.py). The list
# grows by one line here; it never shrinks without a docs/00 §6 row. This script excludes ITSELF from
# the walk by its own exact path — it carries the list; a copy anywhere else is judged.
#
# EXIT: 0 no violations · 1 one or more violations · 2 the census CANNOT ANSWER. On 2 it prints
# `LINEAGE: CANNOT ANSWER — <reason>` and NO summary line, because a summary is a claim the census ran.
# Anything the census could not read — a file, a directory, the ollama registry under --live — is a 2,
# never a pass over what it never opened.
set -u

self=$(basename -- "$0")
self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
default_root=$(CDPATH= cd -- "${self_dir}/.." && pwd)

# Excluded families, case-insensitive ERE. Written to match ollama tags, HF org/repo ids and the
# snake_case / class-name forms a script carries. Two tiers, because a short token is also an ordinary
# word: the DISTINCTIVE tier is matched anywhere in a line (a lab's org id, a family name, or a bare
# product-line name specific enough that no ordinary identifier collides with it — `wan2\.[0-9]`,
# `ling-mini`, `ring-1t`); the SHORT tier (bge, gte, yi, minimax) is matched only in the shapes a model
# name takes, so `string`, `ringBuf` and `step3 :=` stay code. Where a family publishes under an org
# id, the org id is the token (inclusionAI for Ling/Ring, ByteDance-Seed for Seed-OSS, rednote-hilab
# for dots.llm1, stepfun-ai for Step) — a short model name that is also an English word is never added
# to the list bare; it is bounded to the real tag shape instead (24CONF-P7: `minimax-m2`, `yi1.5:9b`,
# `bge:large`, `gte:base` are the family's own bare ollama-library tags, not the org-prefixed HF id).
DENY_LONG='qwen|qwq|tongyi|marco-o1|aidc-ai|alibaba|deepseek|chatglm|glm|codegeex|cogvlm|thudm|zai-org|zhipu'
DENY_LONG="${DENY_LONG}|kimi|moonshot|moonlight|minicpm|openbmb|internlm|intern-s1|internvl|opengvlab"
DENY_LONG="${DENY_LONG}|baichuan|hunyuan|tencent|ernie|baidu|pangu|skywork|baai|flagembedding|minimaxai"
DENY_LONG="${DENY_LONG}|stepfun|bytedance|doubao|seed-oss|inclusionai|rednote|dots\.llm|xverse|meituan"
DENY_LONG="${DENY_LONG}|longcat|wan-ai|wan2\.[0-9]|01-ai|sensenova|iflytek|telechat|tigerbot"
DENY_LONG="${DENY_LONG}|ling-mini|ring-1t"
DENY_SHORT='bge-|gte-|bgem3|(^|[^[:alnum:]])(bge|gte)[_:]|yi[-:][0-9]|(^|[^[:alnum:]])yi[-:][a-z]'
DENY_SHORT="${DENY_SHORT}|(^|[^[:alnum:]])yi[0-9]|(^|[^[:alnum:]])minimax-m[0-9]"
DENY="${DENY_LONG}|${DENY_SHORT}"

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
nevidence=0

walk=$(mktemp) || cannot "mktemp failed"
hits=$(mktemp) || cannot "mktemp failed"
hits2=$(mktemp) || cannot "mktemp failed"
viol=$(mktemp) || cannot "mktemp failed"
evtmp=$(mktemp) || cannot "mktemp failed"
trap 'rm -f "$walk" "$hits" "$hits2" "$viol" "$evtmp"' EXIT

selfpath="${self_dir}/${self}"
cd -- "${root}" || cannot "cannot enter the root \`${root}\`"

# The walk, in paths relative to the root so that every exemption is an exact path SHAPE: `-path ./gates`
# is the root's gates/, not any directory called gates. `.git` alone is name-keyed at any depth. The
# evidence zone is NOT pruned here — it is walked and judged apart (below), so it is seen but never a
# violation. *.md is prose everywhere and never walked.
find . \
    \( -name .git -o -path ./gates -o -path ./vendor -o -path ./build -o -path ./node_modules \
    -o -path ./archive -o -path ./.wip-parked \) -prune -o \
    -type f \( -name '*.json' -o -name '*.jsonl' -o -name '*.sh' -o -name '*.py' -o -name '*.go' \
    -o -name '*.swift' -o -name '*.plist' -o -name '*.yaml' -o -name '*.yml' -o -name '*.toml' \
    -o -name '*.env' -o -name '.env.*' -o -name justfile -o -name Justfile -o -name Makefile \
    -o -name makefile -o -name GNUmakefile -o -name '*.mk' -o -name 'Modelfile*' \) -print > "${walk}"
find_rc=$?
# A `find` that could not descend into a directory has certified a directory it never opened. Its own
# status is the only signal; the paths it printed before failing are not an answer.
if [ "${find_rc}" -ne 0 ]; then
    cannot "the walk failed (find exit ${find_rc}) — a directory under the root could not be read"
fi

sf_json_binds=0
sf_tag_lines=0

# scan_file <path> <rel> <out>: appends one violation line per binding in <path> to <out>; for a JSON
# file it also adds to the json-binding and ollama_tag counters.
scan_file() {
    sf_path=$1
    sf_rel=$2
    sf_out=$3
    case "${sf_rel}" in
    *.json | *.jsonl)
        grep -nEi '"(ollama_tag|model)"[[:space:]]*:' "${sf_path}" > "${hits}" 2> /dev/null
        rc=$?
        # grep: 0 = matched, 1 = no match (both an answer); >1 = it could not read the file.
        if [ "${rc}" -gt 1 ]; then cannot "grep failed (exit ${rc}) reading ${sf_rel}"; fi
        sf_n=$(wc -l < "${hits}" | tr -d ' ')
        sf_t=$(grep -ci 'ollama_tag' "${hits}")
        sf_json_binds=$((sf_json_binds + sf_n))
        sf_tag_lines=$((sf_tag_lines + sf_t))
        grep -Ei "${DENY}" "${hits}" > "${hits2}" 2> /dev/null
        rc=$?
        if [ "${rc}" -gt 1 ]; then cannot "grep failed (exit ${rc}) judging ${sf_rel}"; fi
        while IFS= read -r m; do
            printf 'BOUND-JSON %s:%s\n' "${sf_rel}" "${m%%:*}" >> "${sf_out}"
        done < "${hits2}"
        ;;
    *)
        grep -nEi "${DENY}" "${sf_path}" > "${hits}" 2> /dev/null
        rc=$?
        if [ "${rc}" -gt 1 ]; then cannot "grep failed (exit ${rc}) reading ${sf_rel}"; fi
        while IFS= read -r m; do
            ln=${m%%:*}
            body=${m#*:}
            lead=$(printf '%s' "${body}" | sed 's/^[[:space:]]*//')
            case "${lead}" in
            '#'* | '//'* | '<!--'*) : ;; # a comment is a mention, not a binding
            *) printf 'BOUND-CODE %s:%s\n' "${sf_rel}" "${ln}" >> "${sf_out}" ;;
            esac
        done < "${hits}"
        ;;
    esac
}

while IFS= read -r path; do
    rel=${path#./}
    # This script carries the list, so it is skipped by its own exact path; nothing else is exempt by name.
    if [ "${root}/${rel}" = "${selfpath}" ]; then continue; fi

    # ops/<x>-evidence/ at EXACTLY the second segment (`ops/a/b-evidence/` is not it; case's `*` spans `/`).
    evidence=0
    case "${rel}" in
    ops/*/*)
        seg=${rel#ops/}
        seg=${seg%%/*}
        case "${seg}" in *-evidence) evidence=1 ;; esac
        ;;
    esac

    if [ "${evidence}" -eq 1 ]; then
        : > "${evtmp}"
        scan_file "${path}" "${rel}" "${evtmp}"
        if [ -s "${evtmp}" ]; then nevidence=$((nevidence + 1)); fi
        continue
    fi
    nfiles=$((nfiles + 1))
    scan_file "${path}" "${rel}" "${viol}"
done < "${walk}"
njsonbind=${sf_json_binds}
ntaglines=${sf_tag_lines}

# --live judges the box itself: weights resident in the local ollama registry are one `ollama run`
# from being a binding, whatever the tree says. Static `--check` stays deterministic for post-commit.
if [ "${live}" -eq 1 ]; then
    command -v ollama > /dev/null 2>&1 || cannot "--live asked but no \`ollama\` on PATH — absence of the runtime is not evidence of absence of the weights"
    # The status must be ollama's own: piping into awk would report awk's, and a dead daemon would read
    # as an empty registry and certify weights the census never listed.
    listing=$(ollama list 2> /dev/null) || cannot "\`ollama list\` failed — the registry could not be listed, so its weights were not judged"
    if [ -z "${listing}" ]; then
        cannot "\`ollama list\` printed nothing, not even its header — the registry could not be listed"
    fi
    printf '%s\n' "${listing}" | awk 'NR > 1 { print $1 }' > "${hits}"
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

# The exemptions and the skipped types are PRINTED. An exemption nobody sees becomes permanent.
printf 'LINEAGE: exempt: gates/ (hostile fixtures) · ops/*-evidence/ (frozen evidence) · vendor/ build/ node_modules/ archive/ .wip-parked/ (root only) · comments (prose is not a binding)\n'
printf 'LINEAGE: not walked: .md .txt (prose and plain lists) · every other file type not named under WHAT IS A BINDING (.log .diff .tmpl .pbxproj … and extensionless files) — a name there is neither judged nor certified\n'
printf 'LINEAGE: evidence-zone bindings: %d\n' "${nevidence}"
printf 'LINEAGE: files=%d json-bindings=%d violations=%d\n' "${nfiles}" "${njsonbind}" "${nviol}"

if [ "${nviol}" -gt 0 ]; then exit 1; fi
exit 0
