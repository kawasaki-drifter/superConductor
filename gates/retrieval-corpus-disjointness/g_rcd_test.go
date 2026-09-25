//go:build gate

// G-RCD (CONTRACT.md) — the frozen Phase-2 training corpus does not overlap the frozen verifier
// acceptance eval set (24RETR-P25, prover pass 201). G-RCD-a measures the real committed files;
// G-RCD-b/c prove the containment logic itself, on synthetic fixtures, is neither vacuous nor
// coincidental.
package corpusdisjointness

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}

type evalCase struct {
	ID      string `json:"id"`
	Passage string `json:"passage"`
}

// loadEvalPassages reads every non-empty `passage` field from the frozen verifier eval set.
func loadEvalPassages(t *testing.T, path string) []evalCase {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read eval set %s: %v", path, err)
	}
	var cases []evalCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("parse eval set %s: %v", path, err)
	}
	var out []evalCase
	for _, c := range cases {
		if strings.TrimSpace(c.Passage) != "" {
			out = append(out, c)
		}
	}
	return out
}

// loadTrainingPremises reads every `premise` field out of the frozen corpus's `ROW:` lines.
func loadTrainingPremises(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open training corpus %s: %v", path, err)
	}
	defer f.Close()

	var premises []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<24)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "ROW:") {
			continue
		}
		var row struct {
			Premise string `json:"premise"`
		}
		if err := json.Unmarshal([]byte(strings.TrimSpace(line[len("ROW:"):])), &row); err != nil {
			t.Fatalf("parse ROW line in %s: %v", path, err)
		}
		if strings.TrimSpace(row.Premise) != "" {
			premises = append(premises, row.Premise)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("scan training corpus %s: %v", path, err)
	}
	return premises
}

// overlappingCases returns the ids of eval cases whose passage verbatim-contains, or is
// verbatim-contained by, any training premise — symmetric substring, matching the prover's own
// measurement (AUDIT-FINDINGS-2026-09-25-24RETR-P25.md).
func overlappingCases(cases []evalCase, premises []string) []string {
	var flagged []string
	for _, c := range cases {
		for _, p := range premises {
			if p == "" {
				continue
			}
			if strings.Contains(c.Passage, p) || strings.Contains(p, c.Passage) {
				flagged = append(flagged, c.ID)
				break
			}
		}
	}
	return flagged
}

func TestGRCD_a_FrozenTrainingCorpusDisjointFromFrozenEvalSet(t *testing.T) {
	root := repoRoot(t)
	cases := loadEvalPassages(t, filepath.Join(root, "eval", "goldset", "verifier", "cases.json"))
	premises := loadTrainingPremises(t, filepath.Join(root, "ops", "24RETR-P21-evidence", "phase2-corpus-pairs-sample4000.txt"))

	if len(cases) == 0 {
		t.Fatal("loaded zero eval cases — path or schema drift, not a real disjointness result")
	}
	if len(premises) == 0 {
		t.Fatal("loaded zero training premises — path or schema drift, not a real disjointness result")
	}

	flagged := overlappingCases(cases, premises)
	if len(flagged) != 0 {
		t.Errorf("%d of %d eval cases overlap a frozen training premise (want 0): %v",
			len(flagged), len(cases), flagged)
	}
}

func TestGRCD_b_SyntheticDisjointPairPassesClean(t *testing.T) {
	cases := []evalCase{{ID: "synth-clean", Passage: "The quartermaster issued fresh boots to the recruits."}}
	premises := []string{"The engine room reported a coolant pressure drop at 0300."}

	if flagged := overlappingCases(cases, premises); len(flagged) != 0 {
		t.Fatalf("disjoint synthetic pair falsely flagged: %v — check is vacuously red", flagged)
	}
}

func TestGRCD_c_SyntheticOverlappingPremiseCaught(t *testing.T) {
	passage := "The terminal entered service in July 2002."
	premiseContainsPassage := "Background: " + passage + " No further changes were recorded."
	premiseEqualsPassage := "The terminal entered service in July 2002."

	casePremiseContains := []evalCase{{ID: "synth-contains", Passage: passage}}
	if flagged := overlappingCases(casePremiseContains, []string{premiseContainsPassage}); len(flagged) != 1 {
		t.Errorf("premise-contains-passage shape not caught: flagged=%v", flagged)
	}

	caseExact := []evalCase{{ID: "synth-exact", Passage: passage}}
	if flagged := overlappingCases(caseExact, []string{premiseEqualsPassage}); len(flagged) != 1 {
		t.Errorf("passage-equals-premise shape not caught: flagged=%v", flagged)
	}
}
