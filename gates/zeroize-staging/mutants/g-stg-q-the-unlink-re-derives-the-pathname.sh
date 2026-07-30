#!/usr/bin/env sh
# MUTANT for G-STG-q (the unlink and the verdict resolve through the pin too — obligation 11, CONTRACT.md
# §12a, OPEN-FINDINGS 24STAGE-P7). THE FIX THAT CLOSED ONLY THE OPEN, which is the failure the builder's own
# commit message names: "a fix that closed only the open would leave THIS call reading a foreign object".
#
# THE DEFECT: `destructionTarget.remove` stops resolving through the pinned directory descriptor and goes
# back to `os.Remove` on the re-derived absolute path. Every intermediate component is re-resolved by the
# kernel at that call, so a directory swapped between the OPEN and the UNLINK points the same name somewhere
# else — and the destruction unlinks the operator's own file, having correctly overwritten the mission's.
# The bytes it destroyed were the right ones; the DELETION was of somebody else's data.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: `openForWrite`, `remove` and `lstat` are three methods precisely so
# that one of them being left behind is visible, and this mutation is that oversight expressed once. It is
# also the smaller half of the shape 24STAGE-P7 measured: the prover's arm A had the operator's file
# overwritten AND unlinked; this has it unlinked with no warning and the refusal naming a path inside the
# staging directory.
#
# EFFECT: the swap lands mid-overwrite, os.Remove follows it out of the root and unlinks the operator's file
# -> G-STG-q RED on its finding arm, anti-vacuity control still green. G-STG-o stays GREEN under this
# mutation (its fixture never reaches the unlink — the pinned OPEN refuses first), which is the hole this
# gate was added at acceptance to close.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-stg-q-unlink-by-path: ${f} missing" >&2; exit 1; }

# The anchor is the pin branch of `remove`, and it is matched as a WHOLE METHOD BODY so that a mutation
# which merely edits the comment above it cannot pass for this one.
if ! perl -0ne 'exit(index($_, "func (t destructionTarget) remove() error {\n\tif t.root == nil {\n\t\treturn os.Remove(t.name)\n\t}\n\treturn t.root.Remove(t.name)\n}") >= 0 ? 0 : 1)' "${f}"; then
    echo "mutant g-stg-q-unlink-by-path: destructionTarget.remove is not the shape this mutant expects — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Qfunc (t destructionTarget) remove() error {\E\n\Q	if t.root == nil {\E\n\Q		return os.Remove(t.name)\E\n\Q	}\E\n\Q	return t.root.Remove(t.name)\E\n\Q}\E#func (t destructionTarget) remove() error {\n\t// MUTANT g-stg-q-unlink-by-path: the unlink re-derives the absolute pathname\n\treturn os.Remove(t.display)\n}#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-stg-q-unlink-by-path' "${f}" || { echo "mutant g-stg-q-unlink-by-path: marker absent" >&2; exit 1; }
if grep -qF 'return t.root.Remove(t.name)' "${f}"; then
    echo "mutant g-stg-q-unlink-by-path: the pinned unlink SURVIVES — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'return os.Remove(t.display)' "${f}")" != "1" ]; then
    echo "mutant g-stg-q-unlink-by-path: the pathname-resolved unlink was not installed exactly once" >&2
    exit 1
fi

# Over-application, and this is the whole discipline of this mutant: the OPEN and the ORACLE must both still
# go through the pin. If the open went, the destruction would never reach the unlink and the gate would red
# for g-stg-o's reason; if the oracle went as well, this would stop isolating the unlink.
if ! grep -qF 'return t.root.OpenFile(t.name, os.O_WRONLY|destructionOpenFlags, 0)' "${f}"; then
    echo "mutant g-stg-q-unlink-by-path: over-applied — the pinned OPEN was disturbed" >&2
    exit 1
fi
if ! grep -qF 'return t.root.Lstat(t.name)' "${f}"; then
    echo "mutant g-stg-q-unlink-by-path: over-applied — the pinned ORACLE was disturbed" >&2
    exit 1
fi
if ! grep -qF 'func (t destructionTarget) identityRefusal(fi os.FileInfo) error {' "${f}"; then
    echo "mutant g-stg-q-unlink-by-path: over-applied — the identity comparison was disturbed" >&2
    exit 1
fi
# ...and the unlink must still HAPPEN, or the anti-vacuity control reds instead of the finding arm.
if ! grep -qF 'if rerr := t.remove(); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {' "${f}"; then
    echo "mutant g-stg-q-unlink-by-path: over-applied — the call to remove() was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: the five-line method becomes three, in this file only.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "4" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-q-unlink-by-path: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces the pin branch of remove() with a pathname unlink (-4/+2):" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-q-unlink-by-path: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-q-unlink-by-path applied: the unlink resolves the collected pathname again"
