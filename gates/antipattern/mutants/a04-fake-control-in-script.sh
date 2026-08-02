#!/usr/bin/env sh
# A04 mutant — reintroduce a FAKE CONTROL (`|| true`) on a load-bearing script line.
#
# This is the EXACT regression 24TRIP-P2 demonstrated: a `|| true` swallowed a failing check at
# scripts/run.sh:71 and SURVIVED 9 COMMITS behind the A03-red antipattern package (867a6ea..a324a30),
# because the package's whole-package verdict is permanently FAIL and no per-round observer looked at A04.
# The tripwire's antipattern observer must red on it.
#
# --- RE-DERIVED 2026-08-02 (REVIEW r56, builder hole H-b58-7). ------------------------------------------
#
# This mutant used to anchor on `resident="$(ollama ls 2>/dev/null)"`, and `24SPILL-P17`'s fix (b58,
# 4538cc07) DELETED that line — the launcher no longer invokes the vendored binary at all. The mutant
# refused to apply and said why, which is the honest kind of rot and exactly what its own over-apply guard
# is for. IT IS RE-DERIVED AGAINST THE PROPERTY, NOT RE-POINTED AT A NEW GREP: the property is *a control
# that decides whether the appliance boots can be made to report a clean result it did not compute*, and
# the surviving load-bearing control of that kind is the GUARD-MODEL RESIDENCY CHECK — the one whose own
# `die` text says the guard model is what "the content-refusal/redaction layer needs (docs/01 §6)".
#
# THE NEW MUTATION IS STRICTLY STRONGER THAN THE OLD ONE, and that is worth saying rather than assuming.
# `run.sh` sets `-uo pipefail` and NOT `-e`, so appending `|| true` to a bare ASSIGNMENT (what the old
# anchor was) changed the TEXT and not the behaviour. Here the `|| true` lands between a check and its
# `|| die`, so the check's failure branch becomes unreachable: `grep -q … || true || die …` runs `true`,
# and the appliance boots with the content-refusal layer's weights absent. That is 24TRIP-P2's shape at
# a control that is live today, not a token planted for a text search to find.
#
# Runs from the repo root (scripts/mutants.sh --apply cd's there). Explicit if/then; no `grep && exit`
# ambiguity. Verifies against CODE, not comments.
set -eu

f="scripts/run.sh"

# The check, identified by what it DOES. Comment lines are excluded: a mutant whose anchor a comment can
# satisfy would mutate prose and report success (H-b57-2, H-r55-1).
check_present() {
  awk '/^[[:space:]]*#/ {next} /grep -q "\^\$\{guard\}/ {n++} END {exit !(n==1)}' "$f"
}
die_present() {
  awk '/^[[:space:]]*#/ {next} /die "guard model/ {n++} END {exit !(n==1)}' "$f"
}

if ! check_present || ! die_present; then
  echo "a04 mutant: the guard-model residency check + its \`|| die\` are not the one-check shape this" >&2
  echo "  mutant was derived against — refusing to apply (it would mutate nothing and report success," >&2
  echo "  docs/04 #3). RE-DERIVE against the property: some load-bearing control in scripts/ can be made" >&2
  echo "  to report a clean result it did not compute. NEVER re-point this grep." >&2
  exit 1
fi
if grep -qF '|| true' "$f"; then
  echo "a04 mutant: $f ALREADY contains \`|| true\` — A04 is red before this mutant runs, so it would" >&2
  echo "  certify nothing. That is a finding about the tree, not about this mutant." >&2
  exit 1
fi

# Slip the fake control between the check and its refusal branch. The check now always succeeds, `die` is
# unreachable, and the appliance boots over a missing content-guard model.
perl -i -pe 's{(\{guard\}\\b")( \\)$}{$1 || true$2}' "$f"

# Verify the mutation actually took — A04 greps for the literal `|| true`, so that is what must be there,
# ON THE CHECK'S OWN LINE and not anywhere a comment could have supplied it.
if ! awk '/^[[:space:]]*#/ {next} /grep -q "\^\$\{guard\}/ && /\|\| true/ {n++} END {exit !(n==1)}' "$f"; then
  echo "a04 mutant: the fake control is not on the guard-residency check's own line — the mutation did" >&2
  echo "  not take. This is a bug in the mutant, not in the code." >&2
  exit 1
fi
if ! die_present; then
  echo "a04 mutant: the refusal branch is gone. This mutant must make the refusal UNREACHABLE, never" >&2
  echo "  delete it — a deleted check is a different defect and would red A04 for a different reason." >&2
  exit 1
fi
