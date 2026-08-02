#!/usr/bin/env sh
# MUTANT for G-STOREp, THE UNPROVISIONED-BOOT CONTROL, CLAUSE 2 — THE SAME STORE OBJECT NEVER NOTICES
# THAT THE BOX WAS PROVISIONED. gates/STORE/CONTRACT.md (the PLACEMENT call), builder hole H-r27-3.
#
# THE SIBLING of gstorep-construction-demands-a-provisioned-store.sh, and the reason that one is not
# enough. That arm has TWO separately perturbable clauses and a mutation exists that spares each
# (REVIEW-24SEC-3-accept: *N clauses need N mutants*; REVIEW-r26: *add one when a mutation exists that
# spares the existing arms*):
#
#	CLAUSE 1  NewOllamaStore must SUCCEED on a root that does not exist yet.  → the sibling mutant.
#	CLAUSE 2  the SAME store object must SERVE once the box is provisioned.   → this one.
#
# Under this mutation clause 1 passes in full — construction succeeds, Available is false and Resolve
# refuses while unprovisioned, exactly as the arm demands — and the arm still dies, on the one clause
# that says a fix may not answer a question about the filesystem before the filesystem has the answer.
# Measured: with only the sibling recorded, this clause is certified by nothing.
#
# THE DEFECT: construction asks ONCE whether each appliance-derived child exists and caches the answer;
# derivedDir refuses for any name that was absent then. Everything else in derivedDir is untouched and
# still reached — the Lstat, the entry-kind refusal, the ENOENT tolerance — so this mutant is not a
# weakening of 24SEC-6/-7's fix in any direction. It is a statement about WHEN the appliance is allowed
# to have decided.
#
# WHAT IT COSTS: superd comes up on an unprovisioned box (no crash loop — that is the sibling's damage,
# and this mutant deliberately does not repeat it), the operator provisions a corpus through
# /v1/provision/ingest, the directories appear, and the store serves NOTHING for the lifetime of the
# process. Available stays false for every tag, so the router reports every model unavailable, and
# nothing anywhere refuses loudly: the appliance is silently, permanently empty until it is restarted.
# It is the WORSE of the two failures — clause 1 crash-loops visibly under launchd, this one degrades
# invisibly — and it is the one a reviewer reading a diff is least likely to see.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: caching a filesystem answer taken at construction is what "pin the
# directory" means to most engineers, and the cache is the cheapest possible reading of H-r27-3's
# placement two. It costs two syscalls per PROCESS instead of two per routing decision over an artefact
# that may name hundreds of shards, it removes no check, and it looks in review like the tidy version of
# what shipped. The one thing it cannot do is notice the provisioning flow that populates these
# directories AFTER superd is already running — and that flow is the appliance's whole operating model.
#
# WHAT IT MUST NOT RED, and each is checked below rather than reasoned about: G-STOREp's two DEFECT arms
# and its SWAP arm (their stores' derived children all EXIST at construction — a symlink Lstats fine —
# so the cache says "present" and derivedDir behaves exactly as it does at HEAD), G-STOREp's
# OPERATOR-SYMLINK control (same reason), CLAUSE 1 of this same arm (construction still succeeds against
# a root that does not exist), and every other gate in gates/STORE, gates/bounded-read, gates/loadverify.
set -eu

s="services/inference/ollama_store.go"
[ -f "${s}" ] || { echo "mutant gstorep-provisioning-cached: ${s} missing" >&2; exit 1; }

# Anchored on the three SITES: the struct field, the constructor's return, and derivedDir's first line.
if [ "$(grep -cxF '	root string // ~/.ollama/models, or an override (tests, non-default OLLAMA_MODELS)' "${s}")" != "1" ]; then
    echo "mutant gstorep-provisioning-cached: OllamaStore's root field is not where this mutant expects" >&2
    echo "  it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	return &OllamaStore{root: root}, nil' "${s}")" != "1" ]; then
    echo "mutant gstorep-provisioning-cached: NewOllamaStore's return is not where this mutant expects" >&2
    echo "  it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'func (s *OllamaStore) derivedDir(name string) (string, error) {' "${s}")" != "1" ]; then
    echo "mutant gstorep-provisioning-cached: derivedDir is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	dir := filepath.Join(s.root, name)' "${s}")" != "1" ]; then
    echo "mutant gstorep-provisioning-cached: derivedDir's join is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# (1) The struct carries the cached answer.
perl -0pi -e 's|\Q	root string // ~/.ollama/models, or an override (tests, non-default OLLAMA_MODELS)
\E|\troot string // ~/.ollama/models, or an override (tests, non-default OLLAMA_MODELS)\n\tprovisioned map[string]bool // MUTANT gstorep-provisioning-cached: asked once, at construction\n|' "${s}"

# (2) Construction asks, once, and remembers. It does NOT refuse — that is the sibling mutant's damage.
perl -0pi -e 's|\Q	return &OllamaStore{root: root}, nil
\E|\t// MUTANT gstorep-provisioning-cached: ask ONCE, here, whether the box is provisioned, and keep the\n\t// answer for the lifetime of the process.\n\tprovisioned := map[string]bool{}\n\tfor _, name := range []string{"blobs", "manifests"} {\n\t\t_, lerr := os.Lstat(filepath.Join(root, name))\n\t\tprovisioned[name] = lerr == nil\n\t}\n\treturn \&OllamaStore{root: root, provisioned: provisioned}, nil\n|' "${s}"

# (3) The use side trusts the cached answer BEFORE it asks anything else. Everything below it stays.
perl -0pi -e 's|\Q	dir := filepath.Join(s.root, name)
\E|\tif !s.provisioned[name] {\n\t\treturn "", fmt.Errorf("inference: the store'"'"'s %s directory was not present when the store was constructed", name)\n\t}\n\tdir := filepath.Join(s.root, name)\n|' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# derivedDir's doc comment keeps the paragraph titled "ASKED AT EVERY USE, NOT PINNED AT CONSTRUCTION",
# including the sentence "provisioning is exactly the flow that populates these directories after superd
# is already running" — directly above three lines that make that flow unobservable for the process's
# lifetime. NewOllamaStore's comment keeps "an absent store surfaces as Available==false, not a
# fabricated blob", which is now true FOREVER. Nothing below reads a comment.
grep -qF 'MUTANT gstorep-provisioning-cached' "${s}" || {
    echo "mutant gstorep-provisioning-cached: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c 'provisioned\[name\] = lerr == nil')" != "1" ]; then
    echo "mutant gstorep-provisioning-cached: construction does not cache the answer — the mutation did" >&2
    echo "  not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDir(/,/^}/p' "${s}" | grep -c 'if !s.provisioned\[name\] {')" != "1" ]; then
    echo "mutant gstorep-provisioning-cached: the use side does not consult the cache — the mutation did" >&2
    echo "  not land" >&2
    exit 1
fi
# CLAUSE 1 MUST SURVIVE: construction must still SUCCEED on an unprovisioned root, or this mutant is its
# own sibling and the two certify one clause between them.
#
# ⚠️ RE-AUTHORED r59 (rot repair), same cause as the sibling's. This counted `return nil, fmt.Errorf` and
# expected 1 — the constructor's home-dir refusal. That refusal was later extracted into
# `ResolveStoreRoot`, so the line became `return nil, err` and the count went to 0 while this mutation
# stayed perfectly correct. ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION. It counts
# REFUSALS now — the property the clause is actually about.
if [ "$(sed -n '/^func NewOllamaStore(/,/^}/p' "${s}" | grep -c 'return nil,')" != "1" ]; then
    echo "mutant gstorep-provisioning-cached: construction gained a REFUSAL. It must only REMEMBER —" >&2
    echo "  refusing is gstorep-construction-demands-a-provisioned-store.sh's perturbation, and a mutant" >&2
    echo "  that did both would certify one clause while claiming two" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) EVERY QUESTION derivedDir ASKS IS STILL ASKED, below the cache. If the cache had replaced them,
#     this mutant would red the three defect arms and attribute to none of them.
if ! grep -qxF '	fi, err := os.Lstat(dir)' "${s}"; then
    echo "mutant gstorep-provisioning-cached: over-applied — derivedDir's Lstat was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	case !fi.IsDir():' "${s}"; then
    echo "mutant gstorep-provisioning-cached: over-applied — derivedDir's entry-kind refusal was" >&2
    echo "  disturbed; this mutant adds a cache in front of it and removes nothing" >&2
    exit 1
fi
if ! grep -qxF '	case os.IsNotExist(err):' "${s}"; then
    echo "mutant gstorep-provisioning-cached: over-applied — derivedDir's ENOENT tolerance was disturbed" >&2
    exit 1
fi
# (b) Both call sites still derive through it.
if [ "$(sed -n '/^func (s \*OllamaStore) blobPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("blobs")')" != "1" ]; then
    echo "mutant gstorep-provisioning-cached: over-applied — blobPath's derivation was disturbed" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) manifestPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("manifests")')" != "1" ]; then
    echo "mutant gstorep-provisioning-cached: over-applied — manifestPath's derivation was disturbed" >&2
    exit 1
fi
# (c) The rest of both routes: 24SEC-1, 24SEC-2, 24SEC-3, 24SEC-5.
if ! grep -qxF '	if err := validateTag(tag); err != nil {' "${s}"; then
    echo "mutant gstorep-provisioning-cached: over-applied — validateTag (24SEC-1) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'escapes the store'"'"'s blob directory' "${s}"; then
    echo "mutant gstorep-provisioning-cached: over-applied — blobPath's containment refusal (24SEC-2," >&2
    echo "  G-STOREk) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	info, err := os.Lstat(path)' "${s}"; then
    echo "mutant gstorep-provisioning-cached: over-applied — statBlob's Lstat (24SEC-3) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}"; then
    echo "mutant gstorep-provisioning-cached: over-applied — the no-follow manifest read (24SEC-5) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstorep-provisioning-cached: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out (the constructor's return), the cache in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "12" ]; then
    echo "mutant gstorep-provisioning-cached: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation caches the provisioning answer and changes nothing else:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstorep-provisioning-cached: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstorep-provisioning-cached applied: the store decided at construction whether the box was provisioned"
