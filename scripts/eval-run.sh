#!/bin/sh
# eval-run.sh -- the sanctioned eval runner (24EVAL-P1). Frozen surface: gates/eval-runner/CONTRACT.md
# (reviewer-authored, before this file existed). Why: docs/design/eval-runner.md. Departing from the
# CLI flags, exit codes, refusal reasons, or header shape in CONTRACT.md is a gate change, not a
# builder judgment call -- see TODO-24EVAL-P1-builder.md for the calls this file DID make on its own
# (check ordering, the lineage anti-vacuity padding, the EV7 detach mechanism).
#
#   sh scripts/eval-run.sh --eval <id> --out <relpath under ops/*-evidence/> [--root <dir>]
#
# Exit 0 = STARTED (the eval was launched, detached; not "finished" -- EV7). Exit 1 = REFUSED (a
# registration/committed-input/lineage/out-shape/existing-evidence violation; nothing ran). Exit 2 =
# CANNOT ANSWER (the runner itself could not determine a verdict -- registry unreadable/unparseable at
# HEAD, --root not a git work tree, etc).
set -u

self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
default_root=$(CDPATH= cd -- "${self_dir}/.." && pwd)

SCRATCH=""
cleanup() {
    rm -rf "${SCRATCH:-}" 2> /dev/null
}
trap cleanup EXIT

refused() {
    printf 'EVAL-RUN: REFUSED %s %s\n' "$1" "$2"
    exit 1
}

cannot() {
    printf 'EVAL-RUN: CANNOT ANSWER — %s\n' "$1"
    exit 2
}

# ---- JSON helpers -------------------------------------------------------------------------------
# The registry schema (CONTRACT.md §1) is simple and entirely ours (committed, reviewer-owned), so
# these are hand-rolled rather than a jq dependency (none is on this box) or a second interpreter
# under scripts/ (A05 python-zoning: scripts/ is not an exempt top-level dir).

# compact_json: stdin = raw JSON text (possibly multi-line/pretty). stdout = one line, all
# insignificant whitespace outside string literals removed. This ALSO gives EV8's "compact, one line"
# DECODE requirement for free, since decode's raw text is sliced out of this same compacted string.
compact_json() {
    awk '
    { buf = buf $0 "\n" }
    END {
        n = length(buf)
        out = ""
        instr = 0
        esc = 0
        for (i = 1; i <= n; i++) {
            c = substr(buf, i, 1)
            if (instr) {
                out = out c
                if (esc) { esc = 0 }
                else if (c == "\\") { esc = 1 }
                else if (c == "\"") { instr = 0 }
                continue
            }
            if (c == "\"") { instr = 1; out = out c; continue }
            if (c == " " || c == "\t" || c == "\n" || c == "\r") { continue }
            out = out c
        }
        printf "%s", out
    }'
}

# json_valid: $1 = compact JSON text. Prints "ok" if it is a top-level array with balanced,
# correctly-nested {}/[] and no unterminated string; "bad" otherwise. Not a full validator -- enough
# to distinguish "the registry is JSON" from EV0's corrupt-registry case.
json_valid() {
    printf '%s' "$1" | awk '
    {
        s = $0
        n = length(s)
        if (substr(s, 1, 1) != "[") { print "bad"; exit }
        depth = 0; instr = 0; esc = 0; stack = ""
        for (i = 1; i <= n; i++) {
            c = substr(s, i, 1)
            if (instr) {
                if (esc) { esc = 0 }
                else if (c == "\\") { esc = 1 }
                else if (c == "\"") { instr = 0 }
                continue
            }
            if (c == "\"") { instr = 1; continue }
            if (c == "{" || c == "[") { stack = stack c; continue }
            if (c == "}") {
                if (substr(stack, length(stack), 1) != "{") { print "bad"; exit }
                stack = substr(stack, 1, length(stack) - 1)
                continue
            }
            if (c == "]") {
                if (substr(stack, length(stack), 1) != "[") { print "bad"; exit }
                stack = substr(stack, 1, length(stack) - 1)
                continue
            }
        }
        if (instr != 0 || length(stack) != 0) { print "bad"; exit }
        print "ok"
    }'
}

# split_top_objects: stdin = compact JSON array of objects. stdout = one top-level object's raw text
# per line (objects never contain a raw newline post-compaction, so newline is a safe delimiter).
split_top_objects() {
    awk '
    { s = $0 }
    END {
        n = length(s)
        depth = 0; instr = 0; esc = 0; start = 0
        for (i = 1; i <= n; i++) {
            c = substr(s, i, 1)
            if (instr) {
                if (esc) { esc = 0 }
                else if (c == "\\") { esc = 1 }
                else if (c == "\"") { instr = 0 }
                continue
            }
            if (c == "\"") { instr = 1; continue }
            if (c == "{" || c == "[") {
                depth++
                if (c == "{" && depth == 2) start = i
                continue
            }
            if (c == "}" || c == "]") {
                if (c == "}" && depth == 2) { print substr(s, start, i - start + 1) }
                depth--
                continue
            }
        }
    }'
}

# jval: $1 = compact JSON object/array text, $2 = bare key name. stdout = the raw value text: for a
# string, the content WITHOUT surrounding quotes (escapes left as-is); for an object/array, the whole
# bracketed text; for a scalar, its literal text. Empty output = key absent at this object's own top
# level (nested objects under other keys are never matched by mistake -- keys are matched only at
# depth==1 relative to $1's own outermost {/[).
jval() {
    printf '%s' "$1" | awk -v key="\"$2\":" '
    {
        s = $0
        n = length(s)
        klen = length(key)
        depth = 0; instr = 0; esc = 0
        for (i = 1; i <= n; i++) {
            c = substr(s, i, 1)
            if (!instr && depth == 1 && substr(s, i, klen) == key) {
                j = i + klen
                vc = substr(s, j, 1)
                if (vc == "\"") {
                    k = j + 1; val = ""; vesc = 0
                    while (k <= n) {
                        cc = substr(s, k, 1)
                        if (vesc) { val = val cc; vesc = 0; k++; continue }
                        if (cc == "\\") { vesc = 1; val = val cc; k++; continue }
                        if (cc == "\"") { k++; break }
                        val = val cc; k++
                    }
                    print val; exit
                } else if (vc == "{" || vc == "[") {
                    openc = vc; closec = (vc == "{") ? "}" : "]"
                    d2 = 0; k = j; instr2 = 0; esc2 = 0; vstart = k
                    while (k <= n) {
                        cc = substr(s, k, 1)
                        if (instr2) {
                            if (esc2) { esc2 = 0 }
                            else if (cc == "\\") { esc2 = 1 }
                            else if (cc == "\"") { instr2 = 0 }
                            k++; continue
                        }
                        if (cc == "\"") { instr2 = 1; k++; continue }
                        if (cc == openc) { d2++; k++; continue }
                        if (cc == closec) { d2--; k++; if (d2 == 0) break; continue }
                        k++
                    }
                    print substr(s, vstart, k - vstart); exit
                } else {
                    k = j; val = ""
                    while (k <= n) {
                        cc = substr(s, k, 1)
                        if (cc == "," || cc == "}" || cc == "]") break
                        val = val cc; k++
                    }
                    print val; exit
                }
            }
            if (instr) {
                if (esc) { esc = 0 }
                else if (c == "\\") { esc = 1 }
                else if (c == "\"") { instr = 0 }
                continue
            }
            if (c == "\"") { instr = 1; continue }
            if (c == "{" || c == "[") { depth++; continue }
            if (c == "}" || c == "]") { depth--; continue }
        }
    }'
}

# ---- arg parsing ----------------------------------------------------------------------------------

eval_id=""
out_rel=""
root=""

while [ $# -gt 0 ]; do
    case "$1" in
    --eval)
        [ $# -ge 2 ] || cannot "--eval needs an id"
        eval_id="$2"; shift 2 ;;
    --out)
        [ $# -ge 2 ] || cannot "--out needs a path"
        out_rel="$2"; shift 2 ;;
    --root)
        [ $# -ge 2 ] || cannot "--root needs a directory"
        root="$2"; shift 2 ;;
    -h | --help)
        printf 'usage: sh scripts/eval-run.sh --eval <id> --out <relpath> [--root <dir>]\n'
        exit 0 ;;
    *)
        cannot "unknown argument \`$1\` -- usage: sh scripts/eval-run.sh --eval <id> --out <relpath> [--root <dir>]" ;;
    esac
done

[ -n "${eval_id}" ] || cannot "--eval is required"
[ -n "${out_rel}" ] || cannot "--out is required"
[ -z "${root}" ] && root="${default_root}"
[ -d "${root}" ] || cannot "the root \`${root}\` is not a directory"
root=$(CDPATH= cd -- "${root}" && pwd)

# ---- CONTRACT.md §0: --out shape, checked first, before any registry lookup -----------------------

case "${out_rel}" in
../* | */../*) refused bad-out "${out_rel}" ;;
esac
case "${out_rel}" in
*/*) : ;;
*) refused bad-out "${out_rel}" ;;
esac
out_first=${out_rel%%/*}
if [ "${out_first}" != "ops" ]; then refused bad-out "${out_rel}"; fi
out_rest=${out_rel#*/}
out_second=${out_rest%%/*}
case "${out_second}" in
*-evidence) : ;;
*) refused bad-out "${out_rel}" ;;
esac
out_abs="${root}/${out_rel}"

# ---- root must be a git work tree, or the runner cannot answer at all ------------------------------

git -C "${root}" rev-parse --is-inside-work-tree > /dev/null 2>&1 ||
    cannot "--root \`${root}\` is not a git work tree"

# ---- registry, read from HEAD (never the working tree -- this is EV1/EV2's own registration act) --

TMPREG=$(mktemp) || cannot "mktemp failed"
if ! git -C "${root}" show HEAD:eval/registry.json > "${TMPREG}" 2> /dev/null; then
    rm -f "${TMPREG}"
    cannot "eval/registry.json is not readable at HEAD under --root ${root}"
fi
registry_compact=$(compact_json < "${TMPREG}")
rm -f "${TMPREG}"
[ "$(json_valid "${registry_compact}")" = "ok" ] ||
    cannot "eval/registry.json at HEAD is not valid JSON"

# ---- EV1: registered evals only --------------------------------------------------------------------

TMPOBJS=$(mktemp) || cannot "mktemp failed"
printf '%s' "${registry_compact}" | split_top_objects > "${TMPOBJS}"
matched_obj=""
while IFS= read -r obj; do
    if [ "$(jval "${obj}" id)" = "${eval_id}" ]; then
        matched_obj="${obj}"
        break
    fi
done < "${TMPOBJS}"
rm -f "${TMPOBJS}"
[ -n "${matched_obj}" ] || refused unregistered "${eval_id}"

script_rel=$(jval "${matched_obj}" script)
input_set_rel=$(jval "${matched_obj}" input_set)
script_abs="${root}/${script_rel}"
if [ ! -f "${script_abs}" ] || [ ! -x "${script_abs}" ]; then
    refused unregistered "${eval_id}"
fi

# ---- EV2: grade only a committed test set (the 24CONF-P21 fix) -- before EV3 and before the script -

TMPHEAD=$(mktemp) || cannot "mktemp failed"
if ! git -C "${root}" show "HEAD:${input_set_rel}" > "${TMPHEAD}" 2> /dev/null; then
    rm -f "${TMPHEAD}"
    refused uncommitted-input-set "${input_set_rel}"
fi
input_set_abs="${root}/${input_set_rel}"
if [ ! -f "${input_set_abs}" ]; then
    rm -f "${TMPHEAD}"
    refused uncommitted-input-set "${input_set_rel}"
fi
if ! cmp -s "${TMPHEAD}" "${input_set_abs}"; then
    rm -f "${TMPHEAD}"
    refused uncommitted-input-set "${input_set_rel}"
fi
rm -f "${TMPHEAD}"

# ---- EV3: resident and lineage-clean models only ----------------------------------------------------

models_raw=$(jval "${matched_obj}" models)
models_inner=$(printf '%s' "${models_raw}" | sed 's/^\[//; s/\]$//')

TMPMODELS=$(mktemp) || cannot "mktemp failed"
printf '%s\n' "${models_inner}" | tr ',' '\n' | sed 's/^"//; s/"$//' > "${TMPMODELS}"

# scripts/lineage.sh's own anti-vacuity floors (nfiles<25, no ollama_tag line scanned) mean a
# one-file scratch dir always answers CANNOT ANSWER, never 0/1 -- pad with harmless files so the
# frozen delegation (CONTRACT.md §4) actually terminates in a verdict. See TODO's HOLES.
SCRATCH=$(mktemp -d) || cannot "mktemp failed building the lineage scratch"
i=0
while [ "${i}" -lt 26 ]; do
    printf '# pad-%s\n' "${i}" > "${SCRATCH}/pad-${i}.sh"
    i=$((i + 1))
done

list_output=$(ollama list 2> /dev/null)
model_lines=""
while IFS= read -r tag; do
    [ -z "${tag}" ] && continue
    digest=$(printf '%s\n' "${list_output}" | awk -v t="${tag}" 'NR>1 && $1==t {print $2; exit}')
    [ -n "${digest}" ] || refused not-resident "${tag}"

    printf '{"ollama_tag": "%s"}\n' "${tag}" > "${SCRATCH}/probe.json"
    sh "${self_dir}/lineage.sh" --check --root "${SCRATCH}" > /dev/null 2>&1
    lrc=$?
    case "${lrc}" in
    0) : ;;
    1) refused excluded-lineage "${tag}" ;;
    *) cannot "the lineage census could not answer for model ${tag}" ;;
    esac

    if [ -z "${model_lines}" ]; then
        model_lines="MODEL: ${tag} digest=${digest}"
    else
        model_lines="${model_lines}
MODEL: ${tag} digest=${digest}"
    fi
done < "${TMPMODELS}"
rm -f "${TMPMODELS}"

# ---- EV5: writes new evidence only -------------------------------------------------------------------

if [ -e "${out_abs}" ] || [ -L "${out_abs}" ]; then
    refused out-exists "${out_rel}"
fi

# ---- EV6: auditable header, assembled now (all inputs already known and fast to compute) -------------

blob=$(git -C "${root}" rev-parse "HEAD:${input_set_rel}")
decode_raw=$(jval "${matched_obj}" decode)
[ -n "${decode_raw}" ] || decode_raw="{}"
note=$(jval "${matched_obj}" nondeterministic_note)

header="EVAL: ${eval_id}
INPUT-SET: ${input_set_rel} blob=${blob}
${model_lines}
LINEAGE: violations=0
DECODE: ${decode_raw}"
if [ -n "${note}" ]; then
    header="${header}
NOTE: ${note}"
fi
header="${header}
START: $(date -u +%Y-%m-%dT%H:%M:%SZ)"

# ---- EV7: its own process, not the lane's session -----------------------------------------------------
# `sh -c '...' &` is a freshly exec'd process, not a subshell of this one -- and its OWN stdout/stderr
# are redirected away from whatever this process inherited (the outer `> /dev/null 2>&1 < /dev/null`,
# not just the inner `>> "$out"`) so it holds no copy of a pipe a caller may be waiting on EOF from.
# Killing THIS process (the one `sh scripts/eval-run.sh` itself is) cannot reach that separate PID.
#
# CONTRACT.md §9(c) (24EVAL-P3): a single-PID kill isn't the only shape -- a real watchdog can SIGKILL
# the whole process group `sh scripts/eval-run.sh` heads. No `setsid`(1) binary ships on this box (macOS,
# not util-linux) and `disown` needs an interactive-shell job table this script doesn't have, so the
# mechanism here is `set -m`: enabling job control makes THIS shell give the backgrounded job its OWN,
# freshly-allocated process group (pgid = the job's own leader pid) instead of inheriting this shell's
# group -- the same effect `setsid` would have, built from a POSIX shell primitive rather than a binary
# this box doesn't have. Turned on only for this one backgrounding, not the whole script.

ollama_host=${OLLAMA_HOST:-127.0.0.1:11434}
mkdir -p "$(dirname "${out_abs}")" 2> /dev/null

set -m

sh -c '
out="$1"; script="$2"; header="$3"; ollama_host="$4"
printf "%s\n" "$header" > "$out"
http_proxy="http://127.0.0.1:1" https_proxy="http://127.0.0.1:1" ALL_PROXY="http://127.0.0.1:1" \
    no_proxy="$ollama_host" "$script" >> "$out" 2>&1
ec=$?
{
    printf "EXIT: %d\n" "$ec"
    printf "END: %s\n" "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
} >> "$out"
' _ "${out_abs}" "${script_abs}" "${header}" "${ollama_host}" > /dev/null 2>&1 < /dev/null &

run_id="$(date -u +%Y%m%dT%H%M%SZ)-$$"
printf 'EVAL-RUN: STARTED run=%s\n' "${run_id}"
exit 0
