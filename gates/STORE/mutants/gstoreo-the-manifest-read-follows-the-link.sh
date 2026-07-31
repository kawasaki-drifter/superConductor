#!/usr/bin/env sh
# MUTANT for G-STOREo, THE DEFECT ARM — THE MANIFEST DERIVATION GOES BACK TO RESOLVING THE NAME.
# OPEN-FINDINGS 24SEC-5 (MED, prover pass 59), gates/STORE/CONTRACT.md, gates/bounded-read/CONTRACT.md §6
# BR-9.
#
# THE DEFECT: `artefact.ReadWholeNoFollow` becomes `artefact.ReadWhole`. One symbol, at the one site the
# fix pointed at. Everything else about the read is correct and stays correct — the bound, the
# LimitReader, the +1 overshoot detector, manifestPath's Clean+HasPrefix containment (24SEC-1), the tag
# validation, the blob loop. What it stops asking is whether the final component of the path THE
# APPLIANCE DERIVED is a symbolic link, and `open(2)` without O_NOFOLLOW answers about the target.
#
# WHAT THAT COSTS, MEASURED AT d4fec4e1 THROUGH THE SHIPPED ENTRY POINTS with a symlink planted at
# `manifests/registry.ollama.ai/library/<tag>/latest` — a path the appliance derives itself, defaulting
# registry and namespace ITSELF, from a tag the operator merely names:
#
#   * `Available` returned TRUE, `Resolve` returned the OUTSIDE file's own sha256 as the artefact's
#     IDENTITY, `Open` handed back its bytes verbatim through the seam router.NewVerifying is wired
#     with, and `VerifyArtefact` returned NIL. The manifest is the Merkle root docs/01 §2.3 hangs the
#     whole identity chain from, so this is an out-of-root IDENTITY read, not merely a content one;
#   * beside it and operator-visible: an EXACT-SIZE oracle over any path the box can stat (read.go's own
#     bound refusal — a virtue over a contained path and a disclosure over an uncontained one), a
#     FIRST-BYTE oracle through encoding/json's message, and an EXISTENCE oracle.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, and it is the likeliest regression this fix has — it is
# gstoren-the-streaming-open-follows-the-link's argument arriving one derivation over, which is itself
# the reason 24SEC-5 exists: `ReadWholeNoFollow` is a SECOND ENTRY POINT into the same readWholeOpened,
# differing in one bit. Two exported functions whose bodies are one flag apart is exactly what a later
# round tidies into one, and the tidy that keeps the common name keeps the credulous one. The mutation
# leaves `ReadWholeNoFollow` in core/artefact — exported, documented at length, and UNCALLED — which is
# precisely what that tidy-up looks like halfway through, and what a careless merge resolution looks
# like all the way through.
#
# WHAT IT MUST NOT RED, and this is what makes it a statement about the MANIFEST derivation rather than
# about the store: G-STOREn (both halves — statBlob's Lstat and verifyBlob's OpenRegularNoFollow are
# untouched), G-STOREk/l/m, G-STOREd, and every gate in gates/bounded-read (the one home is untouched;
# this is a CALLER-side revert, which is the distinction BR-7 is about). It must not red G-STOREo's two
# CONTROLS either — the bound still names the size it refused inside the root, and the operator's
# symlinked loadout still loads, because `ReadWhole` was already the following entry point and still is.
set -eu

s="services/inference/ollama_store.go"
r="core/artefact/read.go"
[ -f "${s}" ] || { echo "mutant gstoreo-following-read: ${s} missing" >&2; exit 1; }
[ -f "${r}" ] || { echo "mutant gstoreo-following-read: ${r} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the exact read. NOT on a count of
# `artefact.ReadWholeNoFollow(` — the criterion in that function's doc comment selects five more sites
# than this one (H-r27-1), so a count of the product idiom would rot the moment the fix reaches its
# second caller, which is a change this mutant has no business objecting to.
if [ "$(grep -cF 'func (s *OllamaStore) loadManifest(tag string) (raw []byte, blobs []BlobRef, err error) {' "${s}")" != "1" ]; then
    echo "mutant gstoreo-following-read: loadManifest is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}")" != "1" ]; then
    echo "mutant gstoreo-following-read: the no-follow read is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'func ReadWhole(path string, max int64) ([]byte, error) {' "${r}")" != "1" ]; then
    echo "mutant gstoreo-following-read: the credulous entry point this mutant reverts TO is not where it" >&2
    echo "  expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The delimiter is `|` and not `#` or `{}`: the replacement carries a Go comment, so `#` terminates the
# pattern at the first `//` (measured at g-br-a), and `{}` makes perl count braces (24SEC-3's acceptance).
perl -0pi -e 's|\Q	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)\E\n|\traw, err = artefact.ReadWhole(path, artefact.ControlFileMax) // MUTANT gstoreo-following-read: one entry point is enough\n|' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# loadManifest's doc comment keeps the entire paragraph that argues for this entry point, including
# "manifestPath's Clean+HasPrefix judges the NAME; open(2) resolves the OBJECT" — over a read that has
# gone back to the name. ReadWholeNoFollow's own doc comment, the one that names 24SEC-5 and states the
# criterion, survives untouched in core/artefact on a function with no callers. The mutated tree argues
# against itself in two files. Nothing below reads prose.
grep -qF 'MUTANT gstoreo-following-read' "${s}" || {
    echo "mutant gstoreo-following-read: marker absent" >&2; exit 1; }
if grep -qF 'artefact.ReadWholeNoFollow(' "${s}"; then
    echo "mutant gstoreo-following-read: the no-follow read SURVIVES — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'raw, err = artefact.ReadWhole(path, artefact.ControlFileMax)' "${s}")" != "1" ]; then
    echo "mutant gstoreo-following-read: the credulous read was not installed exactly once" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE ONE HOME IS UNTOUCHED. This is a CALLER-side revert. BR-7/BR-9's subject is not "does the
#     answer exist" but "does this site ask for it"; gutting core/artefact would red gates/bounded-read
#     and both of G-STOREo's controls, and would certify nothing about the manifest derivation.
if ! git diff --quiet HEAD -- core/artefact/; then
    echo "mutant gstoreo-following-read: over-applied — the one home was modified; this mutant un-plumbs" >&2
    echo "  exactly one caller" >&2
    exit 1
fi
if ! grep -qF 'func ReadWholeNoFollow(path string, max int64) ([]byte, error) {' "${r}"; then
    echo "mutant gstoreo-following-read: over-applied — ReadWholeNoFollow itself was removed. This mutant" >&2
    echo "  leaves it standing, exported and UNCALLED; that is what the regression looks like" >&2
    exit 1
fi
if ! grep -qF 'return readWholeOpened(f, fi, path, max)' "${r}"; then
    echo "mutant gstoreo-following-read: over-applied — BR-9's shared implementation was disturbed" >&2
    exit 1
fi
if ! grep -qF 'body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${r}"; then
    echo "mutant gstoreo-following-read: over-applied — the LimitReader (24COST-P3) was disturbed" >&2
    exit 1
fi
# (b) 24SEC-3's site — the OTHER derivation — stays armed, so this mutant's RED is the manifest
#     derivation's alone and G-STOREn's three mutants keep meaning what they mean.
if ! grep -qxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}"; then
    echo "mutant gstoreo-following-read: over-applied — verifyBlob's no-follow open (24SEC-3, G-STOREn" >&2
    echo "  arm 2) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	info, err := os.Lstat(path)' "${s}"; then
    echo "mutant gstoreo-following-read: over-applied — statBlob's Lstat (G-STOREn arm 1) was disturbed" >&2
    exit 1
fi
# (c) 24SEC-1's and 24SEC-2's containment, which are G-STOREi's and G-STOREk's. The finding is that
#     containment of the NAME says nothing about the OBJECT; a mutant that also removed the name check
#     would be perturbing two properties and attributing the RED to whichever it reached first.
if ! grep -qF 'escapes the store'"'"'s blob directory' "${s}"; then
    echo "mutant gstoreo-following-read: over-applied — blobPath's containment refusal (G-STOREk) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qF 'func (s *OllamaStore) manifestPath(tag string) (string, error) {' "${s}"; then
    echo "mutant gstoreo-following-read: over-applied — manifestPath (24SEC-1, G-STOREi) was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstoreo-following-read: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant gstoreo-following-read: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the manifest read:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoreo-following-read: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoreo-following-read applied: the manifest derivation resolves the name again"
