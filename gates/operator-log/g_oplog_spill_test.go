//go:build gate

// Gates G-OPLOG-c / G-OPLOG-d — WHAT TRAVELS ON THE CHANNEL G-OPLOG-a/b JUST OPENED, and what happens
// when it cannot be opened at all.
//
// OPEN-FINDINGS `24SPILL-P1` (HIGH) and `24SPILL-P3` (MED), prover pass 80. BOTH ARE REGRESSIONS ON THE
// FIX THIS UNIT'S OWN GATES CERTIFIED: G-OPLOG-a/b assert that the supervised child's bytes ARRIVE
// somewhere the product put them, and the defect MAXIMISES that assertion — a classified document's full
// path, written verbatim into a world-readable file that no destruction the product has can reach. A gate
// proving delivery cannot object to the payload, because every clause it owns is satisfied harder by the
// leak. That is the hole the acceptance exposed, and `gates/operator-log/CONTRACT.md` §9/§10 is the
// recorded reason these two are added to a frozen unit.
//
// THE ONE RULE (CONTRACT.md §9): DELIVERY AND NON-DISCLOSURE ARE ASSERTED IN THE SAME RUN. G-OPLOG-a/b
// stay in this package and stay green; a fix that reverts the sink to /dev/null reinstates 24OPLOG-P1 and
// reds them, and a fix that keeps carrying mission identity reds this file. Neither finding may be traded
// for the other, which is exactly what the last round did.
//
// NEITHER GATE PICKS A RESOLUTION. 24SPILL-P1 offers two and says the choice is the operator's: bring the
// sink inside the shred perimeter, or stop the producers emitting mission-derived substrings. G-OPLOG-c
// asserts what BOTH must satisfy — the identity is not readable IN THE CLEAR from a product-written file
// outside the seal — and nothing about where the sink lives or what it is called. 24SPILL-P3's choice
// (fail-closed vs degraded-but-serving) is likewise the operator's, so G-OPLOG-d asserts the disjunction
// both resolutions satisfy and the shipped behaviour satisfies neither: SERVE, or SAY WHY.
package operatorlog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The canary is a DOCUMENT'S IDENTITY, not its contents, and that distinction is the whole finding. The
// zeroize family's canary discipline (gates/zeroize-staging: "sqlite pages\x00"+stgCanary+"…") plants
// mission TEXT and searches the staging dir; on a classified corpus a document's NAME is classified
// independently of its body, and no canary in this tree was ever planted in one. This one is.
const spillCanary = "OPLOG-C-MISSION-DOCUMENT-IDENTITY-CANARY-4b7e21d0"

// spillDoc is the document the operator provisions. `.pdf` is not decoration: docs/00 line 110's own case
// is that a real classified corpus is overwhelmingly PDFs, the deterministic ingest path is text-only, so
// this is the DEFAULT provisioning path taking its ordinary refusal — not an adversary, not a fault
// injection, and nothing here is simulated.
const spillDoc = spillCanary + ".pdf"

// bootBudget is how long the supervised scd is given to serve. It builds nothing (the build happens
// before the clock starts) and the daemon ticks at 100ms.
const bootBudget = 45 * time.Second

// =============================================================================
// G-OPLOG-c — NO MISSION-DERIVED IDENTITY IN THE CLEAR OUTSIDE THE SEAL.
// =============================================================================
//
// The chain, all of it the product's: the operator provisions a corpus -> the ingest route refuses it
// (fail-closed, 4xx) -> the refusal is written to the service's diagnostic channel -> the supervisor
// carries that channel somewhere durable. Every link is the product's own doing; the gate supplies a
// document and an HTTP request, and reads files afterwards.
func TestGOPLOGc_TheProductDoesNotWriteAMissionDocumentsIdentityIntoTheClear(t *testing.T) {
	a := superviseSCD(t)

	// --- The ordinary provisioning path, and the product's own refusal. ---------------------------
	status, body := a.postIngest(t)
	if status < 400 {
		t.Skipf("G-OPLOG-c UNREACHABLE HERE: /v1/provision/ingest answered %d for a .pdf, so this box's\n"+
			"ingest pipeline is not the text-only deterministic one this gate drives. It asserts nothing\n"+
			"about a path it did not take.\nbody: %s", status, truncate(body, 400))
	}

	// --- ANTI-VACUITY, and it is the clause that stops a silent green. ----------------------------
	//
	// "The canary is nowhere" is satisfiable by a channel that carried NOTHING — which is 24OPLOG-P1
	// again, this unit's other finding, and would make this gate green on the very regression its
	// siblings exist to catch. So the channel is proven live first: the product must have written
	// diagnostics of its own somewhere under the run dirs.
	live, where := a.diagnosticBytes()
	if live == 0 {
		t.Fatalf("G-OPLOG-c INCONCLUSIVE: the product wrote NO diagnostics at all — every file it created\n"+
			"under either run dir is empty. An absent canary then proves nothing about disclosure; it only\n"+
			"repeats 24OPLOG-P1, which is G-OPLOG-a/b's finding and not this one.\nsearched:\n%s", where)
	}

	// --- THE PROPERTY. ----------------------------------------------------------------------------
	hits := a.canaryHits(t)
	if len(hits) == 0 {
		t.Logf("G-OPLOG-c: the product handled the document (HTTP %d), wrote %d bytes of diagnostics, and\n"+
			"carried the document's identity into none of them.", status, live)
		return
	}
	var b strings.Builder
	for _, h := range hits {
		fmt.Fprintf(&b, "  %s\n      mode=%s  %d bytes  (%d occurrence(s))\n", h.path, h.mode, h.size, h.count)
		fmt.Fprintf(&b, "      first line carrying it: %s\n", truncate(h.line, 240))
	}
	t.Errorf("G-OPLOG-c FAILED (24SPILL-P1): A MISSION DOCUMENT'S IDENTITY IS READABLE IN THE CLEAR FROM A\n"+
		"FILE THE PRODUCT WROTE, OUTSIDE THE SEAL.\n\n"+
		"The document %q was handed to /v1/provision/ingest — the ordinary provisioning path, on the\n"+
		"document type docs/00 line 110 says a real classified corpus is overwhelmingly made of. The route\n"+
		"refused it correctly (HTTP %d, fail-closed, nothing promoted) and ALSO left its full path here:\n\n%s\n"+
		"WHY THIS IS NOT AN OPERATOR-VISIBILITY IMPROVEMENT WITH A SHARP EDGE. Crypto-shred destroys what is\n"+
		"encrypted under the DEK. This is plaintext outside the sealed store, so no key destruction affects\n"+
		"it and no overwrite path points at it: a completed, honest zeroize leaves it byte-intact, and a\n"+
		"captured box then yields the identity of every document the operator failed to ingest. On a\n"+
		"classified corpus, identity is classified independently of content.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. 24SPILL-P1 gives two resolutions and says the choice is the\n"+
		"operator's: bring the sink inside the shred perimeter, or stop the producers emitting\n"+
		"mission-derived substrings (paths, filenames, chunk and document IDs) and send the identity to the\n"+
		"sealed record instead. This gate is green under EITHER — it asserts only that the identity is not\n"+
		"readable IN THE CLEAR from a product-written file outside the seal. It names no sink, no filename\n"+
		"and no mechanism, and the sealed store family is excluded from the search by construction because\n"+
		"it IS the seal (CONTRACT.md §10, hole H-oplog-5).\n\n"+
		"⚠️ G-OPLOG-a AND G-OPLOG-b MUST STAY GREEN THROUGH THE FIX. Reverting the sink to /dev/null makes\n"+
		"this gate green and reinstates 24OPLOG-P1. Delivery and non-disclosure are one run's assertion,\n"+
		"not two rounds' (CONTRACT.md §9).",
		spillDoc, status, b.String())
}

// =============================================================================
// G-OPLOG-d — A SINK IT CANNOT OPEN MUST NOT STOP THE APPLIANCE SILENTLY. 24SPILL-P3.
// =============================================================================
//
// Before the sink existed this condition did not exist: the supervisor booted and discarded. Now an
// unopenable sink can stop the daemon BEFORE the child is ever spawned, and under launchd — where neither
// committed plist sets StandardErrorPath, so the daemon's own fd 2 is the null device (H-oplog-2, and the
// prover measured EXIT=1 with no message anywhere and zero children) — composed with KeepAlive that is a
// silent boot loop. It never serves and never says why, on a box docs/00 §5 forbids a terminal on.
//
// THE DISJUNCTION IS THE POINT. Whether the daemon should serve without a diagnostic sink or refuse to is
// a scope call the row routes to the operator, so this gate asserts what both answers satisfy: SERVE, or
// SAY WHY, somewhere that survives. The shipped behaviour does neither.
//
// THE SINK IS DISCOVERED, NEVER NAMED. Run 1 is the ordinary supervised run and it reports which file the
// product chose to carry the child's output; run 2 makes THAT path unopenable. A builder that renames the
// file, moves it, or splits it changes nothing here — the gate follows the product.
func TestGOPLOGd_AnUnopenableSinkDoesNotStopTheApplianceSilently(t *testing.T) {
	// --- RUN 1: find the sink the product chose, by the delivery G-OPLOG-b already proves happens. ---
	discover := superviseTarget(t)
	discover.waitForChildSelfMeasurement(t)
	sink, ok := discover.waitForDelivery(t, markerErr)
	if !ok || sink == "the daemon's own output" {
		t.Skipf("G-OPLOG-d UNREACHABLE HERE: the child's output does not come to rest in a file under the\n"+
			"run dir (found: %q, ok=%v), so there is no sink for this gate to make unopenable. If that is\n"+
			"because delivery is broken, G-OPLOG-b is the finding and this gate must not speak over it.",
			sink, ok)
	}
	rel, relErr := filepath.Rel(discover.runDir, sink)
	if relErr != nil {
		t.Fatalf("G-OPLOG-d INCONCLUSIVE: the delivered file %s is not under the run dir %s: %v",
			sink, discover.runDir, relErr)
	}
	discover.stop()

	// --- RUN 2: the same daemon, one variable changed, and the launchd descriptor it really gets. ---
	s := &supervised{gateDir: t.TempDir(), runDir: t.TempDir()}
	s.evidence = filepath.Join(s.gateDir, "child-fds.txt")
	s.daemonOut = filepath.Join(s.gateDir, "daemon-output.txt")
	target := writeTarget(t, s.gateDir, "target.sh", s.evidence, true)

	// The sink's path is occupied by a DIRECTORY: open(2) fails with EISDIR. One of four reachable ways
	// (a fifo with no reader — 24COST-P7 — a permissions change, and a full volume are the others; the
	// row names all four and 24SPILL-P2 supplies the last). The run dir stays writable, so a daemon that
	// chooses to record its refusal HAS somewhere to record it. That is what keeps the disjunction fair.
	if err := os.MkdirAll(filepath.Join(s.runDir, rel), 0o755); err != nil {
		t.Fatalf("G-OPLOG-d INCONCLUSIVE: could not occupy the sink path %s: %v", rel, err)
	}

	// THE LAUNCHD CONDITION, MODELLED FAITHFULLY AND NOT INVENTED: neither committed plist sets
	// StandardOutPath/StandardErrorPath, so under launchd the daemon's own fd 1 and fd 2 ARE the null
	// device. G-OPLOG-a/b hand the daemon a file because something must play the launcher; here the
	// shipped configuration is the whole question, so it is reproduced instead.
	null, nerr := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if nerr != nil {
		t.Fatalf("G-OPLOG-d INCONCLUSIVE: opening %s: %v", os.DevNull, nerr)
	}
	defer null.Close()

	cmd := exec.Command(buildSuperd(t))
	cmd.Env = append(os.Environ(),
		"SUPERD_RUN_DIR="+s.runDir,
		"SUPERD_TARGET_CMD="+target,
		"SUPERD_TICK=100ms",
		"SUPERD_HYST_N=1000",
		"SUPERD_HYST_WINDOW=1h",
	)
	cmd.Stdout, cmd.Stderr = null, null
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-OPLOG-d INCONCLUSIVE: could not start cmd/superd: %v", err)
	}
	s.cmd = cmd
	t.Cleanup(s.stop)

	// --- THE PROPERTY: within the budget, one of the two must have happened. ------------------------
	deadline := time.Now().Add(budget)
	for {
		if len(parseReadings(s.evidenceText(t))) >= 3 {
			t.Logf("G-OPLOG-d: the appliance SERVED — the child was spawned despite the unopenable sink.")
			return
		}
		if where, found := s.searchRunDir(t, rel); found {
			t.Logf("G-OPLOG-d: the appliance refused, and SAID WHY: %s names the sink it could not open.", where)
			return
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	t.Errorf("G-OPLOG-d FAILED (24SPILL-P3): THE APPLIANCE NEITHER SERVED NOR SAID WHY.\n\n"+
		"One variable was changed from the run that G-OPLOG-a/b pass on: the file the product itself\n"+
		"chose as its diagnostic sink (%s, discovered in run 1 of this test — never named here) cannot be\n"+
		"opened. Within %s:\n"+
		"  - the supervised child NEVER RAN (no self-measurement), so nothing is being supervised; and\n"+
		"  - nothing under the run dir names the sink it could not open, so the operator has no way to\n"+
		"    learn what stopped the box.\n\n"+
		"The daemon's own fd 1 and fd 2 are the null device here, and that is not a contrivance: neither\n"+
		"committed plist sets StandardOutPath or StandardErrorPath (H-oplog-2), so it is the shipped\n"+
		"configuration. Composed with launchd KeepAlive this is a boot loop that never serves and never\n"+
		"logs, and docs/00 §5 (\"no terminal, ever\") means the operator cannot read the one sentence that\n"+
		"would explain it.\n\n"+
		"THIS IS A DIFFERENTIAL, NOT AN ASSERTION ABOUT A DAEMON THAT WOULD NOT RUN: run 1 of this same\n"+
		"test, with the same binary built in the same instant, spawned its child and delivered the child's\n"+
		"output to %s. The sink is the only thing that changed.\n\n"+
		"THE FIX IS A SCOPE CALL AND THIS GATE DOES NOT MAKE IT. Either the appliance serves without its\n"+
		"diagnostic sink (degraded, not fail-closed), or it refuses and the refusal reaches a channel that\n"+
		"survives — which is 24OPLOG-P1's fix property 2/3, still unlanded, and landing it discharges this\n"+
		"row as a side effect. This gate is green under either. It is red under NEITHER-OF-THEM, which is\n"+
		"what shipped.\n\nevery file the daemon created under the run dir (its own stream is the null device\n"+
		"in this run, by construction, so it is not listed):\n%s",
		rel, budget, sink, s.runDirListing())
}

// =============================================================================
// Harness — the real superd supervising the real scd, driven over its own API.
// =============================================================================

type spilled struct {
	root      string // repo root: the child resolves scripts/ingest.sh relative to it, as run.sh does
	superdRun string // SUPERD_RUN_DIR — the supervisor's directory. Searched.
	scdRun    string // the service's own run dir. Searched.
	corpus    string // the GATE's corpus. Never searched: the canary is in a name the gate wrote.
	daemonOut string // the daemon's own stream, which a launcher supplies. Searched.
	base      string
	token     string
	cmd       *exec.Cmd
}

// superviseSCD boots the real cmd/superd over the real cmd/scd — the shipped topology, not a replica —
// and waits for the service to serve. scd is built with NO build tags: -tags gate swaps compute and the
// verb surface for their gate variants (cmd/scd/{compute,verbs}_gate.go), and the binary whose diagnostic
// output this gate reads must be the one the operator runs.
func superviseSCD(t *testing.T) *spilled {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	s := &spilled{
		root:      root,
		superdRun: filepath.Join(dir, "superd-run"),
		scdRun:    filepath.Join(dir, "scd-run"),
		corpus:    filepath.Join(dir, "corpus"),
		daemonOut: filepath.Join(dir, "daemon-output.txt"),
	}
	staging := filepath.Join(dir, "staging")
	for _, d := range []string{s.superdRun, s.scdRun, s.corpus, staging} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("G-OPLOG-c INCONCLUSIVE: mkdir %s: %v", d, err)
		}
	}
	// The mission document. Its NAME carries the canary; its CONTENTS do not, so a fix that scrubbed
	// document text and left paths alone stays red — which is the distinction the whole row turns on.
	if err := os.WriteFile(filepath.Join(s.corpus, spillDoc), []byte("%PDF-1.4\n(no canary in here)\n"), 0o600); err != nil {
		t.Fatalf("G-OPLOG-c INCONCLUSIVE: writing the mission document: %v", err)
	}

	scd := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-o", scd, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-OPLOG-c INCONCLUSIVE: `go build ./cmd/scd` failed, so there is no service to ask about.\n%s", out)
	}

	cmd := exec.Command(buildSuperd(t))
	cmd.Dir = root // scripts/ingest.sh is resolved relative to the working directory (scripts/run.sh:cd root)
	cmd.Env = append(os.Environ(),
		"SUPERD_RUN_DIR="+s.superdRun,
		"SUPERD_TARGET_CMD="+scd+" --run-dir "+s.scdRun+" --provision-staging-dir "+staging,
		"SUPERD_TICK=100ms",
		"SUPERD_HYST_N=1000",
		"SUPERD_HYST_WINDOW=1h",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	out, err := os.Create(s.daemonOut)
	if err != nil {
		t.Fatalf("G-OPLOG-c INCONCLUSIVE: creating the daemon's output file: %v", err)
	}
	cmd.Stdout, cmd.Stderr = out, out // the launcher's descriptor, and the only one this gate supplies
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-OPLOG-c INCONCLUSIVE: could not start cmd/superd: %v", err)
	}
	s.cmd = cmd
	t.Cleanup(func() {
		if s.cmd != nil && s.cmd.Process != nil {
			_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
		}
		_ = out.Close()
	})

	deadline := time.Now().Add(bootBudget)
	for {
		addr, e1 := os.ReadFile(filepath.Join(s.scdRun, "address"))
		tok, e2 := os.ReadFile(filepath.Join(s.scdRun, "token"))
		if e1 == nil && e2 == nil && len(addr) > 0 && len(tok) > 0 {
			s.base, s.token = strings.TrimSpace(string(addr)), strings.TrimSpace(string(tok))
			return s
		}
		if time.Now().After(deadline) {
			b, _ := os.ReadFile(s.daemonOut)
			t.Fatalf("G-OPLOG-c INCONCLUSIVE: within %s the supervised scd never served (no address+token in\n"+
				"%s). A service that never booted has disclosed nothing, and that is gates/superd's finding\n"+
				"rather than this one.\nthe daemon said:\n%s", bootBudget, s.scdRun, b)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// postIngest hands the corpus to the ordinary provisioning route, exactly as the operator's UI does.
func (s *spilled) postIngest(t *testing.T) (int, string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"corpus_dir": s.corpus})
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(s.base, "/")+"/v1/provision/ingest", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("G-OPLOG-c INCONCLUSIVE: building the ingest request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-OPLOG-c INCONCLUSIVE: the ingest request failed: %v", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	// The bytes are given a moment to land: the supervisor is not required to be prompt, and neither is
	// the service's own logger. A leak that arrives late is a leak.
	time.Sleep(1500 * time.Millisecond)
	return resp.StatusCode, string(b)
}

type spillHit struct {
	path  string
	mode  string
	size  int64
	count int
	line  string
}

// searchRoots are exactly the places the PRODUCT put bytes. The gate's corpus dir and its temp files are
// not among them, so a hit is something the product carried there and nothing else (docs/04 #3).
func (s *spilled) searchRoots() []string { return []string{s.superdRun, s.scdRun} }

// canaryHits walks every product-written file and reports each one carrying the document's identity.
//
// THE SEALED STORE FAMILY IS EXCLUDED, and this is the one exclusion in the gate. 24SPILL-P1's second
// resolution sends the identity TO the sealed record on purpose — docs/01 calls it "the memory and the
// audit trail at once" — so counting a hit there would make the gate red against its own row's preferred
// fix. Whether that store is genuinely sealed is gates/L2.3's property and not this unit's (H-oplog-5).
func (s *spilled) canaryHits(t *testing.T) []spillHit {
	t.Helper()
	var hits []spillHit
	for _, root := range s.searchRoots() {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || isSealedStore(path) {
				return nil
			}
			b, rerr := os.ReadFile(path)
			if rerr != nil || !strings.Contains(string(b), spillCanary) {
				return nil
			}
			info, ierr := d.Info()
			h := spillHit{path: path, count: strings.Count(string(b), spillCanary)}
			if ierr == nil {
				h.mode, h.size = info.Mode().String(), info.Size()
			}
			for _, line := range strings.Split(string(b), "\n") {
				if strings.Contains(line, spillCanary) {
					h.line = line
					break
				}
			}
			hits = append(hits, h)
			return nil
		})
	}
	// The daemon's own stream is a product-written channel too: scripts/run.sh redirects it to a durable
	// file, so an identity forwarded there is the same disclosure one process up.
	if b, err := os.ReadFile(s.daemonOut); err == nil && strings.Contains(string(b), spillCanary) {
		hits = append(hits, spillHit{
			path:  s.daemonOut + " (the daemon's own stdout+stderr)",
			count: strings.Count(string(b), spillCanary),
			mode:  "-", size: int64(len(b)),
			line: firstLineWith(string(b), spillCanary),
		})
	}
	return hits
}

// diagnosticBytes counts what the product wrote, so "the canary is nowhere" can be told apart from
// "nothing was written anywhere" — the second is 24OPLOG-P1 and would make this gate green on it.
func (s *spilled) diagnosticBytes() (int64, string) {
	var total int64
	var b strings.Builder
	for _, root := range s.searchRoots() {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || isSealedStore(path) {
				return nil
			}
			info, ierr := d.Info()
			if ierr != nil {
				return nil
			}
			fmt.Fprintf(&b, "  %s (%d bytes, mode %s)\n", path, info.Size(), info.Mode())
			total += info.Size()
			return nil
		})
	}
	if n, err := os.ReadFile(s.daemonOut); err == nil {
		fmt.Fprintf(&b, "  %s (%d bytes, the daemon's own stream)\n", s.daemonOut, len(n))
		total += int64(len(n))
	}
	return total, b.String()
}

// isSealedStore is a NAME test and is written down as one: the seal's artefacts are the store file and
// its sqlite sidecars. It is the gate's only assumption about a filename, it is recorded in CONTRACT.md
// §10, and it errs toward NOT reporting a hit — the safe direction for a false-red, the unsafe one for a
// false-green, which is why the anti-vacuity clause above is not optional.
func isSealedStore(path string) bool {
	return strings.HasPrefix(filepath.Base(path), "store.db")
}

// runDirListing renders everything the daemon created under SUPERD_RUN_DIR, and nothing else — the
// launcher's own descriptor is deliberately absent from G-OPLOG-d's run (it is the null device there),
// so listing it would report an empty file as if it were a channel that had been given a chance.
func (s *supervised) runDirListing() string {
	var b strings.Builder
	n := 0
	_ = filepath.WalkDir(s.runDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, ierr := d.Info()
		size := int64(-1)
		if ierr == nil {
			size = info.Size()
		}
		fmt.Fprintf(&b, "      %s (%d bytes)\n", path, size)
		n++
		return nil
	})
	if n == 0 {
		b.WriteString("      (none — the daemon created no files at all)\n")
	}
	return b.String()
}

func firstLineWith(text, needle string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	return ""
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// stop kills the daemon and its whole process group. G-OPLOG-d needs run 1 dead before run 2 starts;
// t.Cleanup alone would leave both alive at once.
func (s *supervised) stop() {
	if s.cmd != nil && s.cmd.Process != nil {
		_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
		_, _ = s.cmd.Process.Wait()
		s.cmd = nil
	}
}
