#!/usr/bin/env sh
# MUTANT for G-STG-w (THE DIRECTORY THE DESTRUCTION CHECKED MUST BE THE DIRECTORY IT RESOLVES THE FINAL
# COMPONENT THROUGH — obligation 17, gates/zeroize-staging/CONTRACT.md §16, OPEN-FINDINGS 24STAGE-P9).
# THE DEFECT EXACTLY AS IT SHIPPED: the check keeps its ANSWER and lets go of its OBJECT.
#
# THE DEFECT: `pinPointedAtDir` still runs. The directory is still opened `O_NOFOLLOW|O_DIRECTORY`, the kernel
# still answers, obligation 15's refusal still fires for a symlinked staging directory, and the error text the
# operator reads is unchanged. What goes is the DESCRIPTOR: it is closed as soon as the question is answered,
# and `shredTarget` is handed a bare pathname to resolve from its first component again. **A check and a use
# over one NAME are two decisions about two objects; what makes them one decision about one object is the
# descriptor**, and this mutant deletes exactly that and nothing else.
#
# MEASURED by the prover with an atomic `renameatx_np(RENAME_SWAP)` landing between the two calls, five
# independent runs: an operator artefact OUTSIDE the validated directory UNLINKED 5/5, on call 2 / 3 / 14 /
# 5 / 4, with `ShredCorpusFile` returning `<nil>` in 4 of the 5 — and run 1's refusal saying *"Nothing was
# overwritten and nothing was unlinked"* in the same call that unlinked the operator's file.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, AND IT IS THE STRONGEST CLAIM ANY MUTANT IN THIS UNIT CAN MAKE: this is
# not a hypothetical shape, it is the code that stood through the EIGHTH rotation of this containment fix,
# written by a builder who had just been handed 24STAGE-P8 and who closed it correctly. `_ = f.Close()` three
# lines after an open reads as hygiene. The function that follows takes a pathname because every function in
# this file has always taken a pathname. Nothing in the diff that introduced it looks like a missing guard —
# the guard is RIGHT THERE, one line up, doing its job — which is why it survived a whole review round with
# the finding it answers written into the section above it.
#
# WHAT THE MUTATION DOES **NOT** TOUCH, deliberately: the CALL to `pinPointedAtDir` survives, so obligation
# 15 is still asked and `G-STG-v` stays green under this mutation. That separation is the point —
# `g-stg-v-24stage-p8-as-it-shipped` deletes the QUESTION and this one deletes the ANSWER'S OBJECT, and a
# gate that cannot tell those apart has not gated obligation 17.
#
# EFFECT: the swap lands between the check and the open, the destruction resolves the pathname through the
# symlink partner, and the operator's artefacts outside the validated directory are overwritten and unlinked
# -> G-STG-w RED on the escape arm. The anti-vacuity CONTROL arm stays GREEN — with nothing moving, a
# pathname-resolved destruction destroys the mission's corpus perfectly well, which is exactly why the escape
# arm has to vary the TIME axis to see anything at all.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-stg-w-check-then-use: ${f} missing" >&2; exit 1; }

# Anchored on the SITE — `shredFile` and the two lines obligation 17 added to it — and NOT on a count of an
# idiom. `defer pin.close()` is a shape a future fix may reuse (a second pinned site is the obvious next
# move); a count of it would be an assertion that it never will be, which is the COUNT COLLISION class that
# rotted two mutants in this directory one round ago (H-r10-1).
if [ "$(grep -cF 'func shredFile(path string) error {' "${f}")" != "1" ]; then
    echo "mutant g-stg-w-check-then-use: shredFile is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	return shredTarget(destructionTarget{dir: pin, name: filepath.Base(path), display: path})' "${f}")" != "1" ]; then
    echo "mutant g-stg-w-check-then-use: obligation 17's pinned dispatch is not where this mutant expects" >&2
    echo "  it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	defer pin.close()' "${f}")" != "1" ]; then
    echo "mutant g-stg-w-check-then-use: obligation 17's pin lifetime is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The descriptor is released as soon as the question is answered, and the destruction is handed the pathname.
# `pinnedDir` and every method on it are LEFT IN THE FILE, with `pinDirectory` still called and still
# returning them — which is how a check-then-use survives review, and is also what keeps the mutation to one
# decision.
perl -0pi -e 's#\tdefer pin\.close\(\)\n\tif pin == nil \{\n.*?\n\t\}\n\treturn shredTarget\(destructionTarget\{dir: pin, name: filepath\.Base\(path\), display: path\}\)\n#\tpin.close() // MUTANT g-stg-w-check-then-use: the object that answered the check is let go here\n\treturn shredTarget(destructionTarget{name: path, display: path})\n#s' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# `shredFile` carries a paragraph stating obligation 17 in full — *"The pin is the answer being kept: every
# one of the three calls below resolves the artefact's final component THROUGH the directory this refusal
# validated"* — and `pinnedDir`'s own type comment states the defect this mutant restores, by name, with the
# prover's measurement in it. BOTH SURVIVE. That is docs/04 #5 at its sharpest: the file does not merely fail
# to say it stopped, it argues at length that it did not. Nothing below reads a comment.
grep -qF 'MUTANT g-stg-w-check-then-use' "${f}" || {
    echo "mutant g-stg-w-check-then-use: marker absent" >&2; exit 1; }
if grep -qF 'destructionTarget{dir: pin' "${f}"; then
    echo "mutant g-stg-w-check-then-use: the final component is still resolved THROUGH the pin — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if grep -qxF '	defer pin.close()' "${f}"; then
    echo "mutant g-stg-w-check-then-use: the pin still outlives the check — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'return shredTarget(destructionTarget{name: path, display: path})' "${f}")" != "1" ]; then
    echo "mutant g-stg-w-check-then-use: the pathname-resolved destruction was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - OBLIGATION 15 MUST STILL BE ASKED. This is the whole separation between this mutant and
#    g-stg-v-24stage-p8-as-it-shipped: that one deletes the question, this one deletes the answer's OBJECT.
#    If the call went too, G-STG-v would red alongside G-STG-w and neither RED would be attributable.
if ! grep -qF 'pin, refusal := pinPointedAtDir(path)' "${f}"; then
    echo "mutant g-stg-w-check-then-use: over-applied — obligation 15's consultation was disturbed; this" >&2
    echo "  mutant releases the DESCRIPTOR and leaves the question exactly where it was" >&2
    exit 1
fi
if ! grep -qF 'func pinPointedAtDir(path string) (*pinnedDir, error) {' "${f}"; then
    echo "mutant g-stg-w-check-then-use: over-applied — obligation 15/17's refusal was disturbed" >&2
    exit 1
fi
if ! grep -qF 'a name for a directory is not the directory' "${f}"; then
    echo "mutant g-stg-w-check-then-use: over-applied — the ancestor refusal's wording was disturbed" >&2
    exit 1
fi
#  - THE PIN MECHANISM MUST SURVIVE WHOLE, uncalled from shredFile but present. A mutant that also removed
#    pinDirectory or pinnedDir's three methods would be testing "obligation 17 is unimplemented", which is a
#    louder and less interesting claim than "it is implemented and then let go".
if ! grep -qF 'func pinDirectory(dir string) (*pinnedDir, error) {' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-w-check-then-use: over-applied — the pinned directory open was disturbed" >&2
    exit 1
fi
if ! grep -qF 'func (p *pinnedDir) openForWrite(name string) (*os.File, error) {' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-w-check-then-use: over-applied — the pinned open was disturbed" >&2
    exit 1
fi
if ! grep -qF 'func (p *pinnedDir) remove(name string) error {' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-w-check-then-use: over-applied — the pinned unlink was disturbed" >&2
    exit 1
fi
if ! grep -qF 'func (p *pinnedDir) entryPresent(name string) (bool, error) {' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-w-check-then-use: over-applied — the pinned oracle was disturbed" >&2
    exit 1
fi
#  - obligation 11's final-component flags are a DIFFERENT half with their own gates (G-PT-k, G-STG-h) and
#    must be untouched, or the RED would be shared out between two findings.
if ! grep -qxF 'const pinnedDirOpenFlags = syscall.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_DIRECTORY' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-w-check-then-use: over-applied — the pinned-directory open flags were disturbed" >&2
    exit 1
fi
if ! grep -qxF 'const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-w-check-then-use: over-applied — obligation 11's open flags were disturbed" >&2
    exit 1
fi
#  - the absence oracle is what turns the escape into a `nil`, and the escape arm's HONESTY half turns on
#    that nil. If it went, the gate would red for the oracle's absence instead.
if ! grep -qF 'present, serr := t.entryPresent()' "${f}"; then
    echo "mutant g-stg-w-check-then-use: over-applied — the absence oracle was disturbed" >&2
    exit 1
fi
if ! grep -qF 'return nil // observed absent: whatever the attempts above said, the plaintext is not there' "${f}"; then
    echo "mutant g-stg-w-check-then-use: over-applied — the oracle's SUCCESS arm was disturbed" >&2
    exit 1
fi
#  - AND THE ANTI-VACUITY CONTROL MUST STILL PASS, which means the destruction must still HAPPEN. If
#    shredTarget were disturbed the control arm would red first and the escape arm's verdict would be about
#    a destruction that never ran.
if ! grep -qF 'func shredTarget(t destructionTarget) error {' "${f}"; then
    echo "mutant g-stg-w-check-then-use: over-applied — the destruction itself was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one file, and the block that carried the pin's lifetime becomes two lines.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "8" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-w-check-then-use: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation releases the pin and hands the destruction a pathname:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${f}" || true)" ]; then
    echo "mutant g-stg-w-check-then-use: the mutation touched files other than ${f}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-w-check-then-use: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-w-check-then-use applied: the check keeps its answer and lets go of its object"
