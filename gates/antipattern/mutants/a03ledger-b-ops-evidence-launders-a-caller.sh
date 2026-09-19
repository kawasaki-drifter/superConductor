#!/usr/bin/env sh
# MUTANT for TestA03Ledger_TheStandingSetIsFrozen (`g_a03_ledger_test.go`, `a03DeadSet` in
# `antipattern_test.go`; REVIEW-r152).
#
# THE DEFECT, MEASURED NOT IMAGINED: the census counted `ops/*-evidence/` harnesses as PRODUCTION callers.
# `24RETR-P19` (`ops/24RETR-P19-evidence/mechanism-probe/replay_entity_guard.go`) and `24RETR-P20`
# (`ops/24RETR-P20-evidence/characterise_wall.go`) are `package main` probes that import the product to
# measure it; they call `grounding.ExtractEntityWords` and `grounding.ChunkMentionsAllEntities`, so both
# read as "wired" and `TestA03Ledger_TheStandingSetIsFrozen` reported them as REMOVED ("probably good
# news") while their production callers were still zero. A dead export laundered into "live" by the
# measurement that was written to observe the product — docs/04 #11/#12 through the back door.
#
# THE MUTATION REPRODUCES IT ON THE PRODUCT SIDE. A SELF-MUTANT (reverting the `ops/` skip in the gate) is
# refused by the runner as SELF-MUTATION — a mutant may not modify the gate dir it certifies — so the defect
# is produced the way it actually arose: a new exported production symbol whose ONLY caller is a probe under
# `ops/`. With the census excluding `ops/` the symbol is an unledgered dead export and the ledger gate REDS
# (`ADDED api/prompts/MutantOpsOnlyExport`). If the exclusion is ever reverted, the probe credits the symbol,
# the ledger does not move, and THIS MUTANT SURVIVES — which is the signal.
#
# WHY IT IS NOT a03ledger-a AGAIN: `-a` proves the ledger reds when an export has NO caller. This proves it
# still reds when the only caller is evidence. The two are different holes; only the second one was open.
#
# The probe dir is deliberately NOT named `*-evidence`: `guard-paths` freezes those for every lane, and the
# census skips all of `ops/`, so the name changes nothing about what is being tested.
#
# EFFECT: TestA03Ledger_TheStandingSetIsFrozen RED, naming the added entry and the direction.
set -e
f="api/prompts/prompts.go"
probe_dir="ops/a03mutant-probe"
probe="${probe_dir}/probe.go"
[ -f "$f" ] || { echo "mutant a03ledger-b: $f missing" >&2; exit 1; }

# PRECONDITION: nothing of this name is in the tree yet. If it is, a previous run did not restore and the
# RED below would be certifying a leftover.
existing="$(grep -rl 'MutantOpsOnlyExport' --include='*.go' . 2>/dev/null || true)"
if [ -n "${existing}" ]; then
    echo "mutant a03ledger-b: MutantOpsOnlyExport already exists in the tree (${existing}) — the working tree was not restored; refusing" >&2
    exit 1
fi
if [ -e "${probe_dir}" ]; then
    echo "mutant a03ledger-b: ${probe_dir} already exists — the working tree was not restored; refusing" >&2
    exit 1
fi
if ! grep -qF 'package prompts' "$f"; then
    echo "mutant a03ledger-b: $f is not the prompts package — the mutant has ROTTED; re-point it at a production package" >&2
    exit 1
fi
# The census must actually be excluding `ops/` for this mutant to red. If the exclusion has been removed the
# mutant would survive for the RIGHT reason, but say so here instead of letting it read as a rotted mutant.
if ! grep -qF 'strings.HasPrefix(path, "ops/")' gates/antipattern/antipattern_test.go; then
    echo "mutant a03ledger-b: the census no longer excludes ops/ (a03DeadSet) — this mutant will SURVIVE by design; that is the defect it guards" >&2
fi

cat >> "$f" <<'EOF'

// MUTANT a03ledger-b: an exported symbol whose only caller is an ops/ evidence probe (docs/04 #11/#12).
func MutantOpsOnlyExport() error { return nil }
EOF

mkdir -p "${probe_dir}"
cat > "${probe}" <<'EOF'
// MUTANT a03ledger-b: an evidence-style probe that "wires" a production export, as P19/P20's harnesses did.
package main

import "superconductor/api/prompts"

func main() { _ = prompts.MutantOpsOnlyExport() }
EOF
# A created file must be `git add`ed or the runner's `git diff HEAD` cannot see the mutation (mutants.sh,
# restore_tree: "A mutant that CREATES a file must `git add` it") — the tracked edit above is visible on its
# own, but the created probe would otherwise litter the tree after the restore.
git add -- "${probe}"

# --- THE SELF-CHECK, AGAINST CODE. -------------------------------------------------------------
decl="$(grep -c '^func MutantOpsOnlyExport() error { return nil }$' "$f" || true)"
if [ "${decl}" != "1" ]; then
    echo "mutant a03ledger-b: expected exactly ONE new exported declaration after the mutation, found ${decl}" >&2
    exit 1
fi
# The probe's call, anchored at column 0 where a comment cannot satisfy it.
call="$(grep -c '^func main() { _ = prompts.MutantOpsOnlyExport() }$' "${probe}" || true)"
if [ "${call}" != "1" ]; then
    echo "mutant a03ledger-b: the ops/ probe does not carry its call (${call} match) — the mutant proves nothing" >&2
    exit 1
fi
# AND THE PROBE MUST BE THE ONLY CALLER — outside gates/ and ops/ there must be none. A mutation that
# accidentally acquired a real caller would leave the ledger unmoved and the gate GREEN under a CORRECT
# census, i.e. would report success having mutated nothing (docs/04 #3).
callers="$(grep -rn 'MutantOpsOnlyExport' --include='*.go' . | grep -v '^\./gates/' | grep -v '^\./ops/' | grep -v "${f}:" || true)"
if [ -n "${callers}" ]; then
    echo "mutant a03ledger-b: the new symbol has a PRODUCTION caller, so the ledger will not move — the mutant proves nothing:" >&2
    echo "${callers}" >&2
    exit 1
fi

if ! buildout=$(go build ./api/... ./ops/a03mutant-probe/ 2>&1); then
    echo "mutant a03ledger-b: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant a03ledger-b applied: api/prompts gains an exported symbol whose only caller is ops/a03mutant-probe"
