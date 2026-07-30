#!/usr/bin/env sh
# MUTANT for G-L23v (the sweep does not release a scratch something is SERVING OFF — 24SWEEP-P3, LIVENESS).
#
# THE DEFECT, restored verbatim as it shipped at f7cf8e9: `-force`. One word. The sweep's ownership test is
# `strings.HasPrefix(name, "sc-")` — the volume NAME, a proxy for a LIFETIME — and with -force the release verb
# stops being an observation of anything: it takes the volume out from under whatever is using it.
#
# MEASURED (prover pass 39): a live mission scratch at /Volumes/sc-p39live-5ab32e91 with an open read/write
# handle on work.db -> `detached=[/Volumes/sc-p39live-5ab32e91] errs=[]`, the mount point GONE, `write to the
# live open handle: input/output error`, device not attached — reported as a successfully released orphan. At
# shutdown that is not an I/O error but SILENT STALENESS: Close() -> Store.Close() -> Seal() reads the working
# file OFF that scratch, so everything since the last seal is never sealed and the at-rest store is stale with
# nothing saying so. The reach is the supervisor's own restart path (superd under launchd KeepAlive, scd spawned
# with no Setpgid and never watching its parent).
#
# WHY IT IS THE MUTATION ANYONE WRITES: -force is what makes a teardown reliable, and the mission's OWN teardown
# in ramscratch_darwin.go legitimately keeps it (there, this process is the holder and has already closed the
# store). Copying that verb into the sweep is one word and reads as consistency.
#
# The paragraph above the call — the three measured exit statuses and "this sweep never forces" — is left in
# place ON PURPOSE: a self-check that read it would report success over a sweep that forces, which is docs/04 #5.
#
# EFFECT: the live scratch the gate is serving off is detached and reported as a released orphan -> G-L23v RED.
set -eu

f="services/knowledge/scratch_sweep_darwin.go"
[ -f "${f}" ] || { echo "mutant g-l23v: ${f} missing" >&2; exit 1; }

anchor='		if out, derr := exec.Command("hdiutil", "detach", img.dev).CombinedOutput(); derr != nil { // #nosec G204 -- device node from hdiutil'"'"'s own output'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-l23v: the sweep's release verb not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		if out, derr := exec.Command("hdiutil", "detach", img.dev).CombinedOutput(); derr != nil {\E#\t\t// MUTANT g-l23v-force: 24SWEEP-P3 restored — the release verb observes nothing and takes the volume\n\t\t// out from under whatever is serving off it.\n\t\tif out, derr := exec.Command("hdiutil", "detach", "-force", img.dev).CombinedOutput(); derr != nil {#' "${f}"

# --- Verification, against CODE and by COUNT ------------------------------------------------------------
grep -qF 'MUTANT g-l23v-force' "${f}" || { echo "mutant g-l23v: marker not present after mutation" >&2; exit 1; }
if [ "$(grep -cF 'exec.Command("hdiutil", "detach", "-force", img.dev)' "${f}")" != "1" ]; then
    echo "mutant g-l23v: the forcing verb is not in the sweep exactly once — the mutation did not land." >&2
    exit 1
fi
# The DELETION half: the gentle detach must be GONE, not merely joined by a forcing one.
if grep -qF 'exec.Command("hdiutil", "detach", img.dev)' "${f}"; then
    echo "mutant g-l23v: the gentle detach SURVIVES — the mutation did not land." >&2
    exit 1
fi
# GUARD THE DIFF, not the content of the neighbouring lines: one line out, three in, nothing else in this
# file. (The content form is what rotted g-l23t/g-l23u when this very verb changed —
# REPORT-24STAGE-P4-24SWEEP-P3-builder.md §4.)
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "3" ]; then
    echo "mutant g-l23v: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the release verb and adds a two-line marker comment:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
# The mission's OWN teardown is a different file and a different gate (G-L23r/G-L23s), and it KEEPS -force.
if ! git diff --quiet HEAD -- services/knowledge/ramscratch_darwin.go; then
    echo "mutant g-l23v: over-applied — services/knowledge/ramscratch_darwin.go is modified relative to HEAD." >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-l23v: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-l23v-force applied: the sweep forces, so liveness is inferred from the volume name again"
