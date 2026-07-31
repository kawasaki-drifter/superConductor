#!/usr/bin/env sh
# MUTANT for G-STOREp, THE SWAP ARM — CHECK-THEN-USE OVER A NAME.
# OPEN-FINDINGS 24SEC-6 + 24SEC-7, gates/STORE/CONTRACT.md, G-STOREp's header
# ("THIS TEST EXISTS FOR ONE FIX AND NO OTHER").
#
# THE ARM THIS CERTIFIES IS THE ONE NEITHER SIBLING MUTANT REACHES, and that is the whole reason it
# exists. gstorep-the-{manifest,blob}-derivation-skips-the-question.sh both delete the question outright,
# and both of them red the STATIC arms. This one keeps the question, keeps its exact wording, keeps its
# exact refusals — and asks it ONCE, at construction, then re-derives the STRING at every use. Under it
# the two static arms are GREEN (they plant the link BEFORE the store is constructed, so construction
# refuses and gstorepConstructionRefusalIsAVerdict records that as a verdict) and both controls are
# GREEN. Only TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse dies. Without this mutant that arm
# is certified by nothing and the reviewer cannot tell whether the gate observes the property or only
# its two easiest symptoms.
#
# THE DEFECT: `derivedDir` becomes a bare `filepath.Join`, and its body — byte-identical, refusals and
# all — moves to `derivedDirOnce`, called twice from NewOllamaStore. The standing law is *check-then-use
# must be the same OBJECT, not the same NAME* (docs/04; gates/L1.2's history; 24STAGE-P6 and 24STAGE-P9
# one unit over, where a directory swap landing in exactly this window destroyed an operator artefact
# 5/5 runs). A store that validated `<root>/blobs` at construction and then rebuilds the string on every
# call has MOVED the window, not closed it: nothing is held, so a `mv` plus an `ln -s` between two calls
# on the same live object is simply obeyed from the next call onward.
#
# WHAT THAT COSTS, and it is measured by the arm itself rather than asserted here: the SAME store object
# that had already answered `Available`+`VerifyArtefact` correctly over its own blobs discloses the
# sha256 of a file outside the root one call later; and on the manifests derivation `Resolve` returns a
# SUBSTITUTED IDENTITY — the Merkle root docs/01 §2.3 hangs the whole chain from, and the thing the
# loadout pin is checked against.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, AND IT IS THE LIKELIEST REGRESSION THIS FIX HAS: it is placement
# three of the three H-r27-3 put to the reviewer, it is strictly cheaper than what shipped (two Lstats
# per process instead of two per routing decision, over an artefact that may name hundreds of shards),
# and it is what an engineer who reads "pin the directory" and does not want an error return on every
# derivation actually writes. It passes every test in this package except one, it looks like an
# optimisation in a diff, and derivedDir's own doc comment — "ASKED AT EVERY USE, NOT PINNED AT
# CONSTRUCTION … validating once then re-deriving the STRING is check-then-use over a NAME, which is the
# window rather than the fix" — survives the mutation verbatim, on the function that no longer does it.
#
# WHAT IT MUST NOT RED, and each is checked below rather than reasoned about: G-STOREp's two STATIC arms
# (they are satisfied by a construction refusal, and the both-halves control in each is driven to
# completion FIRST so "refuses everything" cannot pass by skipping), G-STOREp's OPERATOR-SYMLINK control
# (Lstat does not follow a link that is not the final component, so a symlinked root still resolves),
# G-STOREp's UNPROVISIONED-BOOT control (the ENOENT tolerance moves with the body and still tolerates),
# and every other gate in gates/STORE, gates/bounded-read and gates/loadverify.
set -eu

s="services/inference/ollama_store.go"
[ -f "${s}" ] || { echo "mutant gstorep-checked-once: ${s} missing" >&2; exit 1; }

# Anchored on the two SITES this mutation rewrites: the constructor's return, and derivedDir's first
# line. Both are exact-line anchors inside a named function, never a whole-file count.
if [ "$(grep -cxF '	return &OllamaStore{root: root}, nil' "${s}")" != "1" ]; then
    echo "mutant gstorep-checked-once: NewOllamaStore's return is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'func (s *OllamaStore) derivedDir(name string) (string, error) {' "${s}")" != "1" ]; then
    echo "mutant gstorep-checked-once: derivedDir is not where this mutant expects it — ROTTED against" >&2
    echo "  the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	dir := filepath.Join(s.root, name)' "${s}")" != "1" ]; then
    echo "mutant gstorep-checked-once: derivedDir's join is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
# The question this mutant MOVES rather than deletes must be there to move.
if ! grep -qxF '	case !fi.IsDir():' "${s}"; then
    echo "mutant gstorep-checked-once: the entry-kind refusal this mutant relocates INTACT is not there" >&2
    echo "  — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# (1) The constructor asks, once, for both derivations.
perl -0pi -e 's|\Q	return &OllamaStore{root: root}, nil
\E|\ts := &OllamaStore{root: root}\n\t// MUTANT gstorep-checked-once: ask the entry-kind question ONCE, here, and let every derivation\n\t// below re-build the STRING. Cheaper, and check-then-use over a NAME.\n\tfor _, name := range []string{"blobs", "manifests"} {\n\t\tif _, err := s.derivedDirOnce(name); err != nil {\n\t\t\treturn nil, err\n\t\t}\n\t}\n\treturn s, nil\n|' "${s}"

# (2) derivedDir becomes the string; its body — every refusal, byte-identical — becomes derivedDirOnce.
perl -0pi -e 's|\Qfunc (s *OllamaStore) derivedDir(name string) (string, error) {
	dir := filepath.Join(s.root, name)
\E|func (s *OllamaStore) derivedDir(name string) (string, error) {\n\treturn filepath.Join(s.root, name), nil\n}\n\n// derivedDirOnce is derivedDir'"'"'s body verbatim, now reached only from NewOllamaStore.\nfunc (s *OllamaStore) derivedDirOnce(name string) (string, error) {\n\tdir := filepath.Join(s.root, name)\n|' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# derivedDir's doc comment is the longest in this file and its fourth paragraph is titled "ASKED AT EVERY
# USE, NOT PINNED AT CONSTRUCTION". Every word of it survives, attached to a function that now returns a
# string and asks nothing, above a second function that asks and is called twice per process. The mutated
# tree states the property it violates, at length, immediately above the violation. Nothing below reads a
# comment.
grep -qF 'MUTANT gstorep-checked-once' "${s}" || {
    echo "mutant gstorep-checked-once: marker absent" >&2; exit 1; }
# The USE-side function must now be a pure join: no Lstat, no refusal, no question of any kind.
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDir(/,/^}/p' "${s}" | grep -c 'os.Lstat(')" != "0" ]; then
    echo "mutant gstorep-checked-once: derivedDir still asks the kernel at the moment of use — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDir(/,/^}/p' "${s}" | grep -c 'return filepath.Join(s.root, name), nil')" != "1" ]; then
    echo "mutant gstorep-checked-once: the use-side derivation was not reduced to a join exactly once" >&2
    exit 1
fi
# The CONSTRUCTION-side function must exist and must carry the question, intact.
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDirOnce(/,/^}/p' "${s}" | grep -c 'os.Lstat(')" != "1" ]; then
    echo "mutant gstorep-checked-once: derivedDirOnce does not hold the relocated Lstat — this mutant" >&2
    echo "  MOVES the question rather than deleting it, and a deletion would certify the wrong arm" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDirOnce(/,/^}/p' "${s}" | grep -c 'case !fi.IsDir():')" != "1" ]; then
    echo "mutant gstorep-checked-once: derivedDirOnce does not hold the entry-kind refusal" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDirOnce(/,/^}/p' "${s}" | grep -c 'case os.IsNotExist(err):')" != "1" ]; then
    echo "mutant gstorep-checked-once: derivedDirOnce does not hold the ENOENT tolerance — without it" >&2
    echo "  this mutant would red the unprovisioned-boot control too, and attribute to two arms" >&2
    exit 1
fi
# ...and it must actually be REACHED, from the constructor, for both derivations.
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c 's.derivedDirOnce(name)')" != "1" ]; then
    echo "mutant gstorep-checked-once: NewOllamaStore does not call the relocated question — the mutated" >&2
    echo "  store would not check at all, which is a DIFFERENT defect and certifies the static arms" >&2
    exit 1
fi
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c '"blobs", "manifests"')" != "1" ]; then
    echo "mutant gstorep-checked-once: NewOllamaStore does not ask about BOTH derivations" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) BOTH CALL SITES STILL GO THROUGH derivedDir. If either had been un-plumbed instead, this mutant
#     would be one of its two siblings and would red the static arms.
if [ "$(sed -n '/^func (s \*OllamaStore) blobPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("blobs")')" != "1" ]; then
    echo "mutant gstorep-checked-once: over-applied — blobPath no longer derives through derivedDir" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) manifestPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("manifests")')" != "1" ]; then
    echo "mutant gstorep-checked-once: over-applied — manifestPath no longer derives through derivedDir" >&2
    exit 1
fi
# (b) The refusal WORDING is untouched, so a red cannot be attributed to a message change.
if ! grep -qF 'is not an ordinary directory (it is %s)' "${s}"; then
    echo "mutant gstorep-checked-once: over-applied — the entry-kind refusal's wording was disturbed" >&2
    exit 1
fi
# (c) Every other unit's site on both routes.
if ! grep -qxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}"; then
    echo "mutant gstorep-checked-once: over-applied — the no-follow manifest read (24SEC-5) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	info, err := os.Lstat(path)' "${s}"; then
    echo "mutant gstorep-checked-once: over-applied — statBlob's Lstat (24SEC-3) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}"; then
    echo "mutant gstorep-checked-once: over-applied — verifyBlob's no-follow open (24SEC-3) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'escapes the store'"'"'s blob directory' "${s}"; then
    echo "mutant gstorep-checked-once: over-applied — blobPath's containment refusal (G-STOREk) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qF 'manifest path %q escapes store root %q' "${s}"; then
    echo "mutant gstorep-checked-once: over-applied — manifestPath's containment refusal (G-STOREi) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstorep-checked-once: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out at each site, and the relocation in. Not a one-liner, because the defect
# is not a one-liner: moving a check is what check-then-use looks like in a real diff.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "13" ]; then
    echo "mutant gstorep-checked-once: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation relocates the question to construction and leaves everything else alone:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstorep-checked-once: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstorep-checked-once applied: the question is asked at construction and the name re-derived at every use"
