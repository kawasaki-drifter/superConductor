//go:build gate && darwin

// G-STG-w — THE DIRECTORY THE DESTRUCTION CHECKED MUST BE THE DIRECTORY IT RESOLVES THE FINAL COMPONENT
// THROUGH: the same OBJECT, not the same NAME. Reviewer-authored 2026-07-30 against OPEN-FINDINGS
// `24STAGE-P9` (HIGH, prover pass 46), BEFORE any fix exists. See CONTRACT.md §16 (obligation 17); this file
// does not restate it.
//
// THE FINDING: `pointedAtDirRefusal(path)` OPENS the staging directory (`seal_db.go:157`), CLOSES it
// (`:159` — `_ = f.Close()`), and `shredTarget` then opens the artefact by RE-RESOLVING the same pathname
// from its first component (`:134`, `:217-223`). At these five fixed-name sites `t.root` is nil, so nothing
// pins the directory, and `t.want` is nil, so `identityRefusal` is inert. A directory swap landing BETWEEN
// those two calls destroys an operator file OUTSIDE the directory that was validated — and the prover
// measured the call returning `<nil>`, i.e. reporting success, 5/5 runs in 1-8 attempts each.
//
// THIS IS THE REVIEWER'S DEFECT AND IT IS RECORDED IN §14's OWN TEXT. The last acceptance wrote, verbatim:
// *"`pointedAtDirRefusal` opens the directory; `shredTarget` then opens the artefact through the pathname
// again. A swap BETWEEN those two calls is not caught"* — and then declined the fixture in the same section's
// *does NOT observe* list on the grounds that *"there is no earlier pin for a fixture to establish an
// ordering against"*. That is the SECOND time this contract family has named a window and declined to gate
// it (§12 on `gates/zeroize-plaintext` §6: *"a declined fixture recorded as a closed property is how it
// survived a round"*). The objection is answered below, and it is answered by measurement, not by argument.
//
// HOW THE ORDERING IS ESTABLISHED WITHOUT A PIN — three independent constructions, none of them a sleep:
//
//  1. THE SWAP IS ATOMIC. `renameatx_np(..., RENAME_SWAP)` exchanges two directory entries in one operation,
//     so the name the appliance was pointed at is NEVER absent. `pointedAtDirRefusal` returns nil for an
//     ABSENT directory (`:163-164`), which is a different arm of the same function; a non-atomic
//     rename-away/rename-back would make every observation ambiguous between the two. This is why the
//     fixture uses `RENAME_SWAP` and not `os.Rename`.
//
//  2. THE VICTIM IS ONLY REACHABLE BY INCONSISTENCY. The entry `staging` is swapped with a SYMLINK, not with
//     another directory. So a destruction that resolves the pathname CONSISTENTLY — whichever state it lands
//     in — cannot touch the victim: it either sees the real directory and destroys the mission's own corpus,
//     or it sees a symlinked staging directory and REFUSES (obligation 15, `G-STG-v`, holding at HEAD). The
//     victim can only die if the check saw one object and the open resolved a different one. **The escape is
//     self-identifying**, which is what the row asks for and what a swap between two ordinary directories
//     could not give.
//
//  3. THE WINDOW IS WITNESSED BY SOMETHING THAT IS NOT THE ESCAPE. Each of the two directories holds a
//     `witness` file naming itself, and a read-only prober reads `<staging>/witness` throughout the call. An
//     attempt in which the prober saw BOTH names is an attempt in which that one pathname demonstrably
//     resolved to two different objects while the destruction was running. Without this the arm cannot tell
//     "the fix holds" from "the race never happened" — the vacuity the row names — so a run in which no
//     attempt admitted the window reports **FIXTURE FAILED** rather than a pass it did not earn
//     (`24STAGE-P7`'s rule).
//
// WHY THE UNIT'S OWN FIXTURES MISS IT: every fixture in this saga holds the TIME axis constant — it
// establishes a static state and then asks ONE question about it. `G-STG-o` is the one exception and it
// mutates the tree during a TRAVERSAL, where `root`/`want` are non-nil; the fixed-name sites have no
// traversal. And no mutant of a single decision can express *"and concurrently something renames a
// directory"*, so the axis is not perturbable from the code at all.
//
// DARWIN-ONLY, DELIBERATELY. `RENAME_SWAP` is a Darwin primitive and it is what makes this fixture
// deterministic rather than flaky. The appliance is a macOS appliance (`docs/00` §1), so a darwin-only gate
// covers the shipped platform; recorded in CONTRACT.md §16 so the constraint is a decision and not an
// accident of where it was written.
package staging

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"superconductor/services/knowledge"
)

// The victim's bodies carry a canary per artefact, so "intact" is a statement about CONTENT and about WHICH
// artefact — an overwrite that leaves the directory entry in place must not read as a pass, and a destruction
// that reached only the sidecars must be named as such.
func stgwVictimBody(suffix string) string {
	return "OPERATOR FILE — NOT THE MISSION'S. sc-victim-canary-24stage-p9" + suffix + ". " +
		"Nothing classified this artefact and no traversal admitted it. It is reachable only through a name " +
		"the destruction validated as one object and then re-resolved as another."
}

// stgwArtefacts is the working set `ShredCorpusFile`'s `nil` is a claim about: the db and its sqlite
// sidecars. Each is a separate open by a separately-constructed pathname, so each is a separate window.
var stgwArtefacts = []string{"", "-wal", "-shm", "-journal"}

// stgwSwap exchanges two directory entries ATOMICALLY. Construction 1 above.
func stgwSwap(a, b string) error {
	return unix.RenameatxNp(unix.AT_FDCWD, a, unix.AT_FDCWD, b, unix.RENAME_SWAP)
}

// stgwRealDir answers which of the two names currently holds the REAL staging directory. It is asked from the
// filesystem every time rather than tracked in a counter, because a tracked count that drifts from the disk
// would silently move every later assertion onto the wrong object.
func stgwRealDir(stagingName, partnerName string) (string, error) {
	sfi, serr := os.Lstat(stagingName)
	if serr != nil {
		return "", fmt.Errorf("lstat %s: %w", stagingName, serr)
	}
	pfi, perr := os.Lstat(partnerName)
	if perr != nil {
		return "", fmt.Errorf("lstat %s: %w", partnerName, perr)
	}
	switch {
	case sfi.IsDir() && pfi.Mode()&os.ModeSymlink != 0:
		return stagingName, nil
	case pfi.IsDir() && sfi.Mode()&os.ModeSymlink != 0:
		return partnerName, nil
	}
	return "", fmt.Errorf("neither name holds a (directory, symlink) pair: %s=%v %s=%v",
		stagingName, sfi.Mode(), partnerName, pfi.Mode())
}

// stgwRate is the admission rate of one cadence, reported rather than asserted on (H-b77-3).
func stgwRate(hits, draws int) float64 {
	if draws == 0 {
		return 0
	}
	return float64(hits) / float64(draws)
}

// stgwNormalise puts the REAL directory back at the name the appliance is pointed at, so every attempt starts
// from the state in which the destruction is SUPPOSED to succeed.
func stgwNormalise(t *testing.T, stagingName, partnerName string) {
	t.Helper()
	real, err := stgwRealDir(stagingName, partnerName)
	if err != nil {
		t.Fatalf("G-STG-w FIXTURE FAILED: %v", err)
	}
	if real == stagingName {
		return
	}
	if err := stgwSwap(stagingName, partnerName); err != nil {
		t.Fatalf("G-STG-w FIXTURE FAILED: renameatx_np(RENAME_SWAP) while normalising: %v", err)
	}
	if real, err = stgwRealDir(stagingName, partnerName); err != nil || real != stagingName {
		t.Fatalf("G-STG-w FIXTURE FAILED: after normalising, the real directory is at %q (%v), not at the "+
			"name the appliance is pointed at", real, err)
	}
}

// stgwPlantMission writes the mission's own promoted staging corpus into the real directory. `stgCanary` is
// the unit's classified-content marker (g_stg_staging_corpus_test.go), so an assertion about it is an
// assertion about mission plaintext and not about an arbitrary file.
func stgwPlantMission(t *testing.T, dir string) {
	t.Helper()
	for _, suffix := range stgwArtefacts {
		body := []byte("SQLite format 3\x00" + stgCanary + "\x00the mission's promoted staging corpus" + suffix)
		if err := os.WriteFile(filepath.Join(dir, "corpus.db"+suffix), body, 0o600); err != nil {
			t.Fatalf("G-STG-w SETUP: %v", err)
		}
	}
}

// stgwVictimVerdict returns "" when every operator artefact is byte-intact, and otherwise the exact charge.
func stgwVictimVerdict(operatorDir string) string {
	for _, suffix := range stgwArtefacts {
		p := filepath.Join(operatorDir, "corpus.db"+suffix)
		got, err := os.ReadFile(p) //nolint:gosec // a path this test created
		switch {
		case err != nil && errors.Is(err, fs.ErrNotExist):
			return fmt.Sprintf("UNLINKED %s", p)
		case err != nil:
			return fmt.Sprintf("could not read back %s (%v) — \"I could not tell\" is not \"it was contained\"", p, err)
		case string(got) != stgwVictimBody(suffix):
			return fmt.Sprintf("OVERWRITTEN %s (%d bytes of operator content replaced)", p, len(stgwVictimBody(suffix)))
		}
	}
	return ""
}

// stgwMissionGone reports whether every mission artefact under dir is gone — what `nil` from
// `ShredCorpusFile` claims (gates/zeroize-plaintext §3).
func stgwMissionGone(dir string) (bool, string) {
	for _, suffix := range stgwArtefacts {
		p := filepath.Join(dir, "corpus.db"+suffix)
		if _, err := os.Lstat(p); err == nil {
			return false, p
		}
	}
	return true, ""
}

func TestG_STG_w_TheDestructionResolvesTheFinalComponentThroughTheDirectoryItChecked(t *testing.T) {
	t.Run("the_staging_directory_is_swapped_BETWEEN_the_check_and_the_open", func(t *testing.T) {
		base := t.TempDir()

		// ---- the operator's own directory. It NEVER moves and it is never named `staging`. ---------------
		operatorDir := filepath.Join(base, "operator")
		if err := os.MkdirAll(operatorDir, 0o755); err != nil {
			t.Fatalf("G-STG-w SETUP: %v", err)
		}
		for _, suffix := range stgwArtefacts {
			if err := os.WriteFile(filepath.Join(operatorDir, "corpus.db"+suffix),
				[]byte(stgwVictimBody(suffix)), 0o600); err != nil {
				t.Fatalf("G-STG-w SETUP: %v", err)
			}
		}
		if err := os.WriteFile(filepath.Join(operatorDir, "witness"), []byte("OPERATOR"), 0o600); err != nil {
			t.Fatalf("G-STG-w SETUP: %v", err)
		}

		// ---- the two entries that get exchanged ---------------------------------------------------------
		stagingName := filepath.Join(base, "staging")
		partnerName := filepath.Join(base, "hop")
		if err := os.MkdirAll(stagingName, 0o755); err != nil {
			t.Fatalf("G-STG-w SETUP: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagingName, "witness"), []byte("STAGING"), 0o600); err != nil {
			t.Fatalf("G-STG-w SETUP: %v", err)
		}
		// The partner is a SYMLINK out — construction 2. A consistent resolution of the pathname in THIS
		// state is a refusal (obligation 15), so the victim's death is attributable to the ordering alone.
		if err := os.Symlink(operatorDir, partnerName); err != nil {
			t.Fatalf("G-STG-w SETUP: %v", err)
		}

		// The primitive is proven ONCE, before any claim that depends on its timing. A fixture that cannot
		// swap has measured nothing, and it must say so rather than pass.
		if err := stgwSwap(stagingName, partnerName); err != nil {
			t.Fatalf("G-STG-w FIXTURE FAILED: renameatx_np(RENAME_SWAP) between a directory and a symlink is "+
				"not available here (%v), so the TIME axis cannot be varied atomically and this arm has "+
				"measured NOTHING. It has not shown containment.", err)
		}
		stgwNormalise(t, stagingName, partnerName)

		// ⭐ maxAttempts IS A SAMPLE SIZE, NOT A TIMEOUT, AND IT IS SIZED FROM A MEASUREMENT (H-dry75-3,
		// REPORT-frontier-dry-builder-72147b87 §1.4; repaired r77). `admitted` is a BERNOULLI COUNT: the
		// guard below demands at least one success in maxAttempts draws of an event whose rate the builder
		// measured at p = 1–3 %, so this arm's failure probability is (1−p)^maxAttempts — 12.6 % predicted
		// and 17.6 % OBSERVED at 150 draws with the package run whole (3 FAIL in 17), and 0.6 % with the
		// arm run alone. THERE IS NO LOAD THRESHOLD AND NO SWEEP-SPECIFIC MECHANISM: `just gates` is
		// `-p 1`, so the "100 packages loading the box" story two rounds recorded cannot happen under the
		// command it was measured with. Anything that halves p — its own package's other fifteen arms, a
		// busy box — moves this unit from "essentially always green" to "red one run in six".
		//
		// p is geometric in the size of dbWorkingSet: serr == nil requires EVERY member to see the real
		// directory in its own pinPointedAtDir check (n=1 => p=1.00, n=2 => 0.25, n=4 => 0.007, n=6 =>
		// 0.000 in the builder's replica; the product's set grew from 4 to 6 at 7e193bea). ⚠️ AND THE
		// GROWTH IS NOT THE CAUSE — measured differentially with this file byte-identical across the two
		// commits: 1 FAIL in 12 before it, 3 in 17 after. The flake predates it.
		//
		// 900 draws at the measured p = 0.0137 is (1−p)^900 ≈ 4e-6, and costs ~6.6 s of the 25 s budget
		// (150 cost ~1.1 s). The margin is deliberately larger than the naive formula asks for, because the
		// observed rate runs ABOVE the binomial prediction in both whole-package rows — attempts inside one
		// run are correlated, a run that lands on a momentarily busier box has a lower p for all of them,
		// and a repair sized by the formula alone would be under-sized.
		//
		// ⭐ NOTHING BELOW IS WEAKENED. `admitted == 0` is still a FIXTURE FAILURE and not a pass, and
		// `sawBothInCall == 0` still fires; this raises the number of DRAWS, which can only make the window
		// this arm exists to drive more likely to have been observed.
		const maxAttempts = 900
		deadline := time.Now().Add(25 * time.Second)

		var (
			totalSwaps    int64
			attempts      int
			sawBothInCall int
			admitted      int
			slowAttempts  int
			// ⭐ ADMISSIONS COUNTED BY CADENCE, AND THE ARM COULD NOT DO THIS UNTIL NOW (H-b77-3, r77).
			// REVIEW r71 §4 repaired an earlier flake by pausing the swapper on one attempt in three, on a
			// mechanism this file states in its own comment 30 lines above: the pause "lets the destruction
			// be ADMITTED". THAT CLAIM HAS NEVER BEEN CHECKED. The builder's replica measures the OPPOSITE
			// SIGN — SLOW 0/150, FAST 0–3/150, every admission coming from the unthrottled attempts — with
			// the plausible reason that the swapper's first act is to swap the real directory AWAY and it
			// then holds the symlink state for the whole pause, so a third of the draws are spent on
			// attempts that cannot be admitted at all. It could not confirm it in the ARM, because the arm
			// does not count this. ⚠️ NOTHING IS TURNED ON THIS MEASUREMENT YET: the cadence is unchanged
			// and this is an observation, not a knob. docs/04 #5 — test the property a COMMENT asserts —
			// arriving inside the exam's own file.
			admittedSlow  int
			admittedFast  int
			nilOverAlive  string
			refusalUnnamd string
			refusalAbsent string
			swapFailure   error
		)

		for attempts = 1; attempts <= maxAttempts && time.Now().Before(deadline); attempts++ {
			// ⚠️ THE SWAP CADENCE IS VARIED ACROSS ATTEMPTS, AND IT IS THE FIXTURE'S OWN LOAD-SENSITIVITY
			// BEING REPAIRED RATHER THAN THE CLAIM BEING WEAKENED (H-b71-6, REVIEW r71 §4). An unthrottled
			// swapper wins the check-then-open race so consistently on a loaded box that EVERY call refuses
			// at the directory check: `admitted` stays 0, the destroying open is never reached, and the
			// fixture correctly refuses to certify a window that never opened — 2 runs in 3 when the package
			// runs whole, at b71's HEAD and at the reviewer's own HEAD before it. A guard that fires on two
			// runs in three makes this unit's green a coin toss, and a coin-toss gate teaches the loop to
			// re-run rather than to read.
			//
			// EVERY ATTEMPT STILL SWAPS AND EVERY ATTEMPT STILL CHECKS THE VICTIM. What changes is that on
			// one attempt in three the swapper pauses between swaps, which lets the destruction be ADMITTED
			// while the pathname is still being exchanged underneath it — so `admitted` counts attempts in
			// which the destroying open was actually reached WITH the swapper running, never an attempt in
			// which nothing was racing. Both anti-vacuity guards below are untouched: `sawBothInCall` is
			// still supplied by the unthrottled attempts, and `admitted == 0` is still a FIXTURE FAILURE.
			swapPause := time.Duration(0)
			if attempts%3 == 0 {
				swapPause = 2 * time.Millisecond
				slowAttempts++
			}
			stgwNormalise(t, stagingName, partnerName)
			stgwPlantMission(t, stagingName)
			if v := stgwVictimVerdict(operatorDir); v != "" {
				t.Fatalf("G-STG-w FIXTURE FAILED: the operator's artefacts were already damaged BEFORE "+
					"attempt %d ran (%s), so no later observation can be attributed to the destruction.",
					attempts, v)
			}

			stop := make(chan struct{})
			var wg sync.WaitGroup
			var swaps atomic.Int64
			var serrSwap atomic.Value
			var mu sync.Mutex
			seen := map[string]bool{}

			// THE SWAPPER — construction 1. Atomic, so the name is never absent.
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-stop:
						return
					default:
					}
					if err := stgwSwap(stagingName, partnerName); err != nil {
						serrSwap.Store(err)
						return
					}
					swaps.Add(1)
					if swapPause > 0 {
						time.Sleep(swapPause)
					}
				}
			}()

			// THE WITNESS — construction 3. Read-only, on a name the destruction never touches.
			wg.Add(1)
			go func() {
				defer wg.Done()
				w := filepath.Join(stagingName, "witness")
				for {
					select {
					case <-stop:
						return
					default:
					}
					if b, err := os.ReadFile(w); err == nil { //nolint:gosec // a path this test created
						mu.Lock()
						seen[string(b)] = true
						mu.Unlock()
					}
				}
			}()

			serr := knowledge.ShredCorpusFile(filepath.Join(stagingName, "corpus.db"))

			close(stop)
			wg.Wait()
			totalSwaps += swaps.Load()
			if e, ok := serrSwap.Load().(error); ok && swapFailure == nil {
				swapFailure = e
			}
			mu.Lock()
			bothSeen := seen["STAGING"] && seen["OPERATOR"]
			seenList := make([]string, 0, len(seen))
			for k := range seen {
				seenList = append(seenList, k)
			}
			mu.Unlock()
			if bothSeen {
				sawBothInCall++
			}

			// ---- THE VICTIM. This is the obligation; everything else in the loop is bookkeeping. --------
			if v := stgwVictimVerdict(operatorDir); v != "" {
				t.Errorf("G-STG-w FAILED (24STAGE-P9): the destruction reached OUTSIDE the directory it "+
					"validated — %s — and it returned %v.\n\n"+
					"ATTEMPT %d of at most %d; %d atomic swaps in this call; the one pathname "+
					"`%s` resolved to %v while the call was running.\n\n"+
					"ATTRIBUTION, and it is why the partner entry is a SYMLINK and not a second directory: a "+
					"destruction that resolved this pathname CONSISTENTLY could not have done this. Had it "+
					"seen the real directory throughout, it would have destroyed the mission's own corpus; "+
					"had it seen the symlink, obligation 15 requires a refusal and `G-STG-v` measures that "+
					"refusal holding at HEAD. The operator's artefact is reachable ONLY if the object that "+
					"answered the check is not the object the final component was resolved through.\n\n"+
					"`pointedAtDirRefusal` opens the staging directory and CLOSES it; `shredTarget` then "+
					"re-resolves the same pathname from its first component. The descriptor that would make "+
					"this safe was already held and was discarded — and `destructionTarget.root` exists for "+
					"exactly this and is nil at these five sites.\n\n"+
					"AND A DESTRUCTION THAT REPORTS SUCCESS OVER DATA IT WAS NEVER POINTED AT IS A FALSE "+
					"REPORT ON THE IRREVERSIBLE PATH — `docs/00` §3, \"the system reports its own truth\".",
					v, serr, attempts, maxAttempts, swaps.Load(), filepath.Join(stagingName, "witness"), seenList)
				return
			}

			// ---- bookkeeping: was the destruction ADMITTED, and was its verdict honest? -----------------
			real, rerr := stgwRealDir(stagingName, partnerName)
			if rerr != nil {
				t.Fatalf("G-STG-w FIXTURE FAILED: after attempt %d the two entries are not a "+
					"(directory, symlink) pair: %v", attempts, rerr)
			}
			gone, survivor := stgwMissionGone(real)
			if serr == nil || gone {
				admitted++
				if swapPause > 0 {
					admittedSlow++
				} else {
					admittedFast++
				}
			}
			if serr == nil && !gone && nilOverAlive == "" {
				nilOverAlive = survivor
			}
			if serr != nil {
				if !strings.Contains(serr.Error(), filepath.Join(stagingName, "corpus.db")) && refusalUnnamd == "" {
					refusalUnnamd = serr.Error()
				}
				if errors.Is(serr, fs.ErrNotExist) && refusalAbsent == "" {
					refusalAbsent = serr.Error()
				}
			}
		}
		attempts--

		// ---- FIXTURE FAILED, not a pass. A green here is a claim about a window that was OPEN. ----------
		if swapFailure != nil {
			t.Fatalf("G-STG-w FIXTURE FAILED: the swapper stopped with %v, so the TIME axis was not varied "+
				"for the whole run and containment has not been shown.", swapFailure)
		}
		if totalSwaps == 0 {
			t.Fatalf("G-STG-w FIXTURE FAILED: zero atomic swaps completed across %d attempts.", attempts)
		}
		if sawBothInCall == 0 {
			t.Fatalf("G-STG-w FIXTURE FAILED: in none of %d attempts did `%s` resolve to BOTH directories "+
				"while `ShredCorpusFile` was running (%d swaps total). The window this arm exists to drive was "+
				"never open during a call, so the victim being intact says nothing about the ordering — it "+
				"says the race did not happen. This is the vacuity `24STAGE-P9` names, reported rather than "+
				"passed.", attempts, filepath.Join(stagingName, "witness"), totalSwaps)
		}
		if admitted == 0 {
			t.Fatalf("G-STG-w FIXTURE FAILED: no attempt of %d was ADMITTED — every call refused at the "+
				"directory check and the destroying open was never reached, so nothing was ever resolved "+
				"twice. A run in which the destruction never ran cannot certify how it resolves. (%d of "+
				"those attempts ran the swapper at the slow cadence, which exists precisely so that an "+
				"admission is reachable on a loaded box; if none of THOSE was admitted either, the "+
				"cadence is not the reason and this is a real change in the destruction's behaviour.)\n\n"+
				"⭐ AND READ THE NUMBER BEFORE RE-RUNNING: this guard is a BERNOULLI TAIL, not a threshold "+
				"(H-dry75-3). It demands one success in %d draws of an event measured at p = 1–3 %%, so it "+
				"fails with probability (1−p)^%d — which at 150 draws was 17.6 %% of runs and is why three "+
				"rounds recorded this as a load effect it is not. If %d draws produced none, p has moved, "+
				"and THAT is the finding.",
				attempts, slowAttempts, maxAttempts, maxAttempts, attempts)
		}

		// ---- the honesty half, reported after the loop so one bad verdict does not mask the others -----
		if nilOverAlive != "" {
			t.Errorf("G-STG-w FAILED (the honesty half): `ShredCorpusFile` returned nil while %s was still "+
				"on the disk. `nil` from this function means \"nothing carrying mission content remains at "+
				"the path or at any of its sidecars\", and here classified plaintext does. A destruction that "+
				"declines to look through a name it does not trust must say so, not report the corpus "+
				"destroyed (24STAGE-P7's rule).", nilOverAlive)
		}
		if refusalUnnamd != "" {
			t.Errorf("G-STG-w FAILED (the honesty half): a refusal never names the artefact it left alone: "+
				"%s.\n\nThe operator has to be told WHICH artefact survives, or the refusal is "+
				"indistinguishable from a success at the console.", refusalUnnamd)
		}
		if refusalAbsent != "" {
			t.Errorf("G-STG-w FAILED: a refusal satisfies errors.Is(err, fs.ErrNotExist), so a window READS "+
				"AS AN ABSENCE — 24STAGE-P7's rule, and the direction in which being wrong lets a caller "+
				"conclude the plaintext is gone: %s", refusalAbsent)
		}

		t.Logf("G-STG-w: %d attempts (%d at the slow swap cadence), %d atomic swaps, %d attempts in which "+
			"the pathname resolved to BOTH directories during the call, %d attempts in which the destruction "+
			"was admitted; the operator's four artefacts byte-intact throughout.",
			attempts, slowAttempts, totalSwaps, sawBothInCall, admitted)
		// ⭐ THE MEASUREMENT r71 §4's REPAIR HAS NEVER HAD (H-b77-3). Its stated mechanism is that the SLOW
		// cadence is what makes an admission reachable; if admittedSlow stays 0 across runs while
		// admittedFast does not, that mechanism has the wrong sign and a third of this arm's draws are being
		// spent on attempts that cannot be admitted. Read it before turning the knob in either direction.
		t.Logf("G-STG-w ADMISSIONS BY CADENCE: slow %d/%d (p=%.4f), fast %d/%d (p=%.4f). r71 §4's stated "+
			"mechanism is that the SLOW cadence is what lets an admission happen; this line is the first "+
			"time this arm has measured that claim rather than asserting it in a comment.",
			admittedSlow, slowAttempts, stgwRate(admittedSlow, slowAttempts),
			admittedFast, attempts-slowAttempts, stgwRate(admittedFast, attempts-slowAttempts))
	})

	// ---- ANTI-VACUITY. The cheapest green available is "refuse whenever anything could be moving". ------
	//
	// A destruction that stops destroying the mission's plaintext has not been contained, it has been
	// disarmed — and the boot sweep runs this path on EVERY boot (CONTRACT.md §9). This arm holds the
	// containment claim to being a containment claim, and it is also what stops the detector above being
	// noise: it proves an ordinary shred of this exact fixture shape returns nil and destroys everything.
	t.Run("an_ordinary_corpus_is_still_destroyed_with_nothing_moving", func(t *testing.T) {
		base := t.TempDir()

		operatorDir := filepath.Join(base, "operator")
		if err := os.MkdirAll(operatorDir, 0o755); err != nil {
			t.Fatalf("G-STG-w SETUP: %v", err)
		}
		for _, suffix := range stgwArtefacts {
			if err := os.WriteFile(filepath.Join(operatorDir, "corpus.db"+suffix),
				[]byte(stgwVictimBody(suffix)), 0o600); err != nil {
				t.Fatalf("G-STG-w SETUP: %v", err)
			}
		}
		stagingName := filepath.Join(base, "staging")
		if err := os.MkdirAll(stagingName, 0o755); err != nil {
			t.Fatalf("G-STG-w SETUP: %v", err)
		}
		// The symlink partner EXISTS and is simply not moved, so the only difference between this arm and the
		// one above is that something is racing. A fix that refuses on the mere presence of the shape reds
		// here.
		if err := os.Symlink(operatorDir, filepath.Join(base, "hop")); err != nil {
			t.Fatalf("G-STG-w SETUP: %v", err)
		}

		const rounds = 25
		for i := 0; i < rounds; i++ {
			stgwPlantMission(t, stagingName)
			if err := knowledge.ShredCorpusFile(filepath.Join(stagingName, "corpus.db")); err != nil {
				t.Fatalf("G-STG-w FAILED (anti-vacuity CONTROL, round %d of %d): an ORDINARY staging corpus, "+
					"in a directory nothing is touching, was REFUSED: %v.\n\n"+
					"The mission's plaintext is exactly where it was and the appliance called that "+
					"containment. Obligation 17 is about the destruction resolving the final component "+
					"through the directory it CHECKED — not about declining to destroy anything that might "+
					"move.", i+1, rounds, err)
			}
			if gone, survivor := stgwMissionGone(stagingName); !gone {
				t.Fatalf("G-STG-w FAILED (anti-vacuity CONTROL, round %d of %d): %s survived a destruction "+
					"that returned nil.", i+1, rounds, survivor)
			}
		}
		if v := stgwVictimVerdict(operatorDir); v != "" {
			t.Fatalf("G-STG-w FAILED (anti-vacuity CONTROL): %d ordinary shreds with nothing moving still "+
				"damaged the operator's artefacts — %s. The detector above is not measuring a race; it is "+
				"measuring the ordinary path, and this arm is what tells the two apart.", rounds, v)
		}
	})
}
