package main

// self_knowledge.go — boot-time opening of the appliance's own pre-built, read-only documentation
// store (docs/00 §6 2026-08-25 row, TASKS.md "Self-knowledge corpus" arc, step 2). The store itself
// is built at PACKAGE time (scripts/build-self-knowledge.sh) and shipped beside scd.app in the
// bundle (embed-helpers.sh); this file only locates and opens what packaging already wrote. It is
// opened ONCE, here, and never reopened, never provisioned into, and never touched by the staging
// sweep or a zeroize's shredHalves — the two-store split is what lets crypto-shred destroy the
// mission store while this one keeps answering.
//
// Never provisioned, never reopened, never in any shredHalves composition: mission-only-by-omission
// is exactly the failure this arc's docs/00 §6 constraint forbids at every OTHER site that touches
// `s.store` (this file's sibling comments there record each of those decisions explicitly).

import (
	"log"
	"os"
	"path/filepath"

	"superconductor/services/knowledge"
)

// The two corpus labels this arc's step 3 puts on a citation and step 2 puts on a library row —
// named once so every site spells them the same way (docs/00 §6: "the distinction rides on the
// citation, which names its store").
const (
	storeMission   = "mission"
	storeAppliance = "appliance"
)

// selfKnowledgeBudget is the self-knowledge store's OWN retrieval cut (self-knowledge corpus arc,
// step 4) — a SEPARATE budget from knowledge.FinalMax (the mission store's cut), never merged into
// one candidate set and cut together (24INGEST-P5's crowding shape: appliance documentation would
// take slots from mission answers, and a mission question would silently get worse).
//
// MEASURED, not invented — full numbers in TASKS.md's "retrieval across two stores" step. Budgets
// 1, 2, 3 and 5 were tried against the shipped self-knowledge store, live, over several trials per
// question (the reasoning model's known ~5% paraphrase miss rate, 24GROUND-P2, makes a single trial
// unreliable). Budget 1 never grounded an appliance question across trials; 2 and 3 grounded the
// same question at a similar rate (worse than 1, not distinguishably better than each other); 5
// showed no further gain and one single-trial regression. 2 is chosen as the smallest budget that
// measurably beats 1 — there was no measured reason to prefer 3 or 5 over it. No budget in this
// range fixed a SEPARATE, measured defect: one appliance question never grounded at ANY budget
// (confirmed directly against Store.Retrieve up to TopK=20) because its answer sentence is buried
// inside a large multi-topic bullet-list chunk in docs/00 §3 — a chunking dilution, not a budget
// question, and not fixed here (see TASKS.md for detail; it is the reviewer's finding to route).
// PROVISIONAL, NOT MEASURED (24SELF-P1). Raised from 2 to knowledge.FinalMax on 2026-08-25 after
// measuring that 2 cut off the chunks that answer appliance questions: "What is every verb
// response?" has its answering rows at ranks 3-6 and "What happens when Zeroize is triggered?" has
// the L2.3 crypto-shred row at rank 3 — both returned ungrounded end to end, and the first of them
// GROUNDED before the two-store split, when the same documents competed for FinalMax slots in one
// corpus.
//
// THE ORIGINAL 2 WAS CHOSEN HONESTLY AND COULD NOT BE MEASURED. A budget is a TRADE between
// mission recall and appliance recall, and mission recall was identically ZERO at the time
// (24INGEST-P6: the mission corpus was pypdf-extracted and grounds nothing), so every value from 1
// to 5 measured the same. This value is no better founded — it restores the pre-split behaviour
// and special-cases nothing, which is the most defensible thing available until the trade exists.
//
// RE-MEASURE THIS once the Docling payload is provisioned and the mission corpus actually grounds.
// That is the first moment a budget can be chosen on evidence rather than on the absence of it.
const selfKnowledgeBudget = knowledge.FinalMax

// selfKnowledgeEnv overrides the resolved path — the same escape-hatch shape as SC_ENTAIL_* (see
// main.go's entail activation): a dev box or a differently-laid-out install names it directly,
// checked before the bundle-relative guess.
const selfKnowledgeEnv = "SC_SELF_KNOWLEDGE_PATH"

// resolveSelfKnowledgePath finds the shipped store without assuming where the daemon was launched
// from — the same class of problem 24PROV-P6 solved for the ingestor, which is why the answer has
// the same shape: SC_SELF_KNOWLEDGE_PATH first, then the bundle-relative location embed-helpers.sh
// actually writes to.
//
// scd's own executable is nested TWO bundles deep: .../superConductor.app/Contents/MacOS/scd.app/
// Contents/MacOS/scd. embed-helpers.sh puts self-knowledge.db in the OUTER bundle's
// Contents/Resources — five filepath.Dir() calls up from the scd binary reaches Contents/, then
// down into Resources/.
//
// RESOURCES, NOT MacOS. Contents/MacOS is a CODE directory: codesign requires every file in it to
// be signable as code, so a .db there fails the outer signature with "code object is not signed at
// all" and breaks the build (measured 2026-08-25). Resources is sealed into CodeResources by
// digest, which is the right integrity mechanism for data and leaves it just as tamper-evident.
//
// The legacy Contents/MacOS location is still probed AFTER the correct one, so an older bundle on
// a box keeps working rather than silently losing self-knowledge on upgrade.
//
// Returns "" if nothing resolves: self-knowledge is optional, never fatal to boot.
func resolveSelfKnowledgePath() string {
	if p := os.Getenv(selfKnowledgeEnv); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
		log.Printf("scd: %s=%q does not exist — self-knowledge unavailable this boot", selfKnowledgeEnv, p)
		return ""
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	// Five up from .../Contents/MacOS/scd.app/Contents/MacOS/scd reaches the OUTER Contents/.
	contents := exe
	for range 5 {
		contents = filepath.Dir(contents)
	}
	// The correct location first, then the legacy one an older bundle used.
	for _, candidate := range []string{
		filepath.Join(contents, "Resources", "self-knowledge.db"),
		filepath.Join(contents, "MacOS", "self-knowledge.db"),
	} {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

// openSelfKnowledgeStore resolves and opens the shipped store. It never fails the boot: a dev
// binary, an older bundle, or a box with neither fallback simply serves without appliance
// self-knowledge — the same honest-absence shape as an unprovisioned mission corpus, not a
// fail-closed refusal (nothing about this store is trust-bearing the way the mission corpus is).
func openSelfKnowledgeStore() *knowledge.Store {
	path := resolveSelfKnowledgePath()
	if path == "" {
		log.Printf("scd: no self-knowledge store found (%s unset, no bundle-relative self-knowledge.db) — "+
			"appliance questions will not ground", selfKnowledgeEnv)
		return nil
	}
	st, err := knowledge.Open(path)
	if err != nil {
		log.Printf("scd: self-knowledge store at %s could not be opened (appliance questions will not ground): %v",
			path, err)
		return nil
	}
	log.Printf("scd: self-knowledge store opened read-only at %s", path)
	return st
}
