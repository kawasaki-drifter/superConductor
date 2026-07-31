#!/usr/bin/env sh
# MUTANT for G-STOREp, THE UNPROVISIONED-BOOT CONTROL — PLACEMENT TWO, RESOLVE-AND-PIN AT CONSTRUCTION.
# gates/STORE/CONTRACT.md (the PLACEMENT call), builder hole H-r27-3, G-STOREp's header
# ("THE GATE IS NOT SHAPE-INDEPENDENT BETWEEN THOSE THREE PLACEMENTS AND THIS FILE SAYS SO PLAINLY").
#
# THE SECOND OF THE TWO CONTROL MUTANTS, and the only one that reaches this clause. H-r27-3 put THREE
# placements to the reviewer — refuse at every use, resolve-and-pin at CONSTRUCTION, pin at FIRST USE —
# and the reviewer chose the first, with the reason recorded: both production sites call
# `NewOllamaStore("")` at BOOT on a possibly-unprovisioned box (cmd/scd/verbs_prod.go:44,
# compute_prod.go) and `log.Fatalf` on an error, which under launchd KeepAlive is a crash loop and not a
# degraded appliance. TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned is
# where that decision was made OBSERVABLE. Without this mutant it is observable and certified by
# nothing: every defect arm in the file is GREEN under placement two (the arms plant their link before
# the store is constructed, so the construction refusal is a verdict), so a later round could adopt it
# and no mutant would say a word.
#
# THE DEFECT: `NewOllamaStore` resolves and pins both appliance-derived directories, refusing anything
# that is not a real directory RIGHT NOW; `derivedDir` hands back the pin. The entry-kind question is
# still asked, with the same Lstat, about the same two names — this mutant does not weaken the finding's
# fix at all, it MOVES it — and it is strictly stronger than what shipped against the swap arm, because
# a resolved pin does not follow a link planted later. The one thing it cannot do is pin something that
# does not exist yet.
#
# WHAT IT COSTS: a box whose store has never been provisioned does not come up. `NewOllamaStore("")`
# returns "cannot establish what the store's blobs directory is: no such file or directory", both
# cmd/scd sites `log.Fatalf`, launchd restarts, and the appliance crash-loops until somebody
# provisions a directory the appliance itself was going to populate — and `/v1/provision/ingest` is
# exactly the flow that creates these directories AFTER superd is already running. It is strictly worse
# than 24SEC-6/-7 being open.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is one of the three placements the row itself named, it is what
# `pinnedDirOpenFlags` one unit over does, it is cheaper than what shipped (two syscalls per process
# rather than two per routing decision over an artefact that may name hundreds of shards), it is
# STRONGER on the swap arm, and it removes an error return from a hot path. Everything about it reads
# better in review except the one thing only this control can see. Measured in a clone before the gate
# was written (REVIEW-24SEC-6-24SEC-7-gate.md §3, shape 4): it died at this arm and at no other.
#
# WHAT IT MUST NOT RED, and each is checked below rather than reasoned about: G-STOREp's two DEFECT arms
# (their defect store is constructed AFTER the link is planted, so construction refuses and
# gstorepConstructionRefusalIsAVerdict records a verdict — and the BOTH-HALVES control in each of them
# has already been driven to completion by then, which is what stops "refuses everything" passing by
# skipping), G-STOREp's SWAP arm (the pin is RESOLVED, so after one `mv` the pinned path is simply gone
# and nothing outside the root is read), G-STOREp's OPERATOR-SYMLINK control (Lstat does not follow a
# link that is not the final component, and EvalSymlinks resolves the operator's root happily), and
# every other gate in gates/STORE, gates/bounded-read and gates/loadverify.
set -eu

s="services/inference/ollama_store.go"
[ -f "${s}" ] || { echo "mutant gstorep-pinned-at-construction: ${s} missing" >&2; exit 1; }

# Anchored on the three SITES this mutation rewrites: the struct, the constructor's return, and
# derivedDir. Exact-line anchors, never a whole-file count of an idiom.
if [ "$(grep -cxF '	root string // ~/.ollama/models, or an override (tests, non-default OLLAMA_MODELS)' "${s}")" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: OllamaStore's root field is not where this mutant" >&2
    echo "  expects it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	return &OllamaStore{root: root}, nil' "${s}")" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: NewOllamaStore's return is not where this mutant" >&2
    echo "  expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'func (s *OllamaStore) derivedDir(name string) (string, error) {' "${s}")" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: derivedDir is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if ! grep -qxF '	case !fi.IsDir():' "${s}"; then
    echo "mutant gstorep-pinned-at-construction: the entry-kind refusal this mutant RELOCATES is not" >&2
    echo "  there — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# (1) The struct carries the pin.
perl -0pi -e 's|\Q	root string // ~/.ollama/models, or an override (tests, non-default OLLAMA_MODELS)
\E|\troot string // ~/.ollama/models, or an override (tests, non-default OLLAMA_MODELS)\n\tpinned map[string]string // MUTANT gstorep-pinned-at-construction: the appliance'"'"'s own derivations, resolved once\n|' "${s}"

# (2) Construction resolves and pins both derivations, refusing anything that is not a real directory.
perl -0pi -e 's|\Q	return &OllamaStore{root: root}, nil
\E|\t// MUTANT gstorep-pinned-at-construction: placement two — resolve the appliance'"'"'s own derivations\n\t// ONCE, here, and refuse anything that is not a real directory.\n\tpinned := map[string]string{}\n\tfor _, name := range []string{"blobs", "manifests"} {\n\t\tdir := filepath.Join(root, name)\n\t\tfi, lerr := os.Lstat(dir)\n\t\tif lerr != nil {\n\t\t\treturn nil, fmt.Errorf("inference: cannot establish what the store'"'"'s %s directory is: %w", name, lerr)\n\t\t}\n\t\tif !fi.IsDir() {\n\t\t\treturn nil, fmt.Errorf("inference: the store'"'"'s %s directory is not an ordinary directory (it is %s)", name, fi.Mode().Type())\n\t\t}\n\t\tresolved, rerr := filepath.EvalSymlinks(dir)\n\t\tif rerr != nil {\n\t\t\treturn nil, fmt.Errorf("inference: cannot resolve the store'"'"'s %s directory: %w", name, rerr)\n\t\t}\n\t\tpinned[name] = resolved\n\t}\n\treturn \&OllamaStore{root: root, pinned: pinned}, nil\n|' "${s}"

# (3) The use side hands back the pin. The doc comment above it is left untouched, in full.
perl -0pi -e 's|\Qfunc (s *OllamaStore) derivedDir(name string) (string, error) {\E.*?\n\}\n|func (s *OllamaStore) derivedDir(name string) (string, error) {\n\treturn s.pinned[name], nil // MUTANT gstorep-pinned-at-construction: the answer was taken at construction\n}\n|s' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# derivedDir's doc comment survives ENTIRE, including the paragraph titled "ASKED AT EVERY USE, NOT
# PINNED AT CONSTRUCTION" and the sentence naming cmd/scd's two boot sites and launchd KeepAlive by
# name. It sits directly above a one-line function that returns a pin taken at construction. The
# mutated tree explains, in detail, why it must not do the thing it does. Nothing below reads a comment.
grep -qF 'MUTANT gstorep-pinned-at-construction' "${s}" || {
    echo "mutant gstorep-pinned-at-construction: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDir(/,/^}/p' "${s}" | grep -c 'os.Lstat(')" != "0" ]; then
    echo "mutant gstorep-pinned-at-construction: derivedDir still asks at the moment of use — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDir(/,/^}/p' "${s}" | grep -c 'return s.pinned\[name\], nil')" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: the use side does not hand back the pin" >&2
    exit 1
fi
# The question must be RELOCATED, not deleted: the constructor must ask it, about both names, and refuse.
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c 'os.Lstat(dir)')" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: NewOllamaStore does not ask the entry-kind question —" >&2
    echo "  this mutant MOVES it. A deletion would red the defect arms and certify the wrong clause" >&2
    exit 1
fi
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c '!fi.IsDir()')" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: NewOllamaStore does not refuse a non-directory" >&2
    exit 1
fi
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c '"blobs", "manifests"')" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: NewOllamaStore does not pin BOTH derivations" >&2
    exit 1
fi
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c 'filepath.EvalSymlinks(dir)')" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: the pin is not RESOLVED. An unresolved pin is a string," >&2
    echo "  and it would red the swap arm as well — this mutant must reach ONE clause" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) BOTH CALL SITES STILL DERIVE THROUGH derivedDir, so this is a PLACEMENT change and not one of the
#     two un-plumbing mutants.
if [ "$(sed -n '/^func (s \*OllamaStore) blobPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("blobs")')" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: over-applied — blobPath's derivation was disturbed" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) manifestPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("manifests")')" != "1" ]; then
    echo "mutant gstorep-pinned-at-construction: over-applied — manifestPath's derivation was disturbed" >&2
    exit 1
fi
# (b) The rest of both routes is untouched: 24SEC-1, 24SEC-2, 24SEC-3, 24SEC-5.
if ! grep -qxF '	if err := validateTag(tag); err != nil {' "${s}"; then
    echo "mutant gstorep-pinned-at-construction: over-applied — validateTag (24SEC-1) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'escapes the store'"'"'s blob directory' "${s}"; then
    echo "mutant gstorep-pinned-at-construction: over-applied — blobPath's containment refusal" >&2
    echo "  (24SEC-2, G-STOREk) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	info, err := os.Lstat(path)' "${s}"; then
    echo "mutant gstorep-pinned-at-construction: over-applied — statBlob's Lstat (24SEC-3) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}"; then
    echo "mutant gstorep-pinned-at-construction: over-applied — verifyBlob's no-follow open (24SEC-3)" >&2
    echo "  was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}"; then
    echo "mutant gstorep-pinned-at-construction: over-applied — the no-follow manifest read (24SEC-5)" >&2
    echo "  was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstorep-pinned-at-construction: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: the whole of derivedDir's body out plus the constructor's return, the pin in, one
# file. A placement change is not a one-liner in any diff, and pretending otherwise would be the theatre.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "12" ] || [ "${added}" != "21" ]; then
    echo "mutant gstorep-pinned-at-construction: the diff against HEAD is -${removed}/+${added} lines;" >&2
    echo "  the intended mutation moves the question to construction and pins the result:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstorep-pinned-at-construction: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstorep-pinned-at-construction applied: the derived directories are resolved and pinned at construction"
