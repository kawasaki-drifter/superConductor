#!/usr/bin/env sh
# MUTANT a-original-deny (gates/lineage-census, 24LINEAGE-P2 acceptance): restore the pre-24LINEAGE-P2 DENY (14 of 43 candidate names): the defect itself.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the script was
# reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified against the FILE
# and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant a-original-deny: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "DENY=\"${DENY_LONG}|${DENY_SHORT}\""
new = "DENY='qwen|deepseek|chatglm|glm-?[0-9]|kimi|minicpm|internlm|baichuan|hunyuan|ernie|pangu|skywork|yi[-:][0-9]|bge-|gte-'"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant a-original-deny: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant a-original-deny: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or new not in r:
    sys.exit("mutant a-original-deny: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant a-original-deny: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant a-original-deny applied: ${f}"
