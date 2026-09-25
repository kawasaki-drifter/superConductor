//go:build gate

// Gate G0.3v — a path created and `git add`-staged by something OTHER than the mutation currently
// being reverted must not be deleted by that mutation's own restore.
//
// OPEN-FINDINGS 24CONF-P28. Reviewer-authored at reviewer round r245, gate-first — the fix this gates
// does not exist yet.
//
// WHAT WAS MEASURED LIVE (the seventeenth audit pass, `83021f58d`, reproduced by accident): a
// background `--apply-all` sweep and a second, unrelated session's `git add`-staged new file, in the
// same working tree, at the same time. `restore_tree`'s created-path branch (`scripts/mutants.sh:2306-2320`)
// deleted the unrelated file — "created by this mutation, absent at <base>" — and the sweep's own
// final line still reported an unqualified clean pass.
//
// WHY THE EXISTING SAFETY NETS (G0.3e, G0.3e2, above) DO NOT REACH THIS. Both `apply_one` and
// `mutant_applies` take their snapshot (`snapshot_dirty`) and their round-trip fingerprint (`tree_sig`,
// 24RUN-P4) freshly, immediately before running ONE mutant's own script. G0.3e2 proves a file staged
// BEFORE that snapshot survives. The gap this gate observes is narrower: a path created and staged
// STRICTLY INSIDE the window between one mutant's snapshot and its own restore is invisible to the
// snapshot (it did not exist yet) and its deletion does not trip the round-trip check either — the
// signature taken after the restore matches the signature taken before the window opened, because
// NEITHER ONE contains the path. Only the instant in between held it, and nothing looks there.
//
// THE PROPERTY, not the reproduction's own shape: `restore_tree` cannot tell "created by THIS
// mutation" from "created by anything else during this mutation's run" — both are merely "absent at
// base, missing from a snapshot taken before the window opened." A fix must close that, not merely
// narrow the window (docs/03 §5). And a fix must not simply stop deleting absent-at-base paths
// outright — that would reopen 24RUN-P3's original vacuity (docs/04 #3), so this gate's control
// asserts the mutant's OWN legitimate creation is still swept.
//
// THIS GATE WRITES TO THE REAL WORKING TREE (like G0.3e/G0.3e2 above it) — it repairs its own subject
// on every path, and it asserts directly on the file it plants rather than assuming the runner behaved.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// g03vConcurrent is untracked before this test runs and is created, staged, and cleaned up by it —
// standing in for a second session's own new, staged work landing in the same tree mid-sweep.
const g03vConcurrent = "gates/D0/fixtures/g03v-concurrent-new.txt"

// g03vRepair undoes exactly what this file writes: the concurrent fixture (staged or not, present or
// not) and the ordinary mutation target shared with g03e/g03e2 above. Run via defer so it fires
// whether the test passes, fails, or the runner itself misbehaves.
func g03vRepair(t *testing.T, root string) {
	t.Helper()
	_, _ = runAllowFail(t, root, "git", "rm", "-q", "--cached", "--ignore-unmatch", "--", g03vConcurrent)
	_ = os.Remove(filepath.Join(root, g03vConcurrent))
	_, _ = runAllowFail(t, root, "git", "reset", "-q", "HEAD", "--", g03ApplyTgt)
	_, _ = runAllowFail(t, root, "git", "checkout", "-q", "HEAD", "--", g03ApplyTgt)
}

func TestG03v_ConcurrentSessionsStagedNewFileSurvivesAnUnrelatedMutantsRestore(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")

	if _, err := os.Stat(filepath.Join(root, g03vConcurrent)); err == nil {
		t.Fatalf("G0.3v: %s exists before the gate ran — a previous run's damage was not repaired.", g03vConcurrent)
	}

	started := filepath.Join(t.TempDir(), "g03v-started")
	goMarker := filepath.Join(t.TempDir(), "g03v-go")
	const concurrentBody = "CONCURRENT SESSION'S STAGED-NEW FILE — created and `git add`ed WHILE an " +
		"unrelated mutant was mid-run, never committed.\n"

	defer g03vRepair(t, root)

	// The mutant: touch a marker the moment it starts (i.e., the moment its own pre-run snapshot has
	// already been taken by mutant_applies), wait for the test to signal it has finished simulating the
	// concurrent write, then perform its OWN ordinary, real mutation. `perl -e select(...)` for the
	// wait, not `sleep`, because fractional-second `sleep` is not portable across this box's `/bin/sh`.
	unitDir, rel := g03WriteUnit(t, root, "g03v", "g95_synthetic_test.go", "TestG03vSyntheticGate")
	script := "#!/bin/sh\n" +
		"set -eu\n" +
		"touch \"" + started + "\"\n" +
		"i=0\n" +
		"while [ ! -f \"" + goMarker + "\" ] && [ \"$i\" -lt 200 ]; do\n" +
		"  i=$((i+1))\n" +
		"  perl -e 'select(undef,undef,undef,0.05)'\n" +
		"done\n" +
		"if [ ! -f \"" + goMarker + "\" ]; then echo 'g03v: timed out waiting for the concurrent writer' >&2; exit 1; fi\n" +
		"f=\"" + g03ApplyTgt + "\"\n" +
		"if [ ! -f \"$f\" ]; then echo \"g03v: $f is missing\" >&2; exit 1; fi\n" +
		"if ! grep -q 'UNMUTATED' \"$f\"; then echo 'g03v: anchor absent — already mutated?' >&2; exit 1; fi\n" +
		"perl -pi -e 's/UNMUTATED/MUTATED-BY-G03V/' \"$f\"\n" +
		"if ! grep -q 'MUTATED-BY-G03V' \"$f\"; then echo 'g03v: the mutation did not land' >&2; exit 1; fi\n" +
		"exit 0\n"
	g03WriteMutant(t, unitDir, "g95-wait-then-mutate", script, "TestG03vSyntheticGate")

	type result struct {
		out string
		err error
	}
	resCh := make(chan result, 1)
	go func() {
		out, err := runAllowFail(t, root, "sh", runner, "--verify-applies", rel)
		resCh <- result{out, err}
	}()

	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(started); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("G0.3v: the mutant never signalled it started (%s) — the runner may have exited before running it", started)
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Simulate the concurrent session, exactly as 24CONF-P28 reproduced it live: a brand-new file,
	// unrelated to this mutant or its unit, created and `git add`-staged while the mutant sits mid-run,
	// strictly after the snapshot mutant_applies already took.
	if err := os.WriteFile(filepath.Join(root, g03vConcurrent), []byte(concurrentBody), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runAllowFail(t, root, "git", "add", "--", g03vConcurrent); err != nil {
		t.Fatalf("G0.3v: staging the concurrent file: %v\n%s", err, out)
	}

	if err := os.WriteFile(goMarker, []byte("go\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var res result
	select {
	case res = <-resCh:
	case <-time.After(20 * time.Second):
		t.Fatalf("G0.3v: the mutant sweep did not finish after the concurrent write landed")
	}

	got, err := os.ReadFile(filepath.Join(root, g03vConcurrent))
	if err != nil {
		t.Fatalf("G0.3v FAILED: the concurrent session's staged-new file %s is GONE after the restore (%v).\n"+
			"restore_tree's created-path branch cannot tell \"created by THIS mutation\" from \"created by "+
			"something else during this mutation's own run window\" — both are merely absent at base and "+
			"missing from a snapshot taken BEFORE the window opened. The round-trip tree_sig check (24RUN-P4) "+
			"does not catch this either: the file is absent from both the before- and after-signature (it "+
			"existed only inside the window), so the two match and the sweep reports a clean pass. This is "+
			"24CONF-P28 — docs/04 #14, \"silent loss reported as success\", landing in the exam apparatus "+
			"itself.\nrunner output:\n%s", g03vConcurrent, err, res.out)
	} else if string(got) != concurrentBody {
		t.Errorf("G0.3v FAILED: the concurrent file survived but its content was not preserved.\ngot:\n%s\nrunner output:\n%s",
			got, res.out)
	}

	// CONTROL, both halves: the mutant's own real, tracked mutation must still be fully undone by the
	// same restore. A fix that stops deleting absent-at-base paths outright would pass the assertion
	// above for the wrong reason and reopen 24RUN-P3's vacuity (docs/04 #3) — a mutant whose own
	// created junk is never swept certifies nothing.
	tgt, err := os.ReadFile(filepath.Join(root, g03ApplyTgt))
	if err != nil {
		t.Fatalf("G0.3v: the ordinary mutation fixture %s is missing after restore: %v", g03ApplyTgt, err)
	}
	if !strings.Contains(string(tgt), "UNMUTATED") || strings.Contains(string(tgt), "MUTATED-BY-G03V") {
		t.Errorf("G0.3v FAILED (control): the mutant's own real mutation to %s was not fully restored — "+
			"the exam still owes this half.\ngot:\n%s", g03ApplyTgt, tgt)
	}
}
