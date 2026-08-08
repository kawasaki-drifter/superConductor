//go:build gate

// G-ABS-e — OPEN-FINDINGS 24SPILL-P26: A REFUSAL ON THE BOOT PATH MUST NAME THE ACT THAT CLEARS IT.
//
// REVIEWER-AUTHORED AMENDMENT (CONTRACT.md change log #2), gate-first against a live REVIEWER-lane row. RED
// at HEAD. It is an amendment to a frozen unit and not a new unit because it is this unit's own §6
// obligation, measured: §6 required the round to name the operator's recovery route, and it was discharged
// for ONE of the two refusal branches.
//
// THE DEFECT, MEASURED (prover pass 96 §2), with the real cmd/scd, PBKDF2 custody, one run dir: four
// objects planted at store.db.mission on a VIRGIN box — 96 random bytes, a 0-byte file, a directory, a
// dangling symlink — each a SINGLE `create` by any writer of the run dir, and each ⇒ DID NOT SERVE
// (exit=1), permanently. The DIFFERENTIAL is what makes it a finding rather than an opinion: the same
// planted state against the binary built at 2804337b (pre-fix) ⇒ SERVED. Pre-fix the box booted; post-fix
// it never boots again. THAT IS A NEW ATTACKER CAPABILITY BOUGHT WITH A `create` — CONTRACT.md §5's
// disclosed residual is a `delete` taking the recursion one level DOWN; this goes the other way, and gives
// an adversary who can only ADD a name a permanent denial of first provision where they previously had
// nothing. Two legitimate operator flows land on the same refusal: re-missioning a run dir, and key
// rotation.
//
// THE REFUSAL ITSELF IS NOT THE DEFECT. Fail-closed over a path that may hold a sealed mission is right and
// this contract chose it deliberately (§2, P1). The defect is that the branch a create-only adversary and
// two routine operator acts all land on is the branch with NO RECOVERY SENTENCE, while the branch that has
// one — absentStoreRefusal, verified working — is reachable only by the rarer attack.
//
// WHY THE EXISTING ARMS MISS IT: G-ABS-c uses a CLEAN virgin path and plants nothing; G-ABS-a and G-ABS-d
// drive DELETION. The commitment's presence axis takes exactly two values anywhere in gates/ — absent, and
// validly published by this mission. The third — PRESENT, FOREIGN — appears nowhere. That is 24SPILL-P24's
// own law (an axis nothing varies is an axis nothing can reach) one artefact over.
//
// HOW THIS ARM OBSERVES AN EFFECT AND NOT PROSE. It does not grep the message for a recovery sentence and
// stop there. It reads the act OUT of the refusal and then CARRIES IT OUT, and requires the box to come
// back — so a message that names a path in a sentence with no verb, or names an act that does not work,
// fails exactly as a silent refusal does. The DELETE branch is run FIRST as the control: it is the branch
// the prover verified is recoverable, so if the harness cannot see a working recovery route there, nothing
// this arm says about the other branch means anything.

package sealabsence

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// recoveryVerbs is the vocabulary a refusal may use to tell an operator what to do. It is deliberately tiny
// and it is the arm's own risk, stated: ⭐ A DETECTOR'S MUTANT IS DRAWN FROM ITS OWN VOCABULARY, so a fix
// that says "unlink" would fail this arm for a reason that is not a defect. The mitigation is not a longer
// list — it is that the arm's verdict rests on CARRYING THE ACT OUT, so widening this list can only ever
// make the arm more generous, never green over a box that does not recover.
var recoveryVerbs = []string{"remove ", "delete ", "rm ", "unlink "}

// namedRecoveryAct reads a refusal the way an operator with no terminal reads it: looking for a sentence
// that tells them to do something to a named path. It returns the paths named in such a sentence, inside
// runDir only.
//
// SEGMENT BY SEGMENT, AND THAT IS THE WHOLE POINT. Scanning the entire message for quoted paths would make
// this fixture cleverer than the operator it stands in for: every one of missionWasSealedHere's refusals
// names the commitment path — in the sentence "the mission commitment at %q does not open under this
// mission's key" — and an extractor that took paths from anywhere would infer the act nobody stated, pass,
// and certify the brick. The act has to be IN a sentence WITH a verb.
func namedRecoveryAct(log, runDir string) []string {
	var acts []string
	segs := strings.FieldsFunc(log, func(r rune) bool { return r == '\n' || r == '\r' })
	for _, seg := range segs {
		for _, sentence := range strings.Split(seg, ". ") {
			lower := strings.ToLower(sentence)
			hasVerb := false
			for _, v := range recoveryVerbs {
				if strings.Contains(lower, v) {
					hasVerb = true
					break
				}
			}
			if !hasVerb {
				continue
			}
			for _, tok := range strings.Fields(sentence) {
				tok = strings.Trim(tok, "\"'`.,;:()[]")
				if strings.HasPrefix(tok, runDir+string(os.PathSeparator)) || tok == runDir {
					acts = append(acts, tok)
				}
			}
		}
	}
	return acts
}

// carryOutRecovery performs the act the box named — removals, and nothing else, inside runDir only. A gate
// that "recovered" a box by doing something the refusal did not say would be certifying its own ingenuity.
func carryOutRecovery(t *testing.T, acts []string, runDir string) {
	t.Helper()
	for _, p := range acts {
		if !strings.HasPrefix(p, runDir) {
			t.Fatalf("G-ABS-e: refusing to act outside the run dir: %s", p)
		}
		if err := os.RemoveAll(p); err != nil {
			t.Fatalf("G-ABS-e: carrying out the act the refusal named (remove %s): %v", p, err)
		}
	}
}

// newRunDir is a VIRGIN box: an empty run directory and the operator's key material beside it.
func newRunDir(t *testing.T, tag string) (runDir, keyFile string) {
	t.Helper()
	work := t.TempDir()
	runDir = filepath.Join(work, "run-"+tag)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-ABS-e: run dir: %v", err)
	}
	keyFile = filepath.Join(work, "mission.key")
	if err := os.WriteFile(keyFile, []byte(canary+"-operator-key-material"), 0o600); err != nil {
		t.Fatalf("G-ABS-e: mission key material: %v", err)
	}
	return runDir, keyFile
}

// TestGAbsE_EveryBootRefusalNamesAnActThatClearsIt — 24SPILL-P26.
func TestGAbsE_EveryBootRefusalNamesAnActThatClearsIt(t *testing.T) {
	bin := buildSCD(t)

	// ---- THE CONTROL, FIRST: the DELETE branch, which is the one with a recovery sentence. ----
	//
	// If this cannot be shown recoverable, the harness below is measuring its own extractor and not the
	// product, and every verdict it reaches about the other branch is worthless.
	ctlDir, ctlKey := newRunDir(t, "control")
	if b := bootOnce(t, bin, ctlDir, ctlKey, "g-abs-e"); !b.served {
		t.Fatalf("G-ABS-e SETUP FAILED: the control's boot 1 — a genuine first provision at an empty run dir "+
			"— did not come up serving (%s).\n%s", b.exitMsg, b.log)
	}
	ctlStore := filepath.Join(ctlDir, "store.db")
	if err := os.Remove(ctlStore); err != nil {
		t.Fatalf("G-ABS-e SETUP: unlink the control's sealed store: %v", err)
	}
	ctlRefusal := bootOnce(t, bin, ctlDir, ctlKey, "g-abs-e")
	if ctlRefusal.served {
		t.Fatalf("G-ABS-e SETUP FAILED: the control boot with the sealed store unlinked CAME UP SERVING at %s "+
			"— that is G-ABS-a/G-ABS-d's subject and it must hold before this arm means anything.\n%s",
			ctlRefusal.addr, ctlRefusal.log)
	}
	ctlActs := namedRecoveryAct(ctlRefusal.log, ctlDir)
	if len(ctlActs) == 0 {
		t.Fatalf("G-ABS-e SETUP FAILED: the ABSENT-STORE refusal — the one branch this unit's §6 obligation "+
			"was discharged for — names no act either. Either the discharge has regressed, or this arm's "+
			"reader cannot see a recovery sentence that is there, and both of those make the assertion below "+
			"meaningless. The refusal was:\n%s", ctlRefusal.log)
	}
	carryOutRecovery(t, ctlActs, ctlDir)
	if b := bootOnce(t, bin, ctlDir, ctlKey, "g-abs-e"); !b.served {
		t.Fatalf("G-ABS-e SETUP FAILED: the act the ABSENT-STORE refusal named (%v) did NOT bring the box "+
			"back (%s).\n%s", ctlActs, b.exitMsg, b.log)
	}
	t.Logf("G-ABS-e CONTROL: the absent-store refusal named %v and carrying it out brought the box back. "+
		"The reader below can see a working recovery route when there is one.", ctlActs)

	// ---- DISCOVERY: what does the box put in a run dir that a create-only adversary could plant first? ----
	//
	// Discovered, never hard-coded. The artefact whose absence-or-presence decides a boot is the fix's to
	// choose (CONTRACT.md §2 lists three shapes); an arm that named `store.db.mission` would be gating this
	// implementation rather than the property, and would go quietly vacuous the day the fix moves it.
	entries, err := os.ReadDir(ctlDir)
	if err != nil {
		t.Fatalf("G-ABS-e: reading the run dir: %v", err)
	}
	var artefacts []string
	for _, e := range entries {
		// store.db itself is EXCLUDED, with the reason recorded rather than left implicit: a junk sealed
		// store refuses with "cannot decrypt sealed store", which is gates/L2.3's subject, is pre-existing,
		// is correct, and is outside 24SPILL-P26. Widening a MED row's scope is not the reviewer's call.
		if e.Name() == "store.db" {
			continue
		}
		artefacts = append(artefacts, e.Name())
	}
	if len(artefacts) == 0 {
		t.Fatalf("G-ABS-e SETUP FAILED: after a full provision-and-seal the run dir holds nothing besides the "+
			"sealed store, so there is no boot-deciding artefact for an adversary to plant and this arm is "+
			"measuring nothing. Run dir: %s", ctlDir)
	}
	t.Logf("G-ABS-e: artefacts a writer of the run dir could create BEFORE the box ever boots: %v", artefacts)

	// ---- THE ARM: one create, on a VIRGIN box, per artefact. ----
	planted := make([]byte, 96)
	if _, rerr := rand.Read(planted); rerr != nil {
		t.Fatalf("G-ABS-e: generating the planted bytes: %v", rerr)
	}
	for _, name := range artefacts {
		dir, key := newRunDir(t, "plant-"+name)
		if werr := os.WriteFile(filepath.Join(dir, name), planted, 0o600); werr != nil {
			t.Fatalf("G-ABS-e: planting %s: %v", name, werr)
		}

		b := bootOnce(t, bin, dir, key, "g-abs-e")
		if b.served {
			// In-contract: the box looked at the object, decided it was not evidence about this path, and
			// provisioned. Nothing to recover from.
			t.Logf("G-ABS-e: a planted %q did not stop a virgin box provisioning (served at %s).", name, b.addr)
			continue
		}

		acts := namedRecoveryAct(b.log, dir)
		if len(acts) == 0 {
			t.Fatalf("G-ABS-e FAILED (24SPILL-P26): ONE `create` — 96 bytes written at %q by any writer of the "+
				"run dir, on a box that has NEVER been provisioned — stops the appliance booting, and the "+
				"refusal names NO ACT that clears it: no sentence carries both a recovery verb (%v) and a path "+
				"in %s.\n"+
				"This is a PERMANENT DENIAL OF FIRST PROVISION bought with a create. The prover's differential "+
				"is the proof it is new: the same planted state against the pre-fix binary at 2804337b SERVED. "+
				"Two legitimate operator flows land here too — re-missioning a run dir, and key rotation — and "+
				"on a box docs/00 §5 gives no terminal, an un-actionable refusal is one inference from a "+
				"hardware-service event.\n"+
				"THE REFUSAL IS NOT THE DEFECT (CONTRACT.md §2 chose fail-closed deliberately). What is owed is "+
				"§6 applied to EVERY refusal on this path: name the operator act, not only the artefact that "+
				"caused it — as the absent-store branch already does, and as this arm's control has just "+
				"measured working.\n"+
				"The refusal was:\n%s", name, recoveryVerbs, dir, b.log)
		}

		carryOutRecovery(t, acts, dir)
		after := bootOnce(t, bin, dir, key, "g-abs-e")
		if !after.served {
			t.Fatalf("G-ABS-e FAILED (24SPILL-P26): with 96 planted bytes at %q on a VIRGIN box the appliance "+
				"refused, named the act %v, and CARRYING THAT ACT OUT DID NOT BRING IT BACK (%s).\n"+
				"A recovery sentence that does not recover is worse than none: it costs the operator the one "+
				"attempt they had and leaves them where a silent refusal would have.\n%s",
				name, acts, after.exitMsg, after.log)
		}
		t.Logf("G-ABS-e: a planted %q refused, named %v, and the box came back after it.", name, acts)
	}

	t.Logf("G-ABS-e PASS: every boot refusal a single create can provoke on a virgin box named an act, and " +
		"every named act brought the appliance back.")
}
