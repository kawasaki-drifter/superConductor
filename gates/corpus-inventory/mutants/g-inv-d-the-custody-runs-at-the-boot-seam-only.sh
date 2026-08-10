#!/usr/bin/env sh
# MUTANT (G-INV-d) — ⭐ THE CUSTODY IS TAKEN WHERE THE MISSION OPENS, AND NOT WHERE THE CORPUS ARRIVES,
# NOR WHERE THE QUESTION IS ANSWERED.
#
# CONTRACT.md §6.6's SECOND owed mutant: the custody runs at the boot-time OPEN seam ONLY. Every OTHER call
# site is deleted — the promotion seam (`sealed_open.go`, `SealedStore.ReopenCorpus`) and the read seam
# (`store.go`, `Store.Retrieve`, added by `24SPILL-P33`) — and the one in `checkSealedMission` is untouched.
#
# 🚨 RE-AUTHORED AT r73, AND THE REASON IS THE ONE `H-r46-1` NAMES. Authored at r72 against a product with
# TWO call sites, where "the boot seam only" was expressed by deleting ONE line. `24SPILL-P33`'s fix (b75,
# `537d54ef`) added a THIRD seam inside `Store.Retrieve`, and G-INV-d asks its question through
# `citingPath` — so from that commit the one-line deletion left the arm's own read taking the custody, and
# the mutant went **GREEN (VACUOUS)** while still APPLYING cleanly. `--verify-applies` was clean tree-wide;
# only `--apply-all` saw it (builder hole `H-b75-1`, measured and handed back rather than hidden).
# ⭐ THE MUTANT'S NAME WAS ALWAYS RIGHT AND THE PRODUCT MOVED UNDER IT: "the boot seam only" is a statement
# about a SET of call sites, and the set grew. The repair is to re-measure the property, never to re-point
# the anchor at whatever still greps.
#
# WHY A REAL PERSON SHIPS THIS. Every other at-rest check in this family is a BOOT check — 24SPILL-P25's
# record checkpoint, -P28's corpus digest, -P30's index custody, -P31's declaration custody all live behind
# OpenSealed — so "check it when the store is opened" reads as consistency with the surrounding design, and
# it is one call site instead of three. It also LOOKS total: the promoted corpus is on the working DB, the
# mission will be sealed and the next boot will read it, so the objects "cannot hide". They cannot hide from
# the NEXT BOOT. They are answered out of for the whole of THIS one.
#
# WHAT IT COSTS is the reach CONTRACT.md §2 P3 calls the cheapest this finding has: THE PROVISIONING
# ARTEFACT — no scratch access, no live box, no mission key. ReopenCorpus copies the staged file
# byte-for-byte onto the working DB, so a foreign covering index and a hostile statistics row travel through
# the promotion intact and serve the operator a fabricated citation from the moment the corpus goes live.
#
# ⚠️ AND IT IS NOT A DUPLICATE OF `gates/corpus-live`'s
# `g-liv-a-the-custody-is-taken-at-the-two-boot-seams-only`, WHICH DELETES THE READ SEAM AND LEAVES BOTH
# BOOTS. The two mutants partition the three seams differently and are attributable to different reaches:
# that one is the LIVE SCRATCH with no reboot, this one is the ARTEFACT with no live box at all.
#
# G-INV-a/-b/-c must STAY GREEN under it: their act is on the live scratch and they assert after a reopen,
# which goes through `OpenSealed` — precisely the seam this mutant leaves standing. That asymmetry is the
# measurement, and it is what makes G-INV-d's red attributable to the DELETED SEAMS rather than to a custody
# that stopped working.
set -eu
f=services/knowledge/sealed_open.go
r=services/knowledge/store.go

promo="$(mktemp)"
read_seam="$(mktemp)"
trap 'rm -f "${promo}" "${read_seam}"' EXIT INT TERM
cat >"${promo}" <<'GOEOF'

	if ierr := st.takeCorpusInventoryCustody(ctx, corpusIndexSeamPromotion); ierr != nil {
		_ = st.Close()
		cleanStage()
		return nil, fmt.Errorf("knowledge: reopen: %w", ierr)
	}
GOEOF
# The leading blank line is load-bearing: `$(cat …)` strips TRAILING newlines, so an anchor carries the
# newline that PRECEDES it or none at all, and a deletion without one leaves a double blank line that
# `gofmt -l` reports against the product rather than against the exam.
cat >"${read_seam}" <<'GOEOF'

	if err := s.takeCorpusInventoryCustodyAtRead(ctx); err != nil {
		return nil, err
	}
GOEOF

if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamPromotion)' "${f}")" -ne 1 ]; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: expected exactly one promotion-seam custody call" >&2
    echo "    in ${f}. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustodyAtRead(ctx)' "${r}")" -ne 1 ]; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: expected exactly one READ-seam custody call in" >&2
    echo "    ${r}. If the read seam has moved or gone, this mutant no longer expresses 'the boot seam" >&2
    echo "    ONLY' and must be re-authored against the current SET of call sites — not re-pointed." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamOpen)' services/knowledge/seal_corpus.go)" -ne 1 ]; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: the BOOT seam call this mutant deliberately leaves" >&2
    echo "    standing is not where it was. Re-author against the current shape." >&2
    exit 1
fi

apply_delete() {
    OLD="$(cat "$2")" perl -0e '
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
    ' "$1"
}
apply_delete "${f}" "${promo}"
apply_delete "${r}" "${read_seam}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if grep -qF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamPromotion)' "${f}"; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: the promotion-seam call is STILL THERE — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'takeCorpusInventoryCustodyAtRead(ctx)' "${r}"; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: the READ-seam call is STILL THERE. A partial" >&2
    echo "    deletion is exactly the state this mutant rotted into at 537d54ef: it applies, and the arm's" >&2
    echo "    own read takes the custody the mutation claims to have removed." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustody' services/knowledge/seal_corpus.go)" -ne 1 ]; then
    echo "g-inv-d-the-custody-runs-at-the-boot-seam-only: the BOOT seam call was disturbed. This mutant" >&2
    echo "    leaves ONE seam standing; a red with all three gone would be attributable to none of them." >&2
    exit 1
fi
