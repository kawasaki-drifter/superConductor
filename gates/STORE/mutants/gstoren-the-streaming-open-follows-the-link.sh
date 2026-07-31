#!/usr/bin/env sh
# MUTANT for G-STOREn, HALF 2 of 2 — THE LOAD-TIME ACT TAKES THE CREDULOUS ENTRY POINT.
# OPEN-FINDINGS 24SEC-3 (MED, prover pass 58), gates/STORE/CONTRACT.md.
#
# The sibling gstoren-the-presence-stat-follows-the-link.sh perturbs the PRESENCE half. This one perturbs
# the CONTENT half: verifyBlob's open, which is where the finding's teeth are. Prover pass 59 measured the
# two halves red independently and that is why there are two — a single mutant on a two-armed gate reds
# through whichever arm it happens to reach and certifies the other arm not at all.
#
# THE DEFECT: `artefact.OpenRegularNoFollow` becomes `artefact.OpenRegular`. One symbol. Everything else
# about the read is correct and stays correct — BR-5's O_NONBLOCK precondition, the fstat on the
# DESCRIPTOR, the entry-type refusal, the streaming io.Copy that never buffers 21 GB, the digest
# comparison. The appliance still refuses a fifo and a directory at a blob's name. What it stops asking is
# whether the final component of the path it derived is a SYMBOLIC LINK, and `open(2)` without O_NOFOLLOW
# answers about the target.
#
# WHAT THAT COSTS, MEASURED AT 980c75c9 THROUGH THE SHIPPED ENTRY POINT, with a perfectly well-formed
# digest (sha256 + 64 hex, passing validateDigest and blobPath's containment check) planted as a symlink:
#
#   * the refusal DISCLOSED the canary's sha256 — "named blob content mismatch: file hashes to
#     sha256:6045d06c…". The store OPENED, READ and HASHED a file outside its root and printed that
#     file's digest to the operator. G-STOREk's central assertion — that a refusal must not carry the
#     canary's sha256, because failing closed AFTER reading is not the property — is TRUE on the traversal
#     route G-STOREk tests and FALSE on this one, in the same function, at the same reach;
#   * with the manifest stating the target's TRUE hash, VerifyArtefact returned NIL — docs/01 §2.3's
#     load-time act certifying an artefact whose bytes were never under the store root.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, and it is the likeliest regression this fix has: OpenRegularNoFollow
# is a SECOND ENTRY POINT into the same openDecided, differing in one bit. Two exported functions whose
# bodies are one flag apart is exactly what a later round tidies into one, and the tidy that keeps the
# common name keeps the credulous one. The mutation leaves OpenRegularNoFollow in core/artefact, exported,
# documented, and uncalled — which is precisely what that tidy-up looks like halfway through, and what a
# careless merge conflict resolution looks like all the way through.
#
# WHAT IT MUST NOT RED: the PRESENCE half of G-STOREn (statBlob's Lstat and entry-kind refusal are
# untouched, so both `Available(...)==true` assertions still pass), G-STOREh, G-STOREd, G-STOREk,
# G-STOREl, G-STOREc's every-blob-is-verified property (the loop is untouched) and G-BR-e/f/h/i (the one
# home is untouched — this is a CALLER-side revert, which is the distinction BR-7 is about). This mutant
# reds G-STOREn on the disclosure assertion in arm 1 and the nil-return assertion in arm 2, and on nothing
# else. MEASURED at the 24SEC-3 acceptance, not asserted.
set -eu

s="services/inference/ollama_store.go"
h="core/artefact/open.go"
[ -f "${s}" ] || { echo "mutant gstoren-following-open: ${s} missing" >&2; exit 1; }
[ -f "${h}" ] || { echo "mutant gstoren-following-open: ${h} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the exact open. NOT on a count of
# `artefact.OpenRegularNoFollow(` — the fix's own criterion selects more sites than this one (24SEC-5),
# so a count of the product idiom would rot the moment the fix reaches its second caller.
if [ "$(grep -cF 'func (s *OllamaStore) verifyBlob(digest string) error {' "${s}")" != "1" ]; then
    echo "mutant gstoren-following-open: verifyBlob is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}")" != "1" ]; then
    echo "mutant gstoren-following-open: the no-follow open is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'func OpenRegular(path string) (*os.File, os.FileInfo, error) {' "${h}")" != "1" ]; then
    echo "mutant gstoren-following-open: the credulous entry point this mutant reverts TO is not where it" >&2
    echo "  expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's{\Q	f, _, err := artefact.OpenRegularNoFollow(path)\E\n}{\tf, _, err := artefact.OpenRegular(path) // MUTANT gstoren-following-open: one entry point is enough\n}' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# verifyBlob's doc comment keeps the whole paragraph that argues for this flag, including "it is asked of
# the kernel at the open, never by an lstat above it". OpenRegularNoFollow's own doc comment — the one
# that names 24SEC-3 and states the criterion — survives untouched in core/artefact, on a function with no
# callers. The mutated tree argues against itself in two files. Nothing below reads a comment.
grep -qF 'MUTANT gstoren-following-open' "${s}" || {
    echo "mutant gstoren-following-open: marker absent" >&2; exit 1; }
if grep -qF 'artefact.OpenRegularNoFollow(' "${s}"; then
    echo "mutant gstoren-following-open: the no-follow open SURVIVES — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'f, _, err := artefact.OpenRegular(path)' "${s}")" != "1" ]; then
    echo "mutant gstoren-following-open: the credulous open was not installed exactly once" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE ONE HOME IS UNTOUCHED. This is a CALLER-side revert — BR-7's actual subject is not "does the
#     answer exist" but "does this site ask for it". If openDecided or the flag constant moved, this
#     mutant would be perturbing gates/bounded-read's property and its RED would attribute there.
if ! grep -qF 'func OpenRegularNoFollow(path string) (*os.File, os.FileInfo, error) {' "${h}"; then
    echo "mutant gstoren-following-open: over-applied — OpenRegularNoFollow itself was removed. This" >&2
    echo "  mutant leaves it standing, exported and UNCALLED; that is what the regression looks like" >&2
    exit 1
fi
if ! grep -qF 'return openDecided(path, os.O_RDONLY|noFollowOpenFlag, 0, "read")' "${h}"; then
    echo "mutant gstoren-following-open: over-applied — the no-follow flag in the one home was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if !fi.Mode().IsRegular() {' "${h}"; then
    echo "mutant gstoren-following-open: over-applied — the entry-type refusal in the one home (G-BR-f)" >&2
    echo "  was disturbed" >&2
    exit 1
fi
# (b) The PRESENCE half of G-STOREn stays armed, so this mutant's RED is the content half's alone.
if ! grep -qxF '	info, err := os.Lstat(path)' "${s}"; then
    echo "mutant gstoren-following-open: over-applied — statBlob's Lstat (the OTHER half of 24SEC-3, and" >&2
    echo "  this gate's sibling mutant) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if !info.Mode().IsRegular() {' "${s}"; then
    echo "mutant gstoren-following-open: over-applied — statBlob's entry-kind refusal was disturbed" >&2
    exit 1
fi
# (c) The rest of the load-time act: the streaming hash and the comparison that G-STOREc and G-LVa observe.
if ! grep -qF 'if _, err := io.Copy(h, f); err != nil {' "${s}"; then
    echo "mutant gstoren-following-open: over-applied — the streaming hash was disturbed" >&2
    exit 1
fi
if ! grep -qF 'named blob content mismatch: file hashes to %s, manifest states %s' "${s}"; then
    echo "mutant gstoren-following-open: over-applied — the digest comparison was disturbed" >&2
    exit 1
fi
# (d) 24SEC-2's guards, which are G-STOREk's and G-STOREl's.
if ! grep -qF 'escapes the store'"'"'s blob directory' "${s}"; then
    echo "mutant gstoren-following-open: over-applied — blobPath's containment refusal (G-STOREk) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstoren-following-open: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant gstoren-following-open: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the load-time open:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoren-following-open: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoren-following-open applied: the load-time act follows a link out of the store root"
