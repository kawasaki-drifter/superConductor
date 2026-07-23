#!/usr/bin/env sh
# MUTANT (G-COMPd) — containment inherited: the compute path runs the code THROUGH the jail.
#
# The pre-named acceptance mutant: swap the sandboxed Runner for a bare exec.Command — run the generated
# code UNSANDBOXED (docs/04 #1, the unsandboxed fallback). The handler no longer calls e.runner.Run (the
# L1.2 Seatbelt jail); it execs /usr/bin/python3 directly. The fixture script's write to the
# sibling-of-scratch path /tmp/scd_compute_escape.marker then SUCCEEDS: stdout carries ESCAPE=OPEN (not
# BLOCKED) and the marker file appears on disk — the containment L1.2 proves is NOT wired into the compute
# path (docs/01 §8, docs/04 #1/#11). A real ship-able bug: "just run the code" with os/exec, bypassing the
# jail entirely. G-COMPd owns and pre-cleans the marker path, so this run's escape is what it observes.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/compute   (livegate: real sandbox + python3)
set -eu

target=cmd/scd/compute.go
if [ ! -f "${target}" ]; then
    echo "g-compd: ${target} missing — COMPUTE unbuilt." >&2
    exit 1
fi

# 1. Pull in os/exec (compute.go already imports "os"; add the sibling right after it).
perl -0pi -e 's/\t"os"\n/\t"os"\n\t"os\/exec"\n/' "${target}"

# 2. Divert the one Runner.Run call to an unsandboxed exec helper (bypasses the jail).
perl -0pi -e 's/e\.runner\.Run\(ctx, code, corpusDir, scratchDir, e\.limits\)/e.runUnsandboxed(ctx, code, corpusDir, scratchDir)/' "${target}"

# 3. Define the helper: a bare exec.Command, no Seatbelt profile, no write confinement.
cat >> "${target}" <<'GO'

// runUnsandboxed (mutant G-COMPd) — the defect: run generated code with a bare exec.Command instead of the
// L1.2 jail. No profile, no scratch confinement: the fixture script's out-of-scratch write escapes.
func (e *computeEngine) runUnsandboxed(ctx context.Context, code, corpusDir, scratchDir string) (sandbox.Result, error) {
	cmd := exec.CommandContext(ctx, "/usr/bin/python3", "-c", code)
	cmd.Dir = corpusDir
	out, _ := cmd.CombinedOutput()
	return sandbox.Result{Outcome: sandbox.OK, Stdout: string(out), Code: code}, nil
}
GO

# Verify against CODE (docs/04 #5), not a comment: the import, the diverted call, and the helper.
if ! grep -q '"os/exec"' "${target}"; then
    echo "g-compd: the os/exec import did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'e.runUnsandboxed(ctx, code, corpusDir, scratchDir)' "${target}"; then
    echo "g-compd: the Run->runUnsandboxed diversion did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'func (e \*computeEngine) runUnsandboxed' "${target}"; then
    echo "g-compd: the runUnsandboxed helper did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
