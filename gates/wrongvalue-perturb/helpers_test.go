//go:build gate

package wrongvalueperturb

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
)

type perturbMember struct {
	Class string `json:"class"`
	Text  string `json:"text"`
	Tag   string `json:"tag"`
}

// callPerturbClasses runs the REAL eval.wrongvalue_perturb.perturb module as a fresh subprocess (never
// imported into this test binary, never grepped) and decodes its JSON stdout. Fresh process per call is
// deliberate — G-WVP-d's determinism gate needs two independent processes, not two calls in one.
func callPerturbClasses(t *testing.T, claim string) []perturbMember {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	py := `import json
from eval.wrongvalue_perturb.perturb import perturb_classes
print(json.dumps(perturb_classes(` + jsonQuote(claim) + `)))`
	cmd := exec.Command("python3", "-c", py)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("perturb_classes(%q) subprocess failed: %v\n%s", claim, err, out)
	}
	var members []perturbMember
	if err := json.Unmarshal(out, &members); err != nil {
		t.Fatalf("perturb_classes(%q) did not print a JSON list: %v\noutput: %s", claim, err, out)
	}
	return members
}

func jsonQuote(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func classOf(members []perturbMember, class string) (perturbMember, bool) {
	for _, m := range members {
		if m.Class == class {
			return m, true
		}
	}
	return perturbMember{}, false
}
