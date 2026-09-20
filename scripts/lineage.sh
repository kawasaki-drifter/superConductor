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
# product-line name specific enough that no ordinary identifier collides with it — `wan2\.[0-9]`); the
# SHORT tier (bge, gte, yi) is matched only in the shapes a model name takes, so `string`, `ringBuf` and
# `step3 :=` stay code. Where a family publishes under an org id, the org id is the token (inclusionAI
# for Ling/Ring, ByteDance-Seed for Seed-OSS, rednote-hilab for dots.llm1, stepfun-ai for Step) — a
# short model name that is also an English word is never added to the list bare; it is bounded to the
# real tag shape instead (24CONF-P7: `yi1.5:9b`, `bge:large`, `gte:base` are the family's own bare
# ollama-library tags, not the org-prefixed HF id).
#
# THREE FAMILIES ARE GRAMMAR-ANCHORED, NOT ENUMERATED (D-8, ops/conductor/DECISIONS-LOG.md, 2026-09-19):
# MiniMax, inclusionAI's Ling/Ring, and StepFun each shipped a sibling bare tag (`minimax-text-01`,
# `ling-flash-2.0`, `ring-flash`, `step-3`, `step1x`, `24LINEAGE-P3`) that a per-tag enumeration missed
# by construction — enumerating a family's tags one release at a time has no closure property. Instead
# each of these three is matched by the TAG SHAPE its family actually publishes:
#   minimax  — `minimax-` followed by zero or more letters/hyphens then a digit (`minimax-m2`,
#              `minimax-01`, `minimax-text-01`, `minimax-vl-01`); bare "minimax" (the game-theory term)
#              never matches, because it requires the trailing digit no ordinary use of the word has.
#   ling/ring — `ling-`/`ring-` followed by any tag-shaped suffix (`ling-mini`, `ring-1t`, `ling-flash`,
#              `ring-flash`, and future siblings). Both are ordinary English morphemes, so this is the
#              one anchor of the three with real collision risk (`ring-buffer`, `ring-fenced`,
#              `ring-tone`, `ring-leader`, `ring-master`, `ring-side`, `ring-road`, `ring-bearer`,
#              `ring-worm`, `ring-necked` are real compounds a bare hyphen anchor would catch) — those
#              are the ALLOW_SHORT list below, checked against the same line the DENY hit came from.
#   step     — StepFun ships both hyphenated (`step-3`) and merged (`step1x`) version tags; matched as
#              `step-<digits>` or `step<digits><letter>`. Bare `step3`/`step-1`-as-loop-counter/pipeline-
#              stage-label never matches either shape without the family's own digit-then-letter or
#              hyphen-then-digit-only pattern, and the frozen `step3 := 0` / `step3 = 3` / `step3=1`
#              collision fixture (`g_lin_ab_spelling_test.go`) has no hyphen and no trailing letter.
# Every family beyond these three stays on plain enumeration until it recurs (D-8 declines a general
# anchoring framework ahead of measured need).
DENY_LONG='qwen|qwq|tongyi|marco-o1|aidc-ai|alibaba|deepseek|chatglm|glm|codegeex|cogvlm|thudm|zai-org|zhipu'
DENY_LONG="${DENY_LONG}|kimi|moonshot|moonlight|minicpm|openbmb|internlm|intern-s1|internvl|opengvlab"
DENY_LONG="${DENY_LONG}|baichuan|hunyuan|tencent|ernie|baidu|pangu|skywork|baai|flagembedding|minimaxai"
DENY_LONG="${DENY_LONG}|stepfun|bytedance|doubao|seed-oss|inclusionai|rednote|dots\.llm|xverse|meituan"
DENY_LONG="${DENY_LONG}|longcat|wan-ai|wan2\.[0-9]|01-ai|sensenova|iflytek|telechat|tigerbot"
DENY_SHORT='bge-|gte-|bgem3|(^|[^[:alnum:]])(bge|gte)[_:]|yi[-:][0-9]|(^|[^[:alnum:]])yi[-:][a-z]'
DENY_SHORT="${DENY_SHORT}|(^|[^[:alnum:]])yi[0-9]"
DENY_SHORT="${DENY_SHORT}|(^|[^[:alnum:]])minimax-[a-z-]*[0-9]"
DENY_SHORT="${DENY_SHORT}|(^|[^[:alnum:]])(ling|ring)-[[:alnum:]][[:alnum:].-]*"
DENY_SHORT="${DENY_SHORT}|(^|[^[:alnum:]])step-[0-9]+|(^|[^[:alnum:]])step[0-9]+[a-z]"
DENY="${DENY_LONG}|${DENY_SHORT}"
# The ling/ring anchor's own allow-list: ordinary English `ring-`/`ling-` compounds it would otherwise
# catch. A line is judged only if it matches DENY and does NOT ALSO match ALLOW_SHORT — line-granular,
# same coarseness the census already uses for the comment-vs-code split (docs/03 §5 precedent).
ALLOW_SHORT='ring-tone|ring-fenc|ring-buffer|ring-leader|ring-master|ring-side|ring-road|ring-bearer|ring-worm|ring-necked'
ALLOW_SHORT="${ALLOW_SHORT}|ring-0|ring-3|ring-signature|ring-shaped|ring-around|ring-topology|ring-oscillator|ring-terminal"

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
hits3=$(mktemp) || cannot "mktemp failed"
hits4=$(mktemp) || cannot "mktemp failed"
viol=$(mktemp) || cannot "mktemp failed"
evtmp=$(mktemp) || cannot "mktemp failed"
manihits=$(mktemp) || cannot "mktemp failed"
attested=$(mktemp) || cannot "mktemp failed"
unatt=$(mktemp) || cannot "mktemp failed"
trap 'rm -f "$walk" "$hits" "$hits2" "$hits3" "$hits4" "$viol" "$evtmp" "$manihits" "$attested" "$unatt"' EXIT

selfpath="${self_dir}/${self}"
cd -- "${root}" || cannot "cannot enter the root \`${root}\`"

# G-LIN-i (CONTRACT.md §9, D-10): the census can catch an excluded NAME; it cannot see an excluded-taught
# model wearing a clean one. A lane-writable attestation manifest closes that gap. Absence of the manifest
# is the honest default (everything clean is un-attested, not CANNOT ANSWER); presence-but-unreadable is
# CANNOT ANSWER (a permissions bug must not read as a silent `un-attested=0`).
manifest_rel="ops/conductor/MBOM-ATTESTATION.md"
if [ -e "${manifest_rel}" ]; then
    if [ ! -r "${manifest_rel}" ]; then
        cannot "the attestation manifest ${manifest_rel} exists but is not readable — a binding's attested status cannot be known if the ledger that would say so cannot be read"
    fi
    grep -Ei '^ATTESTED:[[:space:]]' "${manifest_rel}" > "${manihits}" 2> /dev/null
    rc=$?
    if [ "${rc}" -gt 1 ]; then cannot "grep failed (exit ${rc}) reading ${manifest_rel}"; fi
    awk '{print tolower($2)}' "${manihits}" > "${attested}"
fi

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

# allow_filter <in> <out> <rel>: copies <in> to <out>, dropping any line that also matches
# ALLOW_SHORT (the ling/ring anchor's ordinary-English collisions). `grep -v` on an all-suppressed
# input exits 1 (no output) — that is an answer, not a read failure; only exit >1 is one.
allow_filter() {
    af_in=$1
    af_out=$2
    af_rel=$3
    if [ ! -s "${af_in}" ]; then
        : > "${af_out}"
        return
    fi
    grep -vEi "${ALLOW_SHORT}" "${af_in}" > "${af_out}" 2> /dev/null
    rc=$?
    if [ "${rc}" -gt 1 ]; then cannot "grep failed (exit ${rc}) allow-filtering ${af_rel}"; fi
}

# scan_file <path> <rel> <out> <mode>: appends one violation line per binding in <path> to <out>; for a
# JSON file it also adds to the json-binding and ollama_tag counters. mode "main" additionally runs the
# G-LIN-i un-attested arm over this file's clean (non-DENY) JSON bindings; mode "evidence" does not — the
# evidence zone is exempt from the verdict entirely, un-attested included.
scan_file() {
    sf_path=$1
    sf_rel=$2
    sf_out=$3
    sf_mode=$4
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
        allow_filter "${hits2}" "${hits3}" "${sf_rel}"
        while IFS= read -r m; do
            printf 'BOUND-JSON %s:%s\n' "${sf_rel}" "${m%%:*}" >> "${sf_out}"
        done < "${hits3}"
        if [ "${sf_mode}" = "main" ] && [ -s "${hits}" ]; then
            # Clean bindings = every hit minus the ones that ended up as an actual violation above (a
            # DENY hit that ALLOW_SHORT rescued is clean too, and belongs in the attestation pool).
            grep -vFxf "${hits3}" "${hits}" > "${hits4}" 2> /dev/null
            rc=$?
            if [ "${rc}" -gt 1 ]; then cannot "grep failed (exit ${rc}) isolating clean bindings in ${sf_rel}"; fi
            while IFS= read -r m; do
                name=$(printf '%s\n' "${m#*:}" | sed -En 's/^[^"]*"(ollama_tag|model)"[[:space:]]*:[[:space:]]*"([^"]*)".*/\2/p')
                if [ -z "${name}" ]; then continue; fi
                lname=$(printf '%s' "${name}" | tr '[:upper:]' '[:lower:]')
                if [ -s "${attested}" ] && grep -Fxq "${lname}" "${attested}"; then
                    :
                else
                    printf 'UNATTESTED-JSON %s:%s\n' "${sf_rel}" "${name}" >> "${unatt}"
                fi
            done < "${hits4}"
        fi
        ;;
    *)
        grep -nEi "${DENY}" "${sf_path}" > "${hits}" 2> /dev/null
        rc=$?
        if [ "${rc}" -gt 1 ]; then cannot "grep failed (exit ${rc}) reading ${sf_rel}"; fi
        allow_filter "${hits}" "${hits3}" "${sf_rel}"
        while IFS= read -r m; do
            ln=${m%%:*}
            body=${m#*:}
            lead=$(printf '%s' "${body}" | sed 's/^[[:space:]]*//')
            case "${lead}" in
            '#'* | '//'* | '<!--'*) : ;; # a comment is a mention, not a binding
            *) printf 'BOUND-CODE %s:%s\n' "${sf_rel}" "${ln}" >> "${sf_out}" ;;
            esac
        done < "${hits3}"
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
        scan_file "${path}" "${rel}" "${evtmp}" "evidence"
        if [ -s "${evtmp}" ]; then nevidence=$((nevidence + 1)); fi
        continue
    fi
    nfiles=$((nfiles + 1))
    scan_file "${path}" "${rel}" "${viol}" "main"
done < "${walk}"
njsonbind=${sf_json_binds}
ntaglines=${sf_tag_lines}

# --live judges the box itself: weights resident in the local ollama registry are one `ollama run`
# from being a binding, whatever the tree says. Static `--check` stays deterministic for post-commit.
if [ "${live}" -eq 1 ]; then
    command -v ollama > /dev/null 2>&1 || cannot "--live asked but no \`ollama\` on PATH — absence of the runtime is not evidence of absence of the weights"
    # The status must be ollama's own: piping into awk would report awk's, and a dead daemon would read
    # as an empty registry and certify weights the census never listed.
    listing=$(ollama list 2> /dev/null || true) || cannot "\`ollama list\` failed — the registry could not be listed, so its weights were not judged"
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

nunattested=0
if [ -s "${unatt}" ]; then
    sort -u "${unatt}"
    nunattested=$(sort -u "${unatt}" | wc -l | tr -d ' ')
fi

# The exemptions and the skipped types are PRINTED. An exemption nobody sees becomes permanent.
printf 'LINEAGE: exempt: gates/ (hostile fixtures) · ops/*-evidence/ (frozen evidence) · vendor/ build/ node_modules/ archive/ .wip-parked/ (root only) · comments (prose is not a binding)\n'
printf 'LINEAGE: not walked: .md .txt (prose and plain lists) · every other file type not named under WHAT IS A BINDING (.log .diff .tmpl .pbxproj … and extensionless files) — a name there is neither judged nor certified\n'
printf 'LINEAGE: evidence-zone bindings: %d\n' "${nevidence}"
printf 'LINEAGE: un-attested=%d\n' "${nunattested}"
printf 'LINEAGE: files=%d json-bindings=%d violations=%d\n' "${nfiles}" "${njsonbind}" "${nviol}"

if [ "${nviol}" -gt 0 ]; then exit 1; fi
exit 0
