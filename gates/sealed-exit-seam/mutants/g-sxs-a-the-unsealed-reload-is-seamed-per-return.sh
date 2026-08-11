#!/usr/bin/env sh
# MUTANT (G-SXS-a) — 🚨 THE SEAM IS ENUMERATED PER RETURN INSTEAD OF TAKEN ON THE EXIT. `ReopenUnsealed`'s
# defer becomes a wrapper on its FIRST return, and the second return — the one that actually fires — walks
# out carrying `carry record: carry record: read source anchor: database disk image is malformed (11)`.
#
# ⭐ THIS IS THE ONE MUTANT IN THIS DIRECTORY THAT DOES NOT DELETE A SEAM. The seam is still there, at a call
# site, with the right role, replacing rather than wrapping, keeping the cause behind `Unwrap`. Every census
# of `withheldEngineWords`'s call sites still counts it. What is gone is the QUANTIFIER — "whatever exit this
# function takes" degraded to "this exit" — which is the property `24COST-P1` was filed for and which
# `sealed_open.go`'s own comment states in its own words: *"a destruction enumerated per-exit is short by
# whichever exit is added next."*
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS THE MOST DANGEROUS MUTANT HERE: a `defer` that rewrites a named
# return is unusual Go and reviews as clever; a wrapper on the return is the idiom the rest of this package
# uses (`store.go:178`, `:435`, `:582`, `seal_corpus.go:269`). Rewriting it that way is a legibility
# improvement that a reviewer would thank you for, and the exit it forgets is the one the measurement in this
# function's own doc comment names. ⚠️ THE ARM THIS MUTANT TARGETS IS THE ONLY THING IN THE TREE THAT KNOWS
# WHICH RETURN LEAKED.
#
# ⚠️ AND `ReopenUnsealed` IS THE EXIT NEITHER `24SPILL-P47` NOR `H-b82-4` NAMED — it was found by the census
# arm, not by either census that preceded it. A mutant here asks whether the arm still sees the exit it
# discovered, rather than only the two the row listed.
#
# WHAT IT COSTS: `cmd/scd/main.go:516` — the operator's corpus reload — answers with the engine's sentence
# on exactly the pages this unit is quantified over.
set -eu
f=services/knowledge/store.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	defer func() { err = withheldEngineWords(roleMission, err) }()

	st, err := Open(newCorpusPath)
	if err != nil {
		return nil, fmt.Errorf("knowledge: reopen (unsealed): %w", err)
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P47 / CONTRACT §2 Q1): the seam is taken on the return rather than on the exit, in the
	// idiom the rest of this package uses. The open is seamed; the carry is not.
	st, err := Open(newCorpusPath)
	if err != nil {
		return nil, withheldEngineWords(roleMission, fmt.Errorf("knowledge: reopen (unsealed): %w", err))
	}
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'defer func() { err = withheldEngineWords(roleMission, err) }()' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-unsealed-reload-is-seamed-per-return: ReopenUnsealed's seam defer is not in ${f}" >&2
    echo "    exactly once. Re-author this mutant against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'return nil, fmt.Errorf("knowledge: reopen (unsealed): carry record: %w", err)' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-unsealed-reload-is-seamed-per-return: the carry-record return — the exit this mutation" >&2
    echo "    leaves UNSEAMED, and the one the measured leak comes out of — is not in ${f} exactly once." >&2
    exit 1
fi

OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
if grep -qF 'defer func() { err = withheldEngineWords(roleMission, err) }()' "${f}"; then
    echo "g-sxs-a-the-unsealed-reload-is-seamed-per-return: THE MUTATION DID NOT APPLY — the defer is still" >&2
    echo "    in ${f} (docs/04 #3)." >&2
    exit 1
fi
if ! grep -qF 'return nil, withheldEngineWords(roleMission, fmt.Errorf("knowledge: reopen (unsealed): %w", err))' "${f}"; then
    echo "g-sxs-a-the-unsealed-reload-is-seamed-per-return: the per-return seam is not in ${f}, so this is a" >&2
    echo "    DELETION and not the enumerated-per-exit defect it claims to be." >&2
    exit 1
fi
if [ "$(grep -cF 'return nil, fmt.Errorf("knowledge: reopen (unsealed): carry record: %w", err)' "${f}")" -ne 1 ]; then
    echo "g-sxs-a-the-unsealed-reload-is-seamed-per-return: the carry-record return was disturbed. The whole" >&2
    echo "    claim of this mutant is that ONE return keeps the seam and the OTHER does not." >&2
    exit 1
fi
