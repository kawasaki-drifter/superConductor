#!/usr/bin/env sh
# MUTANT (G-STOREd) — fold a content hash into Available (the forbidden performance trap).
#
# docs/01 §2.3 implementation constraint: Available is the router's per-routing-decision oracle
# and must be presence/parse ONLY — verification is a load-time act. This mutant replaces
# Available's cheap os.Stat presence check with the full verifyBlob content hash, so a
# present-but-corrupt blob flips Available to false and a ~21 GB artefact hash lands on EVERY
# routing decision. The effect G-STOREd observes: with a corrupt-but-present shard, Available must
# stay true (presence only) while VerifyArtefact fails — this mutation makes Available fail too.
#
# Target: Available's two-line per-blob presence guard
#     `info, err := os.Stat(s.blobPath(b.Digest))` + `if err != nil || info.Size() == 0 {`
#      -> `if err := s.verifyBlob(b.Digest); err != nil {`
# (The 23GATE-F1 Size()>0 fix reshaped this from a one-line `if _, err := os.Stat(...); err != nil {`
#  into the two-line `info, err :=` form, so this mutant was re-expressed at G-STOREh re-acceptance —
#  the intent is unchanged: fold a content hash into the cheap routing oracle. Replacing BOTH lines
#  drops `info`, so no unused-variable compile-red; the mutant reds by EFFECT, docs/04 #3.)
set -eu

# RE-EXPRESSED at the 24SEC-2 acceptance (2026-07-31), INTENT UNCHANGED. blobPath now returns
# (string, error) — the containment half of 24SEC-2 — so Available's per-blob check is a SIX-line
# derive-then-stat block rather than the two-line form this mutant was pinned to, and it had ROTTED
# (--verify-applies: "the original presence-and-size guard was not removed"). The whole block is
# replaced, not just the stat: leaving the derivation would strand `path` unused and red the mutant at
# COMPILE rather than by effect (docs/04 #3).
#
# RE-EXPRESSED AGAIN at the 24SEC-3 acceptance (2026-07-31), INTENT UNCHANGED, and the target is BACK to
# two lines: 24SEC-3 moved the derive-and-stat into `statBlob`, so Available's per-blob check reads
#     info, err := s.statBlob(b.Digest)
#     if err != nil || info.Size() == 0 {
# and the whole of it is replaced by the content hash. NOTHING is stranded — `statBlob` keeps its other
# reader (none today; it is Available's alone) and `os`/`artefact` stay used elsewhere in the file
# (manifestPath, blobPath, ReadWhole), so the imports do not go stale.
#
# THIS MUTATION ALSO SATISFIES G-STOREn, and that is checked below rather than hoped: verifyBlob opens
# with O_NOFOLLOW, so a symlinked blob still reads as unavailable and G-STOREn stays green. The RED
# attributes to G-STOREd — the forbidden performance trap — and to nothing else. MEASURED at this
# acceptance.
perl -0pi -e 's/\t\tinfo, err := s\.statBlob\(b\.Digest\)\n\t\tif err != nil \|\| info\.Size\(\) == 0 \{/\t\tif err := s.verifyBlob(b.Digest); err != nil {/' services/inference/ollama_store.go

if ! grep -q 'if err := s.verifyBlob(b.Digest); err != nil {' services/inference/ollama_store.go; then
    echo "gstored: Available's presence check was not replaced with a content hash — mutation did not apply" >&2
    exit 1
fi
if grep -q 'info.Size() == 0' services/inference/ollama_store.go; then
    echo "gstored: the original presence-and-size guard was not removed — mutation did not apply" >&2
    exit 1
fi
# AND THE PRESENCE CALL MUST BE GONE FROM Available TOO, or `info` is unused and the RED is a compile
# error rather than the effect G-STOREd observes.
if sed -n '/^func (s \*OllamaStore) Available(/,/^}/p' services/inference/ollama_store.go | grep -q 's.statBlob(b.Digest)'; then
    echo "gstored: Available still calls statBlob — the block was only partly replaced and the" >&2
    echo "         returned FileInfo is now unused; this would red at COMPILE, not by effect" >&2
    exit 1
fi
# statBlob itself must SURVIVE, uncalled. That is what the simplification actually looks like in a diff,
# and it keeps 24SEC-3's entry-kind refusal in the tree so this mutant's RED is not smuggling G-STOREn's.
if ! grep -q 'func (s \*OllamaStore) statBlob(digest string) (os.FileInfo, error) {' services/inference/ollama_store.go; then
    echo "gstored: over-applied — statBlob itself was removed; this mutant folds a hash into the" >&2
    echo "         routing oracle, it does not delete 24SEC-3's entry-kind question" >&2
    exit 1
fi
# A compile-red mutant proves nothing about the gate (docs/04 #3) — so prove the tree still builds.
if ! buildout=$(go build ./... 2>&1); then
    echo "gstored: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
