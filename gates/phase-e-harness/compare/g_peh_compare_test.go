//go:build gate

// G-PEH-compare (CONTRACT.md §3) — eval/phase2/compare's three refusal properties and its verdict logic,
// exercised BLACK-BOX against the real compare_grades binary: no gate here reads or greps compare/main.go's
// source, and no ONNX runtime is involved (compare never touches an entailer, it only compares two already-
// written JSON grade results). This package needs no builder-side refactor and runs against the code as it
// stands today.
package pehcompare

import (
	"encoding/json"
	"os"
	"os/exec"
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

// compareBin builds the real eval/phase2/compare binary once per test process and returns its path.
// Building fresh (not caching across the whole `go test` run via a package var) keeps each test simple and
// costs one `go build` — compare has no other dependents in this package, so there is nothing to amortize.
func compareBin(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	bin := filepath.Join(t.TempDir(), "compare_grades")
	cmd := exec.Command("go", "build", "-o", bin, "./eval/phase2/compare")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building eval/phase2/compare: %v\n%s", err, out)
	}
	return bin
}

// synthGrade mirrors the fields of compare/main.go's own gradeResult that its logic actually reads — the
// exact schema grade_entailer writes, but only the subset compare's checks and verdict use. Extra fields
// grade_entailer's real JSON carries (entail_bin, ort_lib, model, tokenizer, cases_file, by_shape, misses)
// are absent here on purpose: compare's own gradeResult struct does not decode them either, so their
// absence changes nothing about what is under test.
type synthGrade struct {
	Label             string  `json:"label"`
	CasesSHA256       string  `json:"cases_sha256"`
	Threshold         float64 `json:"threshold"`
	Total             int     `json:"total"`
	Correct           int     `json:"correct"`
	ExpectAcceptTotal int     `json:"expect_accept_total"`
	ExpectRejectTotal int     `json:"expect_reject_total"`
	FalseRefused      int     `json:"false_refused"`
	FalseAccepted     int     `json:"false_accepted"`
	FalseRefusedRate  float64 `json:"false_refused_rate"`
	FalseAcceptedRate float64 `json:"false_accepted_rate"`
}

// baseline is a self-consistent, matching pair's starting point — every test below copies this and varies
// exactly the field(s) its property is about, so a failure can only be attributed to that field.
func baseline() (inc, stu synthGrade) {
	g := synthGrade{
		Label:             "incumbent",
		CasesSHA256:       "deadbeef00000000000000000000000000000000000000000000000000aa",
		Threshold:         0.5,
		Total:             134,
		Correct:           104,
		ExpectAcceptTotal: 48,
		ExpectRejectTotal: 86,
		FalseRefused:      21,
		FalseAccepted:     9,
		FalseRefusedRate:  21.0 / 48.0,
		FalseAcceptedRate: 9.0 / 86.0,
	}
	s := g
	s.Label = "student"
	return g, s
}

func writeGrade(t *testing.T, dir, name string, g synthGrade) string {
	t.Helper()
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

type runResult struct {
	exitCode int
	output   string
}

func runCompare(t *testing.T, bin, incPath, stuPath string) runResult {
	t.Helper()
	cmd := exec.Command(bin, "-incumbent", incPath, "-student", stuPath)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("running compare_grades: %v\n%s", err, out)
		}
	}
	return runResult{exitCode: code, output: string(out)}
}

// TestGPEHCompareB_RefusesMismatchedCasesSHA256 — G-PEH-compare-b.
func TestGPEHCompareB_RefusesMismatchedCasesSHA256(t *testing.T) {
	bin := compareBin(t)
	dir := t.TempDir()
	inc, stu := baseline()
	stu.CasesSHA256 = "ffffffff00000000000000000000000000000000000000000000000000bb"

	incPath := writeGrade(t, dir, "incumbent.json", inc)
	stuPath := writeGrade(t, dir, "student.json", stu)
	r := runCompare(t, bin, incPath, stuPath)

	if r.exitCode == 0 {
		t.Fatalf("mismatched cases_sha256: want non-zero exit, got 0. output:\n%s", r.output)
	}
	if strings.Contains(r.output, "VERDICT") {
		t.Errorf("mismatched cases_sha256: refused but STILL printed a VERDICT line — a refusal must mean no comparison ran. output:\n%s", r.output)
	}
}

// TestGPEHCompareC_RefusesMismatchedThreshold — G-PEH-compare-c.
func TestGPEHCompareC_RefusesMismatchedThreshold(t *testing.T) {
	bin := compareBin(t)
	dir := t.TempDir()
	inc, stu := baseline()
	stu.Threshold = 0.6

	incPath := writeGrade(t, dir, "incumbent.json", inc)
	stuPath := writeGrade(t, dir, "student.json", stu)
	r := runCompare(t, bin, incPath, stuPath)

	if r.exitCode == 0 {
		t.Fatalf("mismatched threshold: want non-zero exit, got 0. output:\n%s", r.output)
	}
	if strings.Contains(r.output, "VERDICT") {
		t.Errorf("mismatched threshold: refused but STILL printed a VERDICT line. output:\n%s", r.output)
	}
}

// TestGPEHCompareD_RefusesMismatchedTotals — G-PEH-compare-d. Totals disagree despite a MATCHING
// cases_sha256/threshold — the one refusal that cannot be reduced to the sha256 check, so it needs its own
// fixture rather than riding along on G-PEH-compare-b's.
func TestGPEHCompareD_RefusesMismatchedTotals(t *testing.T) {
	bin := compareBin(t)
	dir := t.TempDir()
	inc, stu := baseline()
	stu.Total = inc.Total + 1
	stu.ExpectAcceptTotal = inc.ExpectAcceptTotal + 1

	incPath := writeGrade(t, dir, "incumbent.json", inc)
	stuPath := writeGrade(t, dir, "student.json", stu)
	r := runCompare(t, bin, incPath, stuPath)

	if r.exitCode == 0 {
		t.Fatalf("mismatched totals (matching sha256/threshold): want non-zero exit, got 0. output:\n%s", r.output)
	}
	if strings.Contains(r.output, "VERDICT") {
		t.Errorf("mismatched totals: refused but STILL printed a VERDICT line. output:\n%s", r.output)
	}
}

// TestGPEHCompareE_VerdictQuadrants — G-PEH-compare-e. Six fixture pairs, matching cases_sha256/threshold/
// totals throughout, varying only the two rate fields — the CONTRACT §3 table. Reads the printed VERDICT
// line, the same text an operator reading the tool's own output sees.
func TestGPEHCompareE_VerdictQuadrants(t *testing.T) {
	bin := compareBin(t)

	const shipsLine = "VERDICT: SHIPS"
	const standsLine = "VERDICT: INCUMBENT STANDS"

	cases := []struct {
		name          string
		refusedDelta  float64 // student refused rate - incumbent refused rate
		acceptedDelta float64 // student accepted rate - incumbent accepted rate
		want          string
	}{
		{"ties_on_both", 0, 0, standsLine},
		{"refused_worse_accepted_equal", +0.05, 0, standsLine},
		{"refused_equal_accepted_worse", 0, +0.05, standsLine},
		{"both_worse", +0.05, +0.05, standsLine},
		{"refused_better_accepted_equal", -0.05, 0, shipsLine},
		{"refused_better_accepted_better", -0.05, -0.05, shipsLine},
		{"refused_better_accepted_worse", -0.05, +0.05, standsLine},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			inc, stu := baseline()
			stu.FalseRefusedRate = inc.FalseRefusedRate + c.refusedDelta
			stu.FalseAcceptedRate = inc.FalseAcceptedRate + c.acceptedDelta

			incPath := writeGrade(t, dir, "incumbent.json", inc)
			stuPath := writeGrade(t, dir, "student.json", stu)
			r := runCompare(t, bin, incPath, stuPath)

			if r.exitCode != 0 {
				t.Fatalf("%s: matching cases_sha256/threshold/totals — want exit 0, got %d. output:\n%s", c.name, r.exitCode, r.output)
			}
			if !strings.Contains(r.output, c.want) {
				other := standsLine
				if c.want == standsLine {
					other = shipsLine
				}
				if strings.Contains(r.output, other) {
					t.Errorf("%s: want %q, got the OPPOSITE verdict %q. output:\n%s", c.name, c.want, other, r.output)
				} else {
					t.Errorf("%s: want %q, output contained neither verdict line:\n%s", c.name, c.want, r.output)
				}
			}
		})
	}
}
