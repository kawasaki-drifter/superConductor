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
#
# ⚠️ RE-AUTHORED r59 (rot repair). The anchor used to be `e.runner.Run(…)`. TRACKB-SEAL Session 1 put a
# per-run rebase in front of it — `runner, err := sandbox.WithWorkBase(e.runner, runRoot)` — so the call
# site is now `runner.Run(…)` and this mutation silently stopped applying. Nothing in the loop noticed; the
# gate it certifies was certified by nothing from that commit onward (`H-r46-1`).
#
# THE `_ = runner` IS NOT PADDING. With the rebase in place, diverting the call leaves `runner` declared and
# unused, which is a COMPILE error — and a mutant that fails to build reds every gate in the package for a
# reason that is not this property. It is also the honest shape of the defect: the jail is constructed, its
# work dir is rebased, and then the code is run around it.
perl -0pi -e 's/\tres, err := runner\.Run\(ctx, code, corpusDir, scratchDir, e\.limits\)/\t_ = runner \/\/ MUTANT g-compd: the jail is built, then bypassed\n\tres, err := e.runUnsandboxed(ctx, code, corpusDir, scratchDir)/' "${target}"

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
if ! grep -q 'res, err := e.runUnsandboxed(ctx, code, corpusDir, scratchDir)' "${target}"; then
    echo "g-compd: the Run->runUnsandboxed diversion did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'func (e \*computeEngine) runUnsandboxed' "${target}"; then
    echo "g-compd: the runUnsandboxed helper did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
# THE PROPERTY, NOT THE ANCHOR (r59). The claim is that the compute path no longer runs the generated code
# through the jail. That is falsified by ANY surviving sandboxed Run call in this file, whatever the
# receiver is spelled — which is the check that would have caught this mutant's own rot, because it fails
# when the CALL SITE moves rather than when a literal moves.
if grep -qE '(e\.runner|runner)\.Run\(ctx, code' "${target}"; then
    echo "g-compd: a sandboxed Run call SURVIVES in ${target} — the compute path still runs the generated" >&2
    echo "         code through the jail, so this mutation is inert and would certify nothing" >&2
    exit 1
fi
if ! go build ./cmd/scd/ >/dev/null 2>&1; then
    echo "g-compd: cmd/scd does not BUILD after the mutation. A compile error reds every gate in the" >&2
    echo "         package for a reason that is not this property." >&2
    exit 1
fi
exit 0
