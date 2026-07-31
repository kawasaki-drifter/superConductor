#!/usr/bin/env sh
# MUTANT for G-BR-h (THE STREAMING READ OF AN ARTEFACT THIS PROCESS DID NOT PRODUCE REACHES ITS ENTRY-TYPE
# DECISION — BR-7, gates/bounded-read/CONTRACT.md §5, OPEN-FINDINGS 24COST-P7, HIGH, prover pass 47).
# THE DEFECT EXACTLY AS IT SHIPPED, at the exact site the row names.
#
# THE DEFECT: `verifyBlob` opens the content-addressed blob it is about to hash with a bare `os.Open` and
# streams it into sha256 with `io.Copy`. `os.Open` is `O_RDONLY` with no `O_NONBLOCK`, so `open(2)` on a blob
# planted as a FIFO waits for a peer that may never come — and there is no entry-type decision below it to be
# unreached, because this site never had one.
#
# MEASURED THREE TIMES INDEPENDENTLY, all "DID NOT RETURN": the builder's own probe
# (REPORT-24STAGE-P9-24GUARD-P1-24COST-P4-builder.md §5), the prover's at pass 47 (10 s watchdog, real store,
# real manifest, control with an ordinary file returning `err=<nil>`), and G-BR-h itself at 8 s before the fix
# existed.
#
# WHY IT IS A REAL SHIPPABLE DEFECT — AND IT IS NOT A HYPOTHETICAL, IT IS THE HISTORY. `24COST-P4` closed this
# question one function away, in `ReadWhole`, one round earlier. THIS SITE DID NOT INHERIT IT, and the reason
# is the whole finding rather than an oversight: BR-1's class was whole-FILE reads, a streaming digest read is
# not one, so the site was **invisible to a grep for the class AND ineligible for the class's own fix** — a
# 21 GB NVFP4 shard must never be buffered, and buffering is all `ReadWhole` does. The class had been drawn
# around the MECHANISM instead of the QUESTION. A reviewer looking at this function beside a freshly-hardened
# `ReadWhole` would see a *different kind of read* and move on, which is exactly what happened for a round.
#
# WHAT IT COSTS: `docs/00` §3 says fail CLOSED. A verify that never returns has not failed closed — it has not
# failed at all: no error, no exit code, no log line, and under launchd `KeepAlive` no crash and no restart
# either. The appliance answers no question again and `docs/00` §5 leaves the operator no terminal to find out
# why.
#
# WHY THIS MUTANT AND NOT "delete O_NONBLOCK from the one home": because BR-7's claim is not that the
# precondition EXISTS, it is that THIS SITE INHERITS IT. `g-br-e` perturbs the one home and reds the
# whole-file arms and this one together; this mutant leaves `openDecided` untouched, perfect and fully armed,
# and simply has the streaming caller not use it. **That is the defect the row measured, and it is the one a
# future refactor will re-introduce** — someone who needs a descriptor and does not want the FileInfo will
# write `os.Open` without a thought, and every gate in the whole-file class stays green while they do.
#
# EFFECT: `VerifyArtefact` over an artefact whose layer blob is a FIFO with no peer DOES NOT RETURN within
# G-BR-h's 8 s bound -> G-BR-h RED on its `!returned` branch. G-BR-e and G-BR-f stay GREEN: the whole-file
# class still asks, and the asymmetry between them is what makes this RED attributable to BR-7.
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
[ -f "${s}" ] || { echo "mutant g-br-h-unplumbed-stream: ${s} missing" >&2; exit 1; }
[ -f "${h}" ] || { echo "mutant g-br-h-unplumbed-stream: ${h} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the exact open being unplumbed. NOT on a count of
# `artefact.OpenRegular(`, which BR-7 exists to make callers of — a count of the product idiom this finding
# ASKS FOR would rot the moment the fix succeeds at a second site.
if [ "$(grep -cF 'func (s *OllamaStore) verifyBlob(digest string) error {' "${s}")" != "1" ]; then
    echo "mutant g-br-h-unplumbed-stream: verifyBlob is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}")" != "1" ]; then
    echo "mutant g-br-h-unplumbed-stream: the streaming open is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

# The `#nosec G304` annotation is added WITH the mutation, deliberately, and it is what the defect looked
# like when it shipped: a variable path handed to `os.Open` under a one-line justification. Prover pass 49's
# law cuts both ways — a suppression that ARRIVES with a change is a hypothesis nobody has tested either.
perl -0pi -e 's{\Q	f, _, err := artefact.OpenRegularNoFollow(path)\E\n}{\tf, err := os.Open(path) // MUTANT g-br-h-unplumbed-stream: \x23nosec G304 -- the digest is the store\x27s own\n}' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# `verifyBlob`'s doc comment — the longest in the file — states BR-7 in full, cites 24COST-P7, names the three
# independent measurements and says in terms that "the precondition is separable from the buffering strategy,
# so it now lives alone in artefact.OpenRegular and this function takes it and streams". EVERY WORD SURVIVES
# above a function that opens the blob itself. docs/04 #5. Nothing below reads a comment.
grep -qF 'MUTANT g-br-h-unplumbed-stream' "${s}" || {
    echo "mutant g-br-h-unplumbed-stream: marker absent" >&2; exit 1; }
if grep -qF 'artefact.OpenRegularNoFollow(path)' "${s}"; then
    echo "mutant g-br-h-unplumbed-stream: the streaming read still goes through the one home — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'f, err := os.Open(path)' "${s}")" != "1" ]; then
    echo "mutant g-br-h-unplumbed-stream: the blocking open was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE ONE HOME MUST SURVIVE, WHOLE AND ARMED. That is the entire point of this mutant as opposed to
#    g-br-e's: the answer is present, correct, documented and cited, and this caller does not ask for it.
if ! grep -qF 'f, err := os.OpenFile(path, flags|entryTypeOpenFlags, perm)' "${h}"; then
    echo "mutant g-br-h-unplumbed-stream: over-applied — BR-5's open precondition in the one home was" >&2
    echo "  disturbed; this mutant leaves it intact and UNUSED by this caller" >&2
    exit 1
fi
if ! grep -qxF '	if !fi.Mode().IsRegular() {' "${h}"; then
    echo "mutant g-br-h-unplumbed-stream: over-applied — the entry-type refusal in the one home was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qF 'func OpenRegular(path string) (*os.File, os.FileInfo, error) {' "${h}"; then
    echo "mutant g-br-h-unplumbed-stream: over-applied — OpenRegular itself was disturbed" >&2
    exit 1
fi
#  - THE HASH AND THE COMPARISON MUST SURVIVE. This mutant is about WHAT WAS OPENED, never about whether the
#    content check works: G-LVa/G-LVb are the gates for that, and a perturbation reaching them would share
#    this RED out between two findings in two units.
if ! grep -qF 'if _, err := io.Copy(h, f); err != nil {' "${s}"; then
    echo "mutant g-br-h-unplumbed-stream: over-applied — the streaming hash was disturbed" >&2
    exit 1
fi
if ! grep -qF 'named blob content mismatch: file hashes to %s, manifest states %s' "${s}"; then
    echo "mutant g-br-h-unplumbed-stream: over-applied — the digest comparison (G-LVa) was disturbed" >&2
    exit 1
fi
#  - AND THE WHOLE-FILE CALLER IS UNTOUCHED: this finding is about the site the class could not reach, so
#    `ReadWhole`'s own use of the one home has to be exactly as it was or G-BR-e/f would red alongside.
if ! grep -qF 'f, fi, err := OpenRegular(path)' core/artefact/read.go; then
    echo "mutant g-br-h-unplumbed-stream: over-applied — ReadWhole's use of the one home was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant g-br-h-unplumbed-stream: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-br-h-unplumbed-stream: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the streaming open:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-br-h-unplumbed-stream: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-h-unplumbed-stream applied: the streaming read opens the blob itself and waits for a peer"
