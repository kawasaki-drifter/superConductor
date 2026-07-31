#!/usr/bin/env sh
# MUTANT for G-STOREp, THE OPERATOR-SYMLINK CONTROL — THE SAME QUESTION, ONE COMPONENT HIGHER.
# gates/STORE/CONTRACT.md (the PLACEMENT call), G-STG-v one unit over, OPEN-FINDINGS 24SEC-6's own
# caveat: *"pinnedDirOpenFlags … would refuse a symlinked blobs outright rather than
# resolve-once-then-pin — a real decision with a real consequence … and it is the reviewer's."*
#
# THIS MUTANT IS NOT A DEFECT ARM AND IT IS NOT DECORATIVE. G-STOREp has five arms; three observe the
# finding and two constrain the FIX, and the two that constrain the fix are exactly the clauses no
# defect-arm mutant reaches. A gate whose green controls are certified by nothing is a gate that can be
# weakened into "refuse anything that smells of a link" without a single mutant noticing — and that
# widening was MEASURED to brick the appliance on its own operating system (REVIEW-24SEC-6-24SEC-7-gate
# §3, shape 3: `EvalSymlinks(root) != Clean(root)` refused a completely ordinary store, because
# /var → private/var puts a link above every store path on macOS). N separately-perturbable clauses need
# N mutants, and a CONTROL is a clause.
#
# THE DEFECT: `derivedDir` gains four lines that ask the same entry-kind question about `s.root` itself.
# The appliance's own derivation is still checked, exactly as it is today, with the same refusal — this
# mutant ADDS a check rather than removing one, which is what makes it the control's mutant. The line
# G-STOREp's header draws is: everything AT and ABOVE `<root>` is the OPERATOR'S OWN CONFIGURATION and
# keeps working; everything the appliance DERIVES below it is not the operator's to redirect. Moving
# that line up by one component is the whole mutation.
#
# WHAT IT COSTS: an operator keeping models on a second disk points `~/.ollama/models` at that disk.
# Under this mutation the box serves nothing — `Available` returns false for every tag, `Resolve`,
# `Open` and `VerifyArtefact` all refuse, and the refusal is about a symlink the operator installed
# deliberately and that no finding has ever objected to. docs/00 §1's appliance does not come up.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, and it is the likeliest OVER-correction this fix has: it is one
# `if` block, it reads in a diff as *more* security not less, it makes every defect arm in this file
# greener rather than redder, and the sibling unit's `pinnedDirOpenFlags` really is
# `O_RDONLY|O_NOFOLLOW|O_DIRECTORY` — so an engineer copying the template one unit over, which is what
# both rows instruct, lands here by default. Nothing in the product's own tests, in gates/bounded-read,
# or in the three defect arms above says a word against it. Only the control does.
#
# WHAT IT MUST NOT RED: the three DEFECT arms of G-STOREp (their store roots are ordinary directories,
# so the added check never fires — if it did, this mutant would be perturbing the finding rather than
# the placement), the UNPROVISIONED-BOOT control (an absent root gives an Lstat error, which this check
# steps over deliberately: refusing there would red two controls with one mutation and attribute to
# neither), and every other gate in the tree.
set -eu

s="services/inference/ollama_store.go"
[ -f "${s}" ] || { echo "mutant gstorep-above-the-root: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: derivedDir, then its exact first two lines.
if [ "$(grep -cF 'func (s *OllamaStore) derivedDir(name string) (string, error) {' "${s}")" != "1" ]; then
    echo "mutant gstorep-above-the-root: derivedDir is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	dir := filepath.Join(s.root, name)' "${s}")" != "1" ]; then
    echo "mutant gstorep-above-the-root: derivedDir's join is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	fi, err := os.Lstat(dir)' "${s}")" != "1" ]; then
    echo "mutant gstorep-above-the-root: derivedDir's Lstat is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The delimiter is `|`: the replacement carries a Go comment (`#` would terminate the pattern at the
# first `//`) and braces (`{}` would make perl count them).
perl -0pi -e 's|\Q	dir := filepath.Join(s.root, name)
	fi, err := os.Lstat(dir)
\E|\tdir := filepath.Join(s.root, name)\n\t// MUTANT gstorep-above-the-root: the same question, ONE COMPONENT HIGHER.\n\tif ri, rerr := os.Lstat(s.root); rerr == nil \&\& !ri.IsDir() {\n\t\treturn "", fmt.Errorf("inference: the store root %s is not an ordinary directory (it is %s)", s.root, ri.Mode().Type())\n\t}\n\tfi, err := os.Lstat(dir)\n|' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# derivedDir's doc comment carries the paragraph titled "WHERE THE LINE IS DRAWN, AND IT IS THE
# REVIEWER'S CALL", including "an operator keeping models on a second disk points the root at that disk,
# and both shapes of that (a symlinked ancestor, and the root ITSELF a symlink) are admitted". It
# survives this mutation verbatim, directly above the four lines that stop admitting them. The mutated
# tree contradicts its own doc comment in the function the comment is attached to. Nothing below reads
# a comment.
grep -qF 'MUTANT gstorep-above-the-root' "${s}" || {
    echo "mutant gstorep-above-the-root: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDir(/,/^}/p' "${s}" | grep -c 'os.Lstat(s.root)')" != "1" ]; then
    echo "mutant gstorep-above-the-root: the question about the ROOT was not installed exactly once in" >&2
    echo "  derivedDir — the mutation did not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDir(/,/^}/p' "${s}" | grep -c 'the store root %s is not an ordinary directory')" != "1" ]; then
    echo "mutant gstorep-above-the-root: the widened refusal was not installed" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE APPLIANCE'S OWN DERIVATION IS STILL CHECKED, unchanged. This mutant ADDS a refusal; if it also
#     removed the real one, it would red the three defect arms and certify the control of nothing.
if ! grep -qxF '	fi, err := os.Lstat(dir)' "${s}"; then
    echo "mutant gstorep-above-the-root: over-applied — derivedDir's own Lstat was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	case !fi.IsDir():' "${s}"; then
    echo "mutant gstorep-above-the-root: over-applied — the entry-kind refusal was disturbed; this" >&2
    echo "  mutant widens the rule and removes nothing" >&2
    exit 1
fi
# (b) THE ENOENT TOLERANCE STAYS, at BOTH levels. The added check is deliberately conditioned on
#     `rerr == nil`: an absent root must still be tolerated, or this mutant would red the
#     unprovisioned-boot control as well and its RED would attribute to two controls at once.
if ! grep -qxF '	case os.IsNotExist(err):' "${s}"; then
    echo "mutant gstorep-above-the-root: over-applied — derivedDir's ENOENT tolerance was disturbed" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) derivedDir(/,/^}/p' "${s}" | grep -c 'rerr == nil')" != "1" ]; then
    echo "mutant gstorep-above-the-root: the added check is not conditioned on the root EXISTING; as" >&2
    echo "  written it would red the unprovisioned-boot control too and attribute to two clauses" >&2
    exit 1
fi
# (c) Both call sites still derive through it, so the widening really is reached by both routes.
if [ "$(sed -n '/^func (s \*OllamaStore) blobPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("blobs")')" != "1" ]; then
    echo "mutant gstorep-above-the-root: over-applied — blobPath's derivation was disturbed" >&2
    exit 1
fi
if [ "$(sed -n '/^func (s \*OllamaStore) manifestPath(/,/^}/p' "${s}" | grep -c 's.derivedDir("manifests")')" != "1" ]; then
    echo "mutant gstorep-above-the-root: over-applied — manifestPath's derivation was disturbed" >&2
    exit 1
fi
# (d) NewOllamaStore still makes no filesystem call — this is a USE-side widening, not a placement change.
if ! grep -qxF '	return &OllamaStore{root: root}, nil' "${s}"; then
    echo "mutant gstorep-above-the-root: over-applied — NewOllamaStore was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstorep-above-the-root: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: nothing removed — that is the point of this one — and four lines in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ] || [ "${added}" != "4" ]; then
    echo "mutant gstorep-above-the-root: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation ADDS exactly the refusal one component higher and removes nothing:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstorep-above-the-root: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstorep-above-the-root applied: the operator's own root is now the appliance's to refuse"
