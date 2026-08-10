#!/usr/bin/env sh
# MUTANT (G-RBK-d) — ⭐ THE SECOND SEAM. `corpusExtent` comes off `withheldEngineWords` and the BOOT's own
# refusal hands the operator sqlite's sentence.
#
# `gates/seal-readback/CONTRACT.md` §2 P4 and `24SPILL-P38` (P-f). On the corpus half the working store opens
# perfectly — so `sealed_open.go`'s `unopenableSealedMission`, the product's one existing answer, is never
# reached — and the refusal that DOES fire is `24SPILL-P28`'s corpus attestation. MEASURED under this
# mutation through the product's own route:
#
#   knowledge: sealed store "…/store.db": the corpus it carries could not be measured, so the attestation
#   the seal made about it cannot be checked against it, and "I could not establish it" is never "nothing
#   was changed" (24SPILL-P28): corpus extent: reading the corpus: database disk image is malformed (11)
#
# WHY A REAL PERSON SHIPS THIS: `corpusExtent` does not look like an operator-facing surface. It is an
# internal measurement that returns a checkpoint, three frames below the sentence anybody reads, and the two
# call sites above it both wrap it — so the seam looks redundant with theirs. ⭐ THE BUILDER FOUND THIS SEAM
# BY MEASUREMENT AND SAID SO IN ITS OWN REPORT: `engine_words.go`'s statement was written for the STORE'S
# READERS, and this one was discovered afterwards, by running the corpus half.
#
# ⚠️ AND IT IS THE MUTANT THAT CERTIFIES AN ACCEPTANCE-TIME REPAIR OF THE ARM. Until r80 `G-RBK-d` drove the
# RECORD half alone; with this mutation applied ALL FOUR ARMS STAYED GREEN — measured — because the record
# half refuses through `Store.Query`/`Store.VerifyRecord` and never touches `corpusExtent` at all. ⭐ A SEAM
# IS A CLASS OF CALL SITES AND EVIDENCE AT ONE OF THEM IS A SAMPLE, WHICH IS `24SPILL-P43`'s OWN SHAPE
# ARRIVING INSIDE THE UNIT THAT PRODUCED IT. `REVIEW-seal-readback-accept.md` §3 records it as the
# reviewer's error.
#
# WHAT IT COSTS: the worst morning of a deployment. The box will not open the mission, and the one sentence
# it gives the operator ends in a database engine's diagnostic about b-tree pages — `docs/00` §5, "no
# terminal, ever … NOT IN AN ERROR MESSAGE", on a box `docs/00` §1 leaves dark and unattended.
set -eu
f=services/knowledge/seal_corpus.go

o1="$(mktemp)"; n1="$(mktemp)"; o2="$(mktemp)"; n2="$(mktemp)"
trap 'rm -f "${o1}" "${n1}" "${o2}" "${n2}"' EXIT INT TERM

cat >"${o1}" <<'GOEOF'
		return corpusCheckpoint{}, withheldEngineWords(roleCorpus, err)
GOEOF
cat >"${n1}" <<'GOEOF'
		// MUTANT (24SPILL-P38 (P-f)): this is an internal measurement, not an operator surface — the two
		// callers above compose the sentence the operator reads and they are the ones on the seam.
		return corpusCheckpoint{}, err
GOEOF
cat >"${o2}" <<'GOEOF'
		return corpusCheckpoint{}, withheldEngineWords(roleCorpus, serr)
GOEOF
cat >"${n2}" <<'GOEOF'
		return corpusCheckpoint{}, serr
GOEOF

# --- Verify the anchors are the CODE this mutant is about ---------------------------------------------
if [ "$(grep -cF 'return corpusCheckpoint{}, withheldEngineWords(roleCorpus, err)' "${f}")" -ne 1 ]; then
    echo "g-rbk-d-the-corpus-measurement-hands-over-the-engines-words: corpusExtent's first seamed return" >&2
    echo "    is not in ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'return corpusCheckpoint{}, withheldEngineWords(roleCorpus, serr)' "${f}")" -ne 1 ]; then
    echo "g-rbk-d-the-corpus-measurement-hands-over-the-engines-words: corpusExtent's second seamed return" >&2
    echo "    is not in ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
before="$(grep -cF 'withheldEngineWords(' "${f}")"
if [ "${before}" -ne 2 ]; then
    echo "g-rbk-d-the-corpus-measurement-hands-over-the-engines-words: ${f} has ${before} seam call site(s)," >&2
    echo "    not 2 — this mutant is about BOTH of corpusExtent's returns and nothing else in the file." >&2
    exit 1
fi

apply() {
    OLD="$(cat "$1")" NEW="$(cat "$2")" perl -0e '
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
}
apply "${o1}" "${n1}"
apply "${o2}" "${n2}"

# --- Verify against CODE ------------------------------------------------------------------------------
if [ "$(grep -cF 'withheldEngineWords(' "${f}")" -ne 0 ]; then
    echo "g-rbk-d-the-corpus-measurement-hands-over-the-engines-words: THE MUTATION DID NOT APPLY — ${f}" >&2
    echo "    still has $(grep -cF 'withheldEngineWords(' "${f}") seam call site(s) (docs/04 #3)." >&2
    exit 1
fi
if [ "$(grep -cF 'return corpusCheckpoint{}, err' "${f}")" -lt 1 ] || \
   [ "$(grep -cF 'return corpusCheckpoint{}, serr' "${f}")" -lt 1 ]; then
    echo "g-rbk-d-the-corpus-measurement-hands-over-the-engines-words: the unseamed returns did not land." >&2
    exit 1
fi
# ⭐ THE STORE'S READERS STAY ON THE SEAM, AND THAT IS THE WHOLE POINT OF THIS MUTANT. It certifies that the
# arm can see the SECOND seam; if Query, Retrieve or VerifyRecord came off too, a red would be the first
# seam's absence wearing this mutant's name.
if ! grep -qF 'return out, withheldEngineWords(roleRecord, err)' services/knowledge/store.go; then
    echo "g-rbk-d-the-corpus-measurement-hands-over-the-engines-words: Query's seam was disturbed." >&2
    exit 1
fi
if ! grep -qF 'return out, withheldEngineWords(roleCorpus, err)' services/knowledge/store.go; then
    echo "g-rbk-d-the-corpus-measurement-hands-over-the-engines-words: Retrieve's seam was disturbed." >&2
    exit 1
fi
if ! grep -qF 'return withheldEngineWords(roleRecord, s.verifyRecord(ctx))' services/knowledge/record_chain.go; then
    echo "g-rbk-d-the-corpus-measurement-hands-over-the-engines-words: VerifyRecord's seam was disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rbk-d-the-corpus-measurement-hands-over-the-engines-words: the mutated tree DOES NOT BUILD, so" >&2
    echo "    any red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
