#!/usr/bin/env sh
# MUTANT for G-STOREp, ARM 2 (24SEC-6) — THE BLOBS DERIVATION GOES BACK TO BUILDING A STRING.
# OPEN-FINDINGS 24SEC-6 (MED, prover pass 59), gates/STORE/CONTRACT.md.
#
# The SIBLING of gstorep-the-manifest-derivation-skips-the-question.sh, and it exists because one gate
# with two arms over two derivations needs two mutants: a mutant that reds a two-armed gate through
# either arm cannot tell the reviewer that BOTH arms have teeth (REVIEW-24SEC-3-accept: *N separately
# perturbable clauses need N mutants*). The manifests derivation stays armed here; that one leaves this
# one armed.
#
# THE DEFECT: `s.derivedDir("blobs")` becomes `filepath.Join(s.root, "blobs")` — the line as it stood at
# feec8d67, verbatim. 24SEC-2's containment check (`HasPrefix(path, blobsDir+separator)`) survives and
# still passes, validateDigest's shape rule survives and still passes, statBlob's Lstat and verifyBlob's
# O_NOFOLLOW both survive and are both SATISFIED — nothing on this route is a link at a component the
# appliance opens. That is the whole finding: every check 24SEC-1/-2/-3 installed asks about the FINAL
# COMPONENT or about the NAME, and this defect is one component up from all of them.
#
# WHAT THAT COSTS, MEASURED AT b6eaeecb THROUGH THE SHIPPED ENTRY POINTS with `<root>/blobs` replaced by
# a link to an out-of-root directory: Available==TRUE on both probes; VerifyArtefact==NIL over blobs
# whose bytes were never under the root — the LOAD-TIME act of docs/01 §2.3 certifying an artefact the
# appliance does not hold; and, with a digest the out-of-root file does not hash to, a fail-closed
# refusal that DISCLOSED that file's sha256 (`file hashes to sha256:48bd19df…`). A read primitive plus a
# content oracle, which is G-STOREk's own finding by a route G-STOREk cannot reach.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: `filepath.Join(s.root, "blobs")` is the idiom, an error-returning
# helper is the exception, and this site had the plain Join in every version of the file until 27a42293.
# The fix's whole surface here is one call and one error return — a merge resolution that took the older
# side, or a "simplify: blobPath cannot fail on the directory" tidy-up, produces exactly this.
#
# WHAT IT MUST NOT RED, and each is checked below rather than reasoned about: G-STOREp ARM 1 (manifestPath
# still asks), G-STOREp's two CONTROLS, G-STOREk (blobPath's containment is UNTOUCHED and still refuses a
# traversing digest — that is the point), G-STOREl/m, G-STOREn (both halves), G-STOREo, G-STOREh, G-STOREd.
set -eu

s="services/inference/ollama_store.go"
[ -f "${s}" ] || { echo "mutant gstorep-blobs-unasked: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function first, then the exact call. NOT on a whole-file count of
# `s.derivedDir(` — there are TWO call sites by construction and a whole-file predicate over an idiom
# with a second instance is how this unit's other mutant rotted one round ago (builder hole H-r29-4).
if [ "$(grep -cF 'func (s *OllamaStore) blobPath(digest string) (string, error) {' "${s}")" != "1" ]; then
    echo "mutant gstorep-blobs-unasked: blobPath is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	blobsDir, err := s.derivedDir("blobs")' "${s}")" != "1" ]; then
    echo "mutant gstorep-blobs-unasked: the blobs derivation is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) manifestPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("manifests")')" != "1" ]; then
    echo "mutant gstorep-blobs-unasked: the OTHER derivation — the one this mutant deliberately LEAVES" >&2
    echo "  ASKING — is not in manifestPath; ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The delimiter is `|`: the replacement carries a Go comment, so `#` would terminate the pattern at the
# first `//` (measured at g-br-a) and `{}` makes perl count braces (24SEC-3's acceptance).
perl -0pi -e 's|\Q	blobsDir, err := s.derivedDir("blobs")
	if err != nil {
		return "", err
	}
\E|\tblobsDir := filepath.Join(s.root, "blobs") // MUTANT gstorep-blobs-unasked: build the string, ask nothing\n|' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# derivedDir's doc comment survives whole, naming 24SEC-6 and the blobs derivation explicitly, on a
# function this route no longer calls. blobPath's own comment keeps arguing that returning the error
# "keeps ONE home for the derivation: every caller inherits it" — over a derivation that inherits
# nothing. The mutated tree argues against itself. Nothing below reads a comment.
grep -qF 'MUTANT gstorep-blobs-unasked' "${s}" || {
    echo "mutant gstorep-blobs-unasked: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func (s \*OllamaStore) blobPath(/,/^}/p' "${s}" | grep -c 's.derivedDir(')" != "0" ]; then
    echo "mutant gstorep-blobs-unasked: blobPath still ASKS about its derivation — the mutation did not" >&2
    echo "  land" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) blobPath(/,/^}/p' "${s}" | grep -c 'filepath.Join(s.root, "blobs")')" != "1" ]; then
    echo "mutant gstorep-blobs-unasked: the unasked derivation was not installed exactly once" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE OTHER DERIVATION STILL ASKS. Without this, a RED could be arm 1's.
if [ "$(sed -n '/^func (s \*OllamaStore) manifestPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("manifests")')" != "1" ]; then
    echo "mutant gstorep-blobs-unasked: over-applied — manifestPath's derivation was disturbed; this" >&2
    echo "  mutant un-asks ONE of the two and leaves the other armed" >&2
    exit 1
fi
# (b) derivedDir ITSELF stays, whole. A CALLER-side revert, exactly as its sibling.
if ! grep -qxF '	fi, err := os.Lstat(dir)' "${s}"; then
    echo "mutant gstorep-blobs-unasked: over-applied — derivedDir's Lstat was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	case !fi.IsDir():' "${s}"; then
    echo "mutant gstorep-blobs-unasked: over-applied — derivedDir's entry-kind refusal was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	case os.IsNotExist(err):' "${s}"; then
    echo "mutant gstorep-blobs-unasked: over-applied — derivedDir's ENOENT tolerance was disturbed," >&2
    echo "  which is the clause the unprovisioned-boot control depends on" >&2
    exit 1
fi
# (c) 24SEC-2's containment guard, which is G-STOREk's, at the SAME site and in the SAME expression as
#     the mutated line. It must survive: the finding is that a spotless derived NAME says nothing about
#     what the ancestor IS, and a mutant that removed the name check too would attribute its RED to
#     whichever property the gate reached first.
if ! grep -qF 'escapes the store'"'"'s blob directory' "${s}"; then
    echo "mutant gstorep-blobs-unasked: over-applied — blobPath's containment refusal (24SEC-2," >&2
    echo "  G-STOREk) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if !strings.HasPrefix(path, blobsDir+string(os.PathSeparator)) {' "${s}"; then
    echo "mutant gstorep-blobs-unasked: over-applied — the containment PREDICATE was disturbed" >&2
    exit 1
fi
if ! grep -qF 'func validateDigest(digest string) error {' "${s}"; then
    echo "mutant gstorep-blobs-unasked: over-applied — the shape rule (G-STOREl/G-STOREm) was disturbed" >&2
    exit 1
fi
# (d) 24SEC-3's two halves, on the very route this mutant relocates. Both are SATISFIED under it, and
#     that is the sentence the arm exists to prove.
if ! grep -qxF '	info, err := os.Lstat(path)' "${s}"; then
    echo "mutant gstorep-blobs-unasked: over-applied — statBlob's Lstat (24SEC-3, G-STOREn arm 1) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}"; then
    echo "mutant gstorep-blobs-unasked: over-applied — verifyBlob's no-follow open (24SEC-3, G-STOREn" >&2
    echo "  arm 2) was disturbed" >&2
    exit 1
fi
# (e) NewOllamaStore still makes NO filesystem call — the second control's precondition.
if ! grep -qxF '	return &OllamaStore{root: root}, nil' "${s}"; then
    echo "mutant gstorep-blobs-unasked: over-applied — NewOllamaStore was disturbed; this mutant changes" >&2
    echo "  ONE call site and nothing about construction" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstorep-blobs-unasked: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: four lines out (the call and its error return), one in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "4" ] || [ "${added}" != "1" ]; then
    echo "mutant gstorep-blobs-unasked: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation replaces exactly the blobs derivation:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstorep-blobs-unasked: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstorep-blobs-unasked applied: the blobs derivation is a string again"
