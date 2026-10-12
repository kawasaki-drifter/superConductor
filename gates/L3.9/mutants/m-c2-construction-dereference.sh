#!/usr/bin/env sh
# MUTANT (m-c2-construction-dereference) — 24CODE-P1's own regression, re-applied: NewMirror's
# copyTree must never dereference a symlink planted inside the workspace during construction.
#
# Delete copyTree's symlink skip (services/codeagent/mirror.go) so a workspace symlink to an
# outside file is read through by os.ReadFile exactly as it was before the fix, and its target's
# bytes are materialized inside the mirror as a plain file. This single line is the whole of the
# regression REVIEW-CODE-r4.md measured: treeSize's own symlink skip is untouched by this mutant and
# still reports a near-zero size for the symlink entry, so the byte cap passes while the copy step
# writes the full outside file underneath it — the cap and the copy disagreeing is a CONSEQUENCE of
# this one line, not a second independent defect, which is why one mutant reds both named gates:
#   TestGL39C2f_ConstructionNeverDereferencesWorkspaceSymlink — the content-leak half
#   TestGL39C2g_CapMeasuresWhatConstructionWouldRead           — the cap-bypass half (same root cause)
# Measured directly against this tree before authoring this script: reverting ONLY treeSize's own
# skip (leaving copyTree's intact) does NOT red G-L39-C2g — copyTree still refuses to materialize
# anything, so the actual bytes under the mirror's root stay at zero regardless of what the cap
# arithmetic computes. The defect is observable only through copyTree, so that is what this mutant
# targets; a mutant that touched treeSize alone would be touching something adjacent, not the thing
# C2g's gate is actually watching.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c2-construction-dereference.sh   (gate, deterministic)
set -eu

target=services/codeagent/mirror.go
if [ ! -f "${target}" ]; then
    echo "m-c2-construction-dereference: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'ModeSymlink' "${target}")" != "2" ]; then
    echo "m-c2-construction-dereference: expected exactly two symlink-skip guards (treeSize, copyTree)" >&2
    echo "  in ${target} — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		target := filepath.Join(dst, rel)'''
replacement = '''		target := filepath.Join(dst, rel) // MUTANT m-c2-construction-dereference: copyTree's symlink skip deleted'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c2-construction-dereference: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c2-construction-dereference' "${target}" || { echo "m-c2-construction-dereference: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
