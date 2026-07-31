#!/usr/bin/env sh
# MUTANT for G-STOREp, ARM 1 (24SEC-7) — THE MANIFESTS DERIVATION GOES BACK TO BUILDING A STRING.
# OPEN-FINDINGS 24SEC-7 (MED, prover pass 60), gates/STORE/CONTRACT.md.
#
# G-STOREp gates ONE property over TWO derivations, and the two are separately perturbable — a fix that
# taught `blobPath` to ask and left `manifestPath` re-deriving the name is not a hypothetical, it is the
# exact history of this file (24SEC-3 closed the blob route; 24SEC-5 was the manifest route arriving one
# round later; 24SEC-7 is 24SEC-6 arriving one derivation over). N derivations of one property need N
# mutants or the reviewer cannot tell which arm has teeth. This one perturbs the MANIFESTS derivation;
# gstorep-the-blob-derivation-skips-the-question.sh perturbs the other; and neither of them reaches the
# three remaining arms, which is why there are five.
#
# THE DEFECT: `s.derivedDir("manifests")` becomes `filepath.Join(s.root, "manifests")` — the line as it
# stood at feec8d67, verbatim. Nothing else about the derivation changes and nothing else needs to:
# validateTag's traversal refusal (24SEC-1), the Clean+HasPrefix containment beneath it (24SEC-1),
# parseTag's defaults and ReadWholeNoFollow's O_NOFOLLOW (24SEC-5) all survive intact and all stay
# SATISFIED — that is the finding. `O_NOFOLLOW` binds the FINAL COMPONENT; every directory above it is
# re-resolved by the kernel at each open(2), so a symlink at the appliance's OWN derivation relocates
# the whole route with ordinary regular files and directories throughout.
#
# WHAT THAT COSTS, MEASURED AT b6eaeecb THROUGH THE SHIPPED ENTRY POINTS with `<root>/manifests`
# replaced by a link to an out-of-root directory: Available==TRUE, Resolve returning the out-of-root
# file's own sha256 as this artefact's IDENTITY with err==nil, Open() handing back 470 bytes
# byte-identical to the out-of-root manifest through the seam router.NewVerifying is wired with, and
# VerifyArtefact==NIL against its pin. Beside it, three operator-visible oracles: the EXACT-SIZE oracle
# (3000017 bytes named in a refusal), the FIRST-BYTE oracle (json's "invalid character 'O'") and the
# EXISTENCE oracle. The manifest is the Merkle root docs/01 §2.3 hangs the whole identity chain from,
# so this is an out-of-root IDENTITY read, not merely a content one.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is a REVERT to the line every version of this file carried until
# 27a42293, and `filepath.Join(s.root, "manifests", …)` is what an engineer writes without thinking. The
# fix's whole surface at this site is that one call — there is no guard to delete, no branch to invert,
# nothing that looks like a security check in a diff. A merge resolution that took the older side would
# produce exactly this, silently, and every other check in the file would still pass.
#
# WHAT IT MUST NOT RED, and each is checked below rather than reasoned about: G-STOREp ARM 2 (blobPath
# still asks — that is the point of having two mutants), G-STOREp's two CONTROLS (the operator's symlink
# at or above the root is untouched, and construction still makes no filesystem call), G-STOREi (24SEC-1's
# two guards), G-STOREo (the no-follow manifest read), G-STOREn (both halves), G-STOREk/l/m.
set -eu

s="services/inference/ollama_store.go"
[ -f "${s}" ] || { echo "mutant gstorep-manifests-unasked: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function first, then the exact call. NOT on a whole-file count of
# `s.derivedDir(` — there are TWO call sites by construction (that is 24SEC-6+24SEC-7 read together) and
# a whole-file predicate over an idiom with a second instance is precisely how this unit's other mutant
# rotted one round ago (builder hole H-r29-4).
if [ "$(grep -cF 'func (s *OllamaStore) manifestPath(tag string) (string, error) {' "${s}")" != "1" ]; then
    echo "mutant gstorep-manifests-unasked: manifestPath is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	manifestsDir, err := s.derivedDir("manifests")' "${s}")" != "1" ]; then
    echo "mutant gstorep-manifests-unasked: the manifests derivation is not where this mutant expects" >&2
    echo "  it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) blobPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("blobs")')" != "1" ]; then
    echo "mutant gstorep-manifests-unasked: the OTHER derivation — the one this mutant deliberately" >&2
    echo "  LEAVES ASKING — is not in blobPath; ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The delimiter is `|`: the replacement carries a Go comment, so `#` would terminate the pattern at the
# first `//` (measured at g-br-a) and `{}` makes perl count braces (24SEC-3's acceptance).
perl -0pi -e 's|\Q	manifestsDir, err := s.derivedDir("manifests")
	if err != nil {
		return "", err
	}
\E|\tmanifestsDir := filepath.Join(s.root, "manifests") // MUTANT gstorep-manifests-unasked: build the string, ask nothing\n|' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# derivedDir's doc comment is the longest in the file and states this property in full, naming 24SEC-7 and
# the manifests derivation by name — EVERY WORD OF IT SURVIVES, on a function this route no longer calls.
# manifestPath's own comment keeps arguing about containment over a route that is no longer contained.
# The mutated tree argues against itself, at length, in the function it is wrong in. Nothing below reads
# a comment.
grep -qF 'MUTANT gstorep-manifests-unasked' "${s}" || {
    echo "mutant gstorep-manifests-unasked: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func (s \*OllamaStore) manifestPath(/,/^}/p' "${s}" | grep -c 's.derivedDir(')" != "0" ]; then
    echo "mutant gstorep-manifests-unasked: manifestPath still ASKS about its derivation — the mutation" >&2
    echo "  did not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) manifestPath(/,/^}/p' "${s}" | grep -c 'filepath.Join(s.root, "manifests")')" != "1" ]; then
    echo "mutant gstorep-manifests-unasked: the unasked derivation was not installed exactly once" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE OTHER DERIVATION STILL ASKS. Without this, a RED could be arm 2's and this mutant would be a
#     statement about the store rather than about the manifests route.
if [ "$(sed -n '/^func (s \*OllamaStore) blobPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("blobs")')" != "1" ]; then
    echo "mutant gstorep-manifests-unasked: over-applied — blobPath's derivation was disturbed; this" >&2
    echo "  mutant un-asks ONE of the two and leaves the other armed" >&2
    exit 1
fi
# (b) derivedDir ITSELF stays, whole. This is a CALLER-side revert: gutting the answer would red both
#     arms plus every control and would certify nothing about which caller asks.
if ! grep -qxF '	fi, err := os.Lstat(dir)' "${s}"; then
    echo "mutant gstorep-manifests-unasked: over-applied — derivedDir's Lstat was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	case !fi.IsDir():' "${s}"; then
    echo "mutant gstorep-manifests-unasked: over-applied — derivedDir's entry-kind refusal was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	case os.IsNotExist(err):' "${s}"; then
    echo "mutant gstorep-manifests-unasked: over-applied — derivedDir's ENOENT tolerance was disturbed," >&2
    echo "  which is the clause the unprovisioned-boot control depends on" >&2
    exit 1
fi
# (c) 24SEC-1's two guards, which are G-STOREi's, at the SAME site. The finding is that containment of
#     the NAME says nothing about what the ANCESTOR is; a mutant that also removed the name checks would
#     be perturbing two properties and attributing the RED to whichever it reached first.
if ! grep -qxF '	if err := validateTag(tag); err != nil {' "${s}"; then
    echo "mutant gstorep-manifests-unasked: over-applied — validateTag (24SEC-1, G-STOREi) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'manifest path %q escapes store root %q' "${s}"; then
    echo "mutant gstorep-manifests-unasked: over-applied — manifestPath's containment refusal (24SEC-1," >&2
    echo "  G-STOREi) was disturbed" >&2
    exit 1
fi
# (d) 24SEC-5's and 24SEC-3's sites, one route over each.
if ! grep -qxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}"; then
    echo "mutant gstorep-manifests-unasked: over-applied — the no-follow manifest read (24SEC-5," >&2
    echo "  G-STOREo) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}"; then
    echo "mutant gstorep-manifests-unasked: over-applied — verifyBlob's no-follow open (24SEC-3," >&2
    echo "  G-STOREn) was disturbed" >&2
    exit 1
fi
# (e) NewOllamaStore still makes NO filesystem call — the second control's precondition.
if ! grep -qxF '	return &OllamaStore{root: root}, nil' "${s}"; then
    echo "mutant gstorep-manifests-unasked: over-applied — NewOllamaStore was disturbed; this mutant" >&2
    echo "  changes ONE call site and nothing about construction" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstorep-manifests-unasked: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: four lines out (the call and its error return), one in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "4" ] || [ "${added}" != "1" ]; then
    echo "mutant gstorep-manifests-unasked: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation replaces exactly the manifests derivation:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstorep-manifests-unasked: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstorep-manifests-unasked applied: the manifests derivation is a string again"
