#!/usr/bin/env sh
# MUTANT for G-STG-v (ANTI-VACUITY: an ORDINARY corpus reached through a symlinked ANCESTOR must still be
# DESTROYED — obligation 15, gates/zeroize-staging/CONTRACT.md §14, and §9 for refusal-used-as-an-excuse).
#
# THE DEFECT: obligation 15 is read as *"refuse a symlink anywhere in the path"* and implemented with one
# `filepath.EvalSymlinks` comparison. It is shorter than the pinned open, it needs no platform seam and no
# `O_DIRECTORY`, it refuses the prover's replaced staging directory correctly, and IT IS THE FIRST THING
# ANYBODY WRITES when handed the finding — the row's own words are "the staging DIRECTORY replaced by a
# symlink", and this refuses exactly that.
#
# WHAT IT COSTS, AND THIS IS THE ONE THAT IS PLATFORM-SPECIFIC: on macOS `/var` is a symlink to
# `private/var`, so EVERY default `$TMPDIR` staging path — and every `t.TempDir()` in this product's own
# test tree — has a symlinked ancestor. An appliance shipped with this refuses to destroy its own plaintext
# at the operator's default staging location, on the operating system it ships on. That is not a degraded
# mode: `docs/00` §3's zeroize stops working, `POST /v1/provision/ingest`'s deferred shred stops working,
# and the boot sweep stops working — all three reporting a legible, confident, WRONG refusal that names a
# symlink the operator did not create and cannot remove. **A CONTAINMENT FIX THAT REFUSES A LINK ANYWHERE IN
# THE PATH DOES NOT HARDEN THE APPLIANCE, IT STOPS IT DESTROYING ITS OWN PLAINTEXT** — which is the one
# thing this whole contract exists to make it do.
#
# WHY THE ESCAPE ARM CANNOT SEE IT, WHICH IS THE POINT OF THE PAIR: under this mutation the prover's
# scenario is still refused, the victim is still intact, the refusal still names the path and is still not
# `fs.ErrNotExist`. Every assertion in `the_staging_directory_is_a_symlink_out` passes. The two arms of
# G-STG-v are two gates over one fix and this mutant is what proves the second one is load-bearing:
# obligation 15 is about the directory the appliance was POINTED AT, and everything above it is the
# operator's own configuration, resolved normally.
#
# EFFECT: `ShredCorpusFile(<base>/link/staging/corpus.db)` is REFUSED because `<base>/link` is a symlink the
# TEST created above the staging directory -> G-STG-v RED on the anti-vacuity arm. The escape arm stays
# GREEN.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-stg-v-any-ancestor: ${f} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the one line the refusal is inserted before.
#
# RE-ANCHORED 2026-07-30 at the acceptance of `24STAGE-P9`, and this one rotted in the most instructive way of
# the six. ROT CLASS: **A RESHAPED PRODUCER ROTS ITS GATES — AND THE ANCHOR LINE SURVIVED VERBATIM IN ANOTHER
# FILE.** `f, err := os.OpenFile(dir, pinnedDirOpenFlags, 0)` is still in the tree, character for character;
# obligation 17 MOVED it, into `pinDirectory` in `staging_links_unix.go`, because the descriptor now has to
# outlive the check. A `grep -c` on the old file returned 0 and the mutant refused — correctly, and by luck of
# which file it was told to count in. **AN ANCHOR IS A (FILE, LINE) PAIR AND ONLY THE LINE WAS EVER CHECKED.**
#
# So the insertion point moves to the DECISION rather than to the syscall: `pinPointedAtDir` is where
# obligation 15's classification happens and it is where a shipped over-refusal would be written. The
# mechanism below — `pinDirectory`, now one file over — is still left in place and unreached, which is the
# whole shape this mutant is about.
if [ "$(grep -cF 'func pinPointedAtDir(path string) (*pinnedDir, error) {' "${f}")" != "1" ]; then
    echo "mutant g-stg-v-any-ancestor: pinPointedAtDir is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	pin, err := pinDirectory(dir)' "${f}")" != "1" ]; then
    echo "mutant g-stg-v-any-ancestor: the pinned directory open is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	f, err := os.OpenFile(dir, pinnedDirOpenFlags, 0)' services/knowledge/staging_links_unix.go)" != "1" ]; then
    echo "mutant g-stg-v-any-ancestor: the pinned open itself is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The whole path is resolved and any difference is a refusal. The pinned open is LEFT IN PLACE below it,
# unreached on this input — a shipped over-refusal looks like an extra guard in front of a correct one, not
# like a replacement of it, and that is what makes it survive review.
perl -0pi -e 's#(\Q	pin, err := pinDirectory(dir)\E)#\tif resolved, eerr := filepath.EvalSymlinks(dir); eerr == nil \&\& resolved != dir \{ // MUTANT g-stg-v-any-ancestor\n\t\treturn nil, fmt.Errorf("%s: it was NOT destroyed — a component of the path (%s) is a SYMLINK resolving "+\n\t\t\t"to %s, and a name for a directory is not the directory", path, dir, resolved)\n\t\}\n$1#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-stg-v-any-ancestor' "${f}" || { echo "mutant g-stg-v-any-ancestor: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'filepath.EvalSymlinks(dir)' "${f}")" != "1" ]; then
    echo "mutant g-stg-v-any-ancestor: the whole-path resolution was not installed exactly once — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE CALL SITE MUST SURVIVE. This mutant's claim is that obligation 15 is asked TOO WIDELY, not that it
#    is not asked; deleting the call would be g-stg-v-as-shipped and would red the other arm.
if ! grep -qF 'pin, refusal := pinPointedAtDir(path)' "${f}"; then
    echo "mutant g-stg-v-any-ancestor: over-applied — obligation 15/17's call site was disturbed" >&2
    exit 1
fi
#  - THE PINNED OPEN MUST SURVIVE, unreached but present. A mutant that also removed it would be testing
#    "obligation 15 is implemented with the wrong mechanism", which is a different and much louder claim.
#    ASKED OF THE FILE IT NOW LIVES IN — that is the whole lesson of this mutant's rot, above.
if ! grep -qF 'pin, err := pinDirectory(dir)' "${f}"; then
    echo "mutant g-stg-v-any-ancestor: over-applied — the call to the pinned directory open was disturbed" >&2
    exit 1
fi
if ! grep -qF 'f, err := os.OpenFile(dir, pinnedDirOpenFlags, 0)' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-v-any-ancestor: over-applied — the pinned directory open was disturbed" >&2
    exit 1
fi
#  - AND THE PIN MUST STILL BE KEPT (obligation 17). This mutant's claim is about the WIDTH of the ancestor
#    question, not about whether the check's descriptor is held on to; if the dispatch through the pin went,
#    the RED would be shared with G-STG-w.
if ! grep -qF 'return shredTarget(destructionTarget{dir: pin, name: filepath.Base(path), display: path})' "${f}"; then
    echo "mutant g-stg-v-any-ancestor: over-applied — obligation 17's pinned dispatch (G-STG-w) was disturbed" >&2
    exit 1
fi
#  - AN ABSENT DIRECTORY MUST STILL NOT BE A REFUSAL. That arm is what keeps "there is nothing to destroy"
#    from becoming "the plaintext survived" (gates/zeroize-plaintext §3's iff), and `EvalSymlinks` of an
#    absent path errors, so the inserted guard passes it through — deliberately, so this mutant perturbs
#    exactly one axis.
if ! grep -qF 'case errors.Is(err, fs.ErrNotExist):' "${f}"; then
    echo "mutant g-stg-v-any-ancestor: over-applied — the absent-directory arm was disturbed" >&2
    exit 1
fi
#  - the destruction and obligation 11's final-component protection are untouched.
if ! grep -qF 'return shredTarget(destructionTarget{name: path, display: path})' "${f}"; then
    echo "mutant g-stg-v-any-ancestor: over-applied — the destruction itself was disturbed" >&2
    exit 1
fi
if ! grep -qxF 'const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-v-any-ancestor: over-applied — obligation 11's open flags were disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: nothing removed, four lines added, one file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ] || [ "${added}" != "4" ]; then
    echo "mutant g-stg-v-any-ancestor: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation inserts exactly a whole-path resolution in front of the pinned open:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-v-any-ancestor: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-v-any-ancestor applied: a symlink anywhere above the artefact is a refusal"
