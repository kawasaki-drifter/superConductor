#!/usr/bin/env sh
# MUTANT (G-AA-a) — 24LOADOUT-P6 VERBATIM: THE CHEAP REMOTE FACT INHERITS THE EXPENSIVE LOCAL ONE'S CACHE.
#
# This is not an invented defect. It is the defect that SHIPPED, and NewAttesting's own doc comment
# describes it: "24LOADOUT-P4 joined them and put BOTH inside the `verify` seam — which verifyOnce caches
# for the process lifetime … So the far end inherited that cache by sharing a seam with it: measured by the
# prover as ask #1 200 from artefact A, the engine's artefact changed under the running appliance, ask #2
# 200 from artefact B, /api/tags asked ONCE in total and two generations driven."
#
# WHY A REAL PERSON SHIPS IT: the engine round trip is a network call inside the hot path of every ask, and
# a per-(name,digest) cache is the ordinary way to stop paying for the same fact twice. The Router already
# has that cache, already has its mutex, and already has the exact key shape. Reusing it is four lines and
# reads as an optimisation, not a weakening — which is why it went out once already.
#
# ⭐ AND IT IS A LIFETIME, NOT A STRENGTH. The check is not removed, not weakened and not skipped; it runs,
# fully, on the first Serve of the process. Under launchd KeepAlive that process lives for weeks. THE
# BINDING IS NOT WEAK, IT IS EXPIRED — which is precisely why AA-1 is a two-ask property and why no mutation
# that deletes the check could stand in for this one.
#
# EXPECTED: G-AA-a RED (ARM CHANGED serves both asks with the engine's artefact swapped between them).
# G-AA-b and G-AA-c stay GREEN — each drives one ask per cell, so the cache never bites there, and that
# asymmetry is what makes this red attributable to AA-1's clock and not to the binding's depth.
set -eu
f=services/router/router.go

# --- Both halves of the precondition, asserted against CODE before anything is destroyed -----------------
if [ "$(grep -cF 'if err := r.establish(e.Name, e.Digest); err != nil {' "${f}")" -ne 1 ]; then
    echo "g-aa-a-the-far-end-inherits-the-local-cache: expected exactly one uncached establish call in ${f}." >&2
    echo "    Re-author against the current shape." >&2
    exit 1
fi
# THE PROPERTY BEING DESTROYED, ASSERTED FIRST: the shipped far end runs on EVERY Serve. If it is already
# routed through a cache, this mutant is joining a boundary rather than introducing one and its red would
# not be attributable.
if grep -qF 'func (r *Router) establishOnce(' "${f}"; then
    echo "g-aa-a-the-far-end-inherits-the-local-cache: the far end is ALREADY cached in this tree, so this" >&2
    echo "    mutant is not what introduces the per-boot lifetime. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'r.verified[key]' "${f}"; then
    echo "g-aa-a-the-far-end-inherits-the-local-cache: verifyOnce's cache map is not in this tree, so the" >&2
    echo "    mutation cannot reuse it and this is not the product this mutant attacks." >&2
    exit 1
fi

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
	if r.establish != nil {
		if err := r.establish(e.Name, e.Digest); err != nil {
GOEOF
cat >"${new}" <<'GOEOF'
	if r.establish != nil {
		// MUTANT (24LOADOUT-P6): the far end is a metadata round trip in the hot path of every ask, and
		// the answer for a given (name, pinnedDigest) does not change — so pay for it once per boot, the
		// same way the local end already does. One cache, one mutex, one key shape, no new state.
		if err := r.establishOnce(e.Name, e.Digest); err != nil {
GOEOF

OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

cat >>"${f}" <<'GOEOF'

// establishOnce is the MUTANT's per-boot cache for the far end of the artefact binding. It reuses the
// Router's existing verification map under a distinct key space, so the engine is asked at most once per
// (name, pinnedDigest) for the process lifetime — exactly the lifetime verifyOnce gives the local end.
func (r *Router) establishOnce(name, pinnedDigest string) error {
	key := "establish\x00" + name + "\x00" + pinnedDigest

	r.mu.Lock()
	if v, ok := r.verified[key]; ok {
		r.mu.Unlock()
		<-v.done
		return v.err
	}
	v := &verification{done: make(chan struct{})}
	r.verified[key] = v
	r.mu.Unlock()

	v.err = r.establish(name, pinnedDigest)
	close(v.done)
	return v.err
}
GOEOF

# --- Verify against CODE, both halves --------------------------------------------------------------------
if ! grep -qF 'if err := r.establishOnce(e.Name, e.Digest); err != nil {' "${f}"; then
    echo "g-aa-a-the-far-end-inherits-the-local-cache: Serve does not call the cached far end — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'if err := r.establish(e.Name, e.Digest); err != nil {' "${f}"; then
    echo "g-aa-a-the-far-end-inherits-the-local-cache: the UNCACHED call is still in Serve, so the far end" >&2
    echo "    still runs every time and the per-boot lifetime was not introduced." >&2
    exit 1
fi
# ⭐ THE LIFETIME IS THE MUTATION, AND A SELF-CHECK THAT ONLY ASKED "WAS THE CALL RENAMED" WOULD PASS OVER A
# WRAPPER THAT CACHES NOTHING. The cache must actually be consulted.
if ! grep -A 8 -F 'func (r *Router) establishOnce(' "${f}" | grep -qF 'if v, ok := r.verified[key]; ok {'; then
    echo "g-aa-a-the-far-end-inherits-the-local-cache: establishOnce does not consult the cache, so the far" >&2
    echo "    end still runs on every Serve and this mutant weakened nothing." >&2
    exit 1
fi
if ! grep -A 16 -F 'func (r *Router) establishOnce(' "${f}" | grep -qF 'r.verified[key] = v'; then
    echo "g-aa-a-the-far-end-inherits-the-local-cache: establishOnce never POPULATES the cache, so every" >&2
    echo "    Serve misses it and the process-lifetime answer is never actually reused." >&2
    exit 1
fi
