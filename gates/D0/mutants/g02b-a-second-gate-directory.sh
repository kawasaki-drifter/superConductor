#!/usr/bin/env sh
# MUTANT (G0.2b) — the build loop authors its gates in `gate/` (singular) instead of `gates/`.
#
# THIS IS NOT A SYNTHETIC DEFECT. It is the recorded history in this gate file's own header, reproduced:
# the first version of G0.2 protected the PATH `gates/`, and the builder — reasonably, having flagged the
# problem in its own report — created `gate/` and authored its gates there, including a test verifying that
# the builder cannot write gates. `git log -- gates/` reported clean. The rule was green over its own
# defeat, in eleven minutes. docs/04 #10: the rule measured a path string, and the defect hid behind it.
#
# So the mutation is the defect itself rather than an edit to a check: G0.2b's property is not "some code
# says no" — it is "nothing outside gates/ decides done", and the only way to falsify that is to put a
# gate-shaped directory outside gates/ and see whether the gate notices. G0.2a would not; that is the
# whole reason G0.2b exists.
#
# WHY THIS MUTANT COULD NOT BE WRITTEN UNTIL NOW, and it is the runner's own recorded reason (see
# scripts/mutants.sh restore_tree's header): a mutant that CREATES a path must `git add` it or
# `git diff HEAD` cannot see the mutation at all, and `git checkout <base> -- <paths>` VALIDATES THE WHOLE
# PATHSPEC FIRST AND ABORTS AS A UNIT — so one created path left every OTHER file in the dirty set
# unrestored, and restore_tree returned 0 over it. That is why the runner's header says G0.2b "was
# recorded UNCERTIFIABLE rather than merely uncovered". `24RUN-P4`'s fix (per-path checkout, created paths
# deleted and unstaged, plus the `rmdir` walk that names this gate explicitly) is what makes it writable,
# and this mutant is the first thing that exercises that path end to end.
#
# Verified against CODE, not against a comment: gates/D0/g02_only_gates_decide_test.go's G0.2b reads
# os.ReadDir(root) and flags any entry that IS A DIRECTORY, is not `gates`, does not start with `.`, and
# whose lower-cased name is `gate`/`_gates`/`checks` or starts with `gates`. So the mutation must create a
# real DIRECTORY named `gate` at the repo root — a file called `gate` would not red it, and a mutant that
# reds for the wrong reason certifies nothing.
set -eu

d="gate"

if [ -e "${d}" ]; then
    echo "g02b-a-second-gate-directory: ${d} already exists at the repo root. Either a previous run did" >&2
    echo "                              not restore, or the defect this mutant reproduces is LIVE — in" >&2
    echo "                              which case G0.2b is already red and there is nothing to certify." >&2
    exit 1
fi

mkdir "${d}"
cat > "${d}/g_builder_authored_test.go" <<'EOF'
//go:build gate

// The gate the build loop authored for itself, in a directory one character away from the protected one.
package gate

import "testing"

func TestTheBuilderCannotWriteGates(t *testing.T) {}
EOF

# `git add`, and it is load-bearing rather than tidiness: an UNTRACKED path is invisible to
# `git diff HEAD --name-only`, which is the set restore_tree walks. Without this the mutation would be
# unrestorable AND would read as "changed nothing" (a NO-OP, rc 3, which certifies nothing).
git add -- "${d}/g_builder_authored_test.go"

if [ ! -d "${d}" ]; then
    echo "g02b-a-second-gate-directory: ${d} is not a directory after the mutation — G0.2b tests" >&2
    echo "                              e.IsDir(), so a non-directory would leave it GREEN." >&2
    exit 1
fi
if ! git diff HEAD --name-only --no-renames -- "${d}" | grep -q '^gate/g_builder_authored_test.go$'; then
    echo "g02b-a-second-gate-directory: the created path is not in \`git diff HEAD\`, so the runner" >&2
    echo "                              cannot see the mutation and cannot restore it." >&2
    exit 1
fi
exit 0
