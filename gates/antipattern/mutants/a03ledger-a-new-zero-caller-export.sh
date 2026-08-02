#!/usr/bin/env sh
# MUTANT for TestA03Ledger_TheStandingSetIsFrozen (`g_a03_ledger_test.go`, r60, OPEN-FINDINGS 24SPILL-P21).
#
# THE DEFECT: an exported production symbol lands with no production caller — `docs/04` #11/#12, the whole of
# A03. A previous build carried a ring-buffer backfill absent from the running connector, a Loadout, a
# KeyStore, a DiskGovernor, a LongTermMemory, a "Show on map" that set a selection nothing consumed, and a
# ProvisioningService with no caller in the app at all.
#
# WHY THIS MUTANT IS OWED SEPARATELY FROM A03'S OWN. `TestA03_NoTestOnlyExports` is COMMITTED RED by design —
# it is the governance-precedes-consumer ledger — so a mutant cannot be written against it: a red that goes
# redder certifies nothing (`H-r38-4`), and the runner would report INCONCLUSIVE. The ledger gate is the
# GREEN half that carries A03's signal, and this is the mutation it exists to catch.
#
# ⚠️ THE MUTATION IS AN ADDITION, NOT A DELETION, AND THAT IS DELIBERATE. Everything else in `mutants/`
# removes the thing its gate guards. Here the thing guarded is *the ledger does not move*, and movement is
# what must be produced. The other direction (an entry REMOVED) is asserted by the same gate and reds too;
# it cannot be mutated toward without wiring a real dead export, which would be a fix and not a mutant.
#
# MEASURED SEPARATELY, r60: `24SPILL-P21`'s own M2 — `cmd/scd/compute.go`'s `sandbox.WithWorkBase(e.runner,
# runRoot)` reduced to `runner := e.runner` — ALSO reds this gate, with
# `ADDED services/sandbox/WithWorkBase … The ledger went from 14 to 15`. That is the real-regression shape
# and it is recorded as `gates/rest-plaintext/mutants/g-rest-e-…`, in the unit whose property it is. It is
# NOT duplicated here: a tree-wide unit's mutants must be tree-wide-shaped, and a mutant that rots when one
# handler is refactored would rot this unit for a reason that has nothing to do with it.
#
# EFFECT: TestA03Ledger_TheStandingSetIsFrozen RED, naming the added entry and the direction.
set -e
f="api/prompts/prompts.go"
[ -f "$f" ] || { echo "mutant a03ledger: $f missing" >&2; exit 1; }

# PRECONDITION: nothing of this name is in the tree yet, anywhere. If it is, a previous run did not restore
# and the RED below would be certifying a leftover.
existing="$(grep -rl 'MutantUnwiredRemediation' --include='*.go' . 2>/dev/null || true)"
if [ -n "${existing}" ]; then
    echo "mutant a03ledger: MutantUnwiredRemediation already exists in the tree (${existing}) — the working tree was not restored; refusing" >&2
    exit 1
fi
if ! grep -qF 'package prompts' "$f"; then
    echo "mutant a03ledger: $f is not the prompts package — the mutant has ROTTED; re-point it at a production package" >&2
    exit 1
fi

cat >> "$f" <<'EOF'

// MUTANT a03ledger: an exported symbol with no production caller (docs/04 #11/#12).
func MutantUnwiredRemediation() error { return nil }
EOF

# --- THE SELF-CHECK, AGAINST CODE. -------------------------------------------------------------
# The declaration itself, anchored at column 0 where a comment cannot satisfy it — not the marker comment,
# which only proves the append RAN.
decl="$(grep -c '^func MutantUnwiredRemediation() error { return nil }$' "$f" || true)"
if [ "${decl}" != "1" ]; then
    echo "mutant a03ledger: expected exactly ONE new exported declaration after the mutation, found ${decl}" >&2
    exit 1
fi

# AND IT MUST HAVE NO CALLER — the entire point. A mutation that accidentally wired itself would leave the
# ledger unmoved and the gate GREEN, i.e. would report success having mutated nothing (docs/04 #3).
callers="$(grep -rn 'MutantUnwiredRemediation' --include='*.go' . | grep -v '^\./gates/' | grep -v "${f}:" || true)"
if [ -n "${callers}" ]; then
    echo "mutant a03ledger: the new symbol has a caller, so the ledger will not move — the mutant proves nothing:" >&2
    echo "${callers}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant a03ledger: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant a03ledger applied: api/prompts gains an exported symbol with no production caller"
