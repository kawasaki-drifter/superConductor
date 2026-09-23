//go:build gate

// G-EV6 (CONTRACT.md §8) — auditable header. Every evidence file begins with EVAL/INPUT-SET/MODEL*/
// LINEAGE/DECODE/START, in that order, and ends (once finished) with EXIT/END. `blob=` is checked against
// the gate's OWN independent `git rev-parse HEAD:<path>` — never trusted from the runner's own claim.
package evalrunner

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var headerLineRe = []struct {
	name string
	re   *regexp.Regexp
}{
	{"EVAL", regexp.MustCompile(`(?m)^EVAL: (\S+)$`)},
	{"INPUT-SET", regexp.MustCompile(`(?m)^INPUT-SET: (\S+) blob=([0-9a-f]{40})$`)},
	{"LINEAGE", regexp.MustCompile(`(?m)^LINEAGE: violations=0$`)},
	{"DECODE", regexp.MustCompile(`(?m)^DECODE: (.*)$`)},
	{"START", regexp.MustCompile(`(?m)^START: (\S+)$`)},
}

func TestGEV6_HeaderPresentInOrder(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{standardEntry("hdr")})
	wantBlob := fx.blobSHA("eval/goldset/basic.json")

	r := run(t, fx, nil, "--eval", "hdr", "--out", "ops/ev6-evidence/a.txt")
	wantStarted(t, r)
	evidence, ok := waitForFinished(filepath.Join(fx.root, "ops/ev6-evidence/a.txt"), 15*time.Second)
	if !ok {
		t.Fatalf("run never finished")
	}

	lines := strings.Split(evidence, "\n")
	// EVAL, INPUT-SET, MODEL(s), LINEAGE, DECODE, START must appear, in that relative order (MODEL lines
	// may repeat once per registry model; here there is exactly one).
	idx := map[string]int{}
	for i, line := range lines {
		for _, h := range headerLineRe {
			if h.re.MatchString(line) && idx[h.name] == 0 {
				idx[h.name] = i + 1 // 1-based so "missing" (0) is distinguishable from "line 0"
			}
		}
		if regexp.MustCompile(`^MODEL: gpt-oss:20b digest=`).MatchString(line) {
			idx["MODEL"] = i + 1
		}
	}
	order := []string{"EVAL", "INPUT-SET", "MODEL", "LINEAGE", "DECODE", "START"}
	prev := 0
	for _, name := range order {
		if idx[name] == 0 {
			t.Fatalf("missing %s: line in header:\n%s", name, evidence)
		}
		if idx[name] < prev {
			t.Errorf("%s: line out of order (want after the previous header line):\n%s", name, evidence)
		}
		prev = idx[name]
	}

	if m := regexp.MustCompile(`(?m)^INPUT-SET: eval/goldset/basic\.json blob=([0-9a-f]{40})$`).FindStringSubmatch(evidence); m == nil {
		t.Errorf("no INPUT-SET line naming eval/goldset/basic.json:\n%s", evidence)
	} else if m[1] != wantBlob {
		t.Errorf("blob=%s, want the gate's own git rev-parse HEAD:eval/goldset/basic.json = %s", m[1], wantBlob)
	}

	if !regexp.MustCompile(`(?m)^EXIT: 0$`).MatchString(evidence) {
		t.Errorf("no `EXIT: 0` line for a successful run:\n%s", evidence)
	}
	if !regexp.MustCompile(`(?m)^END: \S+$`).MatchString(evidence) {
		t.Errorf("no `END:` line:\n%s", evidence)
	}
}

// A two-model entry gets one MODEL line per model, in registry order.
func TestGEV6_OneModelLinePerModel(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123", "gemma4:26b": "sha-def456"})
	fx.registerAndCommit([]registryEntry{{
		ID: "pair", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b", "gemma4:26b"},
	}})
	r := run(t, fx, nil, "--eval", "pair", "--out", "ops/ev6-evidence/b.txt")
	wantStarted(t, r)
	evidence, ok := waitForFinished(filepath.Join(fx.root, "ops/ev6-evidence/b.txt"), 15*time.Second)
	if !ok {
		t.Fatalf("run never finished")
	}
	for _, tag := range []string{"gpt-oss:20b", "gemma4:26b"} {
		re := regexp.MustCompile(`(?m)^MODEL: ` + regexp.QuoteMeta(tag) + ` digest=`)
		if !re.MatchString(evidence) {
			t.Errorf("no MODEL line for %s:\n%s", tag, evidence)
		}
	}
	first := strings.Index(evidence, "MODEL: gpt-oss:20b")
	second := strings.Index(evidence, "MODEL: gemma4:26b")
	if first < 0 || second < 0 || first > second {
		t.Errorf("MODEL lines not in registry order:\n%s", evidence)
	}
}
