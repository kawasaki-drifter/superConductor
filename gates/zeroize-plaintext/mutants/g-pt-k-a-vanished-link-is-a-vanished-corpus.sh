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

# Anchored on the BRANCH and not on the idiom: `return fmt.Errorf(` occurs many times in this file, and the
# reviewer's g-stg-l mutant rotted on exactly that mistake one round ago (a count of an idiom that recurred).
anchor='	case openRefusedALink(err):'
if [ "$(grep -cxF "${anchor}" "${s}")" != "1" ]; then
    echo "mutant g-pt-k-vanished: shredFile's link-refusal branch is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# `return fmt.Errorf(` -> `causes = append(causes, fmt.Errorf(`, inside that branch only, with the closing
# paren balanced by the extra `)` at the end of the composed message. The message text itself is untouched:
# what this mutant deletes is the RETURN, which is the half that makes the refusal mean anything.
perl -0pi -e 's#(\Q	case openRefusedALink(err):\E\n.*?)\Q		return fmt.Errorf("%s: is a SYMLINK%s\E#${1}\t\tcauses = append(causes, fmt.Errorf("%s: is a SYMLINK%s#s' "${s}"
perl -0pi -e 's#(\Q	case openRefusedALink(err):\E\n.*?)\Q			t.display, readlinkForOperator(t.display))\E#${1}\t\t\tt.display, readlinkForOperator(t.display))) // MUTANT g-pt-k-vanished: recorded, and the link unlinked anyway#s' "${s}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-pt-k-vanished' "${s}" || { echo "mutant g-pt-k-vanished: marker not present" >&2; exit 1; }
grep -qF 'causes = append(causes, fmt.Errorf("%s: is a SYMLINK%s' "${s}" ||
    { echo "mutant g-pt-k-vanished: the refusal is not recorded as a cause — the mutation did not land" >&2; exit 1; }
# The DELETION post-check, asked of THIS BRANCH ONLY. The negative lookahead stops the match crossing into the
# NEXT case, and it is there because the first version of this check did cross: `openFoundNothingWritable`'s
# branch below has a `return fmt.Errorf` of its own, so a plain `.*?` reported the return as surviving when it
# had not — the mutation had landed and the script refused to apply. It failed loudly, which is the right
# direction, but a post-check that cannot tell which branch it is reading is not a post-check.
if perl -0ne 'exit(/case openRefusedALink\(err\):(?:(?!\n\tcase ).)*?return fmt\.Errorf/s ? 0 : 1)' "${s}"; then
    echo "mutant g-pt-k-vanished: the link branch's early return SURVIVES — the mutation did not land." >&2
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
# The Lstat oracle is what turns the unlink into a nil, so it must survive too — this mutant's effect depends
# on it, and if it went the gate would red for the oracle's absence instead.
grep -qF 'if _, serr := t.lstat(); serr != nil {' "${s}" ||
    { echo "mutant g-pt-k-vanished: over-applied — the absence oracle was disturbed" >&2; exit 1; }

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
