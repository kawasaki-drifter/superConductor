#!/usr/bin/env sh
# MUTANT (G-FPR-ctl) — CONTRACT §6 item 2. Rather than reverting the fix, this mutant WIDENS it past the
# genuine sense distinction: frameOperatorSenseActive is made to report EVERY occurrence of a lexicon
# word as non-epistemic, unconditionally — "stop checking this lexicon at all" wearing a narrower
# disguise, CONTRACT §1's FPR-2 corollary names exactly this failure mode.
#
# Verified against CODE, never comments: the anchor is the function's own signature line; the mutation
# makes the body ignore its switch entirely.
#
# PREDICTED EFFECT: G-FPR-ctl goes RED — ctl_target_hedge ("the target throughput is...", genuine
# irrealis) and ctl_states_attribution ("the report states that...", genuine attribution) are now wrongly
# ADMITTED, because the sense check no longer distinguishes their epistemic reading from the ordinary
# one it exists to carve out. G-FPR-hom/G-FPR-adj stay green: every admit-row ALREADY wants
# frameOperatorSenseActive to return false for its lexicon word (that is what makes it ADMIT today), so
# making it unconditionally false changes nothing for those rows — only the controls, which need it to
# return TRUE for their genuine epistemic use, are affected.
set -eu
s=api/grounding/support.go

anchor='func frameOperatorSenseActive(op string, toks []string, i, n int) bool {
	switch op {'

n="$(grep -c 'func frameOperatorSenseActive(op string, toks \[\]string, i, n int) bool {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gfpr-widen-to-swallow-controls: expected exactly one frameOperatorSenseActive definition in" >&2
    echo "        ${s}; found ${n}. The guard has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='func frameOperatorSenseActive(op string, toks []string, i, n int) bool {
	// MUTANT gfpr-widen-to-swallow-controls: every lexicon word treated as non-epistemic, always —
	// the switch below is now dead code, kept only so the function still compiles.
	return false
	switch op {'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gfpr-widen-to-swallow-controls: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfpr-widen-to-swallow-controls: every lexicon word treated as non-epistemic' "${s}"; then
    echo "gfpr-widen-to-swallow-controls: mutation did not apply." >&2
    exit 1
fi
