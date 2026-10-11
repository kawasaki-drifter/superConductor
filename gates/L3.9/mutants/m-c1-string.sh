#!/usr/bin/env sh
# MUTANT (m-c1-string) — C1 registration's forbidden check must compare by file IDENTITY, not by
# a raw string equality on the UNRESOLVED root.
#
# NewWorkspace (services/codeagent/workspace.go) guards its loop with
# `withinByIdentity(real, f)`, where `real` is root AFTER filepath.EvalSymlinks. Replace that
# with a raw `root == f` — comparing the UNRESOLVED caller-supplied root against the forbidden
# entry as plain strings. A symlink alias of a forbidden path (TestGL39C1b's fixture) then
# differs textually from the canonical forbidden entry and the check never fires, so the alias
# registers successfully — exactly the unsoundness CONTRACT.md §C1 names.
#
# FINALIZED AGAINST THE REAL BEHAVIOUR, not the first draft: a mutation that only swaps the
# comparator INSIDE withinByIdentity (os.SameFile -> a string compare) is VACUOUS against this
# fixture, because NewWorkspace already resolves `root` via EvalSymlinks before any comparison
# runs, so by that point the two sides are already byte-identical strings regardless of how they
# are then compared. The real lexical-vs-identity divergence is between the UNRESOLVED caller
# input and the resolved forbidden entry — this mutant targets that, and was verified by hand
# (TestGL39C1b and, collaterally, TestGL39C1c both FAIL; every other gate in the package stays
# green) before being committed here.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c1-string.sh   (gate, deterministic)
set -eu

target=services/codeagent/workspace.go
if [ ! -f "${target}" ]; then
    echo "m-c1-string: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'if withinByIdentity(real, f) {' "${target}")" != "1" ]; then
    echo "m-c1-string: the identity check is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -i -pe 's/\Qif withinByIdentity(real, f) {\E/if root == f { \/\/ MUTANT m-c1-string: raw string compare on the UNRESOLVED root, not identity/' "${target}"

grep -qF 'MUTANT m-c1-string' "${target}" || { echo "m-c1-string: marker absent — the mutation applied to nothing" >&2; exit 1; }
if grep -q 'if withinByIdentity(real, f) {' "${target}"; then
    echo "m-c1-string: the identity check is still present — mutation did not replace it" >&2
    exit 1
fi
exit 0
