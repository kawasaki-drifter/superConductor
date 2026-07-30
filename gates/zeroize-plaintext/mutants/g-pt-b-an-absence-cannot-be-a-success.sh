#!/usr/bin/env sh
# MUTANT (G-PT-b) — THE APPLIANCE THAT CAN NEVER COMPLETE A ZEROIZE.
#
# `shredFile`'s verdict has three outcomes: the entry is gone (nil), the entry cannot be examined (refuse,
# cause joined), the entry is still there (refuse). This deletes the FIRST — so an absence, which is the
# outcome the whole function exists to produce, falls through to the STILL-THERE refusal, and every perfectly
# clean destruction reports that the mission's plaintext survived it.
#
# The slip is one arm of a switch and it is entirely ordinary: the oracle's two non-error answers read as
# "found it" and "something went wrong", and forgetting that ABSENCE IS THE SUCCESS SIGNAL is the mistake this
# codebase already makes in both directions. Nothing about the mutated code looks wrong — the refusal message
# is honest, the causes are joined, the type says it can fail.
#
# What it costs is everything: every clean shred refuses, so Scrub refuses, so Zeroize refuses, so
# cryptoshred records the working plaintext as a survivor on a mission that was destroyed perfectly, and
# /v1/operator/zeroize answers 500 to every operator who ever fires it. An operator who cannot destroy a
# box they are about to lose has the WORST version of 24ZERO-P3, not a cautious one — which is why the
# anti-vacuity half is not a formality (gates/zeroize-plaintext/CONTRACT.md §3, rows 2 and 6).
#
# RE-AUTHORED 2026-07-30 at the acceptance of `24STAGE-P9`. ROT CLASS: **A RESHAPED PRODUCER ROTS ITS GATES**
# — the law arriving on schedule, and the builder enumerated this one himself (REPORT §4). Obligation 17 had
# to move the ORACLE, because through a pinned directory descriptor there is no `os.FileInfo` to hand back
# without inventing one: `if _, serr := t.lstat(); errors.Is(serr, fs.ErrNotExist) { return nil }` became
# `present, serr := t.entryPresent()` and a switch, with THE SAME COMMENT now sitting on `case !present`.
#
# **THE PROPERTY DID NOT MOVE. ONLY ITS SPELLING DID** — which is why this is re-authored against the new
# shape rather than retired, and why the effect is stated in terms of the OUTCOME (a clean shred refuses) and
# not of the line. The one thing that DID change is where an absence now lands: it used to fall into "it
# cannot be confirmed gone" and it now falls into "IS STILL THERE after the shred", so the mutated appliance
# does not merely decline to certify the destruction, it asserts the plaintext survived. Strictly louder and
# strictly more wrong, and G-PT-b reds on either.
#
# G-PT-b must go RED.
set -eu

s="services/knowledge/seal_db.go"
[ -f "${s}" ] || { echo "g-pt-b-an-absence-cannot-be-a-success: ${s} missing" >&2; exit 1; }

# ANCHORED ON THE SITE — the oracle's whole decision, matched as one block, so that a mutation which merely
# edits the comment above it cannot pass for this one and so that a further reshaping ROTS LOUDLY here rather
# than silently landing somewhere adjacent.
if ! perl -0ne 'exit(index($_, "	present, serr := t.entryPresent()\n	switch {\n	case serr != nil:\n") >= 0 ? 0 : 1)' "${s}"; then
    echo "g-pt-b-an-absence-cannot-be-a-success: the verdict oracle is not the shape this mutant expects —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	case !present:' "${s}")" != "1" ]; then
    echo "g-pt-b-an-absence-cannot-be-a-success: the oracle's SUCCESS arm is not where this mutant expects" >&2
    echo "  it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The success arm goes. `present` becomes `_` in the same edit, because Go refuses to compile an unused
# variable and a compile-fail RED certifies nothing — the deletion is still ONE DECISION ("an absence is not
# a success"), expressed in the two places the language requires it to be expressed.
perl -0pi -e 's#\Q	present, serr := t.entryPresent()\E\n\Q	switch {\E\n\Q	case serr != nil:\E\n(\Q		return fmt.Errorf("%s: it cannot be confirmed gone: %w", t.display, errors.Join(append(causes, serr)...))\E\n)\Q	case !present:\E\n\Q		return nil // observed absent: whatever the attempts above said, the plaintext is not there\E\n\Q	}\E\n#\t_, serr := t.entryPresent() // MUTANT g-pt-b: absence is no longer the success signal\n\tif serr != nil {\n$1\t}\n#' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# The paragraph above the oracle — "AND THIS IS THE ORACLE, WHICH IS WHY IT GOES THROUGH THE PIN TOO" — and
# `statToPresence`'s own comment about the three answers BOTH survive this mutation intact. The file still
# says it distinguishes an absence from a survivor. That is docs/04 #5, so nothing below reads a comment.
if grep -qF 'observed absent: whatever the attempts above said' "${s}"; then
    echo "g-pt-b-an-absence-cannot-be-a-success: mutation did not apply — an observed absence is still nil" >&2
    exit 1
fi
if ! grep -qF 'MUTANT g-pt-b: absence is no longer the success signal' "${s}"; then
    echo "g-pt-b-an-absence-cannot-be-a-success: mutation did not apply — the marker is absent" >&2
    exit 1
fi
if grep -qxF '	case !present:' "${s}"; then
    echo "g-pt-b-an-absence-cannot-be-a-success: the oracle's success arm SURVIVES — the mutation did not land" >&2
    exit 1
fi

# Over-application, positionally: the STILL-THERE refusal is G-PT-a's subject and must survive — it is also
# what this mutant's effect now depends on, so if it went the gate would red for its absence instead. The
# "I could not tell" arm is G-PT-f's and must survive. And the ORACLE ITSELF must still be CALLED, or this
# stops being "an absence is not a success" and becomes "nothing is observed at all" (G-PT-c's subject).
if ! grep -qF 'IS STILL THERE after the shred' "${s}"; then
    echo "g-pt-b-an-absence-cannot-be-a-success: over-applied — the still-there refusal (G-PT-a) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'it cannot be confirmed gone' "${s}"; then
    echo "g-pt-b-an-absence-cannot-be-a-success: over-applied — the cannot-tell refusal (G-PT-f) was disturbed" >&2
    exit 1
fi
if ! grep -qF 't.entryPresent()' "${s}"; then
    echo "g-pt-b-an-absence-cannot-be-a-success: over-applied — the oracle is no longer consulted at all" >&2
    exit 1
fi
# statToPresence and the pinned fstatat are what MAP an lstat outcome onto the three answers. They are a
# different decision with their own gates (G-PT-f, G-PT-e), and a perturbation reaching them would share this
# RED out between two findings.
if ! grep -qF 'func statToPresence(_ os.FileInfo, err error) (bool, error) {' "${s}"; then
    echo "g-pt-b-an-absence-cannot-be-a-success: over-applied — the presence mapping (G-PT-f) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if errors.Is(err, fs.ErrNotExist) {' "${s}"; then
    echo "g-pt-b-an-absence-cannot-be-a-success: over-applied — the observation's absence arm (G-PT-f) was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: the seven-line oracle becomes four, in this file only. -5/+2 and not -6/+3, because the
# refusal's own `fmt.Errorf` line is re-emitted CHARACTER FOR CHARACTER and git reports it as context.
# MEASURED, not counted by hand — REPORT-24STAGE-P5-builder.md's rule: assert the GIT shape, not the shape
# you imagined.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "5" ] || [ "${added}" != "2" ]; then
    echo "g-pt-b-an-absence-cannot-be-a-success: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation deletes exactly the oracle's success arm:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "g-pt-b-an-absence-cannot-be-a-success: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-b-an-absence-cannot-be-a-success: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "g-pt-b applied: an absence is no longer the success signal, so every clean shred reports a survivor"
