#!/usr/bin/env sh
# MUTANT for TestA05_PythonZoning (REVIEW r153 hole 1, closed in r154): Python under `ingestion-old/` — a look-alike of the A05 skip `ingestion`.
#
# A05 used to skip any top-level dir that HasPrefix'd `.git`/`.venv`/`ingestion`/`sandbox`/`eval`, so this
# name was forgiven Python by resembling one. The skips are exact segments now (a05SkippedTopDir). This drops
# a Python file at `ingestion-old/` and the zoning gate must go RED naming it; if the skip is ever loosened
# back to a prefix match the mutant SURVIVES and that is the signal. (A self-mutant reverting the gate is
# impossible — the runner refuses a mutant that edits the gate dir it certifies — so the defect is produced the
# way it would actually arise: a probe script written into a place a loose rule forgives.)
#
# Runs from the repo root. Explicit if/then; verifies against the FILE SYSTEM and the INDEX, not comments.
set -eu
dir="ingestion-old"
target="${dir}/a05_mutant_probe.py"

if [ -e "${dir}" ]; then
    echo "mutant a05-python-in-loose-skip-ingestion-old: ${dir} already exists — the working tree was not restored (or the tree grew this path); refusing" >&2
    exit 1
fi

mkdir -p "${dir}"
printf '%s\n' '# MUTANT a05-python-in-loose-skip-ingestion-old: a Python probe where A05 zoning must refuse it.' 'print("probe")' > "${target}"
# A created file must be `git add`ed or the runner's `git diff HEAD` cannot see the mutation (mutants.sh,
# restore_tree: "A mutant that CREATES a file must `git add` it").
git add -- "${target}"

# --- THE SELF-CHECK, AGAINST THE INDEX AND THE FILE. -------------------------------------------------
if [ ! -s "${target}" ]; then
    echo "mutant a05-python-in-loose-skip-ingestion-old: the probe was not written — the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
if ! git ls-files --error-unmatch -- "${target}" >/dev/null 2>&1; then
    echo "mutant a05-python-in-loose-skip-ingestion-old: the probe is not in the index — the runner cannot see, or restore, it" >&2
    exit 1
fi
# The property under test: this name is NOT one of the exact skipped top-level dirs. Checked here so a future
# edit to `dir` cannot turn this into a mutant of an exempt path and "survive" for the wrong reason.
case "${dir}" in
    .git|.venv|ingestion|sandbox|eval)
        echo "mutant a05-python-in-loose-skip-ingestion-old: ${dir} IS an exactly-skipped top-level dir — this mutant would survive by design" >&2
        exit 1 ;;
esac
echo "mutant a05-python-in-loose-skip-ingestion-old applied: ${target}"
