#!/usr/bin/env sh
# MUTANT (G-LIV-c) — ⭐ THE ARM THAT RANKS IS GUARDED; THE ARM THAT LISTS IS NOT.
#
# The read-seam custody is left exactly where it is and made CONDITIONAL on there being query text, so it
# runs for the citing path and not for the library arm.
#
# WHY A REAL PERSON SHIPS THIS, AND THE ARGUMENT IS ALMOST RIGHT. A foreign covering index re-aims a query by
# being CHOSEN by the planner, and the thing that makes the planner choose it in the prover's own probe is a
# hostile `sqlite_stat1` row over a ranked join. The library arm has no query text, no `corpus_fts`, no
# `bm25()` and no statistics — it is `SELECT … FROM corpus_chunk WHERE provenance <> '' ORDER BY id LIMIT ?`,
# which reads like a plain walk of the table. Halving the number of guarded reads halves a cost the builder
# measured at 22.6 µs per answer and up to 59 µs on a real provisioned mission (`H-b75-4`). The reasoning is
# wrong for one reason and it is a fact about sqlite rather than about this product: **`ORDER BY id` is
# served by the foreign index's own FIRST COLUMN**, so the library arm is forged by the `CREATE INDEX` ALONE,
# with no statistics row anywhere — which is `CONTRACT.md` §2 P3 and is why `G-LIV-c` asserts `sqlite_stat1`
# does not exist before it asks its question.
#
# WHAT IT COSTS is `/v1/library` (`cmd/scd/main.go` `handleLibrary`) and `provisionedCorpus`
# (`cmd/scd/verbs_prod.go`) listing an attacker's corpus mid-mission while every neighbouring chunk on the
# citing path comes back honest — the cheaper half of the finding, reachable with one statement.
#
# ⭐ AND `G-LIV-a`/`-b` MUST STAY GREEN UNDER IT. Both ask through the ranked arm, which this mutant leaves
# guarded. That asymmetry is the measurement: it makes `G-LIV-c`'s red attributable to the UNGUARDED ARM
# rather than to a custody that stopped working.
set -eu
f=services/knowledge/store.go

if [ "$(grep -cF 'takeCorpusInventoryCustodyAtRead(ctx)' "${f}")" -ne 1 ]; then
    echo "g-liv-c-only-the-ranked-arm-is-guarded: expected exactly one read-seam custody call in ${f}." >&2
    echo "    Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'strings.TrimSpace(q.Text) != ""' "${f}")" -ne 1 ]; then
    echo "g-liv-c-only-the-ranked-arm-is-guarded: expected exactly one arm discriminator in ${f}, which is" >&2
    echo "    the condition this mutant reuses. Re-author against the current shape." >&2
    exit 1
fi

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
	if err := s.takeCorpusInventoryCustodyAtRead(ctx); err != nil {
		return nil, err
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (gates/corpus-live §2 P3): only the RANKED arm resolves through an index a planner has to
	// choose, so only the ranked arm pays for the custody. The library arm is a walk of corpus_chunk.
	if strings.TrimSpace(q.Text) != "" {
		if err := s.takeCorpusInventoryCustodyAtRead(ctx); err != nil {
			return nil, err
		}
	}
GOEOF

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

# --- Verify against CODE, both halves -------------------------------------------------------------
if [ "$(grep -cF 'strings.TrimSpace(q.Text) != ""' "${f}")" -ne 2 ]; then
    echo "g-liv-c-only-the-ranked-arm-is-guarded: the guard was NOT made conditional — the mutation did" >&2
    echo "    not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustodyAtRead(ctx)' "${f}")" -ne 1 ]; then
    echo "g-liv-c-only-the-ranked-arm-is-guarded: the read-seam call is no longer present exactly once." >&2
    echo "    This mutant CONDITIONS the call; it does not delete or duplicate it." >&2
    exit 1
fi
