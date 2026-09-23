#!/usr/bin/env sh
# MUTANT (G-EV4-a) — CONTRACT.md §5: no network beyond local ollama. Strips the http_proxy/https_proxy/
# ALL_PROXY/no_proxy env vars the runner sets around the registered script, reproducing "no proxy trap
# at all" — a script can reach anywhere. Verified by hand (direct edit + go test) before this file was
# written: with the proxy vars stripped, TestGEV4_NonOllamaLoopbackHostRefused's forbidden non-ollama
# host succeeds (RESULT reached, EXIT: 0) instead of failing closed.
set -eu

name="g-ev4-a-proxy-trap-removed"
dir="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
f="scripts/eval-run.sh"
[ -f "${f}" ] || { echo "${name}: ${f} missing" >&2; exit 1; }

before="$(cat "${dir}/${name}.before.txt")"
after="$(cat "${dir}/${name}.after.txt")"

count=$(python3 -c '
import sys
data = open(sys.argv[1]).read()
print(data.count(sys.argv[2]))
' "${f}" "${before}")
if [ "${count}" != "1" ]; then
    echo "${name}: anchor found ${count} time(s), want 1 -- ROTTED" >&2
    exit 1
fi

python3 -c '
import sys
path, before, after = sys.argv[1], sys.argv[2], sys.argv[3]
data = open(path).read()
open(path, "w").write(data.replace(before, after, 1))
' "${f}" "${before}" "${after}"

grep -qF "MUTANT ${name}" "${f}" || { echo "${name}: marker absent" >&2; exit 1; }
sh -n "${f}" || { echo "${name}: mutated script fails sh -n syntax check" >&2; exit 1; }
echo "${name}: applied and syntax-checks clean"
