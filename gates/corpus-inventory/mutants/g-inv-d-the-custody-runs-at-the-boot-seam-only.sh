#!/usr/bin/env sh
# MUTANT (G-INV-d) — ⭐ THE CUSTODY IS TAKEN WHERE THE MISSION OPENS, AND NOT WHERE THE CORPUS ARRIVES.
#
# CONTRACT.md §6.6's SECOND owed mutant: the custody runs at the boot-time OPEN seam only, and G-INV-d must
# catch it AT THE PROMOTION. The call at the promotion seam (sealed_open.go, SealedStore.ReopenCorpus) is
# deleted; the one in checkSealedMission is untouched.
#
# WHY A REAL PERSON SHIPS THIS. Every other at-rest check in this family is a BOOT check — 24SPILL-P25's
# record checkpoint, -P28's corpus digest, -P30's index custody, -P31's declaration custody all live behind
# OpenSealed — so "check it when the store is opened" reads as consistency with the surrounding design, and
# it is one call site instead of two. It also LOOKS total: the promoted corpus is on the working DB, the
# mission will be sealed and the next boot will read it, so the objects "cannot hide". They cannot hide from
# the NEXT BOOT. They are answered out of for the whole of THIS one.
#
# WHAT IT COSTS is the reach CONTRACT.md §2 P3 calls the cheapest this finding has: THE PROVISIONING
# ARTEFACT — no scratch access, no live box, no mission key. ReopenCorpus copies the staged file
# byte-for-byte onto the working DB, so a foreign covering index and a hostile statistics row travel through
# the promotion intact and serve the operator a fabricated citation from the moment the corpus goes live.
#
# G-INV-a/-b/-c must STAY GREEN under it: their act is on the live scratch and they assert after a reopen,
# which is precisely the seam this mutant leaves standing. That asymmetry is the measurement — it is what
# makes G-INV-d's red attributable to the DELETED SEAM rather than to a broken custody.
set -eu
f=services/knowledge/sealed_open.go

old="$(mktemp)"
trap 'rm -f "${old}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
	if ierr := st.takeCorpusInventoryCustody(ctx, corpusIndexSeamPromotion); ierr != nil {
		_ = st.Close()
		cleanStage()
		return nil, fmt.Errorf("knowledge: reopen: %w", ierr)
	}
GOEOF

if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamPromotion)' "${f}")" -ne 1 ]; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: expected exactly one promotion-seam custody call" >&2
    echo "    in ${f}. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamOpen)' services/knowledge/seal_corpus.go)" -ne 1 ]; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: the BOOT seam call this mutant deliberately leaves" >&2
    echo "    standing is not where it was. Re-author against the current shape." >&2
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
if grep -qF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamPromotion)' "${f}"; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: the promotion-seam call is STILL THERE — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustody' services/knowledge/seal_corpus.go)" -ne 1 ]; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: the BOOT seam call was disturbed. This mutant" >&2
    echo "    measures ONE deleted seam; a red with both gone would be attributable to neither." >&2
    exit 1
fi
