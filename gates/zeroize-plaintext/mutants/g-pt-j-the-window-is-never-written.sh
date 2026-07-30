#!/usr/bin/env sh
# MUTANT for G-PT-j (the bounded overwrite is still an overwrite — 24STAGE-P5). The builder's defect class 1.
#
# THE DEFECT: a bare os.Remove with extra steps. The buffer is fixed, the random bytes are read, the loop
# advances, Sync runs, the unlink happens and the report is nil — and nothing is ever written to the file. It
# is the cheapest way to satisfy a bound on the working set, it passes every allocation assertion, and it
# leaves the mission's plaintext on the medium until something else happens to write over it. That is
# 24STAGE-P2 — the finding this whole unit exists for (CONTRACT.md §1) — reintroduced by deleting one call.
#
# EFFECT: the mission canary is readable at the START, the MIDDLE and the END of the artefact through a
# descriptor held open across the unlink -> G-PT-j RED.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-pt-j-window-never-written: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if _, werr := f.WriteAt(buf[:n], off); werr != nil {' "${f}")" != "1" ]; then
    echo "mutant g-pt-j-window-never-written: the overwrite's write is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		if _, werr := f.WriteAt(buf[:n], off); werr != nil {\E\n\Q			return fmt.Errorf("the overwrite failed at offset %d of %d: %w", off, size, werr)\E\n\Q		}\E#\t\t// MUTANT g-pt-j-window-never-written: the window is filled from crypto\/rand and NEVER written back —\n\t\t// a bare os.Remove with extra steps, and the plaintext stays on the medium.#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-pt-j-window-never-written' "${f}" || { echo "mutant g-pt-j-window-never-written: marker not present" >&2; exit 1; }
# The DELETION post-check: the write must be GONE. A mutation that did not land looks exactly like one that did.
if grep -qF 'f.WriteAt(buf[:n], off)' "${f}"; then
    echo "mutant g-pt-j-window-never-written: the overwrite SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application: the unlink and the Lstat oracle must be untouched, or this reds G-PT-a/G-PT-b instead —
# the artefact must still be REMOVED and still be reported clean. That is what makes this mutant the
# "unlinked but never overwritten" defect rather than "the shred stopped working".
if ! grep -qF 'if rerr := os.Remove(path); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {' "${f}"; then
    echo "mutant g-pt-j-window-never-written: over-applied — the unlink was disturbed" >&2
    exit 1
fi
if ! grep -qF 'window := int64(shredWindowBytes)' "${f}"; then
    echo "mutant g-pt-j-window-never-written: over-applied — the fixed window was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: three lines out, two in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "3" ] || [ "${added}" != "2" ]; then
    echo "mutant g-pt-j-window-never-written: the mutation's diff against HEAD is -${removed}/+${added} lines;" >&2
    echo "  the intended mutation removes the three-line write and adds a two-line marker:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-pt-j-window-never-written: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-pt-j-window-never-written applied: the artefact is unlinked and never overwritten"
