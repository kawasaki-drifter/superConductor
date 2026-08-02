#!/usr/bin/env sh
# MUTANT for G-STOREp, THE UNPROVISIONED-BOOT CONTROL, CLAUSE 1 — CONSTRUCTION REFUSES AN UNPROVISIONED
# BOX. gates/STORE/CONTRACT.md (the PLACEMENT call), builder hole H-r27-3, G-STOREp's header ("THE GATE
# IS NOT SHAPE-INDEPENDENT BETWEEN THOSE THREE PLACEMENTS AND THIS FILE SAYS SO PLAINLY").
#
# WHY A CONTROL GETS A MUTANT AT ALL. G-STOREp has five arms; three observe the finding and two
# constrain the FIX, and the two that constrain the fix are exactly the clauses no defect-arm mutant
# reaches — measured this pass, arm by arm, not assumed. A green control certified by nothing is a
# control a later round can adopt its way past without a single mutant objecting, and this one guards
# the appliance's ability to BOOT.
#
# THE ARM HAS TWO SEPARATELY PERTURBABLE CLAUSES AND THEREFORE TWO MUTANTS (REVIEW-24SEC-3-accept:
# *N clauses need N mutants*; REVIEW-r26: *add one when a mutation exists that spares the others*).
# Clause 1 is CONSTRUCTION: NewOllamaStore must succeed on a root that does not exist yet. Clause 2 is
# the SAME OBJECT afterwards: it must serve once the box is provisioned. This mutant kills clause 1 and
# leaves clause 2 untouched and passing; gstorep-the-unprovisioned-answer-is-cached-at-construction.sh
# does the exact reverse. Neither reaches the other, measured.
#
# THE DEFECT: NewOllamaStore refuses to build a store whose appliance-derived children are not there.
# `derivedDir` is BYTE-IDENTICAL under this mutation — every refusal it makes, its ENOENT tolerance, its
# entry-kind question, all untouched — so this mutant says nothing about the finding and everything
# about WHERE the question may be asked from.
#
# WHAT IT COSTS: cmd/scd/verbs_prod.go:44 and compute_prod.go both call NewOllamaStore("") at BOOT and
# log.Fatalf on an error. Under launchd KeepAlive that is a crash loop, not a degraded appliance — and
# the box crash-loops until somebody provisions directories the appliance itself was going to populate,
# because /v1/provision/ingest is exactly the flow that creates them AFTER superd is already running.
# A red here says the appliance will not come up, which is strictly worse than 24SEC-6/-7 being open.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: "validate your inputs in the constructor" is the most ordinary
# review comment in the language, the check is six lines, it fails FAST and LOUD instead of lazily, and
# it makes every defect arm in this file greener rather than redder (a store that refuses to exist
# answers no question about a replaced directory). It is also the first thing an engineer writes on the
# way to placement two — H-r27-3's resolve-and-pin-at-CONSTRUCTION — which is why this mutant is the
# cheap half of that placement rather than the whole of it: SEE THE NOTE BELOW.
#
# A FULL PLACEMENT-TWO MUTANT WAS BUILT FIRST, MEASURED, AND DISCARDED — recorded here because the
# measurement is the reason this file has the shape it has (REVIEW-24SEC-6-24SEC-7-accept.md §7). It
# pinned `filepath.EvalSymlinks(<root>/<name>)` at construction. On macOS t.TempDir() sits under
# /var → /private/var, so the RESOLVED pin no longer has filepath.Clean(s.root) as a prefix and
# manifestPath's own containment check (24SEC-1) then refused a completely ordinary store:
#   inference: refusing tag "olmo3": manifest path "/private/var/.../models/manifests/..." escapes
#   store root "/var/.../models"
# It red ALL FIVE arms through the both-halves control — the same brick reviewer shape 3 died of — so
# its RED attributed to nothing. Placement two, implemented faithfully, is not a single-clause
# perturbation: resolved it breaks containment, unresolved it degenerates into the check-then-use shape
# gstorep-the-question-is-asked-once-at-construction.sh already certifies.
#
# WHAT IT MUST NOT RED, and each is checked below rather than reasoned about: G-STOREp's two DEFECT arms
# (their defect store's derived child EXISTS — it is a symlink, and Lstat succeeds on one — so
# construction proceeds and derivedDir refuses at USE exactly as it does at HEAD), G-STOREp's SWAP arm,
# G-STOREp's OPERATOR-SYMLINK control, clause 2 of this very arm, and every other gate in gates/STORE,
# gates/bounded-read and gates/loadverify.
set -eu

s="services/inference/ollama_store.go"
[ -f "${s}" ] || { echo "mutant gstorep-construction-demands-provisioning: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the constructor's exact return line.
if [ "$(grep -cxF '	return &OllamaStore{root: root}, nil' "${s}")" != "1" ]; then
    echo "mutant gstorep-construction-demands-provisioning: NewOllamaStore's return is not where this" >&2
    echo "  mutant expects it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
# The thing this mutant deliberately LEAVES ALONE has to be there to be left alone.
if ! grep -qxF '	case os.IsNotExist(err):' "${s}"; then
    echo "mutant gstorep-construction-demands-provisioning: derivedDir's ENOENT tolerance — which this" >&2
    echo "  mutant leaves BYTE-IDENTICAL — is not there; ROTTED against the source; re-author it" >&2
    exit 1
fi

# The delimiter is `|`: the replacement carries a Go comment (`#` would terminate the pattern at the
# first `//`) and braces (`{}` would make perl count them).
perl -0pi -e 's|\Q	return &OllamaStore{root: root}, nil
\E|\t// MUTANT gstorep-construction-demands-provisioning: fail FAST — a store whose appliance-derived\n\t// children are not on disk yet is not a store.\n\tfor _, name := range []string{"blobs", "manifests"} {\n\t\tif _, lerr := os.Lstat(filepath.Join(root, name)); lerr != nil {\n\t\t\treturn nil, fmt.Errorf("inference: the store'"'"'s %s directory is not there: %w", name, lerr)\n\t\t}\n\t}\n\treturn \&OllamaStore{root: root}, nil\n|' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# NewOllamaStore's own doc comment says "It never creates the directory — it reads an already-populated
# store the operator provisioned; an absent store surfaces as Available==false, not a fabricated blob."
# It survives verbatim, immediately above six lines that turn an absent store into a CONSTRUCTION ERROR
# instead. derivedDir's "ABSENCE IS TOLERATED" paragraph survives too, on a function that is still
# correct and can no longer be reached on an unprovisioned box. Nothing below reads a comment.
grep -qF 'MUTANT gstorep-construction-demands-provisioning' "${s}" || {
    echo "mutant gstorep-construction-demands-provisioning: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c 'os.Lstat(filepath.Join(root, name))')" != "1" ]; then
    echo "mutant gstorep-construction-demands-provisioning: construction does not ask the filesystem" >&2
    echo "  anything — the mutation did not land" >&2
    exit 1
fi
# ⚠️ RE-AUTHORED r59 (rot repair). This counted `return nil, fmt.Errorf` and expected 2 — the home-dir
# refusal plus this mutant's. The home-dir refusal was later extracted into `ResolveStoreRoot`, so the
# constructor's own line became `return nil, err` and the count went to 1 for a reason that has nothing to
# do with this mutation. ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION. It now counts
# REFUSALS — which is the property it was always asking about — rather than one spelling of one refusal.
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c 'return nil,')" != "2" ]; then
    echo "mutant gstorep-construction-demands-provisioning: construction does not REFUSE on the answer" >&2
    echo "  (expected the root-resolution refusal plus this mutant's); the mutation did not land" >&2
    exit 1
fi
# AND THE SECOND REFUSAL IS THIS MUTANT'S, not a third one the constructor grew. Counting alone would be
# satisfied by any new refusal appearing beside an unapplied mutation.
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c "inference: the store's %s directory is not there")" != "1" ]; then
    echo "mutant gstorep-construction-demands-provisioning: the second refusal in the constructor is not" >&2
    echo "  this mutant's — the mutation did not land where the count says it did" >&2
    exit 1
fi
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c '"blobs", "manifests"')" != "1" ]; then
    echo "mutant gstorep-construction-demands-provisioning: construction does not demand BOTH" >&2
    echo "  derivations" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) derivedDir IS BYTE-IDENTICAL. This mutant perturbs WHERE the question may be asked from and not
#     WHAT it asks, so every defect arm must stay green through it; disturbing the answer would red
#     three arms and attribute this mutant's verdict to none of them.
if git diff -U0 HEAD -- "${s}" | grep -q 'derivedDir'; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — the diff touches derivedDir;" >&2
    echo "  this mutant changes construction ONLY" >&2
    exit 1
fi
if ! grep -qxF '	fi, err := os.Lstat(dir)' "${s}"; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — derivedDir's Lstat was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qxF '	case !fi.IsDir():' "${s}"; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — derivedDir's entry-kind" >&2
    echo "  refusal was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	case os.IsNotExist(err):' "${s}"; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — derivedDir's ENOENT" >&2
    echo "  tolerance was disturbed, which is the clause this mutant exists to leave standing" >&2
    exit 1
fi
# (b) Both call sites still derive through it.
if [ "$(sed -n '/^func (s \*OllamaStore) blobPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("blobs")')" != "1" ]; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — blobPath's derivation was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) manifestPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("manifests")')" != "1" ]; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — manifestPath's derivation" >&2
    echo "  was disturbed" >&2
    exit 1
fi
# (c) The rest of both routes: 24SEC-1, 24SEC-2, 24SEC-3, 24SEC-5.
if ! grep -qxF '	if err := validateTag(tag); err != nil {' "${s}"; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — validateTag (24SEC-1)" >&2
    exit 1
fi
if ! grep -qF 'escapes the store'"'"'s blob directory' "${s}"; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — blobPath's containment" >&2
    echo "  refusal (24SEC-2, G-STOREk) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	info, err := os.Lstat(path)' "${s}"; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — statBlob's Lstat (24SEC-3)" >&2
    exit 1
fi
if ! grep -qxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}"; then
    echo "mutant gstorep-construction-demands-provisioning: over-applied — the no-follow manifest read" >&2
    echo "  (24SEC-5) was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstorep-construction-demands-provisioning: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: nothing removed — this mutant ADDS a precondition — six lines in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ] || [ "${added}" != "7" ]; then
    echo "mutant gstorep-construction-demands-provisioning: the diff against HEAD is -${removed}/+${added}" >&2
    echo "  lines; the intended mutation ADDS exactly a construction-time precondition:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstorep-construction-demands-provisioning: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstorep-construction-demands-provisioning applied: an unprovisioned box no longer constructs a store"
