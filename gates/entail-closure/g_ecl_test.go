//go:build gate

// G-ECL — THE NLI RUNNER MUST HAVE NOTHING TO SPEAK WITH.
//
// WHAT THIS UNIT IS FOR. `services/entail/client.go` spawns `cmd/scd-entail`, and that spawn site is
// declared not-outbound-capable in `gates/remote-host`'s `declaredNonOutboundSeams`. The declaration
// rests on a claim about the PROGRAM: that its dependency closure contains no HTTP client, so it
// cannot originate a request whatever it is asked to do. This unit is the thing that keeps that claim
// true, and nothing else does.
//
// WHY IT NEEDS A GATE (24ENTAIL-P3, measured 2026-08-25). The claim was FALSE for nine days and
// nobody noticed. `cmd/scd-entail` linked `net/http` through `github.com/sugarme/tokenizer`, whose
// root package imported it for HuggingFace download helpers the appliance never calls. Every
// behavioural check passed the whole time — the runner classified correctly, made no request, and
// showed nothing wrong — because the defect was in what the binary COULD do, not in what it did.
// `bc45beadf` vendored the dependency and deleted its one HTTP-importing file. The closure is clean
// today. The next dependency added to the entail runner can restore an HTTP client silently, and the
// seam declaration in gates/remote-host would become false again with no test failing.
//
// THE ASYMMETRY THAT MAKES THIS WORTH GATING. An outbound call that HAPPENS is loud: something must
// route it, something can log it, and G-RH-a censuses the client surface. An outbound CAPABILITY that
// merely exists is silent — it costs nothing, breaks nothing, and waits. `docs/00 §1`'s air-gap is
// not a claim that the appliance chooses not to speak; it is a claim that it cannot. A binary that
// links an HTTP client has already broken that, before any packet moves.
//
// WHAT IS FIXED IN PLACE, AND WHAT DELIBERATELY IS NOT. This gate fixes ONE property: no HTTP client
// in the entail runner's closure. It does NOT pin the vendoring, the tokenizer library, or the
// current dependency list — any of those may be replaced freely, and a replacement that brings no
// HTTP client passes on its merits (r47: a gate that pins a mechanism forbids its replacement).
package entailclosure

import (
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// forbidden are the stdlib packages that constitute an HTTP client. `net` and `net/url` are NOT here
// and that is deliberate: `net/url` is pure string parsing with no socket, and `net` alone can arrive
// through DNS or unix-socket code that speaks to nothing remote. The honest claim this unit defends is
// about HTTP CAPABILITY, not about every package whose path begins with "net". Naming more than the
// property needs would make the gate fail for reasons the declaration does not depend on.
var forbidden = map[string]string{
	"net/http":           "the HTTP client itself",
	"net/http/httputil":  "HTTP client/server plumbing",
	"net/http/cookiejar": "HTTP client state",
	"net/rpc":            "an RPC client over the wire",
	"net/smtp":           "an SMTP client",
}

// closureOf returns every package `go list -deps` reports for pkg — the FULL transitive closure the
// linker sees, which is the only list that answers "what can this binary do". Reading the target's
// own import block would answer a different and much weaker question: 24ENTAIL-P3's defect was three
// levels down, and cmd/scd-entail's own imports were innocent throughout.
func closureOf(t *testing.T, root, pkg string) []string {
	t.Helper()
	cmd := exec.Command("go", "list", "-deps", pkg)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("G-ECL INCONCLUSIVE: `go list -deps %s` failed in %q: %v\n%s", pkg, root, err, out)
	}
	var pkgs []string
	for _, line := range strings.Split(string(out), "\n") {
		if p := strings.TrimSpace(line); p != "" {
			pkgs = append(pkgs, p)
		}
	}
	return pkgs
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// -----------------------------------------------------------------------------------------------
// G-ECL-a — THE ENTAIL RUNNER'S CLOSURE CARRIES NO HTTP CLIENT.
// -----------------------------------------------------------------------------------------------
func TestGECLa_TheEntailRunnerCannotSpeakHTTP(t *testing.T) {
	root := repoRoot(t)
	closure := closureOf(t, root, "./cmd/scd-entail")

	// CONTROL: THE CLOSURE MUST BE A REAL ONE. A toolchain failure that returned two packages would
	// make an empty finding look like a clean one, which is the fail-quiet shape this suite prices.
	// scd-entail links onnxruntime, a tokenizer and encoding/json — its closure is in the hundreds.
	if len(closure) < 20 {
		t.Fatalf("G-ECL-a INCONCLUSIVE: `go list -deps ./cmd/scd-entail` reported only %d package(s):\n%v\n"+
			"This gate's entire finding comes from that list, and a short list is a toolchain failure, not a\n"+
			"clean closure. FAIL-CLOSED, never fail-quiet.", len(closure), closure)
	}

	var found []string
	for _, p := range closure {
		if why, bad := forbidden[p]; bad {
			found = append(found, p+" ("+why+")")
		}
	}
	sort.Strings(found)

	if len(found) > 0 {
		t.Fatalf("G-ECL-a FAILED (24ENTAIL-P3): `cmd/scd-entail` links an HTTP client:\n\n    %s\n\n"+
			"THE SEAM DECLARATION IN gates/remote-host IS NOW FALSE. `services/entail/client.go:c.bin.Path`\n"+
			"is declared not-outbound-capable on the ground that this binary has nothing to speak with. A\n"+
			"binary that links an HTTP client has already broken docs/00 §1's air-gap — which is a claim that\n"+
			"the appliance CANNOT speak, not that it chooses not to — before any packet moves.\n\n"+
			"This is how 24ENTAIL-P3 arrived and hid for nine days: every behavioural check passed, because\n"+
			"the runner made no request. The defect was in what it COULD do.\n\n"+
			"THE REMEDY IS TO REMOVE THE CAPABILITY, NOT TO WIDEN THIS LIST. If a new dependency brought it\n"+
			"in, vendor it and strip the offending file (bc45beadf did exactly that for\n"+
			"github.com/sugarme/tokenizer/file-util.go), or choose a dependency that does not link one. If\n"+
			"the capability is genuinely required, then the seam declaration must be WITHDRAWN and the seam\n"+
			"rostered with a containment gate — a different decision, and the reviewer's.\n\n"+
			"Closure size was %d packages.", strings.Join(found, "\n    "), len(closure))
	}
	t.Logf("G-ECL-a: %d packages in closure, no HTTP client among them.", len(closure))
}

// -----------------------------------------------------------------------------------------------
// G-ECL-b — THE INSTRUMENT BITES.
// -----------------------------------------------------------------------------------------------
//
// G-ECL-a passing means "no forbidden package was found". That sentence is also true of a gate whose
// `forbidden` map is empty, whose closure lookup silently returns nothing, or whose comparison never
// matches. This arm proves the discriminator works by pointing the SAME machinery at a package that
// certainly does link an HTTP client, and requiring it to be caught.
//
// `cmd/scd` is the appliance daemon: it serves the app API over loopback and is rostered, censused
// and expected to carry `net/http`. If this arm ever passes, the instrument in G-ECL-a is broken and
// its green means nothing.
func TestGECLb_TheInstrumentCatchesAKnownHTTPLinker(t *testing.T) {
	root := repoRoot(t)
	closure := closureOf(t, root, "./cmd/scd")

	var found []string
	for _, p := range closure {
		if _, bad := forbidden[p]; bad {
			found = append(found, p)
		}
	}
	if len(found) == 0 {
		t.Fatalf("G-ECL-b FAILED: the discriminator found NO forbidden package in `cmd/scd`'s closure of %d,\n"+
			"and cmd/scd serves the app API over HTTP. The instrument does not bite, so G-ECL-a's green is\n"+
			"vacuous — it would report a clean closure for a binary that links anything at all.", len(closure))
	}
	t.Logf("G-ECL-b: instrument bites — found %v in cmd/scd's closure.", found)
}
