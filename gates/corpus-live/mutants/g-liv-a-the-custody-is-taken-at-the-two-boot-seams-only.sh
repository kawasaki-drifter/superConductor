#!/usr/bin/env sh
# MUTANT (G-LIV-a) — ⭐ THE CUSTODY IS TAKEN AT THE SEAMS, AND THE BOX DOES NOT REBOOT.
#
# This is `24SPILL-P33` ITSELF, put back: the read-seam call in Store.Retrieve is deleted and the two boot
# seams (seal_corpus.go's checkSealedMission, sealed_open.go's ReopenCorpus) are left exactly as they are.
# The mutated tree is `HEAD~1` of the fix by behaviour — the state in which the prover measured probe
# `P-LIVE-1` and in which `gates/corpus-inventory` was 5/5 GREEN.
#
# WHY A REAL PERSON SHIPS THIS, AND ONE DID: every other custody in this family is a BOOT check
# (`24SPILL-P25`'s record checkpoint, `-P28`'s corpus digest, `-P30`'s index custody, `-P31`'s declaration
# custody, `-P32`'s inventory), so "the store is inspected when it is opened" reads as the design rather than
# as a gap — and it costs one comparison per seam instead of one per answer (REPORT-24SPILL-P33 §4: 22.6 µs
# on every `Retrieve`, +37 % on the exam's own citing-path number). The reason it is wrong is not the cost
# and not the code: it is that `docs/00` §1's box RUNS DARK and does not reboot between the plant and the
# next question, so the interval between two seams is THE MISSION.
#
# WHAT IT COSTS is `gates/corpus-live/CONTRACT.md` §2 P1: the same live handle that served the ingested text
# a second earlier serves a genuine chunk id, under a genuine provenance, carrying a sentence that is in no
# document this box has ever held — no `Close`, no reseal, no reopen, and `requireNoReboot` proves it.
#
# THE BOOT SEAMS ARE ASSERTED PRESENT AFTERWARDS, and that is what makes the red attributable: a red with all
# three seams gone would be `24SPILL-P32`'s finding again and would say nothing about this one.
set -eu
f=services/knowledge/store.go

old="$(mktemp)"
trap 'rm -f "${old}"' EXIT INT TERM
# ⚠️ THE LEADING BLANK LINE IS LOAD-BEARING AND IS NOT COSMETIC. `$(cat …)` strips TRAILING newlines, so an
# anchor cannot carry the one that terminates its own last line; it can carry the one that PRECEDES it. Take
# the newline off the front and the deletion leaves a double blank line — a tree `gofmt -l` reports, which is
# `just fmt`-shaped noise a reader would attribute to the fix rather than to the exam.
cat >"${old}" <<'GOEOF'

	if err := s.takeCorpusInventoryCustodyAtRead(ctx); err != nil {
		return nil, err
	}
GOEOF

if [ "$(grep -cF 'takeCorpusInventoryCustodyAtRead(ctx)' "${f}")" -ne 1 ]; then
    echo "g-liv-a-the-custody-is-taken-at-the-two-boot-seams-only: expected exactly one read-seam custody" >&2
    echo "    call in ${f}. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamOpen)' services/knowledge/seal_corpus.go)" -ne 1 ]; then
    echo "g-liv-a-the-custody-is-taken-at-the-two-boot-seams-only: the OPEN seam this mutant deliberately" >&2
    echo "    leaves standing is not where it was. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamPromotion)' services/knowledge/sealed_open.go)" -ne 1 ]; then
    echo "g-liv-a-the-custody-is-taken-at-the-two-boot-seams-only: the PROMOTION seam this mutant" >&2
    echo "    deliberately leaves standing is not where it was. Re-author against the current shape." >&2
    exit 1
fi

OLD="$(cat "${old}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = "";
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if grep -qF 'takeCorpusInventoryCustodyAtRead(ctx)' "${f}"; then
    echo "g-liv-a-the-custody-is-taken-at-the-two-boot-seams-only: the read-seam call is STILL THERE — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamOpen)' services/knowledge/seal_corpus.go)" -ne 1 ] \
   || [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamPromotion)' services/knowledge/sealed_open.go)" -ne 1 ]; then
    echo "g-liv-a-the-custody-is-taken-at-the-two-boot-seams-only: a BOOT seam was disturbed. This mutant" >&2
    echo "    deletes ONE seam; a red with the others gone would be attributable to neither." >&2
    exit 1
fi
