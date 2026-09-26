// Command compare_grades is the second half of the Phase-E harness: takes two grade_entailer JSON
// outputs (../grade) and prints the head-to-head this campaign is actually for. Refuses to compare two
// runs that did not grade byte-identical cases.json content (CasesSHA256 mismatch) -- "frozen criteria
// untouched" is asserted here, not just claimed.
//
// Usage:
//
//	go run ./eval/phase2/compare -incumbent /tmp/incumbent-grade.json -student /tmp/student-grade.json
//
// Verdict: SHIPS iff the student's false-refused rate is strictly lower AND its false-accepted rate is
// not higher than the incumbent's, on the same frozen 134-case set. Anything else: INCUMBENT STANDS.
// This tool only reports; the trust-path swap itself is never made here or by anything it calls (D-26:
// "reserved operator act... file it for Dave").
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type gradeResult struct {
	Label             string  `json:"label"`
	Model             string  `json:"model"`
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

func load(path string) gradeResult {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "compare_grades:", err)
		os.Exit(1)
	}
	var r gradeResult
	if err := json.Unmarshal(data, &r); err != nil {
		fmt.Fprintln(os.Stderr, "compare_grades: parsing", path, "-", err)
		os.Exit(1)
	}
	return r
}

func main() {
	incPath := flag.String("incumbent", "", "incumbent's grade_entailer JSON output (required)")
	stuPath := flag.String("student", "", "student's grade_entailer JSON output (required)")
	flag.Parse()
	if *incPath == "" || *stuPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	inc, stu := load(*incPath), load(*stuPath)

	if inc.CasesSHA256 != stu.CasesSHA256 {
		fmt.Fprintf(os.Stderr, "compare_grades: REFUSED -- the two runs graded DIFFERENT cases.json content "+
			"(incumbent sha256=%s, student sha256=%s). The comparison would not be apples-to-apples. "+
			"Re-run both against the identical frozen file.\n", inc.CasesSHA256, stu.CasesSHA256)
		os.Exit(1)
	}
	if inc.Total != stu.Total || inc.ExpectAcceptTotal != stu.ExpectAcceptTotal || inc.ExpectRejectTotal != stu.ExpectRejectTotal {
		fmt.Fprintln(os.Stderr, "compare_grades: REFUSED -- case totals disagree despite matching cases.json digest; something is wrong with one of the runs.")
		os.Exit(1)
	}
	if inc.Threshold != stu.Threshold {
		fmt.Fprintf(os.Stderr, "compare_grades: REFUSED -- the two runs used different thresholds "+
			"(incumbent=%.4f, student=%.4f) -- not the same harness.\n", inc.Threshold, stu.Threshold)
		os.Exit(1)
	}

	fmt.Printf("%-30s %14s %14s %10s\n", "", "incumbent", "student", "delta")
	fmt.Printf("%-30s %13d/%d %13d/%d\n", "cases (total)", inc.Total, inc.Total, stu.Total, stu.Total)
	fmt.Printf("%-30s %13.1f%% %13.1f%% %+9.1fpp\n", "overall accuracy",
		100*float64(inc.Correct)/float64(inc.Total), 100*float64(stu.Correct)/float64(stu.Total),
		100*float64(stu.Correct)/float64(stu.Total)-100*float64(inc.Correct)/float64(inc.Total))
	fmt.Printf("%-30s %13d/%d %13d/%d\n", "false-refused (want lower)",
		inc.FalseRefused, inc.ExpectAcceptTotal, stu.FalseRefused, stu.ExpectAcceptTotal)
	fmt.Printf("%-30s %13.1f%% %13.1f%% %+9.1fpp\n", "false-refused rate",
		100*inc.FalseRefusedRate, 100*stu.FalseRefusedRate, 100*stu.FalseRefusedRate-100*inc.FalseRefusedRate)
	fmt.Printf("%-30s %13d/%d %13d/%d\n", "false-accepted (must not rise)",
		inc.FalseAccepted, inc.ExpectRejectTotal, stu.FalseAccepted, stu.ExpectRejectTotal)
	fmt.Printf("%-30s %13.1f%% %13.1f%% %+9.1fpp\n", "false-accepted rate",
		100*inc.FalseAcceptedRate, 100*stu.FalseAcceptedRate, 100*stu.FalseAcceptedRate-100*inc.FalseAcceptedRate)

	refusedDown := stu.FalseRefusedRate < inc.FalseRefusedRate
	acceptedNotUp := stu.FalseAcceptedRate <= inc.FalseAcceptedRate
	fmt.Println()
	if refusedDown && acceptedNotUp {
		fmt.Println("VERDICT: SHIPS -- student beats incumbent on false-refused, does not regress false-accepted.")
	} else {
		reason := ""
		if !refusedDown {
			reason += "false-refused did not improve; "
		}
		if !acceptedNotUp {
			reason += "false-accepted regressed; "
		}
		fmt.Println("VERDICT: INCUMBENT STANDS --", reason)
	}
	fmt.Println("(This tool only reports. The trust-path swap is a reserved operator act -- not made here.)")
}
