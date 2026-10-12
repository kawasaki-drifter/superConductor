#!/usr/bin/env sh
# MUTANT (G-BKP-real) — CONTRACT §6 item 1. The fix hoisted frameGuard/adjunctGuard into sentenceBacks as
# deterministic, backend-INDEPENDENT guards (24GROUND-P41). This mutant reintroduces exactly the
# backend-specificity the finding is about: both guards run ONLY when the installed Entailer is the
# lexical stub, restoring the real-backend blind spot BKP-1 forbids.
#
# Verified against CODE, never comments: the anchor is the frameGuard/adjunct-guard block inside
# sentenceBacks specifically (sentenceScore's own, separate copy at the top of the file is untouched —
# this unit's gate exercises ChunkBacksClaim -> factBacks -> sentenceBacks, not the score path).
#
# PREDICTED EFFECT: G-BKP-real goes RED (the eleven refuse-rows the real backend currently gets wrong
# stay wrong, now by construction instead of by accident) while G-BKP-lex stays green (the lexical
# backend still always satisfies the `ok` branch, so its behaviour is unchanged) — the asymmetry
# CONTRACT §1 says is the whole defect.
set -eu
s=api/grounding/support.go

anchor='	// 24GROUND-P41: frame and adjunct preservation, deterministic and backend-independent, same call
	// position as the three guards above. See frameGuard/adjunctGuard'"'"'s own doc comments.
	if !frameGuard(chunkText, claim) {
		return false
	}
	if !adjunctGuard(chunkText, claim) {
		return false
	}'

n="$(grep -c '24GROUND-P41: frame and adjunct preservation, deterministic and backend-independent' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gbkp-real-ignore-the-real-backend: expected exactly one sentenceBacks frame/adjunct-guard block" >&2
    echo "        in ${s}; found ${n}. The veto has been reshaped - re-author this mutant." >&2
    exit 1
fi

replacement='	// MUTANT gbkp-real-ignore-the-real-backend: frame/adjunct preservation now consulted ONLY on the
	// lexical backend - the exact backend-specificity 24GROUND-P41/BKP-1 forbids, reintroduced.
	if _, ok := v.Entailer.(lexicalEntailer); ok {
		if !frameGuard(chunkText, claim) {
			return false
		}
		if !adjunctGuard(chunkText, claim) {
			return false
		}
	}'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gbkp-real-ignore-the-real-backend: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gbkp-real-ignore-the-real-backend' "${s}"; then
    echo "gbkp-real-ignore-the-real-backend: mutation did not apply." >&2
    exit 1
fi
if grep -q '24GROUND-P41: frame and adjunct preservation, deterministic and backend-independent' "${s}"; then
    echo "gbkp-real-ignore-the-real-backend: the original unconditional guard block survived." >&2
    exit 1
fi
if ! grep -q '^func frameGuard(' "${s}" || ! grep -q '^func adjunctGuard(' "${s}"; then
    echo "gbkp-real-ignore-the-real-backend: frameGuard/adjunctGuard must SURVIVE (still called on the" >&2
    echo "        lexical branch), so the RED is the veto's behaviour and not a compile error." >&2
    exit 1
fi
