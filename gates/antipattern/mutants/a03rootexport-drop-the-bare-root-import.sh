#!/usr/bin/env sh
# MUTANT for TestA03RootExport_CreditsCrossPackageCaller (`g_a03_root_export_credited_test.go`, r117,
# OPEN-FINDINGS 24TRIP-P16, Property 2).
#
# THE DEFECT, REPRODUCED EXACTLY. `a03DeadSet` resolved internal imports by a `"superconductor/"` prefix that
# assumes a TRAILING SLASH, so the module ROOT package `superconductor` — imported by the BARE path
# "superconductor" — was dropped like a foreign import. Every cross-package caller of a root-package export
# went uncredited, and a live export (`ExtractIngestor`, called at cmd/scd/ingestor_bundle.go:24) read DEAD.
# That is why TestA03Ledger_TheStandingSetIsFrozen carried a false positive (14->15) for 33 commits. r117's
# fix maps the bare root import to dir "."; this mutant drops it again — treating the root import as foreign,
# which is the ORIGINAL bug's shape and cause. `./ExtractIngestor` returns to the dead set and the gate reds.
#
# FAITHFUL, NOT ADJACENT. The mutation removes exactly the crediting of the root import — the mechanism the
# gate guards — and nothing else: the slash-prefix subpackage branch and the no-caller flag are untouched, so
# the census still reports a genuinely-uncalled export (services/seal/UnsealDEK) dead. If it did not, the gate
# would red on the anti-vacuity half instead, and a wrong-reason red certifies nothing.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/gates/antipattern/antipattern_test.go"
[ -f "$f" ] || { echo "mutant a03rootexport: $f missing" >&2; exit 1; }

anchor='targetDir = "." // the module root package'"'"'s home dir'
if ! grep -qF -- "${anchor}" "$f"; then
  echo "mutant a03rootexport: the root-import crediting line was not found in ${f} — the mutant has ROTTED (the 24TRIP-P16 fix moved); re-point it" >&2
  exit 1
fi

# Drop the bare root import instead of mapping it to ".": `continue` skips to the next import, so the root
# package's cross-package callers are never credited — exactly the pre-fix behaviour.
A="${anchor}" perl -0pi -e 's|\Q$ENV{A}\E|continue // MUTANT (24TRIP-P16): the bare root import is dropped like a foreign one|' "$f"

# --- THE SELF-CHECK, AGAINST CODE. ------------------------------------------------------------------------
if grep -qF -- "${anchor}" "$f"; then
  echo "mutant a03rootexport: the crediting line is STILL present — nothing was mutated (docs/04 #3)" >&2
  exit 1
fi
if ! grep -qF -- 'MUTANT (24TRIP-P16): the bare root import is dropped' "$f"; then
  echo "mutant a03rootexport: the replacement was not written — the mutation did not land" >&2
  exit 1
fi
# The mutated tree must still COMPILE (a compile-fail RED certifies nothing). Vet compiles the gate-tagged
# test files, which `go build` alone does not.
if ! vetout=$(cd "$root" && go vet -tags gate ./gates/antipattern/ 2>&1); then
  echo "mutant a03rootexport: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
  echo "$vetout" >&2
  exit 1
fi
echo "mutant applied: the bare root import is dropped; ExtractIngestor returns to the A03 dead set"
