#!/usr/bin/env sh
# MUTANT for G-REST-d. AMENDMENT 2 (r60) — added at the acceptance of `24SPILL-P18`, argued for by the
# builder's own HOLE `H-P18-1` and adopted here on its merits.
#
# THE DEFECT: `services/sandbox`'s Run removes its private work dir even when the work dir was created under
# a CALLER-SUPPLIED base — i.e. the guard the 24SPILL-P18 fix added is deleted and the unconditional
# `defer os.RemoveAll(work)` is back. Run returns before the caller's handler does, so the caller's shred,
# the boot sweep and the fifth zeroize half all walk a tree job.py has already left. The generated code is
# unlinked-and-recoverable at no name, on the durable volume, on every run that SUCCEEDS.
#
# WHY THIS MUTANT EXISTS WHEN CONTRACT §7.1 SAYS ONE CANNOT. §7.1 argued there is NO WRONG LINE to mutate —
# the defect is the ORDER of two individually-correct ones — and that was true of the tree it was written
# against. THE FIX MADE IT FALSE: there is now a single conditional whose removal restores the finding
# exactly. A fix converts an unexpressible defect into an expressible one, and the recorded mutant set is
# what stops it silently reverting.
#
#   ⭐ RE-ASK "CAN A MUTANT EXPRESS THIS?" *AFTER* THE FIX, NOT ONLY BEFORE IT.
#
# It also discriminates. The other G-REST-d mutant (`…-half-unlinks-instead-of-shredding`) mutates
# `services/knowledge` and asks *does the destroyer OVERWRITE*; this one mutates `services/sandbox` and asks
# *does anything UNLINK before the destroyer arrives*. Two halves of §7's property, two packages, two
# mutants. A mutant on `ComputeHalf` alone cannot see this fix regress.
#
# EFFECT: G-REST-d RED through the MAIN assertion ("THE MODEL-GENERATED CODE'S BYTES SURVIVED THE
# APPLIANCE'S OWN DESTRUCTION") — not through the control branch. G-REST-a/-b/-c are NOT red: every one of
# them sweeps by filepath.Walk, and the mutated tree's defect is precisely an inode with no name.
set -e
f="services/sandbox/sandbox.go"
[ -f "$f" ] || { echo "mutant g-rest-d-jail: $f missing" >&2; exit 1; }

# --- ⚠️ THE SELF-CHECK HAZARD, NAMED BEFORE IT IS AVOIDED. -------------------------------------------
# `defer os.RemoveAll(work)` appears THREE times in this file: ONCE as live code and TWICE inside comments
# (WithWorkBase's doc, and Run's own struck justification). A `grep -qF 'defer os.RemoveAll(work)'` is
# therefore satisfied BEFORE this mutant runs — it would report success over a mutation that never applied.
# That is reviewer mutant #3 (`docs/04` #3: a name pointing at nothing) and `gvsub-e`'s r59 repair, verbatim,
# and the quoted comment text is deliberately left in the product because the provenance of a corrected
# claim is what stops it being corrected back. So every check below is ANCHORED AT ITS OWN INDENTATION,
# where a comment line cannot satisfy it: the live statement sits at ONE tab after the mutation and at TWO
# tabs before it, and the two comment occurrences sit behind `//`.
#
#   ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION — MEASURE THE PROPERTY.

# PRECONDITION: the guarded form is what is in the tree right now, byte for byte.
if ! perl -0ne 'exit(index($_, "\tif r.workBase == \"\" {\n\t\tdefer os.RemoveAll(work)\n\t}\n") >= 0 ? 0 : 1)' "$f"; then
    echo "mutant g-rest-d-jail: Run's \`if r.workBase == \"\" { defer os.RemoveAll(work) }\` guard is not at the expected site — the mutant has ROTTED; re-author it against Run's current teardown" >&2
    exit 1
fi
# And it is the ONLY live occurrence, at two tabs — so the count checks below mean what they say.
before_one_tab="$(grep -c '^	defer os\.RemoveAll(work)$' "$f" || true)"
if [ "${before_one_tab}" != "0" ]; then
    echo "mutant g-rest-d-jail: an UNGUARDED \`defer os.RemoveAll(work)\` is already present before the mutation (${before_one_tab}) — the tree is not the one this mutant is written against" >&2
    exit 1
fi

perl -0pi -e 's#\tif r\.workBase == "" \{\n\t\tdefer os\.RemoveAll\(work\)\n\t\}\n#\t// MUTANT g-rest-d-jail: the jail unlinks the work dir even inside a tree the caller destroys\n\tdefer os.RemoveAll(work)\n#' "$f"

# --- THE SELF-CHECK, AGAINST CODE AT ITS OWN INDENTATION. --------------------------------------------
grep -qF 'MUTANT g-rest-d-jail' "$f" || { echo "mutant g-rest-d-jail: marker not present after mutation" >&2; exit 1; }

after_one_tab="$(grep -c '^	defer os\.RemoveAll(work)$' "$f" || true)"
if [ "${after_one_tab}" != "1" ]; then
    echo "mutant g-rest-d-jail: expected exactly ONE unguarded \`defer os.RemoveAll(work)\` at func-body indentation after the mutation, found ${after_one_tab} — the mutation did not land" >&2
    exit 1
fi
after_two_tab="$(grep -c '^		defer os\.RemoveAll(work)$' "$f" || true)"
if [ "${after_two_tab}" != "0" ]; then
    echo "mutant g-rest-d-jail: the GUARDED removal is still present (${after_two_tab}) — the mutation is not complete" >&2
    exit 1
fi
guard="$(grep -c 'r\.workBase == ""' "$f" || true)"
if [ "${guard}" != "0" ]; then
    echo "mutant g-rest-d-jail: the \`r.workBase == \"\"\` guard survives (${guard}) — the mutation is not complete" >&2
    exit 1
fi

# OVER-APPLY: WithWorkBase itself must be untouched. If the mutation reached it, the RED below would be
# about a rebase that no longer exists rather than about the teardown's order.
if ! grep -qF 'func WithWorkBase(r Runner, base string) (Runner, error) {' "$f"; then
    echo "mutant g-rest-d-jail: WithWorkBase was disturbed — over-applied" >&2; exit 1
fi
if ! grep -qF 'work, err := os.MkdirTemp(r.workBase, "l12run-")' "$f"; then
    echo "mutant g-rest-d-jail: Run no longer creates its work dir under r.workBase — over-applied, or the mutant has ROTTED" >&2; exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-rest-d-jail: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-rest-d-jail applied: the jail unlinks the generated code before the caller's destroyer arrives"
