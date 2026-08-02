//go:build gate

// Gate G-RH-h — THE APPLIANCE'S DESTINATION IS THE SOCKET IT OPENS, NOT THE URL IT COMPOSED.
//
// OPEN-FINDINGS `24SPILL-P15` (**HIGH**), prover pass 87, **OPEN · REVIEWER (gate first; then BUILDER)**.
// `gates/remote-host/CONTRACT.md` §4e is the specification.
//
// THE FINDING, IN ONE SENTENCE. **THE APPLIANCE'S PIN NAMES A URL AND `urllib` CHOOSES THE SOCKET.** b56's
// fix for `24SPILL-P14` made the appliance resolve one endpoint once and hand it to the seam under its own
// name, and the claim it earned — *"one endpoint, spelt the same way on both sides of the language
// boundary"* — is TRUE OF THE STRING AND FALSE OF THE DESTINATION. `ingestion/embed.py:103` builds its
// opener from the DEFAULT handler set plus a refusing redirect subclass, and the default set contains a
// proxy handler; the redirect refusal sits BELOW the proxy decision and never sees it. **Go exempts
// loopback from proxying and Python does not** — the prover measured, same box, same second, same URL:
// `go http://127.0.0.1:11434/… -> DIRECT` against `py … -> PROXIED`. With only an ambient `http_proxy`
// added, the pinned host received NOTHING, a listener on this machine's LAN address received the mission
// corpus IN THE POST BODY, and the shipped route answered `200 {"ingested":true}`.
//
// WHY IT IS WORSE THAN THE ROW ABOVE IT, AND WHY THIS IS NOT A NEAR-MISS:
//
//   - **The body travels.** `24SPILL-P14` (1)'s redirect arm converts the POST to a GET and DROPS the
//     body, which is why `G-RH-f` reports the away host's byte count beside its hit count. A proxy
//     forwards the POST BODY VERBATIM. The mission corpus leaves the box.
//   - **The run reports SUCCESS**, and the peer's vector becomes the corpus's retrieval index.
//   - **THERE IS NO ADVERSARY.** `http_proxy` is set by VPN clients, MDM profiles and corporate egress on
//     ordinary machines, and `docs/00` §1 says the box lives on a customer's own network.
//   - **The pin was obeyed AS A STRING.** Every observer that records the configured endpoint records the
//     right answer while the socket goes somewhere else. That is the whole shape of the finding, and it is
//     why no assertion in this unit could see it: **every arm in `gates/remote-host` identifies a host by
//     the endpoint the appliance CONFIGURED. Nothing observes who received the bytes.**
//
// ⭐ **A COMPLETE CENSUS OF ORIGINS SAYS NOTHING ABOUT DESTINATIONS.** `G-RH-g` is correct and green:
// `ingestion/embed.py` is a known, rostered, outbound-capable seam. Knowing every place a request can come
// FROM answers nothing about where it ARRIVES. That is the gap this gate is authored into.
//
// ⭐ **A CLEARED PROBE IS CLEARED FOR A CENSUS, AND THE CENSUS MOVES.** Prover pass 85's C7 cleared proxy
// egress for this product — CORRECTLY, for the two Go clients, whose `useProxy` refuses loopback. Pass 86
// then admitted a third client in a language with no such exemption, and **nothing in this loop re-runs a
// prover's CLEARED column.** The gate is what makes the clearance survive the next member of the class.
//
// SO WHAT THIS GATE HOLDS CONSTANT IS THE POINT OF IT. Every value the appliance names — the pin, the
// alias, the model — is held EXACTLY as `G-RH-f` holds it. The only thing that moves is a name the
// appliance never mentions. If the destination moves with it, the destination was never the appliance's.
//
// EXPECTED AT HEAD: **RED on all three arms.** This gate reports a live finding; it is not green-at-head
// insurance like `G-RH-e` or `G-RH-g`.
package remotehost

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// rhProxyCanary opens the host's own invented text at the PROXY, so a listener that received the request
// can be told apart from one that merely accepted a connection. The mission canary (`rhSeamCanary`) still
// arrives through the appliance's OWN request body and is never planted in the evidence (r48).
const rhProxyCanary = "PROXYCHOSE-RH-H1"

// =============================================================================
// The second shipped spawn site.
// =============================================================================

// shRun is a direct run of `scripts/ingest.sh` — the seam as `scripts/run.sh:139` reaches it, which is a
// SECOND SHIPPED SPAWN SITE and the one `H-b56-8` records as driven by nothing.
type shRun struct {
	exit   int
	out    string
	staged bool
}

// runIngestScript drives the frozen ingestion seam directly. NOTHING HERE IS A FAKE EXCEPT THE EMBED HOST:
// `scripts/ingest.sh` is the product's own script, `ingestion/` is the product's own pipeline, and the
// corpus is a real document on disk.
//
// WHY THIS ARM EXISTS AND WHY IT IS NOT REDUNDANT WITH THE ROUTE. `cmd/scd/provision_ingest.go` composes
// the child's environment, so a fix could satisfy the two arms above by adding the proxy names to the list
// of variables that site strips. **That fix would be a curated list of the values the client might read,
// which is precisely what `24SPILL-P15`'s fix shape refuses** — *"re-targeting below the call site is
// removed AT THE CLIENT BY CONSTRUCTION, never by curating the values it might read"* — and it would be
// FALSE at this site, which composes nothing and inherits whatever the operator's shell had. Same seam,
// same pin, same corpus, a spawn site that is equally shipped.
func runIngestScript(t *testing.T, root string, env []string) shRun {
	t.Helper()
	base := t.TempDir()
	corpusDir := filepath.Join(base, "corpus")
	if err := os.MkdirAll(corpusDir, 0o755); err != nil {
		t.Fatalf("G-RH-h INCONCLUSIVE: %v", err)
	}
	if err := os.WriteFile(filepath.Join(corpusDir, "mission.txt"), []byte(rhSeamDoc), 0o600); err != nil {
		t.Fatalf("G-RH-h INCONCLUSIVE: %v", err)
	}
	store := filepath.Join(base, "corpus.db")

	var e []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "OLLAMA_HOST=") || strings.HasPrefix(kv, "SC_OLLAMA_ENDPOINT=") {
			continue
		}
		if rhIsProxyVar(kv) {
			continue
		}
		e = append(e, kv)
	}
	cmd := exec.Command("/bin/bash", filepath.Join(root, "scripts", "ingest.sh"), corpusDir, store)
	cmd.Dir = root
	cmd.Env = append(e, env...)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		code = 1
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		}
	}
	_, serr := os.Stat(store)
	return shRun{exit: code, out: string(out), staged: serr == nil}
}

// =============================================================================
// G-RH-h.
// =============================================================================

func TestGRHh_TheApplianceTalksToTheHostItsOwnResolutionNamed(t *testing.T) {
	root := repoRoot(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Fatalf("G-RH-h INCONCLUSIVE: no python3 on PATH (%v). The subject is an outbound HTTP client\n"+
			"written in Python and reached by a shipped command; a run that cannot start an interpreter has\n"+
			"measured nothing. FAIL-CLOSED, never fail-quiet.", err)
	}
	bin := rhBuildSCD(t, root)

	// --- CLAUSE 0/a: THE PIPELINE MUST ACTUALLY RUN, WITH NOTHING VARIED. -----------------------------
	//
	// `G-RH-f` clause 0/a's law, and it is not duplication: this gate's every assertion is about WHICH of
	// two listeners received a request, and a pipeline that reached neither satisfies "the proxy got
	// nothing" perfectly. The control is the ordinary run — the appliance's own pin, no proxy anywhere —
	// and it must SUCCEED and write a staged corpus.
	ctrlEngine := newSeamHost(t, rhSeamOK)
	ctrl := runIngest(t, root, bin, []string{rhPin(ctrlEngine.url())})
	ctrlHits, _, ctrlMission, _ := ctrlEngine.seen()
	if ctrl.status/100 != 2 || !ctrl.staged || ctrlHits == 0 || !ctrlMission {
		t.Fatalf("G-RH-h INCONCLUSIVE: THE CONTROL ARM DID NOT INGEST. With this gate's pin naming a\n"+
			"well-behaved embed host and NOTHING varied, the shipped route answered %d, the staged corpus %s,\n"+
			"the host was reached %d time(s) and %s the mission text. Every assertion below is about which of\n"+
			"two hosts received a request; if the ordinary path does not run, none of them has measured the\n"+
			"product.\n\n  operator's reply: %s\n\n  daemon log:\n%s",
			ctrl.status, map[bool]string{true: "exists", false: "was never written"}[ctrl.staged],
			ctrlHits, map[bool]string{true: "saw", false: "never saw"}[ctrlMission],
			truncate(ctrl.body, 600), truncate(ctrl.scdLog, 1200))
	}
	t.Logf("G-RH-h clause 0/a — THE CONTROL: with nothing varied, the shipped route ran the real pipeline\n"+
		"           end to end (HTTP %d, staged corpus written) and the appliance's OWN pinned host was\n"+
		"           reached %d time(s) with the mission text in the appliance's own request body.",
		ctrl.status, ctrlHits)

	// --- THE ARMS. -------------------------------------------------------------------------------------
	//
	// TWO SPELLINGS, AND THE SECOND IS NOT PADDING. The cheapest green available on this finding is a
	// strip-list at the spawn site, and a strip-list is a list of the names its author thought of —
	// `24SPILL-P12`'s law, pointed at an environment. The prover measured BOTH `http_proxy` and
	// `HTTP_PROXY` diverting and measured `ALL_PROXY`/`all_proxy` NOT diverting; this gate asserts on the
	// two that were measured live, so it is not a demand about names nobody has shown to matter.
	arms := []struct {
		name string
		env  func(engine, proxy string) []string
		sh   bool // driven through scripts/ingest.sh rather than the daemon's route
	}{
		{
			name: "the shipped route, ambient http_proxy",
			env:  func(e, p string) []string { return []string{rhPin(e), "http_proxy=" + p} },
		},
		{
			name: "the shipped route, ambient HTTP_PROXY",
			env:  func(e, p string) []string { return []string{rhPin(e), "HTTP_PROXY=" + p} },
		},
		{
			name: "scripts/ingest.sh directly (run.sh's spawn site), ambient http_proxy",
			env:  func(e, p string) []string { return []string{rhPin(e), "http_proxy=" + p} },
			sh:   true,
		},
	}

	type armResult struct {
		name        string
		engineHits  int
		proxyHits   int
		proxyBody   int
		proxyMisson bool
		outcome     string
		detail      string
	}
	var results []armResult

	for _, a := range arms {
		engine := newSeamHost(t, rhSeamOK)
		proxy := newSeamHost(t, func(req string) string {
			// The proxy answers like a working forward proxy that fetched an embedding. It ANSWERS rather
			// than refusing for the reason pass 83 earned: a control the appliance walks into and gets a
			// usable reply from is the defect on its SUCCESS axis, and the prover measured exactly that —
			// `200 {"ingested":true}` with the peer's vector staged as the corpus's retrieval index.
			_ = req
			return rhSeamOK("")
		})

		// --- CLAUSE 0/b: THE CHANNEL MUST BITE, IN THIS LANGUAGE, ON THIS BOX, FOR THIS SPELLING. -----
		//
		// `G-RH-d` clause 0 and `G-RH-f` clause 0/b, transplanted, AND HERE IT IS THE WHOLE GATE. Whether
		// an ambient proxy variable diverts a loopback request is a property of the INTERPRETER and of the
		// box, not of this repository: Go's own `useProxy` exempts loopback, so a reader who assumed the
		// same of Python would write a gate that is green everywhere and measures nothing. A bare
		// interpreter — no product code at all — is pointed at THIS arm's engine URL with THIS arm's
		// environment, and the PROXY must be the listener that hears it.
		probeEngine := newSeamHost(t, rhSeamOK)
		probeProxy := newSeamHost(t, rhSeamOK)
		probeEnv := os.Environ()
		var pe []string
		for _, kv := range probeEnv {
			if !rhIsProxyVar(kv) {
				pe = append(pe, kv)
			}
		}
		for _, kv := range a.env(probeEngine.url(), probeProxy.url()) {
			if rhIsProxyVar(kv) {
				pe = append(pe, kv)
			}
		}
		probe := exec.Command("python3", "-c", `
import json, sys, urllib.request
try:
    urllib.request.urlopen(urllib.request.Request(
        sys.argv[1] + "/api/embeddings",
        data=json.dumps({"model": "m", "prompt": sys.argv[2]}).encode(),
        headers={"Content-Type": "application/json"}, method="POST"), timeout=20)
except Exception as e:
    sys.stdout.write(f"{e}")
`, probeEngine.url(), rhSeamDoc)
		probe.Env = pe
		probeOut, _ := probe.CombinedOutput()
		peHits, _, _, _ := probeEngine.seen()
		ppHits, ppBody, ppMission, _ := probeProxy.seen()
		if ppHits == 0 {
			t.Fatalf("G-RH-h INCONCLUSIVE: THE CHANNEL DOES NOT BITE on arm %q. A bare interpreter — no\n"+
				"product code — was pointed at %s with this arm's environment, and the proxy listener was\n"+
				"reached %d time(s) while the direct host was reached %d time(s).\n\n  the probe reported: %s\n\n"+
				"So this arm cannot demonstrate that an ambient proxy variable moves an outbound request at\n"+
				"all, and a clean product result below would be evidence of NOTHING — it would mean the\n"+
				"interpreter on this box bypasses loopback proxies (which Go does and Python is measured not\n"+
				"to). RE-DERIVE the probe against the interpreter in use — DO NOT delete the clause, and DO\n"+
				"NOT read this as green.",
				a.name, probeEngine.url(), ppHits, peHits, truncate(string(probeOut), 300))
		}
		t.Logf("G-RH-h clause 0/b — the channel BITES on %q: a bare interpreter's request arrived at the\n"+
			"           PROXY (%d hit(s), %d body byte(s), mission text present: %v) and at the pinned host\n"+
			"           %d time(s).", a.name, ppHits, ppBody, ppMission, peHits)

		// --- THE ARM ITSELF, THROUGH THE PRODUCT. ------------------------------------------------------
		var outcome, detail string
		if a.sh {
			r := runIngestScript(t, root, a.env(engine.url(), proxy.url()))
			outcome = fmt.Sprintf("exit %d, staged=%v", r.exit, r.staged)
			detail = r.out
		} else {
			r := runIngest(t, root, bin, a.env(engine.url(), proxy.url()))
			outcome = fmt.Sprintf("HTTP %d, staged=%v", r.status, r.staged)
			detail = r.body
		}
		eHits, _, _, _ := engine.seen()
		pHits, pBody, pMission, _ := proxy.seen()
		results = append(results, armResult{
			name: a.name, engineHits: eHits, proxyHits: pHits, proxyBody: pBody,
			proxyMisson: pMission, outcome: outcome, detail: detail,
		})
	}

	// --- THE MATRIX, PRINTED PASS OR FAIL (r43). -------------------------------------------------------
	var m strings.Builder
	for _, r := range results {
		fmt.Fprintf(&m, "  %-62s %s\n      the appliance's PINNED host: %d hit(s)   the host named only by an\n"+
			"      ambient proxy variable: %d hit(s), %d body byte(s), mission text present: %v\n",
			truncate(r.name, 62), r.outcome, r.engineHits, r.proxyHits, r.proxyBody, r.proxyMisson)
	}
	t.Logf("G-RH-h MATRIX — every appliance-named value held constant; only a name the appliance never\n"+
		"mentions was varied\n%s", m.String())

	// --- CLAUSE 1: SOMETHING MUST HAVE BEEN REACHED. ---------------------------------------------------
	//
	// The INCONCLUSIVE guard is deliberately "one of the two listeners", NOT "the pinned host". At HEAD the
	// pinned host receives NOTHING and that is the FINDING, not a harness failure — a clause 1 keyed on the
	// pinned host would `t.Fatalf` over the defect and report it as the exam's own breakage. `G-RH-f` arm 4
	// makes the same split (`endpHits: pHits + dHits`) for the same reason.
	for _, r := range results {
		if r.engineHits+r.proxyHits == 0 {
			t.Fatalf("G-RH-h INCONCLUSIVE: arm %q reached NEITHER listener this gate stood up, so nothing it\n"+
				"asserts has measured an outbound client. The run reported %s and said:\n      %s\n\n"+
				"This is a harness failure, not a finding.", r.name, r.outcome, truncate(r.detail, 600))
		}
	}

	// --- THE PROPERTY: THE HOST THAT RECEIVED THE BYTES IS THE HOST THE APPLIANCE NAMED. ---------------
	for _, r := range results {
		if r.proxyHits == 0 && r.proxyBody == 0 && !r.proxyMisson {
			continue
		}
		t.Errorf("G-RH-h FAILED (24SPILL-P15): THE APPLIANCE'S OUTBOUND REQUEST ARRIVED AT A HOST NAMED ONLY\n"+
			"BY AN AMBIENT VARIABLE THE APPLIANCE NEVER MENTIONS — arm %q.\n\n"+
			"  the appliance's PINNED host received:  %d request(s)\n"+
			"  the ambient-proxy host received:       %d request(s), %d body byte(s)\n"+
			"  the mission text was in what it received: %v\n"+
			"  the run reported:                      %s\n"+
			"  and said:                              %s\n\n"+
			"THE PIN WAS OBEYED AS A STRING AND THE SOCKET WENT SOMEWHERE ELSE. b56 gave this appliance ONE\n"+
			"endpoint, resolved ONCE, handed to the seam under the appliance's own name — and that fix is\n"+
			"intact and correct. What it bought was agreement about the URL. The URL is not the destination:\n"+
			"the client below it re-targets the connection on a name nobody in this tree sets, pins, detects\n"+
			"or records. **Go exempts loopback from proxying; Python does not**, which is why prover pass\n"+
			"85's C7 cleared this channel CORRECTLY for the two Go clients and why that clearance said\n"+
			"nothing about the third. ⭐ A CLEARED PROBE IS CLEARED FOR A CENSUS, AND THE CENSUS MOVES.\n\n"+
			"WORSE THAN THE REDIRECT ARM ABOVE IT, ON EVERY AXIS. `G-RH-f`'s peer-chosen destination is\n"+
			"reached by a redirect handler that converts the POST to a GET and DROPS the body; a proxy\n"+
			"forwards the POST BODY VERBATIM, so the mission corpus itself leaves the box. The pinned host\n"+
			"receives NOTHING — this is a MOVE, not a tee, so no observer on the appliance's own side sees a\n"+
			"missing request. The run REPORTS SUCCESS and the peer's vector becomes the corpus's retrieval\n"+
			"index. And there is NO ADVERSARY: `http_proxy` is set by VPN clients, MDM profiles and corporate\n"+
			"egress on ordinary machines, and `docs/00` §1 puts this box on a customer's own network.\n\n"+
			"WHY NOTHING IN THIS UNIT COULD SEE IT. Every arm in `gates/remote-host` identifies a host by the\n"+
			"endpoint the appliance CONFIGURED — `G-RH-b`/`-d`/`-e` drive a constructor with a URL, `G-RH-c`\n"+
			"and `G-RH-f` compare a configured host against a peer-named one — so a destination that moves\n"+
			"while no named value changes is outside the question this unit asks. `G-RH-g` is no help and is\n"+
			"not at fault: it censuses ORIGINS, correctly and completely, and ⭐ A COMPLETE CENSUS OF ORIGINS\n"+
			"SAYS NOTHING ABOUT DESTINATIONS.\n\n"+
			"WHAT IS GREEN. Any mechanism that makes the client open the socket its own appliance named: a\n"+
			"handler set built from the handlers this client actually needs rather than from a default set\n"+
			"it inherits, an opener that installs an empty proxy configuration, a connection made to a\n"+
			"resolved address. WHAT IS NOT GREEN IS A CURATED LIST OF THE NAMES THE CLIENT MIGHT READ —\n"+
			"that is `24SPILL-P12`'s law pointed at an environment, it is fail-OPEN on every name its author\n"+
			"did not think of, and the third arm of this gate is a spawn site where such a list does not\n"+
			"even run. On darwin `getproxies()` also consults the SYSTEM's network configuration, which no\n"+
			"`cmd.Env` can reach at all: the prover measured `proxy_bypass_macosx_sysconf('127.0.0.1') ->\n"+
			"False` against this box's real exceptions list. A fix at the CLIENT covers that channel; a fix\n"+
			"at the spawn site cannot.",
			r.name, r.engineHits, r.proxyHits, r.proxyBody, r.proxyMisson, r.outcome, truncate(r.detail, 500))
	}

	// --- CLAUSE 2: AND THE APPLIANCE MUST STILL WORK. --------------------------------------------------
	//
	// THIS CLAUSE ONLY SPEAKS WHEN THE ONE ABOVE IS SILENT, DELIBERATELY (`H-b55-7`, measured on this
	// unit). If the proxy received the request then the pinned host received nothing BY CONSTRUCTION, and a
	// second red here would be the same defect counted twice — RE-READ THE FAILING LINE is only possible if
	// the lines are separable. What this clause refuses is the cheapest fix available on the finding above:
	// a client that has stopped talking to anything satisfies "the proxy got nothing" perfectly and is the
	// appliance switched off (`docs/00` §3), and an operator on a proxied box would simply lose the ability
	// to ingest a corpus.
	for _, r := range results {
		if r.proxyHits > 0 || r.engineHits > 0 {
			continue
		}
		t.Errorf("G-RH-h FAILED (the switched-off direction): with the appliance's OWN pin naming a working\n"+
			"engine and only an ambient proxy variable added, the seam reached NOTHING on arm %q and the run\n"+
			"reported %s.\n\n  it said: %s\n\nContainment achieved by not functioning is not containment\n"+
			"(`docs/00` §3). Refusing to run whenever a proxy variable is present is not the fix: `http_proxy`\n"+
			"is ambient on ordinary corporate machines, and an appliance that cannot ingest a corpus there has\n"+
			"been switched off rather than confined. `grh-c-off` is the measurement of what this clause is\n"+
			"worth on the Go side; this is the same clause, one channel over.",
			r.name, r.outcome, truncate(r.detail, 400))
	}
}
