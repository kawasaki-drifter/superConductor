#!/usr/bin/env sh
# MUTANT (G-LVb) — fold a per-request blob-content hash into the load path, giving step (1) teeth.
#
# G-LVb asserts that step (1) ALONE (router.New, no verify seam) is BLIND to in-place blob corruption:
# it serves a tag whose named blob was corrupted with the manifest untouched. That blindness is what
# makes G-LVa's refusal mean something (the catch is step (2)'s work, not step (1) over-firing) AND it
# guards the operator's H1 cost decision — step (2) runs once per (tag, manifest-digest), NOT a blob
# hash on every request (~9 s/request, rejected on the merits, docs/01 §2.3 H1).
#
# This mutant folds a content hash into `Available`, which router.resolve consults on EVERY request
# (resolve -> r.available -> skip if false). A corrupted blob then reads Available == false, resolve
# drops the entry, and router.New's Serve refuses with "no eligible, available model" — step (1)'s path
# has grown teeth over blob content. EFFECT the gate observes: G-LVb's serve of the corrupted blob, which
# it requires to SUCCEED, now fails -> RED. This is the verification-as-availability antipattern (§2.3:
# "verification is a load-time act, never an availability act") and the per-request-cost posture in one.
#
# It ADDS the content check while leaving the presence-and-size guard intact (distinct from gstored,
# which REPLACES it), so it reds by EFFECT, not compile. G-LVa stays green: its genuine artefact still
# passes verifyBlob (Available == true, serves) and its corrupted case still refuses (now at Available
# rather than at step (2)); --apply-all checks only G-LVb's pattern for this mutant regardless.
set -eu

perl -0pi -e 's/(\t\tif err != nil \|\| info\.Size\(\) == 0 \{\n\t\t\treturn false\n\t\t\}\n)/$1\t\tif s.verifyBlob(b.Digest) != nil {\n\t\t\treturn false\n\t\t}\n/' services/inference/ollama_store.go

# Verify against CODE (docs/04 #5): the per-request content hash must be present AND the original
# presence-and-size guard must still be there (this ADDS teeth, it does not swap the presence check out).
if ! grep -q 'if s.verifyBlob(b.Digest) != nil {' services/inference/ollama_store.go; then
    echo "glvb: the per-request content hash was not folded into Available — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'if err != nil || info.Size() == 0 {' services/inference/ollama_store.go; then
    echo "glvb: the presence-and-size guard was lost — mutation applied to the wrong site" >&2
    exit 1
fi
exit 0
