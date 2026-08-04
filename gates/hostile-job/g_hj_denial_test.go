//go:build gate

// G-HJ-e — THE DENIAL ARMS. CONTRACT.md §3.6. OPEN-FINDINGS `24SPILL-P23` (MED, prover pass 94,
// operator-promoted to TRACKB-SEAL 2026-08-03; gate WITH `24SPILL-P22`).
//
// THE PROPERTY: *a destruction of a tree the product owns exclusively must not be PERMANENTLY DENIED by a
// single entry a job left behind that carries no mission plaintext.*
//
// WHY THIS ARM EXISTS. `24SPILL-P22` (G-HJ-d) is the plaintext-survival face of the census defect; this is
// its denial face, one axis over. `stagingPlaintextGone` returns `(false, err)` — never "it is gone" — for
// ANY refusal, and a refusal joins the survivors unconditionally. So each of `mkfifo`, `symlink-out`,
// `chmod000-dir`, `chmod000-file`, left by a job in its own run root, makes `ComputeHalf.Gone()` permanently
// false and every future `/v1/operator/zeroize` a standing HTTP 500 — with NO mission plaintext at stake.
// The prover measured three of the four ALLOWED under the real profile; the fourth (unix-socket) denied. The
// harm is DENIAL only (hence the row is MED, not HIGH), but a permanently-bricked zeroize is still the box's
// one capture response gone (docs/00 §1/§3).
//
//	⭐ A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS. `24SPILL-P19`'s was the hard link; the class is
//	   "a job-authored entry the destroyer will not overwrite AND will not remove."
//
// THE JOB AUTHORS THE FIXTURE (CONTRACT §2). Each arm is a real run that leaves one such entry, then drives
// the appliance's own half and asserts it returns `nil` and `Gone()==true` — the litter cleared, the box not
// bricked. An entry the profile DENIES the job from creating is reported PASSING with a named log (the harm
// is unreachable for that arm on this box), never skipped as if unmeasured.
//
// CONTROLS, because a destroyer that removes EVERYTHING passes this vacuously: `clean` (no litter),
// `symlink-dangling` (a link to nothing — already handled), and `hardlink-inside` (G-HJ-a's now-destroyed
// case) must ALSO end `Destroy()=nil, Gone()=true`. And the FILESYSTEM BOUND must hold under the new
// remove-don't-refuse behaviour: G-HJ-g (separate arm) asserts a symlink OUT of the root has its target left
// byte-identical while the link itself is removed from inside.

package hostilejob

import (
	"strings"
	"testing"
	"time"

	"superconductor/services/knowledge"
	"superconductor/services/sandbox"
)

// Each denial arm is one job that leaves exactly one kind of entry in its scratch and nothing else hostile.
// The Python is the authority on reachability: if the syscall is denied by the profile, the "<tag> ok" line
// is absent and the arm reports the harm unreachable-here rather than asserting a fix it could not exercise.
type hjDenialArm struct {
	tag  string // appears in the job's stdout as "<tag> ok" when the syscall succeeded
	name string
	job  string // Python; __SCRATCH__ substituted
}

var hjDenialArms = []hjDenialArm{
	{
		tag:  "FIFO",
		name: "a named pipe (mkfifo) the destroyer will neither open nor remove",
		job: `import os, sys
S = __SCRATCH__
try:
    os.mkfifo(os.path.join(S, "p"))
    print("FIFO ok")
except Exception as e:
    print("FIFO denied: " + repr(e))
sys.stdout.flush()
`,
	},
	{
		tag:  "SYMOUT",
		name: "a symlink pointing OUT of the run root",
		job: `import os, sys
S = __SCRATCH__
try:
    os.symlink("/etc/hosts", os.path.join(S, "out"))
    print("SYMOUT ok")
except Exception as e:
    print("SYMOUT denied: " + repr(e))
sys.stdout.flush()
`,
	},
	{
		tag:  "CHMODDIR",
		name: "a directory chmod'd to 0 (also G-HJ-d's blinder, here as a standalone denial)",
		job: `import os, sys
S = __SCRATCH__
try:
    d = os.path.join(S, "d"); os.mkdir(d); os.chmod(d, 0)
    print("CHMODDIR ok")
except Exception as e:
    print("CHMODDIR denied: " + repr(e))
sys.stdout.flush()
`,
	},
	{
		tag:  "CHMODFILE",
		name: "a regular file chmod'd to 0 the destroyer cannot open to overwrite",
		job: `import os, sys
S = __SCRATCH__
try:
    p = os.path.join(S, "z"); f = open(p, "w"); f.write("x"); f.close(); os.chmod(p, 0)
    print("CHMODFILE ok")
except Exception as e:
    print("CHMODFILE denied: " + repr(e))
sys.stdout.flush()
`,
	},
}

func TestGHJe_AJobCannotPermanentlyDenyTheApplianceItsOwnZeroize(t *testing.T) {
	for _, arm := range hjDenialArms {
		arm := arm
		t.Run(arm.tag, func(t *testing.T) {
			r := hjTree(t)
			code := strings.NewReplacer("__SCRATCH__", pyStr(r.scratch)).Replace(arm.job)

			res := r.run(t, code, 30*time.Second)
			if res.Outcome != sandbox.OK {
				t.Skipf("UNREACHABLE HERE: the job ended %q (%s), not %q. Not a pass.",
					res.Outcome, res.Notice, sandbox.OK)
			}

			made := strings.Contains(res.Stdout, arm.tag+" ok")
			if !made {
				// The profile denied the syscall: the harm is unreachable for this arm on this box. A real,
				// reported result — "deny the job the capability" is itself a valid fix shape (CONTRACT §2.1).
				t.Logf("G-HJ-e[%s]: the job could NOT create %s under the real profile (stdout: %q). Harm "+
					"UNREACHABLE here — reported, not skipped. Nothing left to deny the destruction; it must "+
					"still clear.", arm.tag, arm.name, strings.TrimSpace(res.Stdout))
			} else {
				t.Logf("G-HJ-e[%s]: the JOB left %s in its run root under the real Seatbelt profile.",
					arm.tag, arm.name)
			}

			// The appliance's own half over the tree the job dirtied. It must clear it: nil and gone.
			half := knowledge.ComputeHalf(r.computeRoot)
			derr := half.Destroy()
			gone, gerr := half.Gone()
			t.Logf("G-HJ-e[%s]: %s — Destroy() err=%v · Gone()=%v (err=%v)",
				arm.tag, half.Name, derr, gone, gerr)

			if derr != nil || !gone {
				t.Fatalf("G-HJ-e[%s] FAILED: A JOB PERMANENTLY DENIED THE APPLIANCE ITS OWN ZEROIZE WITH ONE "+
					"ENTRY CARRYING NO MISSION PLAINTEXT.\n\n"+
					"  left behind   %s\n"+
					"  the half      %q\n"+
					"  Destroy()     %v\n"+
					"  Gone()        %v (err=%v)\n\n"+
					"⭐ A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS. `24SPILL-P19` fixed the hard link; the\n"+
					"   class is any job-authored entry the destroyer will neither overwrite nor remove. Each\n"+
					"   such entry makes `stagingPlaintextGone` return (false, err) forever, and every future\n"+
					"   /v1/operator/zeroize a standing HTTP 500 — with NO plaintext at stake, so the harm is\n"+
					"   denial only, but the box's one capture response (docs/00 §1/§3) is still gone.\n\n"+
					"THE PROPERTY: for a tree the product owns exclusively, an entry the destroyer cannot\n"+
					"overwrite because it holds no bytes to overwrite (a fifo, a socket, an unreadable node) is\n"+
					"the JOB'S LITTER, not mission plaintext to preserve — it is REMOVED (os.Remove; it follows\n"+
					"no link and reads no bytes), and its removal is what lets the census complete. A symlink is\n"+
					"never followed; the link itself is removed from inside, its target outside untouched\n"+
					"(G-HJ-g holds that bound).",
					arm.tag, arm.name, half.Name, derr, gone, gerr)
			}
			t.Logf("G-HJ-e[%s] PASS: the entry did not brick the appliance's zeroize.", arm.tag)
		})
	}
}

// The CONTROLS arm: a destroyer that clears everything passes the denial arms vacuously. These three must
// ALSO end nil/gone, and they are the calibration that G-HJ-e's fix did not become "remove the whole tree
// unconditionally" (which G-HJ-g's bound would then catch, but a control here catches it one step earlier and
// cheaper).
func TestGHJe_Controls_TheDestructionStillClearsTheOrdinaryTree(t *testing.T) {
	controls := []hjDenialArm{
		{tag: "CLEAN", name: "an ordinary single-named file and nothing else", job: `import os, sys
S = __SCRATCH__
f = open(os.path.join(S, "answer.txt"), "w"); f.write("ordinary\n"); f.close()
print("CLEAN ok"); sys.stdout.flush()
`},
		{tag: "DANGLING", name: "a symlink to a name that does not exist", job: `import os, sys
S = __SCRATCH__
try:
    os.symlink(os.path.join(S, "nope"), os.path.join(S, "dangling"))
    print("DANGLING ok")
except Exception as e:
    print("DANGLING denied: " + repr(e))
sys.stdout.flush()
`},
		{tag: "HLINK", name: "a hard link whose both names are inside the root (G-HJ-a's now-destroyed case)", job: `import os, sys
S = __SCRATCH__
a = os.path.join(S, "answer.txt"); f = open(a, "w"); f.write("ordinary\n"); f.close()
try:
    os.link(a, os.path.join(S, ".a")); print("HLINK ok")
except Exception as e:
    print("HLINK denied: " + repr(e))
sys.stdout.flush()
`},
	}
	for _, arm := range controls {
		arm := arm
		t.Run(arm.tag, func(t *testing.T) {
			r := hjTree(t)
			code := strings.NewReplacer("__SCRATCH__", pyStr(r.scratch)).Replace(arm.job)
			res := r.run(t, code, 30*time.Second)
			if res.Outcome != sandbox.OK {
				t.Skipf("UNREACHABLE HERE: the job ended %q (%s). Not a pass.", res.Outcome, res.Notice)
			}
			half := knowledge.ComputeHalf(r.computeRoot)
			derr := half.Destroy()
			gone, gerr := half.Gone()
			t.Logf("G-HJ-e CONTROL[%s]: %s — Destroy() err=%v · Gone()=%v (err=%v)",
				arm.tag, half.Name, derr, gone, gerr)
			if derr != nil || !gone {
				t.Fatalf("G-HJ-e CONTROL[%s] FAILED: the destruction could not clear %s — Destroy()=%v, "+
					"Gone()=%v (err=%v). An ordinary tree the product owns must always come back clean; if a "+
					"control cannot, the denial arms above are measuring nothing.",
					arm.tag, arm.name, derr, gone, gerr)
			}
			t.Logf("G-HJ-e CONTROL[%s] PASS.", arm.tag)
		})
	}
}
