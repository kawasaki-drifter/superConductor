#!/usr/bin/env sh
# MUTANT for G-PT-k (obligation 11's SECOND half — the refusal RETURNS BEFORE THE UNLINK), and it is the
# version of the defect that a code review passes.
#
# THE DEFECT: obligation 11 is fully present. The open is O_NOFOLLOW, the kernel declines the symlink, the cause
# is recorded, the paragraph naming the path and the target is composed exactly as written — and then execution
# falls through to `os.Remove(path)`, which unlinks THE LINK. The `os.Lstat` oracle downstream then finds
# nothing at the path, reads ErrNotExist as an ABSENCE, and the whole call returns **nil**.
#
# That is not a hypothetical. It is what the code did between the O_NOFOLLOW landing and the return landing, and
# the builder said so in the report that built it (REPORT-24STAGE-P6-builder.md §1): *"the open of a symlink
# failed, the cause was appended, os.Remove unlinked the link, and os.Lstat then read ErrNotExist as an absence
# — so shredFile returned nil."* 24STAGE-P3 obligation 2's own sentence — *a vanished link is not a vanished
# corpus* — made true again at a function that performs no traversal.
#
# WHAT IT COSTS: the operator's bytes are untouched (the open never followed the link, correctly), the LINK is
# gone, and every one of the five production callers is told the path is clean. So the mission's plaintext sits
# on durable storage at the far end of a link that no longer exists to point at it: nothing left to name it,
# nothing to refuse next time, and provision_ingest.go proceeds. It is strictly worse than the finding it
# replaces, because the finding at least left evidence behind.
#
# THE POINT OF THIS MUTANT is that G-PT-k's assertions are not only about the operator's bytes: the arm also
# requires a NON-NIL verdict that NAMES the path. A gate that checked only "the target was not overwritten"
# would be green here — and a report about a destruction standing in for the destruction is 24ZERO-P2 and
# docs/04 #1, the defect class this whole unit exists for.
#
# EFFECT: ShredCorpusFile reports nil over a symlink out of the staging directory, and the link is unlinked
# -> G-PT-k RED (the symlink arm's verdict assertion).
set -eu

s="services/knowledge/seal_db.go"
[ -f "${s}" ] || { echo "mutant g-pt-k-vanished: ${s} missing" >&2; exit 1; }

# ANCHORED ON THE SITE — RE-AUTHORED 2026-07-30 at the acceptance of `24STAGE-P8`. ROT CLASS: **COUNT
# COLLISION**, the reviewer's, diagnosed by the builder as a new class (H-r10-1). This check used to be
# `grep -cxF '	case openRefusedALink(err):' == 1`, and the comment above it said, in these words, that it was
# *"anchored on the BRANCH and not on the idiom"*. IT WAS ANCHORED ON THE IDIOM. `case openRefusedALink(err):`
# is not a branch, it is the SHAPE of a branch, and obligation 15 then legitimately added a second one to this
# same file — `pointedAtDirRefusal` asking the kernel the same question one component up, which is the
# correct fix and the one this unit's own contract demanded.
#
# **A COUNT OF A PRODUCT IDIOM IS AN ASSERTION THAT THE IDIOM WILL NEVER BE USED TWICE.** The count was itself
# the repair for the ledger's earlier twin problem, and it is rotted by the very next fix that reuses the
# idiom correctly. The anchor is now a distinctive line INSIDE the branch being perturbed — `shredTarget`'s
# own composed refusal — which is unique whatever else asks the same question elsewhere in the file.
anchor='		return fmt.Errorf("%s: is a SYMLINK%s'
if [ "$(grep -cF "${anchor}" "${s}")" != "1" ]; then
    echo "mutant g-pt-k-vanished: shredTarget's link-refusal branch is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '			t.display, readlinkForOperator(t.display))' "${s}")" != "1" ]; then
    echo "mutant g-pt-k-vanished: that refusal's closing line is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# `return fmt.Errorf(` -> `causes = append(causes, fmt.Errorf(`, inside that branch only, with the closing
# paren balanced by the extra `)` at the end of the composed message. The message text itself is untouched:
# what this mutant deletes is the RETURN, which is the half that makes the refusal mean anything.
perl -0pi -e 's#\Q		return fmt.Errorf("%s: is a SYMLINK%s\E#\t\tcauses = append(causes, fmt.Errorf("%s: is a SYMLINK%s#' "${s}"
perl -0pi -e 's#\Q			t.display, readlinkForOperator(t.display))\E#\t\t\tt.display, readlinkForOperator(t.display))) // MUTANT g-pt-k-vanished: recorded, and the link unlinked anyway#' "${s}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-pt-k-vanished' "${s}" || { echo "mutant g-pt-k-vanished: marker not present" >&2; exit 1; }
grep -qF 'causes = append(causes, fmt.Errorf("%s: is a SYMLINK%s' "${s}" ||
    { echo "mutant g-pt-k-vanished: the refusal is not recorded as a cause — the mutation did not land" >&2; exit 1; }
# The DELETION post-check, asked of THIS BRANCH ONLY — and it is now a plain grep for the exact line the
# mutation rewrites, which is the same repair the anchor above got.
#
# WHAT IT REPLACED, AND WHY THAT MATTERS MORE THAN THE LINE COUNT: this used to be a perl scan reading
# *"from `case openRefusedALink(err):` up to the next `case`, is there still a `return fmt.Errorf`"*. Its
# own comment recorded that an earlier draft had CROSSED INTO THE NEXT BRANCH and it fixed that with a
# negative lookahead — but the lookahead only stops the scan going FORWARD too far. Obligation 15 added a
# second `case openRefusedALink(err):` ABOVE this one, so the scan started in the wrong branch entirely and
# found `pointedAtDirRefusal`'s perfectly healthy return: the check would have reported the mutation as not
# landed when it had. A post-check that cannot tell WHICH branch it is reading is not a post-check — the
# script said so about itself, one round before the thing it warned about happened.
if grep -qF '		return fmt.Errorf("%s: is a SYMLINK%s' "${s}"; then
    echo "mutant g-pt-k-vanished: shredTarget's link branch still returns early — the mutation did not land." >&2
    exit 1
fi

# Over-application. The refusal must still be COMPOSED with its full text (or this becomes "the refusal is
# silent", which is a different defect), the unlink must still be there (it is the mechanism this mutant
# exploits), the open must still decline the link (obligation 11's other half — that is g-pt-k-follows'
# subject), and obligation 12 must be untouched (g-pt-k-type-only's).
grep -qF 'the destruction was pointed at a NAME, and a name is not the ' "${s}" ||
    { echo "mutant g-pt-k-vanished: over-applied — the refusal's text was disturbed" >&2; exit 1; }
grep -qF 'if rerr := t.remove(); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {' "${s}" ||
    { echo "mutant g-pt-k-vanished: over-applied — the unlink was disturbed" >&2; exit 1; }
grep -qF 'names, ok := hardLinkCount(fi)' "${s}" ||
    { echo "mutant g-pt-k-vanished: over-applied — obligation 12's link count was disturbed" >&2; exit 1; }
grep -qxF 'const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK' services/knowledge/staging_links_unix.go ||
    { echo "mutant g-pt-k-vanished: over-applied — obligation 11's open flags were disturbed" >&2; exit 1; }
# The absence oracle is what turns the unlink into a nil, so it must survive too — this mutant's effect
# depends on it, and if it went the gate would red for the oracle's absence instead.
#
# RE-ANCHORED 2026-07-30 at the acceptance of `24STAGE-P9`, and BOTH of the two checks below rotted for the
# SAME reason: obligation 17 reshaped the two lines it had to move. ROT CLASS: **a reshaped producer rots its
# gates** — not a count collision this time, and not the mutation: the mutation landed and the script then
# refused its own success. `lstat() (os.FileInfo, error)` became `entryPresent() (bool, error)` (through a
# pinned directory there is no FileInfo to hand back without inventing one) and `pointedAtDirRefusal` became
# `pinPointedAtDir` (a check whose object is let go is a check about a NAME). Both checks are re-pointed at
# the lines that now carry the property, because the property did not move — only its spelling did.
grep -qF 'present, serr := t.entryPresent()' "${s}" ||
    { echo "mutant g-pt-k-vanished: over-applied — the absence oracle was disturbed" >&2; exit 1; }
grep -qF 'return nil // observed absent: whatever the attempts above said, the plaintext is not there' "${s}" ||
    { echo "mutant g-pt-k-vanished: over-applied — the oracle's SUCCESS arm was disturbed" >&2; exit 1; }
# ...and OBLIGATION 15's own link refusal — the second use of the idiom, one component up, that rotted this
# mutant's old anchor — must be untouched. It is G-STG-v's subject and has its own mutants; a perturbation
# that reached it would share this RED out between two findings.
grep -qF 'a name for a directory is not the directory' "${s}" ||
    { echo "mutant g-pt-k-vanished: over-applied — obligation 15's ancestor refusal (G-STG-v) was disturbed" >&2; exit 1; }
grep -qF 'pin, refusal := pinPointedAtDir(path)' "${s}" ||
    { echo "mutant g-pt-k-vanished: over-applied — obligation 15/17's call site (G-STG-v, G-STG-w) was disturbed" >&2; exit 1; }

# GUARD THE DIFF: two lines out, two in, one file. The two perl passes each rewrite exactly one line of the
# composed refusal — the first its `return`, the second its closing paren — and the message body in between is
# re-emitted unchanged, so git reports -2/+2. (Measured at authoring. REPORT-24STAGE-P5-builder.md's lesson:
# assert the GIT shape, not the shape you imagined.)
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "2" ]; then
    echo "mutant g-pt-k-vanished: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the link refusal's return with a recorded cause:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-pt-k-vanished: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pt-k-vanished applied: the link is refused in the report and unlinked, and the path reports clean"
