#!/usr/bin/env sh
# MUTANT (G-LIV-b) — ⭐ THE FIRST ANSWER PAYS FOR THE COMPARISON AND EVERY LATER ANSWER TRUSTS IT.
#
# `gates/corpus-live/CONTRACT.md` §6.6's FIRST owed mutant, verbatim: "one that takes the custody at the
# seams AND ONCE AT THE FIRST `Retrieve` ONLY — a cache warmed at the first read and never re-examined. The
# attacking arms must catch it."
#
# WHY A REAL PERSON SHIPS THIS, AND THE BUILDER'S OWN NUMBERS ARE THE ARGUMENT FOR IT. The shipped fix is
# unconditional and costs 22.6 µs on EVERY `Retrieve` — +37 % on the exam's own citing-path answer, and
# double that (104 µs) on a mission carrying `corpus_embedding`, i.e. every mission `ingestion/corpus.py`
# really provisions (`H-b75-4`). The obvious relief is to observe that a mission's schema is settled by the
# time it answers its first question — the boot seams have run, the corpus is promoted, nothing in this
# product writes DDL while serving — and to do the work once. **That reasoning is correct about this
# appliance and silent about the attacker**, who is not this appliance and whose whole reach is writing DDL
# while the box is serving (`24SPILL-P25`).
#
# WHAT IT COSTS is exactly `24SPILL-P33` with one read's delay: the arms serve the truth once BEFORE the act,
# on the same handle, so the cache is warmed on a clean store and never looks again. The next answer cites a
# document this box has never held.
#
# THE SHAPE. A `sync.Once` at package scope is the cheapest expression of "once, and never again" and is what
# makes the mutation one file and one anchor; a per-`Store` field is the tidier form of the same ship and is
# indistinguishable at this surface, because a mission is one `Store` in one process. What the arms are
# grading is the PROPERTY — the set is compared once and not re-examined — and neither spelling changes it.
#
# It is deliberately NOT the schema-cookie shape (§6.6's second owed mutant): a cookie-gated check DOES
# re-fire when this fixture adds an index, and is measured GREEN under these arms. See
# `REVIEW-r73-*` §3 and `REPORT-24SPILL-P33-builder` §8(ii).
set -eu
f=services/knowledge/corpus_live.go

if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamRead)' "${f}")" -ne 1 ]; then
    echo "g-liv-b-the-set-is-compared-once-and-then-cached: expected exactly one delegation to the seam" >&2
    echo "    custody in ${f}. Re-author against the current shape." >&2
    exit 1
fi
if grep -qF '"sync"' "${f}"; then
    echo "g-liv-b-the-set-is-compared-once-and-then-cached: ${f} already imports sync, so this mutant's" >&2
    echo "    import insertion would not be the change it claims. Re-author against the current shape." >&2
    exit 1
fi

imp_old="$(mktemp)"; imp_new="$(mktemp)"
fn_old="$(mktemp)"; fn_new="$(mktemp)"
trap 'rm -f "${imp_old}" "${imp_new}" "${fn_old}" "${fn_new}"' EXIT INT TERM

cat >"${imp_old}" <<'GOEOF'
import (
	"context"
	"fmt"
)
GOEOF
cat >"${imp_new}" <<'GOEOF'
import (
	"context"
	"fmt"
	"sync"
)
GOEOF
cat >"${fn_old}" <<'GOEOF'
func (s *Store) takeCorpusInventoryCustodyAtRead(ctx context.Context) error {
	if err := s.takeCorpusInventoryCustody(ctx, corpusIndexSeamRead); err != nil {
GOEOF
cat >"${fn_new}" <<'GOEOF'
// MUTANT (gates/corpus-live §6.6.i): the schema of a serving mission is settled, so pay for the comparison
// once — on the first answer — and let every later answer go straight to the query.
var liveInventoryCustodyOnce sync.Once

func (s *Store) takeCorpusInventoryCustodyAtRead(ctx context.Context) error {
	var custodyErr error
	liveInventoryCustodyOnce.Do(func() {
		custodyErr = s.takeCorpusInventoryCustody(ctx, corpusIndexSeamRead)
	})
	if err := custodyErr; err != nil {
GOEOF

OLD_A="$(cat "${imp_old}")" NEW_A="$(cat "${imp_new}")" \
OLD_B="$(cat "${fn_old}")" NEW_B="$(cat "${fn_new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  for my $pair (["OLD_A","NEW_A"], ["OLD_B","NEW_B"]) {
    my $old = $ENV{$pair->[0]};
    my $new = $ENV{$pair->[1]};
    my $i = index($c, $old);
    die "anchor $pair->[0] not found\n" if $i < 0;
    die "anchor $pair->[0] not unique\n" if index($c, $old, $i + 1) >= 0;
    substr($c, $i, length($old)) = $new;
  }
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if ! grep -qF 'liveInventoryCustodyOnce.Do(' "${f}"; then
    echo "g-liv-b-the-set-is-compared-once-and-then-cached: the cache is NOT in ${f} — the mutation did" >&2
    echo "    not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamRead)' "${f}")" -ne 1 ]; then
    echo "g-liv-b-the-set-is-compared-once-and-then-cached: the delegation is no longer present exactly" >&2
    echo "    once. The mutant must GATE the comparison, not delete it — a deleted one is the other" >&2
    echo "    mutant (g-liv-a-the-custody-is-taken-at-the-two-boot-seams-only) and would be a duplicate." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustodyAtRead(ctx)' services/knowledge/store.go)" -ne 1 ]; then
    echo "g-liv-b-the-set-is-compared-once-and-then-cached: the read-seam CALL SITE in store.go was" >&2
    echo "    disturbed. This mutant leaves the call standing and gates what it does." >&2
    exit 1
fi
