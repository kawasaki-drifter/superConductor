#!/usr/bin/env sh
# MUTANT for G-STG-v (THE DESTRUCTION IS CONFINED TO THE DIRECTORY THE APPLIANCE WAS POINTED AT, NOT ONLY TO
# THE NAME IT WAS GIVEN — obligation 15, gates/zeroize-staging/CONTRACT.md §14, OPEN-FINDINGS 24STAGE-P8).
# THE DEFECT EXACTLY AS IT SHIPPED: `shredFile` does not ask about the directory at all.
#
# THE DEFECT: `O_NOFOLLOW` constrains only the FINAL COMPONENT of a pathname. Every directory above it is
# re-resolved by the kernel at each open(2), so a staging directory replaced by a symlink points the same
# fixed name at somewhere else entirely — and at these five `ShredCorpusFile` sites `destructionTarget` is
# built with `root` nil and `want` nil, so `identityRefusal` is inactive and nothing else asks.
#
# MEASURED by the prover with the staging DIRECTORY replaced by a symlink and the final component an
# ordinary regular file — the ancestor axis, which no fixture in this unit had ever varied:
#
#	ShredCorpusFile(<base>/staging/corpus.db)  ->  <nil>
#	<base>/elsewhere/corpus.db  (262 bytes, outside the staging dir, never classified, admitted by no
#	                             traversal)  ->  OVERWRITTEN with crypto/rand, then UNLINKED
#
# THE DESTRUCTION REPORTED SUCCESS. And `identityRefusal`'s own error text names this exact scenario as what
# the pin exists for, while at these five sites nothing asked.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is the code that stood through SEVEN rotations of this containment
# fix, under a comment asserting the property it did not hold — *"a fixed name under the operator's staging
# path, reached with no traversal on the way … and on the FINAL component they are exactly right."* True
# about the final component. False about the path. Deleting the call restores that state exactly; nothing
# about the deletion looks like a removal of a safety check, because the safety check reads as a redundant
# stat beside an open that is already O_NOFOLLOW.
#
# EFFECT: the destruction follows the replaced staging directory and destroys an artefact outside its remit,
# returning nil -> G-STG-v RED on the ESCAPE arm. The anti-vacuity arm stays GREEN — an ordinary corpus under
# a symlinked ANCESTOR is destroyed by a product that asks no ancestor question at all, which is exactly why
# one arm cannot stand in for the other and why this mutant's `.gate` names only the escape arm.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-stg-v-as-shipped: ${f} missing" >&2; exit 1; }

# Anchored on the SITE — shredFile and its own call — not on a count of an idiom anywhere in the file. Both
# of the earlier count collisions (g-stg-r, g-pt-k) were caused by anchoring on a shape that a correct fix
# then used a second time, and obligation 15 is the fix that did it. This mutant does not repeat that.
#
# RE-ANCHORED 2026-07-30 at the acceptance of `24STAGE-P9`. ROT CLASS: **A RESHAPED PRODUCER ROTS ITS GATES**
# — the anchor is a COPY OF A PRODUCT LINE and obligation 17 rewrote that line. `pointedAtDirRefusal(path)`
# returned only an error and its descriptor was discarded three lines later; it is now `pinPointedAtDir(path)`
# returning `(*pinnedDir, error)`, and the consultation is a five-line block with two `shredTarget` calls —
# one through the pin, one for the arm where the directory is ABSENT.
#
# **WHAT THIS MUTANT DELETES IS UNCHANGED IN SUBSTANCE: THE WHOLE QUESTION.** It restores the state in which
# `shredFile` does not ask about the directory at all and hands `shredTarget` a bare pathname — which is
# 24STAGE-P8 exactly as it shipped, and is also, incidentally, the ABSENT-DIRECTORY arm the source now keeps
# for a reason (OPEN-FINDINGS 24STAGE-P10 says that arm is a live residual; this mutant is not about that, and
# a mutant is not the place to make that argument). It stays ONE DECISION — *the directory is not asked
# about* — and the pin was always a consequence of asking, never a second question.
if [ "$(grep -cF 'func shredFile(path string) error {' "${f}")" != "1" ]; then
    echo "mutant g-stg-v-as-shipped: shredFile is not where this mutant expects it — it has ROTTED against" >&2
    echo "  the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	pin, refusal := pinPointedAtDir(path)' "${f}")" != "1" ]; then
    echo "mutant g-stg-v-as-shipped: obligation 15/17's call is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	return shredTarget(destructionTarget{dir: pin, name: filepath.Base(path), display: path})' "${f}")" != "1" ]; then
    echo "mutant g-stg-v-as-shipped: obligation 17's pinned dispatch is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The consultation goes; the destruction itself is untouched. `pinPointedAtDir` and `pinDirectory` are LEFT
# IN THE FILE, uncalled — which is how this shipped in spirit at the five sites and is also what keeps the
# mutation to one decision. Go does not object to an unused function, so no compile-fail masks the RED.
perl -0pi -e 's#\tpin, refusal := pinPointedAtDir\(path\)\n\tif refusal != nil \{\n\t\treturn refusal\n\t\}\n\tdefer pin\.close\(\)\n\tif pin == nil \{\n.*?\n\t\}\n\treturn shredTarget\(destructionTarget\{dir: pin, name: filepath\.Base\(path\), display: path\}\)\n#\t// MUTANT g-stg-v-as-shipped: the open below is already O_NOFOLLOW\n\treturn shredTarget(destructionTarget{name: path, display: path})\n#s' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# This function carries a long comment describing obligation 15's measurement and another describing why the
# directory is asked about separately. Neither is a mechanism, and both SURVIVE this mutation — which is the
# shape docs/04 #5 names: the file still says it does the thing.
grep -qF 'MUTANT g-stg-v-as-shipped' "${f}" || { echo "mutant g-stg-v-as-shipped: marker absent" >&2; exit 1; }
if grep -qF 'pin, refusal := pinPointedAtDir(path)' "${f}"; then
    echo "mutant g-stg-v-as-shipped: the directory is still asked about — the mutation did not land" >&2
    exit 1
fi
if grep -qF 'pinPointedAtDir(path)' "${f}"; then
    echo "mutant g-stg-v-as-shipped: obligation 15/17 is still consulted somewhere in this file" >&2
    exit 1
fi
if grep -qF 'destructionTarget{dir:' "${f}"; then
    echo "mutant g-stg-v-as-shipped: a pinned destruction target is still constructed — the mutation did" >&2
    echo "  not land" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE DESTRUCTION MUST STILL HAPPEN, unchanged. If the mutation also disturbed shredTarget the escape arm
#    would red because nothing was destroyed at all, which is the opposite finding.
if ! grep -qF 'return shredTarget(destructionTarget{name: path, display: path})' "${f}"; then
    echo "mutant g-stg-v-as-shipped: over-applied — the destruction itself was disturbed" >&2
    exit 1
fi
#  - THE REFUSAL'S OWN BODY MUST SURVIVE INTACT. What this mutant deletes is the CALL. Gutting
#    pinPointedAtDir instead would be a second mutant for the same gate wearing the first one's name,
#    and it would also silence the ancestor question for any future caller.
if ! grep -qF 'func pinPointedAtDir(path string) (*pinnedDir, error) {' "${f}"; then
    echo "mutant g-stg-v-as-shipped: over-applied — obligation 15/17's refusal was disturbed; this mutant" >&2
    echo "  deletes the CALL and leaves the mechanism whole" >&2
    exit 1
fi
if ! grep -qF 'func pinDirectory(dir string) (*pinnedDir, error) {' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-v-as-shipped: over-applied — obligation 17's pinned open was disturbed" >&2
    exit 1
fi
if ! grep -qF 'a name for a directory is not the directory' "${f}"; then
    echo "mutant g-stg-v-as-shipped: over-applied — the ancestor refusal's wording was disturbed" >&2
    exit 1
fi
#  - obligation 11's final-component protection is a DIFFERENT half with its own gates (G-PT-k, G-STG-h) and
#    must be untouched, or the RED would be shared out between two findings.
if ! grep -qxF 'const pinnedDirOpenFlags = syscall.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_DIRECTORY' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-v-as-shipped: over-applied — the pinned-directory open flags were disturbed" >&2
    exit 1
fi
if ! grep -qxF 'const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK' services/knowledge/staging_links_unix.go; then
    echo "mutant g-stg-v-as-shipped: over-applied — obligation 11's open flags were disturbed" >&2
    exit 1
fi
#  - the absence oracle is what turns the escape into a `nil`, so it must survive: this mutant's effect
#    depends on it, and if it went the gate would red for the oracle's absence instead. (RE-ANCHORED: it was
#    `t.lstat()` and obligation 17 made it `t.entryPresent()`; the property did not move.)
if ! grep -qF 'present, serr := t.entryPresent()' "${f}"; then
    echo "mutant g-stg-v-as-shipped: over-applied — the absence oracle was disturbed" >&2
    exit 1
fi
if ! grep -qF 'return nil // observed absent: whatever the attempts above said, the plaintext is not there' "${f}"; then
    echo "mutant g-stg-v-as-shipped: over-applied — the oracle's SUCCESS arm was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: twelve lines out, two in, one file. (Re-measured 2026-07-30 against obligation 17's block;
# the old figures were -3/+1 against the three-line `pointedAtDirRefusal` consultation.)
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "12" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-v-as-shipped: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation deletes exactly obligation 15's consultation:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-v-as-shipped: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-v-as-shipped applied: the destruction re-resolves the directory it was pointed at"
