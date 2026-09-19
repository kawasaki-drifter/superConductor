#!/usr/bin/env sh
# MUTANT for TestA05_PythonZoning (D-3, DECISIONS-LOG 2026-09-19): Python directly under ops/ — not inside any `-evidence` directory.
#
# The exemption D-3 grants is EXACT-SEGMENT `ops/<x>-evidence/` and nothing else (binding 1). This drops a
# Python file at `ops/` — a place the exemption must NOT reach — and the zoning gate must go RED naming
# it. If the exemption is ever loosened into a prefix/suffix/name match that admits this path, the mutant
# SURVIVES and that is the signal. (A self-mutant reverting the exemption is impossible: the runner refuses
# a mutant that edits the gate dir it certifies. So the defect is produced the way it would actually arise —
# a probe script written into a place a loose rule would forgive.)
#
# Runs from the repo root. Explicit if/then; verifies against the FILE SYSTEM and the INDEX, not comments.
set -eu
dir="ops"
target="${dir}/a05_mutant_probe.py"

if [ -e "${target}" ]; then
    echo "mutant a05-python-in-ops-bare-file: ${target} already exists — the working tree was not restored; refusing" >&2
    exit 1
fi
if [ ! -d "${dir}" ]; then
    echo "mutant a05-python-in-ops-bare-file: ${dir}/ is not a directory — this mutant was derived against a tree that had it; RE-DERIVE it, never re-point the path" >&2
    exit 1
fi

mkdir -p "${dir}"
printf '%s\n' '# MUTANT a05-python-in-ops-bare-file: a Python probe where A05 zoning must refuse it.' 'print("probe")' > "${target}"
# A created file must be `git add`ed or the runner's `git diff HEAD` cannot see the mutation (mutants.sh,
# restore_tree: "A mutant that CREATES a file must `git add` it").
git add -- "${target}"

# --- THE SELF-CHECK, AGAINST THE INDEX AND THE FILE. -------------------------------------------------
if [ ! -s "${target}" ]; then
    echo "mutant a05-python-in-ops-bare-file: the probe was not written — the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
if ! git ls-files --error-unmatch -- "${target}" >/dev/null 2>&1; then
    echo "mutant a05-python-in-ops-bare-file: the probe is not in the index — the runner cannot see, or restore, it" >&2
    exit 1
fi
# The property under test: this path is NOT exactly `ops/<x>-evidence/`. Checked here so a future edit to
# `dir` cannot turn this into a mutant of an exempt path and have it "survive" for the wrong reason.
case "${dir}" in
    ops/*-evidence)
        echo "mutant a05-python-in-ops-bare-file: ${dir} IS an exempt ops/<x>-evidence dir — this mutant would survive by design" >&2
        exit 1 ;;
esac
echo "mutant a05-python-in-ops-bare-file applied: ${target}"
