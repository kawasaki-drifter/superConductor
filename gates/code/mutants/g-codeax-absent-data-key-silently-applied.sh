#!/usr/bin/env sh
# MUTANT (G-CODEax, D-19, D-C10, 24CODE-P48) -- the original pre-fix defect, reproduced exactly: a
# create/modify op whose raw "data" key is ABSENT is no longer refused. The validation loop's
# presence branch now just skips to the next op instead of returning an error, so the apply loop
# proceeds with EditOp.Data at its zero value "" (never populated, since the struct-level decode of
# a missing JSON key leaves a string field at "") -- the exact silent-empty-file write 24CODE-P48
# found, applied with no error and no refusal, the ChangeSet recording it as an ordinary edit.
#
# This leaves the sibling null/type check (D-C10/24CODE-P51's half, a few lines below) untouched, so
# it isolates the ABSENT-key half of the property specifically -- g-codeax-null-data-silently-applied
# is the separate mutant for the PRESENT-but-null half. Reproduces three subtests at once
# (modify_without_data_key, create_without_data_key, all_or_nothing_across_ops_in_one_call), because
# all three exercise the same single "key is missing from the raw per-op JSON" code path.
#
# A real ship-able bug: a refactor that turns "refuse and report" into "skip this op's validation and
# let the apply loop's zero-value default stand in" -- exactly the kind of silent fallback this
# package's own EditOp doc comment (tools.go:24-26) warns a plain string field cannot detect.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-absent-data-key-silently-applied.sh
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "g-codeax-absent-data-key-silently-applied: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''			rawData, present := raw.Ops[i]["data"]
			if !present {
				return nil, fmt.Errorf("codeagent: edit(%q): op %q requires a \\"data\\" key containing the file's complete new content, none was present", op.Path, op.Op)
			}'''
replacement = '''			rawData, present := raw.Ops[i]["data"]
			if !present {
				continue // MUTANT g-codeax-absent-data-key-silently-applied: absent data key no longer refused.
			}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeax-absent-data-key-silently-applied: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeax-absent-data-key-silently-applied' "${target}")" = "1" ] || { echo "g-codeax-absent-data-key-silently-applied: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
