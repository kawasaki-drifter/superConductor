#!/usr/bin/env sh
# MUTANT (G-CWP) -- CONTRACT.md §5 item 1. Reverts cmd/scd-entail/main.go's probability fix (24GROUND-P44:
# probs[best], the WINNING label's own probability) back to the pre-fix wire bug (probs[1], always the
# entailment-class probability regardless of which label won the argmax) -- the structural defect this
# unit was originally filed against, and the one G-CWP-neg's own rows were measured RED on at authoring.
# Rebuilds the out-of-process scd-entail binary from the mutated source and repoints
# gates/entail-pin/loadout-entail.json (the reviewer-owned, non-frozen pin -- see that file's own README)
# at the rebuilt binary, for the duration of this mutant's run only.
#
# Verified against CODE, never comments: the anchor is the literal return statement 24GROUND-P44's own
# doc comment (main.go:4-7) names as the bug.
#
# PREDICTED EFFECT: G-CWP-neg goes RED again (both rows wrongly ADMITTED, exactly as CONTRACT §0/§2
# measured before the wire fix existed) while G-CWP-ctl/G-CWP-ctl-genericword/G-CWP-sanity stay green.
# G-CWP-sanity calls Entails directly and asserts only the LABEL, which this mutant never touches. The
# two controls were already correctly admitted under the fix, and the old bug's probs[1] (near-zero
# whenever the winning label is Contradiction, since probs[1] is the ENTAILMENT-class share) only ever
# makes the `prob >= v.Threshold` poisoning check fire LESS often, never more -- a row that was admitted
# because the real backend's Contradiction confidence used to clear the threshold cannot be flipped to
# "poisoned" by a change that makes that same comparison harder to clear, not easier.
set -eu
s=cmd/scd-entail/main.go
pin=gates/entail-pin/loadout-entail.json

anchor='	return labels[best], probs[best], false, nil'
n="$(grep -cF "${anchor}" "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gcwp-revert-wire-prob: expected exactly one probs[best] return in ${s}; found ${n}." >&2
    echo "        The wire format has been reshaped -- re-author this mutant." >&2
    exit 1
fi
replacement='	return labels[best], probs[1], false, nil // MUTANT gcwp-revert-wire-prob: pre-24GROUND-P44 bug restored'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gcwp-revert-wire-prob: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'return labels\[best\], probs\[1\], false, nil' "${s}"; then
    echo "gcwp-revert-wire-prob: mutation did not apply." >&2
    exit 1
fi
if grep -q 'return labels\[best\], probs\[best\], false, nil' "${s}"; then
    echo "gcwp-revert-wire-prob: the fixed return survived." >&2
    exit 1
fi

# --- rebuild the out-of-process binary from the mutated source, and repoint the pin at it --------------
# cmd/scd-entail is built WITHOUT cgo (CLAUDE.md's own identity section) -- it loads the onnxruntime
# dylib at runtime via purego, so a plain `go build` is the correct, documented invocation here.
scratch_dir=/tmp/gcwp-mutant-revert-wire-prob
mkdir -p "${scratch_dir}"
scratch_bin="${scratch_dir}/scd-entail"
if ! go build -o "${scratch_bin}" ./cmd/scd-entail; then
    echo "gcwp-revert-wire-prob: the mutated cmd/scd-entail failed to build." >&2
    exit 1
fi
scratch_sha="$(shasum -a 256 "${scratch_bin}" | awk '{print $1}')"

python3 - "${pin}" "${scratch_bin}" "${scratch_sha}" <<'PYEOF'
import json, sys
path, binpath, sha = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    doc = json.load(f)
doc["entail"]["bin"]["path"] = binpath
doc["entail"]["bin"]["sha256"] = sha
with open(path, "w") as f:
    json.dump(doc, f, indent=2)
    f.write("\n")
PYEOF

if ! grep -q "${scratch_bin}" "${pin}"; then
    echo "gcwp-revert-wire-prob: the pin file was not repointed at the rebuilt binary." >&2
    exit 1
fi
if grep -q "${scratch_sha}" "${pin}" ; then
    :
else
    echo "gcwp-revert-wire-prob: the pin file's sha256 was not updated to the rebuilt binary's digest." >&2
    exit 1
fi
