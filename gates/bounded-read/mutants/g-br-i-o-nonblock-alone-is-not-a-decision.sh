#!/usr/bin/env sh
# MUTANT for G-BR-i (THE STREAMING REFUSAL IS A DECISION AND NOT A READ — BR-7, gates/bounded-read/CONTRACT.md
# §5, OPEN-FINDINGS 24COST-P7). **THIS IS THE CHEAPEST WRONG FIX FOR THE FINDING, AND IT IS THE ONE G-BR-i
# WAS WRITTEN TO FORBID BEFORE ANY FIX EXISTED.**
#
# THE DEFECT: `verifyBlob` gets `O_NONBLOCK` and nothing else. The open no longer waits for a peer — so the
# hang is gone and the row's headline measurement is gone — and the appliance still has **no entry-type
# decision at this site at all**. It streams whatever is at the pathname into sha256 and reports whatever
# that fails with.
#
# WHY THAT IS NOT A FIX, and it is a distinction this project has already paid for once: a fifo WITH A PEER
# opens perfectly well under `O_NONBLOCK`. `io.Copy` then follows the stream for as long as the writer lives,
# because a pipe whose writer is open never reaches EOF — so the appliance is reading an object that has no
# size and no end, from a path it was pointed at, and calling the result a content-addressed blob. The bytes
# are CONSUMED: whatever the load path eventually reports, they are gone from the pipe and were never an
# artefact.
#
# WHY IT IS A REAL SHIPPABLE DEFECT — IT IS WHAT A COMPETENT ENGINEER WOULD SHIP AGAINST THE ROW. The row's
# evidence is three measurements that all say DID NOT RETURN, and `O_NONBLOCK` makes all three return. Every
# visible sign says fixed. The flag is a PRECONDITION OF A DECISION, not the decision — it is what makes the
# `fstat` reachable — and a fix that installs the precondition and never asks the question has closed the
# measurement and left the finding.
#
# AND THE ASYMMETRY THIS MUTANT WAS PREDICTED TO SHOW DOES NOT EXIST — MEASURED, AND THE PREDICTION WAS THE
# REVIEWER'S OWN. REVIEW-24COST-P7-gate.md §4(a) says "G-BR-h is satisfiable by O_NONBLOCK ALONE", and §9
# item 5 wrote that down as the asymmetry to record at acceptance. Run against this build, **G-BR-h reds
# too** — on its HONESTY half, at g_br_streaming_test.go:166:
#
#   G-BR-h FAILED (the honesty half): the blob was refused and the refusal never names the artefact:
#   inference: artefact "olmo3-instruct:7b": named blob content mismatch: file hashes to
#   sha256:e3b0c442…b855, manifest states sha256:61e4…
#
# `e3b0c442…` is the sha256 of the EMPTY STRING: a peerless fifo read non-blocking yields zero bytes, so the
# call returns a content mismatch composed of two hex strings and nothing else. The assertion that catches it
# is the one §8 of that same review flagged as *"a constraint on the error text, which is a proxy, and I am
# recording that I know it"*. **THE PROXY IS THE HALF THAT DOES THE WORK HERE.** The builder measured this
# first (REPORT-24COST-P7-builder.md §4.2, against a different mutation) and was right; it is re-measured
# here against this one. The prediction is corrected in REVIEW-24COST-P7-accept.md rather than quietly
# dropped, because a wrong prediction that is silently deleted is how a gate's blind spot survives.
#
# **THIS IS NOT A HYPOTHETICAL. IT IS THE MEASURED HISTORY OF THIS UNIT'S OWN SIBLING GATE.** At last round's
# acceptance `G-BR-f` asserted `err != nil` over a deleted entry-type refusal and STAYED GREEN, because
# `O_NONBLOCK` survives the open and reaches the READ: an empty non-blocking fifo answers `EAGAIN`, an error
# comes back, and the assertion passes over a product with no refusal in it
# (REVIEW-round-12-accept, `bff73f6d`). G-BR-i exists because of that measurement, and this mutant is the
# arm that proves G-BR-i does not repeat it.
#
# WHY THIS MUTANT AND NOT g-br-f's: g-br-f deletes the entry-type clause from the ONE HOME, so every caller
# in the class loses it at once. This one leaves `openDecided` untouched — armed, correct, cited — and has
# the STREAMING caller reimplement half of it. That is BR-7's actual subject: not "does the answer exist"
# but "does this site inherit it". The two are separately perturbable and this is the narrow arm.
#
# EFFECT, MEASURED over the whole unit (all nine gates, 2026-07-30):
#
#   RED   G-BR-i   the pipe is EMPTY after the call — every byte of the payload was consumed
#   RED   G-BR-h   the refusal is a digest mismatch over the empty string and never names the blob
#   green G-BR-a  G-BR-b  G-BR-c  G-BR-d  G-BR-e  G-BR-f  G-BR-g
#
# The whole-file class is untouched and stays green, which is what makes this RED BR-7's and not BR-5's.
# G-BR-i's own RED arrived first as `FIXTURE FAILED` on the read-back's EAGAIN — the gate detecting the
# defect and reporting it as its own fixture breaking. The builder found that (REPORT §4.3), it is his, and
# the gate was amended at this acceptance so that a TOTAL consumption reports as the finding it is.
#
# RE-EXPRESSED at the 24SEC-2 acceptance (2026-07-31), INTENT UNCHANGED. 24SEC-2's containment half
# made blobPath return (string, error), which forced the derivation out of argument position and broke
# the BR-7 one-home witness line this script is pinned to. The builder predicted 2 casualties in
# gates/STORE and measured 6 (these four are the tree-wide half it scoped out of the prediction, and it
# said so). Re-pointed at the anchor as it now stands; the CLAIM is untouched --- verifyBlob still
# reaches the one home, and this script still perturbs exactly that reach.
# RE-EXPRESSED AGAIN at the 24SEC-3 acceptance (2026-07-31), INTENT UNCHANGED. 24SEC-3 gave verifyBlob's
# streaming open the no-follow bit — artefact.OpenRegular -> artefact.OpenRegularNoFollow, a SECOND ENTRY
# POINT into the same openDecided rather than a second home — so the BR-7 witness line this script is
# pinned to changed name and the mutant ROTTED. Re-pointed at the symbol as it now stands; the CLAIM is
# untouched, because it was never about which entry point: it is that this site reaches the one home at
# all, and unplumbing it is still exactly what this script does. The builder predicted this casualty by
# name, tree-wide, in TODO-24SEC-3-builder.md before writing the code.
#
# CROSS-UNIT COLLATERAL, MEASURED at the 24SEC-3 acceptance and recorded rather than engineered away:
# this mutation now ALSO reds gates/STORE's G-STOREn. It cannot not — unplumbing verifyBlob's open is
# the only way to ask BR-7's question at this site, and after 24SEC-3 the entry point being unplumbed
# is the no-follow one, so the symlink property goes with it. The `.gate` beside this file names this
# unit's gate, so the pass is decided on BR-7's property; but a reader running this mutation TREE-WIDE
# must not read the G-STOREn red as evidence about BR-7. Narrowing the mutation to preserve G-STOREn
# would mean leaving the caller plumbed, which is the one thing it exists to perturb.
set -eu

s="services/inference/ollama_store.go"
h="core/artefact/open.go"
[ -f "${s}" ] || { echo "mutant g-br-i-nonblock-only: ${s} missing" >&2; exit 1; }
[ -f "${h}" ] || { echo "mutant g-br-i-nonblock-only: ${h} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the exact open being replaced, then the import block
# this mutation has to extend.
if [ "$(grep -cF 'func (s *OllamaStore) verifyBlob(digest string) error {' "${s}")" != "1" ]; then
    echo "mutant g-br-i-nonblock-only: verifyBlob is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}")" != "1" ]; then
    echo "mutant g-br-i-nonblock-only: the streaming open is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	"strings"' "${s}")" != "1" ]; then
    echo "mutant g-br-i-nonblock-only: the import block is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

# The import is part of the mutation and it is part of the DEFECT'S HONESTY: reaching for the flag means
# reaching for `syscall`, which is precisely the diff an engineer closing this row by hand would write.
perl -0pi -e 's{\Q	"strings"\E\n}{\t"strings"\n\t"syscall"\n}' "${s}"
perl -0pi -e 's{\Q	f, _, err := artefact.OpenRegularNoFollow(path)\E\n}{\tf, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0) // MUTANT g-br-i-nonblock-only: \x23nosec G304 -- the digest is the store\x27s own\n}' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# `verifyBlob`'s doc comment keeps the whole paragraph headed AND THE REFUSAL IS A DECISION, NOT A READ —
# including the sentence "a fifo WITH a writer opens fine even under O_NONBLOCK, and io.Copy over one never
# reaches EOF while the writer lives" and the sentence naming this exact vacuity as what G-BR-i measures.
# The mutated tree ARGUES AGAINST ITSELF, at length, in the function it is wrong in. Nothing below reads a
# comment.
grep -qF 'MUTANT g-br-i-nonblock-only' "${s}" || {
    echo "mutant g-br-i-nonblock-only: marker absent" >&2; exit 1; }
if grep -qF 'artefact.OpenRegularNoFollow(path)' "${s}"; then
    echo "mutant g-br-i-nonblock-only: the streaming read still goes through the one home — the mutation" >&2
    echo "  did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'os.O_RDONLY|syscall.O_NONBLOCK' "${s}")" != "1" ]; then
    echo "mutant g-br-i-nonblock-only: the flag-only open was not installed exactly once" >&2
    exit 1
fi
# AND THE DECISION MUST BE ABSENT AT THIS SITE — the whole claim. If some future verifyBlob grew its own
# IsRegular check, this mutant would be mutating a site that already asks and would certify nothing.
#
# SCOPED TO THE FUNCTION at the 24SEC-3 acceptance, and the widening was WRONG rather than merely loose.
# This check read the whole FILE. 24SEC-3 added `statBlob` to it — a DIFFERENT act, Available's, which
# legitimately asks `info.Mode().IsRegular()` about the blob's own directory entry — so a file-wide grep
# turned a sound sibling guard into a false "re-author it". The claim was always about verifyBlob's site,
# and a claim about a site must be measured over that site: sed the enclosing function, then grep. (Same
# shape as reviewer r22's H-r21-2 — cite the SYMBOL, not the file that happens to contain it.)
if sed -n '/^func (s \*OllamaStore) verifyBlob(/,/^}/p' "${s}" | grep -qF 'IsRegular'; then
    echo "mutant g-br-i-nonblock-only: verifyBlob itself asks about the entry type — this mutant" >&2
    echo "  claims to leave the site with NO decision and it has not; re-author it" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE ONE HOME MUST SURVIVE, WHOLE AND ARMED, exactly as in g-br-h. The answer exists; this caller has
#    reimplemented half of it. That asymmetry IS BR-7.
if ! grep -qxF '	if !fi.Mode().IsRegular() {' "${h}"; then
    echo "mutant g-br-i-nonblock-only: over-applied — the entry-type refusal in the one home was disturbed" >&2
    exit 1
fi
if ! grep -qF 'f, err := os.OpenFile(path, flags|entryTypeOpenFlags, perm)' "${h}"; then
    echo "mutant g-br-i-nonblock-only: over-applied — BR-5's open precondition in the one home was disturbed" >&2
    exit 1
fi
#  - THE HASH AND THE COMPARISON MUST SURVIVE: this mutant is about what was opened and what was consumed,
#    never about whether the content check works (G-LVa/G-LVb, another unit).
if ! grep -qF 'if _, err := io.Copy(h, f); err != nil {' "${s}"; then
    echo "mutant g-br-i-nonblock-only: over-applied — the streaming hash was disturbed" >&2
    exit 1
fi
if ! grep -qF 'named blob content mismatch: file hashes to %s, manifest states %s' "${s}"; then
    echo "mutant g-br-i-nonblock-only: over-applied — the digest comparison (G-LVa) was disturbed" >&2
    exit 1
fi
#  - AND THE WHOLE-FILE CALLER IS UNTOUCHED, so G-BR-e/G-BR-f stay green and this RED belongs to BR-7 alone.
if ! grep -qF 'f, fi, err := OpenRegular(path)' core/artefact/read.go; then
    echo "mutant g-br-i-nonblock-only: over-applied — ReadWhole's use of the one home was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant g-br-i-nonblock-only: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out, two in — the open is REPLACED (-1/+1) and the import the flag needs is a
# pure INSERTION (+1). MEASURED, not estimated: the first draft of this guard said -2/+3 on the reasoning
# that a two-line import block edit removes a line, and the runner refused the mutant. That is the guard
# working, and it is this project's own law arriving on the reviewer's own file — measure the mutation,
# never reason it.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "2" ]; then
    echo "mutant g-br-i-nonblock-only: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the streaming open and adds one import:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-br-i-nonblock-only: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-i-nonblock-only applied: the streaming read has the flag and asks no question"
