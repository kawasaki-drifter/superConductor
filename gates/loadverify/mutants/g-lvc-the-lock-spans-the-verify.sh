#!/usr/bin/env sh
# MUTANT for G-LVc (A VERIFY THAT HAS NOT RETURNED DOES NOT WEDGE AN UNRELATED TAG — LV-3,
# gates/loadverify/CONTRACT.md, OPEN-FINDINGS 24COST-P7, HIGH, prover pass 47, property (2) of two).
# THE DEFECT EXACTLY AS IT SHIPPED: the lock's EXTENT, restored.
#
# THE DEFECT: `verifyOnce` takes `r.mu` — the Router's ONLY mutex — and holds it across the whole of
# `r.verify` with a deferred unlock. So ONE artefact whose verify does not return wedges verification for
# EVERY tag, for the process lifetime.
#
# MEASURED by the prover: a real `router.NewVerifying`, two independent entries, the healthy one carrying a
# 2-second `context.WithTimeout` — **`healthy, unrelated tag: DID NOT RETURN within 10s`**. The caller's
# deadline cannot rescue it, because `sync.Mutex.Lock` is not context-aware; a `select` on a `ctx.Done()` the
# lock never consults is not a timeout, it is a comment.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, AND WHY IT IS THE MOST ORDINARY BUG IN THIS FILE. `lock; defer unlock`
# at the top of a function is the correct habit almost everywhere and it is what a reviewer's eye reads as
# *safe*. The cache it guards genuinely does need a lock. **What is wrong is not the lock, it is what fell
# INSIDE it** — and the thing that fell inside is a ~9-second Merkle hash over an artefact on disk, which is
# to say an unbounded call into the filesystem under the process's only mutex. Nothing about the shape says
# so: the call is one line, it is named `verify`, and it sits between two map operations that plainly belong
# together.
#
# IT IS ALSO WHAT THE CONTRACT'S OWN WORDS INVITE. *"Once per (tag, manifest-digest)"* is a statement about
# how OFTEN the hash runs. It never said, and never meant, that one artefact's hash is a global barrier —
# but a mutex held across the call satisfies the sentence exactly, and that is how the two got welded
# together in the first place.
#
# AND A WEDGE IS NOT A FAIL-CLOSED. `docs/00` §3 says fail CLOSED; a call that never returns has not failed
# closed, it has not failed at all — no error, no exit code, no log line, no crash, and under launchd
# `KeepAlive` no restart either. The appliance answers no question again, and `docs/00` §5 leaves the
# operator no terminal to find out why.
#
# WHAT IS DELIBERATELY LEFT INTACT, because it is what makes this mutant the FINDING and not a rewrite: the
# per-key `verification` value, its completion channel, the insertion before the verify, and the whole
# twenty-five-line doc comment that says THE LOCK IS NOT WRONG, ITS EXTENT WAS and cites the prover's
# measurement. **The `// OUTSIDE THE LOCK, DELIBERATELY` comment is left sitting directly above a call that
# is now inside it** — docs/04 #5 at its purest, and exactly how this shipped.
#
# EFFECT: with one tag's verify in flight and not returning, a request for an UNRELATED capability's tag does
# not return within G-LVc's 8 s bound -> G-LVc RED on its `!returned` branch. G-LVd stays GREEN: the racers
# for the same key still queue behind one verify and step (2) still runs exactly once, which is the whole
# asymmetry — the mutant restores the defect and keeps the property the defect was paying for.
set -eu

f="services/router/router.go"
[ -f "${f}" ] || { echo "mutant g-lvc-lock-spans-verify: ${f} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the exact extent being widened.
if [ "$(grep -cF 'func (r *Router) verifyOnce(name, pinnedDigest string) error {' "${f}")" != "1" ]; then
    echo "mutant g-lvc-lock-spans-verify: verifyOnce is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	v.err = r.verify(name, pinnedDigest)' "${f}")" != "1" ]; then
    echo "mutant g-lvc-lock-spans-verify: the verify call is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	r.mu.Unlock()' "${f}")" != "1" ]; then
    echo "mutant g-lvc-lock-spans-verify: the unlock that ENDS the map's critical section is not where this" >&2
    echo "  mutant expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's{\Q	r.mu.Lock()\E\n\Q	if v, ok := r.verified[key]; ok {\E\n\Q		r.mu.Unlock()\E\n\Q		<-v.done\E\n\Q		return v.err\E\n\Q	}\E\n\Q	v := &verification{done: make(chan struct{})}\E\n\Q	r.verified[key] = v\E\n\Q	r.mu.Unlock()\E\n}{\tr.mu.Lock()\n\tdefer r.mu.Unlock() // MUTANT g-lvc-lock-spans-verify: once per (tag, digest), and once at a time\n\tif v, ok := r.verified[key]; ok {\n\t\t<-v.done\n\t\treturn v.err\n\t}\n\tv := &verification{done: make(chan struct{})}\n\tr.verified[key] = v\n}' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g-lvc-lock-spans-verify' "${f}" || {
    echo "mutant g-lvc-lock-spans-verify: marker absent" >&2; exit 1; }
if [ "$(grep -cxF '	defer r.mu.Unlock() // MUTANT g-lvc-lock-spans-verify: once per (tag, digest), and once at a time' "${f}")" != "1" ]; then
    echo "mutant g-lvc-lock-spans-verify: the deferred unlock was not installed exactly once" >&2
    exit 1
fi
# THE PROOF THE EXTENT ACTUALLY WIDENED, and it is structural rather than textual: there must no longer be a
# bare `r.mu.Unlock()` anywhere between the lock and the verify call. A mutant that merely ADDED a defer
# while leaving the explicit unlock in place would release the mutex before the verify — the product would
# be unchanged in behaviour and would also double-unlock and panic.
if grep -qxF '	r.mu.Unlock()' "${f}"; then
    echo "mutant g-lvc-lock-spans-verify: an explicit unlock SURVIVES in verifyOnce — the critical section" >&2
    echo "  still ends before the verify, so the mutation did not land" >&2
    exit 1
fi
if ! awk '/func \(r \*Router\) verifyOnce/{inf=1} inf && /defer r.mu.Unlock\(\)/{d=1} inf && d && /v.err = r.verify\(name, pinnedDigest\)/{print "held"; exit}' "${f}" | grep -q held; then
    echo "mutant g-lvc-lock-spans-verify: the verify call is not inside the deferred unlock's scope — this" >&2
    echo "  mutant claims the lock now SPANS the verify and it does not" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE PER-KEY SERIALISATION MUST SURVIVE, ALL OF IT. That is LV-4 and G-LVd's subject: if the completion
#    channel or the insert-before-verify went too, G-LVd would red alongside G-LVc and the RED would be
#    shared between the two halves of one property — which is the exact reading the pair exists to foreclose.
if ! grep -qF 'v := &verification{done: make(chan struct{})}' "${f}"; then
    echo "mutant g-lvc-lock-spans-verify: over-applied — the per-key verification value (LV-4) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	r.verified[key] = v' "${f}"; then
    echo "mutant g-lvc-lock-spans-verify: over-applied — the cache insertion (LV-4) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	close(v.done)' "${f}"; then
    echo "mutant g-lvc-lock-spans-verify: over-applied — the completion channel's close (LV-4) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '		<-v.done' "${f}"; then
    echo "mutant g-lvc-lock-spans-verify: over-applied — the racer's wait on the completion channel was" >&2
    echo "  disturbed" >&2
    exit 1
fi
#  - THE VERIFY SEAM AND ITS WIRING MUST SURVIVE. A mutant that unhooked step (2) would red G-LVa, which is
#    a different obligation in the same unit (glva-unwire-step2-serve.sh is that mutant).
if ! grep -qF 'if err := r.verifyOnce(e.Name, e.Digest); err != nil {' "${f}"; then
    echo "mutant g-lvc-lock-spans-verify: over-applied — Serve's call into step (2) (G-LVa) was disturbed" >&2
    exit 1
fi
#  - and nothing outside the Router is touched. The finding is the extent of one mutex in one function; a
#    perturbation reaching the store would put this RED in bounded-read's ledger instead.
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${f}" || true)" ]; then
    echo "mutant g-lvc-lock-spans-verify: the mutation touched files other than ${f}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: the critical section is re-shaped, so this is a small block and not one line. The numbers
# are MEASURED, not estimated — pinned at 24COST-P7's acceptance against the source as it then stood.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" -gt 9 ] || [ "${added}" -gt 8 ]; then
    echo "mutant g-lvc-lock-spans-verify: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation re-shapes exactly the map's critical section:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-lvc-lock-spans-verify: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-lvc-lock-spans-verify applied: one artefact's hash is the Router's global barrier again"
