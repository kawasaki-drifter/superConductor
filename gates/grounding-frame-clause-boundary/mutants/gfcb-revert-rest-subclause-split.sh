#!/usr/bin/env sh
# MUTANT (G-FCB-revert-rest-subclause-split) — CONTRACT §6 item 6 (FCB-5/FCB-6, 24GROUND-P53 group A).
# Deletes the sub-clause split `frameRestSubclauses` adds (api/grounding/support.go, c858e8a7e): reverts
# it to returning `rest` undivided, so `frameOperatorsScoped`'s per-sub-clause loop iterates exactly one
# "sub-clause" — the whole of `rest`, exactly as it tested before this amendment. Without it, the Project
# Grayburn sentence's LATER sub-clause ("with up to four variants") shares tokens with the undivided
# `rest`, so the EARLIER sub-clause's own hedge ("likely") is wrongly pulled in again — the defect
# `G-FCB-rest-subclause-variants` is filed against.
#
# Verified against CODE, never comments: the anchor is `frameRestSubclauses`'s exact body (git show
# c858e8a7e -- api/grounding/support.go).
#
# PREDICTED EFFECT: G-FCB-rest-subclause-variants goes RED (wrongly refused again — "likely" required of
# a claim stating only the later, unrelated sub-clause). G-FCB-ctl-rest-subclause-layout stays green
# (still correctly refused — it states the EARLIER sub-clause itself, so the undivided-`rest` overlap
# test still finds overlap and still requires "likely", same verdict as the real fix). Every row in
# `rows` (items 1-5's own arms, including `trailing_condition`) is untouched: none of their `rest`
# segments carries a second, later comma, so `frameRestSubclauses` returning `[]string{rest}` here is
# observationally identical to splitting a comma-less string — MEASURED: `strings.Split("x", ",")` and
# `[]string{"x"}` are the same slice for any `rest` with zero commas of its own.
set -eu
s=api/grounding/support.go

anchor='func frameRestSubclauses(rest string) []string {
	return strings.Split(rest, ",")
}'

n="$(grep -c 'return strings.Split(rest, ",")' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gfcb-revert-rest-subclause-split: expected exactly one frameRestSubclauses body in ${s};" >&2
    echo "        found ${n}. The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='func frameRestSubclauses(rest string) []string {
	// MUTANT gfcb-revert-rest-subclause-split: split removed, rest tested as one undivided span again.
	return []string{rest}
}'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gfcb-revert-rest-subclause-split: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfcb-revert-rest-subclause-split: split removed' "${s}"; then
    echo "gfcb-revert-rest-subclause-split: mutation did not apply." >&2
    exit 1
fi
if grep -q 'return strings.Split(rest, ",")' "${s}"; then
    echo "gfcb-revert-rest-subclause-split: the original split survived." >&2
    exit 1
fi
