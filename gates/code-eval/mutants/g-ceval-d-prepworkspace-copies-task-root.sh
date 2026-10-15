#!/usr/bin/env sh
# MUTANT (G-CEVAL-d, CONTRACT.md §1/§3/§4) -- --prep-workspace copies the WHOLE task directory
# (check.py, reference/, task.txt included) instead of just workspace/. A real ship-able bug: a
# developer "simplifies" the copy to the task root while refactoring, silently handing the hidden
# grader and the reference solution to the agent. The static half (which never runs the driver)
# cannot see this; only the dynamic half, which is exactly why CONTRACT.md requires both.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-d-prepworkspace-copies-task-root.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-d-prepworkspace-copies-task-root: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/\n    ws = os\.path\.join\(task_dir, "workspace"\)\n/\n    ws = task_dir  # MUTANT g-ceval-d-prepworkspace-copies-task-root\n/' "${target}"

if ! grep -q 'MUTANT g-ceval-d-prepworkspace-copies-task-root' "${target}"; then
    echo "g-ceval-d-prepworkspace-copies-task-root: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
