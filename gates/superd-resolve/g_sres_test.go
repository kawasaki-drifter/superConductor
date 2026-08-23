//go:build gate

// Gates G-SRES-a … G-SRES-i (+ G-SRES-h2) — superd SELF-RESOLVES its supervised target and its run dir from its own
// executable path. BUILD-QUEUE.md Q3; docs/00-PRODUCT.md §6 (2026-07-27 vehicle row, amended 2026-07-28);
// docs/01-ARCHITECTURE.md §5; docs/05-REPO.md §4; gates/superd-resolve/CONTRACT.md.
//
// Written against the docs, BUILD-QUEUE Q3, and the two Track B artefacts superd must rendezvous with
// (packaging/launchagents/com.superconductor.superd.plist, superConductor/Anchors.swift) — WITHOUT reading
// cmd/superd's implementation. The resolution behaviour does not exist yet; core/bundlepath does not exist,
// so these gates do not compile, and a gate that does not compile is RED. That is the correct starting
// state (gates/README.md), not a bug.
//
// The measured origin (REPORT-BUNDLE-SKELETON.md §5 Finding B): the app-sandboxed shell cannot
// `launchctl setenv`, so superd's required env is never injected and an SMAppService-activated superd
// Fatalfs and KeepAlive-THRASHES — the v1 crash-loop-forever failure re-created by configuration; and the
// shell's sandbox-container run dir is not superd's real one, so two processes each believe they are
// rendezvousing and are not.
//
// This is a RESOLUTION change, not a SUPERVISION change: gates/superd (G-SUPERD-a/b/c) must stay green
// UNMODIFIED. Nothing here re-tests supervision except where it is the only way to observe that the
// resolved run dir is the one supervision actually operates in (G-SRES-b).
package superdresolve

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"superconductor/core/bundlepath"
)

const (
	// tick is the supervision cadence we ask for, so the gates are not slow. NOT install-location
	// specific — it stays in the committed plist and is out of this unit's scope.
	tick = "100ms"
	// react is the budget from launch (or fault) to observing the effect.
	react = 12 * time.Second
	// settle is how long we let a WRONG resolution prove itself before declaring a decoy cold. A decoy
	// that is going to be spawned is spawned within a tick or two; this is ~15 ticks of margin.
	settle = 1500 * time.Millisecond
)

// -----------------------------------------------------------------------------
// G-SRES-a — bundle-shaped, TOLD NOTHING: the NESTED scd is really spawned, and nothing else is.
//
// superd is installed at <bundle>/Contents/MacOS/superd and launched with no SUPERD_TARGET_CMD and no
// SUPERD_RUN_DIR — exactly the state Finding B leaves it in when the sandboxed shell cannot inject them.
// Three decoys are planted, each a real executable that records its own PID if it ever runs:
//
//   - the BARE sibling <bundle>/Contents/MacOS/scd — row 109's original shape, and the AMFI casualty:
//     a bare nested Mach-O carrying the keychain entitlement is SIGKILLed at exec (Finding A, proven on
//     the box). A resolver that picks it ships a supervisor whose child dies on every single spawn.
//   - <cwd>/scd and a full bundle-shaped <cwd>/Contents/MacOS/scd.app/Contents/MacOS/scd — what a
//     CWD-anchored resolver finds.
//
// RED unless the nested target really ran AND every decoy stayed cold.
// -----------------------------------------------------------------------------
func TestGSResA_BundleResolvesNestedScdAndNothingElse(t *testing.T) {
	b := newBox(t, "superConductor.app")
	b.start(t, nil, b.superd)

	if n := b.nested.waitIncarnations(1, react); n < 1 {
		t.Fatalf("G-SRES-a FAILED: superd was launched from %s with NO SUPERD_TARGET_CMD/SUPERD_RUN_DIR and\n"+
			"never spawned the bundled scd at\n  %s\nwithin %s. Told nothing, it must derive its target from its\n"+
			"OWN executable path (BUILD-QUEUE Q3, option (b)) — an SMAppService-activated superd is told nothing,\n"+
			"because the app-sandboxed shell cannot launchctl setenv (Finding B). Decoys spawned instead: %v.\n"+
			"superd log:\n%s", b.superd, b.nested.path, react, b.spawnedDecoys(), b.log())
	}
	time.Sleep(settle)
	b.assertDecoysCold(t, "G-SRES-a")
}

// -----------------------------------------------------------------------------
// G-SRES-b — the RENDEZVOUS is real, and the resolved dir is the one supervision actually operates in.
//
// Finding B's second half: the shell's run dir was inside its sandbox container while superd would use
// the real ~/Library/Application Support — they would not share one. So it is not enough that superd
// computes a run dir; the dir it writes its flight record into and the dir it hands the child must be the
// SAME dir, and that dir must be the derived one — never CWD/.run.
//
// A path superd merely computed proves nothing, so this gate kills a REAL child (docs/02 §4.1) and
// requires the re-spawn AND the `restart` firing to appear THERE.
// -----------------------------------------------------------------------------
func TestGSResB_RunDirIsTheSharedRealOneNotCWD(t *testing.T) {
	b := newBox(t, "superConductor.app")
	b.start(t, nil, b.superd)

	if n := b.nested.waitIncarnations(1, react); n < 1 {
		t.Fatalf("G-SRES-b FAILED: the bundled scd never started (see G-SRES-a).\nsuperd log:\n%s", b.log())
	}

	// (1) The child was handed the derived run dir — the rendezvous half the shell used to inject.
	want := b.derivedRunDir
	got := b.nested.runDirArg()
	if got == "" {
		t.Fatalf("G-SRES-b FAILED: superd spawned the bundled scd with NO --run-dir argument (argv seen: %v).\n"+
			"Anchors.swift composed `scd --run-dir <dir>` and scripts/run.sh launches it the same way; a child\n"+
			"left to pick its own run dir does not rendezvous with the supervisor that spawned it.", b.nested.argv())
	}
	if !samePath(got, want) {
		t.Fatalf("G-SRES-b FAILED: superd handed the child --run-dir\n  %s\nbut the derived run dir is\n  %s\n"+
			"Two processes that each believe they are rendezvousing and are not — Finding B, re-created inside\n"+
			"one process.", got, want)
	}

	// (2) The derived dir is under the real Application Support, not CWD.
	if !samePath(filepath.Dir(filepath.Dir(want)), filepath.Join(b.home, "Library", "Application Support")) {
		t.Fatalf("G-SRES-b FAILED: the run dir %q is not under <home>/Library/Application Support/superConductor.\n"+
			"That is the real, non-sandboxed dir superd and the scd it spawns must share; the shipped bundle has\n"+
			"no repo .run/. (NOT a claim about the SHELL's dir — the app sandbox redirects HOME, so Anchors.swift\n"+
			"resolves inside its container: measured, 24BUNDLE-P1, CONTRACT change log row 3.)", want)
	}

	// (3) Kill a REAL child: the re-spawn and the firing must land in THAT dir. This is what makes the
	// resolved dir the OPERATING dir rather than a string superd computed and filed away.
	pid := b.nested.currentPID(t)
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		t.Fatalf("G-SRES-b FAILED: could not SIGKILL the supervised child pid %d: %v", pid, err)
	}
	if n := b.nested.waitIncarnations(2, react); n < 2 {
		t.Fatalf("G-SRES-b FAILED: killed the real child (pid %d) but no new incarnation appeared within %s.\n"+
			"Resolution that does not carry through to supervision is resolution nobody uses.\nsuperd log:\n%s",
			pid, react, b.log())
	}
	flight := filepath.Join(want, "flight.jsonl")
	if !waitFor(flight, react) {
		t.Fatalf("G-SRES-b FAILED: the child was re-spawned but no flight record appeared at\n  %s\nwithin %s.\n"+
			"superd is supervising out of a DIFFERENT directory than the one it derived. Files found under the\n"+
			"derived run dir: %v\nsuperd log:\n%s", flight, react, lsDir(want), b.log())
	}
	if body := readFile(flight); !strings.Contains(body, "restart") {
		t.Fatalf("G-SRES-b FAILED: the flight record at %s records no `restart` firing after a real kill.\n"+
			"Contents:\n%s", flight, body)
	}

	// (4) And nothing was written into the CWD — no repo-shaped .run/ in a shipped install.
	if _, err := os.Stat(filepath.Join(b.cwd, ".run")); err == nil {
		t.Fatalf("G-SRES-b FAILED: superd created a `.run/` directory in its CWD (%s). The run dir is derived from\n"+
			"the home directory, not from wherever launchd happened to start the process — a launchd agent's CWD\n"+
			"is `/`.", b.cwd)
	}
	if _, err := os.Stat(filepath.Join(b.cwd, "flight.jsonl")); err == nil {
		t.Fatalf("G-SRES-b FAILED: superd wrote its flight record into its CWD (%s) rather than the derived run dir.", b.cwd)
	}
}

// -----------------------------------------------------------------------------
// G-SRES-c — resolution is anchored to the REAL executable: not argv[0], not the CWD.
//
// Same bundle as (a), but superd is exec'd with a LYING argv[0] that points into the CWD, and its CWD is
// the directory holding the bundle-shaped decoy. os.Args[0] and os.Getwd() are both ordinary things to
// write and both are wrong here: launchd sets neither to anything superd may trust. Only os.Executable()
// (symlinks resolved) survives.
// -----------------------------------------------------------------------------
func TestGSResC_AnchoredToRealExecutableNotArgv0OrCWD(t *testing.T) {
	b := newBox(t, "superConductor.app")
	b.start(t, nil, filepath.Join(b.cwd, "superd")) // argv[0] lies: it names a path in the CWD decoy tree

	if n := b.nested.waitIncarnations(1, react); n < 1 {
		t.Fatalf("G-SRES-c FAILED: with a lying argv[0] (%q) and CWD=%s, superd did not spawn the bundled scd at\n"+
			"  %s\nwithin %s. Resolution must be anchored to os.Executable() — the REAL file — because launchd\n"+
			"controls neither argv[0] nor the CWD. Decoys spawned instead: %v.\nsuperd log:\n%s",
			filepath.Join(b.cwd, "superd"), b.cwd, b.nested.path, react, b.spawnedDecoys(), b.log())
	}
	time.Sleep(settle)
	b.assertDecoysCold(t, "G-SRES-c")
}

// -----------------------------------------------------------------------------
// G-SRES-d — outside a bundle with no overrides: FAILS CLOSED, NAMED, having done NOTHING.
//
// "Never guess" is the whole property. A guess is how a supervisor supervises the wrong binary and reports
// success. And the refusal must come BEFORE any side effect: a superd that mkdirs a run dir and then dies
// leaves an operator a directory that looks like a working install (the ordering this project already
// ratified for a failed sealed reopen, 24PROV-P3 — no half-swap).
// -----------------------------------------------------------------------------
func TestGSResD_NotBundledFailsClosedNamedAndInert(t *testing.T) {
	b := newBoxUnbundled(t)

	l := b.start(t, nil, b.superd)
	code, ok := l.waitExit(react)
	if !ok {
		t.Fatalf("G-SRES-d FAILED: superd, launched from %s (NOT a bundle) with no SUPERD_TARGET_CMD/SUPERD_RUN_DIR,\n"+
			"was still running after %s. It must fail CLOSED, not guess and not hang. Decoys spawned: %v.\n"+
			"superd log:\n%s", b.superd, react, b.spawnedDecoys(), b.log())
	}
	if code == 0 {
		t.Fatalf("G-SRES-d FAILED: superd exited 0 from a non-bundle path with nothing configured. A supervisor that\n"+
			"cannot find what it supervises and reports success is the antipattern this whole exam exists for\n"+
			"(docs/04 #2).\nsuperd log:\n%s", b.log())
	}

	// The refusal must be NAMED — the sentinel, imported from the real package, not prose that drifts.
	out := b.log()
	if !strings.Contains(out, bundlepath.ErrNotBundled.Error()) {
		t.Fatalf("G-SRES-d FAILED: superd exited %d but never named bundlepath.ErrNotBundled (%q) on its output.\n"+
			"An unnamed refusal is indistinguishable from a crash to the launchd KeepAlive loop that will\n"+
			"immediately restart it.\nsuperd output:\n%s", code, bundlepath.ErrNotBundled.Error(), out)
	}
	// ...and it must say WHERE it looked (CONTRACT H-sres-diag): on an air-gapped box the operator cannot
	// attach a debugger to find out which path superd rejected.
	if !strings.Contains(out, b.superd) && !strings.Contains(out, canon(b.superd)) {
		t.Fatalf("G-SRES-d FAILED: the refusal does not name the executable path it resolved from (%s). "+
			"A refusal an operator cannot act on is half a refusal.\nsuperd output:\n%s", b.superd, out)
	}

	// Inert: nothing spawned, nothing created.
	b.assertDecoysCold(t, "G-SRES-d")
	appSupport := filepath.Join(b.home, "Library", "Application Support", "superConductor")
	if _, err := os.Stat(appSupport); err == nil {
		t.Fatalf("G-SRES-d FAILED: superd refused to resolve, yet created %s. Fail closed means BEFORE the side\n"+
			"effects: a run dir left behind by a daemon that never ran reads to an operator as a working install\n"+
			"(the no-half-swap ordering, 24PROV-P3).", appSupport)
	}
}

// -----------------------------------------------------------------------------
// G-SRES-e — the OVERRIDE still wins: the dev path is preserved.
//
// Q3 demotes the env vars to optional dev overrides; it does not delete them. gates/superd and
// gates/superd-deploy drive superd by env, and both must keep working. Inside a bundle, with both set, the
// ENV target is supervised and the bundled one stays cold. (This comment originally named scripts/run.sh
// as a driver too; measured false at acceptance — nothing in scripts/ launches superd. F-Q3-2.)
// -----------------------------------------------------------------------------
func TestGSResE_EnvOverridesWinInsideABundle(t *testing.T) {
	b := newBox(t, "superConductor.app")
	envRun := filepath.Join(b.root, "envrun")
	mkdirAll(t, envRun)
	envTarget := plantWorker(t, filepath.Join(b.root, "envtarget", "scd"), b.evidence, "envtarget")

	b.start(t, map[string]string{
		"SUPERD_TARGET_CMD": envTarget.path,
		"SUPERD_RUN_DIR":    envRun,
	}, b.superd)

	if n := envTarget.waitIncarnations(1, react); n < 1 {
		t.Fatalf("G-SRES-e FAILED: SUPERD_TARGET_CMD=%s was set and superd never spawned it within %s. The env\n"+
			"vars are demoted to OVERRIDES by Q3, not removed — gates/superd and gates/superd-deploy drive superd this\n"+
			"way. Spawned instead: %v.\nsuperd log:\n%s", envTarget.path, react, b.spawnedDecoys(), b.log())
	}
	time.Sleep(settle)
	if b.nested.ran() {
		t.Fatalf("G-SRES-e FAILED: with SUPERD_TARGET_CMD set, superd ALSO spawned the bundle-derived target at\n"+
			"  %s\nAn override that supplements rather than replaces gives the box two supervised children and two\n"+
			"stores.", b.nested.path)
	}
	b.assertDecoysCold(t, "G-SRES-e")

	// The env run dir is the operating one, proven by a real fault landing there.
	pid := envTarget.currentPID(t)
	_ = syscall.Kill(pid, syscall.SIGKILL)
	if n := envTarget.waitIncarnations(2, react); n < 2 {
		t.Fatalf("G-SRES-e FAILED: killed the env-configured child (pid %d) and it was not re-spawned within %s.\n"+
			"superd log:\n%s", pid, react, b.log())
	}
	if !waitFor(filepath.Join(envRun, "flight.jsonl"), react) {
		t.Fatalf("G-SRES-e FAILED: SUPERD_RUN_DIR=%s was set but the flight record never appeared there (found: %v).\n"+
			"superd log:\n%s", envRun, lsDir(envRun), b.log())
	}
	if _, err := os.Stat(b.derivedRunDir); err == nil {
		t.Fatalf("G-SRES-e FAILED: SUPERD_RUN_DIR was set to %s, yet superd also created the derived run dir %s.\n"+
			"An override replaces; it does not additionally create.", envRun, b.derivedRunDir)
	}
}

// -----------------------------------------------------------------------------
// G-SRES-f — a PARTIAL override keeps the rendezvous.
//
// The env vars are independent: setting one must not require the other. Inside a bundle with ONLY
// SUPERD_RUN_DIR set, the target is still derived — and the child must be handed the OVERRIDDEN dir.
//
// This is the sharp one. An implementation that composes Target against the DERIVED run dir and then
// overlays the override on RunDir afterwards passes every other gate here and breaks the rendezvous under
// exactly the configuration a developer uses: superd supervises out of one dir while its child writes to
// another. That is Finding B, one layer down.
// -----------------------------------------------------------------------------
func TestGSResF_PartialRunDirOverrideKeepsRendezvous(t *testing.T) {
	b := newBox(t, "superConductor.app")
	envRun := filepath.Join(b.root, "envrun")
	mkdirAll(t, envRun)

	b.start(t, map[string]string{"SUPERD_RUN_DIR": envRun}, b.superd)

	if n := b.nested.waitIncarnations(1, react); n < 1 {
		t.Fatalf("G-SRES-f FAILED: with only SUPERD_RUN_DIR set, superd did not derive and spawn the bundled scd\n"+
			"at %s within %s. The two overrides are INDEPENDENT — supplying one must not require the other.\n"+
			"superd log:\n%s", b.nested.path, react, b.log())
	}
	got := b.nested.runDirArg()
	if !samePath(got, envRun) {
		t.Fatalf("G-SRES-f FAILED: SUPERD_RUN_DIR=%s, but superd handed its child --run-dir\n  %s\n"+
			"(argv seen: %v). The run dir must be resolved BEFORE the target command is composed, or the override\n"+
			"splits the supervisor from its child — superd supervising out of one directory while the child it\n"+
			"spawned writes to another. That is Finding B re-created inside one process.", envRun, got, b.nested.argv())
	}
	pid := b.nested.currentPID(t)
	_ = syscall.Kill(pid, syscall.SIGKILL)
	if n := b.nested.waitIncarnations(2, react); n < 2 {
		t.Fatalf("G-SRES-f FAILED: killed the child (pid %d); no re-spawn within %s.\nsuperd log:\n%s", pid, react, b.log())
	}
	if !waitFor(filepath.Join(envRun, "flight.jsonl"), react) {
		t.Fatalf("G-SRES-f FAILED: superd's own flight record never appeared in the overridden run dir %s\n"+
			"(found: %v). Supervisor and child must share ONE dir.\nsuperd log:\n%s", envRun, lsDir(envRun), b.log())
	}
	if _, err := os.Stat(b.derivedRunDir); err == nil {
		t.Fatalf("G-SRES-f FAILED: SUPERD_RUN_DIR overrode the run dir, yet the derived dir %s was created too.",
			b.derivedRunDir)
	}
}

// -----------------------------------------------------------------------------
// G-SRES-g — the COMMITTED superd LaunchAgent plist carries no install-location-specific configuration.
//
// Green at authoring time BY DESIGN. Its job is to forbid the cheapest-green alternative to Q3: baking the
// paths into the plist. That "solves" the injection problem while destroying the property that makes a
// committed artifact honestly governed — a plist with /Users/dave in it is a file that is correct on
// exactly one machine, and silently wrong everywhere else, which is the class docs/04 exists for.
//
// BOTH HALVES: the scanner is also run over a synthesized VIOLATING plist and must flag it, and over a
// synthesized clean one and must not. A scanner that flags nothing passes everything — the reviewer has
// shipped exactly that mistake before (docs/04 #3, a mutant that mutated nothing and reported success).
//
// Comments are STRIPPED before scanning. The live plist's own comment names both variables; a check
// satisfied — or defeated — by a comment is docs/04 #5, and this project has committed that error once
// already, inside its own mutant harness.
// -----------------------------------------------------------------------------
func TestGSResG_CommittedPlistIsPathAgnostic(t *testing.T) {
	plist := filepath.Join(repoRoot(t), "packaging", "launchagents", "com.superconductor.superd.plist")
	raw, err := os.ReadFile(plist)
	if err != nil {
		t.Fatalf("G-SRES-g FAILED: cannot read the governed LaunchAgent artifact %s: %v", plist, err)
	}
	body := stripXMLComments(string(raw))

	// The scanner's teeth, proven here rather than asserted (both halves).
	dirty := `<plist version="1.0"><dict>
	<key>Program</key><string>/Users/dave/Applications/superConductor.app/Contents/MacOS/superd</string>
	<key>EnvironmentVariables</key><dict>
		<key>SUPERD_TARGET_CMD</key><string>/Users/dave/x/scd</string>
		<key>SUPERD_RUN_DIR</key><string>/Users/dave/Library/Application Support/superConductor/run</string>
	</dict></dict></plist>`
	if f := machineSpecific(dirty); len(f) < 3 {
		t.Fatalf("G-SRES-g FAILED (negative control): the scanner found only %d finding(s) %v in a plist with a\n"+
			"baked absolute Program path AND both install-location env vars. A scanner that cannot see the defect\n"+
			"it exists to catch makes the positive result meaningless.", len(f), f)
	}
	if f := machineSpecific(`<plist version="1.0"><dict><key>BundleProgram</key><string>Contents/MacOS/superd</string>
		<key>EnvironmentVariables</key><dict><key>SUPERD_TICK</key><string>1s</string></dict></dict></plist>`); len(f) != 0 {
		t.Fatalf("G-SRES-g FAILED (negative control): the scanner flagged a clean, bundle-relative plist: %v. A check\n"+
			"that rejects everything proves nothing about the artifact.", f)
	}

	// The real artifact.
	if f := machineSpecific(body); len(f) != 0 {
		t.Fatalf("G-SRES-g FAILED: the committed superd LaunchAgent plist carries install-location-specific\n"+
			"configuration: %v\n(%s)\nAfter Q3 superd derives its target and run dir from its own executable path;\n"+
			"baking them into the committed artifact re-breaks the path-agnosticism that makes it governable, and\n"+
			"produces a file that is correct on exactly one machine.", f, plist)
	}
	if !strings.Contains(body, "<key>BundleProgram</key>") {
		t.Fatalf("G-SRES-g FAILED: the plist has no BundleProgram key. `Program` takes an ABSOLUTE path;\n"+
			"BundleProgram is bundle-root-relative, which is why the artifact resolves wherever the .app is\n"+
			"installed.\n%s", body)
	}
}

// -----------------------------------------------------------------------------
// G-SRES-h — a bundle path containing a SPACE is supervised correctly.
//
// `~/Downloads/superConductor 2.app` is what macOS produces from a second download, and `/Volumes/My
// Disk/` is an ordinary install location. A derivation that hands its target around as a shell string
// word-splits into a command that does not exist — a supervisor that can never spawn anything, on a box
// the operator cannot debug. The frozen Layout.Target is an argv precisely so this cannot happen.
// -----------------------------------------------------------------------------
func TestGSResH_BundlePathWithSpaceIsNotWordSplit(t *testing.T) {
	b := newBox(t, "superConductor 2.app")
	b.start(t, nil, b.superd)

	if n := b.nested.waitIncarnations(1, react); n < 1 {
		t.Fatalf("G-SRES-h FAILED: superd installed at\n  %s\n(a path containing a space — an ordinary macOS install\n"+
			"location) never spawned the bundled scd at\n  %s\nwithin %s. The derived target is an argv, not a shell\n"+
			"string; word-splitting it produces a command that cannot exist.\nsuperd log:\n%s",
			b.superd, b.nested.path, react, b.log())
	}
	if got := b.nested.runDirArg(); got == "" {
		t.Fatalf("G-SRES-h FAILED: the child received no --run-dir (argv seen: %v) — the composed command was\n"+
			"mangled by the space.", b.nested.argv())
	} else if !samePath(got, b.derivedRunDir) {
		t.Fatalf("G-SRES-h FAILED: the child received --run-dir %q, want %q (argv seen: %v).",
			got, b.derivedRunDir, b.nested.argv())
	}
	time.Sleep(settle)
	b.assertDecoysCold(t, "G-SRES-h")
}

// -----------------------------------------------------------------------------
// G-SRES-h2 — the OVERRIDE branch carries a space-bearing run dir INTACT.
//
// G-SRES-h above proves the DERIVED argv survives a space, because it is a []string and never becomes a
// shell word. It says nothing about the branch that made the defect live: `SUPERD_TARGET_ARGV`, the
// injected override the shell composes once the App Sandbox is off (docs/00 §6, 2026-08-23).
//
// MEASURED ON THE BOX 2026-08-23, from the SHIPPED bundle, with the older whitespace-split
// `SUPERD_TARGET_CMD`: the run dir is `~/Library/Application Support/superConductor/run`, so `--run-dir`
// arrived as the fragment `/Users/dave/Library/Application`, Go's `flag.Parse` stopped dead at the next
// element, and BOTH trailing flags were never parsed at all. scd died six times on
// `mkdir /Users/dave/Library/Application: not a directory` and superd escalated. It failed LOUDLY only
// because an unrelated file happened to occupy that path; on a clean box scd creates
// `~/Library/Application/` and serves the appliance out of the wrong directory in silence.
//
// So this arm asks the one question the derived arm cannot: given a LIST on the wire (elements separated
// by ASCII US, 0x1f — a byte no path argument carries), does every element reach the child unbroken? The
// separator is written here as a literal rather than imported, because the wire format is the property:
// a gate that read the product's own constant would agree with any value the product chose.
//
// Three things are asserted together, and the third is the one a truncating parser passes by accident:
// the full path arrives, the flags AFTER it arrive (a truncated `--run-dir` value is exactly what makes
// `flag.Parse` abandon everything downstream), and the FRAGMENT — the path cut at its first space — is
// nowhere in the child's argv.
// -----------------------------------------------------------------------------
func TestGSRES_H2_ArgvOverride_SpaceBearingRunDir(t *testing.T) {
	b := newBoxUnbundled(t)

	runDir := filepath.Join(b.root, "run dir with spaces")
	stagingDir := filepath.Join(runDir, "staging dir")
	mkdirAll(t, stagingDir)

	// The fake scd sits behind a space of its own, so the BINARY path is on the axis too, not only the
	// flag values: a whitespace parser tears argv[0] apart first and there is nothing left to exec.
	fakePath := filepath.Join(b.root, "bin dir", "fakeScd")
	fake := plantWorker(t, fakePath, b.evidence, "argvfake")

	// ANTI-VACUITY. The space IS this gate. A fixture that lost it would go green under every mutant
	// below and certify nothing, so the fixture is asserted before the body runs.
	for _, p := range []string{fakePath, runDir, stagingDir} {
		if !strings.Contains(p, " ") {
			t.Fatalf("G-SRES-h2 HARNESS BROKEN: fixture path %q contains no space. This gate's whole axis is the\n"+
				"space; without one it is vacuous and would certify a word-splitting parser as correct.", p)
		}
	}

	elems := []string{fakePath, "--run-dir", runDir, "--provision-staging-dir", stagingDir, "--se-custody"}
	// 0x1f, ASCII US — the wire format, pinned here as a literal (see the header comment).
	rawArgv := strings.Join(elems, "\x1f")

	b.start(t, map[string]string{
		"SUPERD_RUN_DIR":     runDir,
		"SUPERD_TARGET_ARGV": rawArgv,
	}, b.superd)

	// (A) the override is honoured at all, and the child really ran.
	if n := fake.waitIncarnations(1, react); n < 1 {
		t.Fatalf("G-SRES-h2 FAILED: superd was handed SUPERD_TARGET_ARGV\n  %q\n(elements separated by \\x1f) naming\n"+
			"  %s\nand never spawned it within %s. A parser that splits this list on WHITESPACE instead of on the\n"+
			"separator tears the binary path at its first space and execs a path that cannot exist — a supervisor\n"+
			"that can never spawn anything, on a box with no terminal to discover it from.\nsuperd log:\n%s",
			rawArgv, fakePath, react, b.log())
	}

	got := fake.argv()

	// (B) the run dir arrives WHOLE — byte-identical, not merely path-equivalent. superd passes argv
	// through untouched, so anything other than equality here is mangling.
	rd := fake.runDirArg()
	if rd == "" {
		t.Fatalf("G-SRES-h2 FAILED: the child received no --run-dir at all (argv seen: %q). The override list was\n"+
			"mangled between the environment and the exec.", got)
	}
	if rd != runDir {
		t.Fatalf("G-SRES-h2 FAILED: the child received --run-dir %q, want %q — the path was cut, not carried.\n"+
			"argv seen: %q", rd, runDir, got)
	}

	// (C) the flags AFTER the space-bearing value are still there. This is the assertion a truncating
	// parser fails second and silently: Go's flag.Parse stops at the first non-flag argument, so a torn
	// --run-dir value does not just corrupt one path, it discards every flag downstream of it.
	staging := ""
	for i, v := range got {
		if v == "--provision-staging-dir" && i+1 < len(got) {
			staging = got[i+1]
		}
	}
	if staging != stagingDir {
		t.Fatalf("G-SRES-h2 FAILED: --provision-staging-dir = %q, want %q (argv seen: %q). A value torn at a space\n"+
			"makes flag.Parse abandon everything after it — the flag is not wrong, it is ABSENT, and the daemon\n"+
			"reports 501 \"no staging dir\" while looking configured.", staging, stagingDir, got)
	}
	seCustody := false
	for _, v := range got {
		if v == "--se-custody" {
			seCustody = true
		}
	}
	if !seCustody {
		t.Fatalf("G-SRES-h2 FAILED: --se-custody is missing from the child's argv (%q). It is the LAST element of\n"+
			"the list and therefore the first casualty of a parser that stops early.", got)
	}

	// (D) the FRAGMENT is nowhere. Assertions (B) and (C) look at the elements that should exist; this
	// one looks for the element that must not — the path cut at its first space, which is precisely what
	// a whitespace split produces and what the box saw on 2026-08-23.
	for _, whole := range []string{fakePath, runDir, stagingDir} {
		frag := whole
		if i := strings.Index(whole, " "); i >= 0 {
			frag = whole[:i]
		}
		for _, v := range got {
			if v == frag {
				t.Fatalf("G-SRES-h2 FAILED: the child's argv carries %q — the fragment of\n  %s\ncut at its first space.\n"+
					"The list was word-split, not separator-split.\nargv seen: %q", frag, whole, got)
			}
		}
	}

	// Nothing else was spawned: the override names one binary and superd must supervise that one.
	time.Sleep(settle)
	b.assertDecoysCold(t, "G-SRES-h2")
}

// -----------------------------------------------------------------------------
// G-SRES-i — the SEAM derives the frozen layout, and refuses rather than guesses.
//
// The signature pin (gates/README.md: the gates import the real package, so drift does not compile, and a
// gate that does not compile is red). SECONDARY by construction: a perfectly correct Resolve that
// cmd/superd never calls is green here and RED at (a), (b) and (c). The effect gates decide.
// -----------------------------------------------------------------------------
func TestGSResI_ResolveDerivesFrozenLayoutOrRefuses(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	mkdirAll(t, home)

	bundle := filepath.Join(root, "superConductor.app")
	exe := filepath.Join(bundle, "Contents", "MacOS", "superd")
	nested := filepath.Join(bundle, "Contents", "MacOS", "scd.app", "Contents", "MacOS", "scd")
	touchExec(t, exe)
	touchExec(t, nested)

	lay, err := bundlepath.Resolve(exe, home)
	if err != nil {
		t.Fatalf("G-SRES-i FAILED: Resolve(%q, %q) returned %v for a correctly-shaped bundle.", exe, home, err)
	}
	wantRun := filepath.Join(home, "Library", "Application Support", "superConductor", "run")
	if !samePath(lay.RunDir, wantRun) {
		t.Fatalf("G-SRES-i FAILED: RunDir = %q, want %q — the frozen derivation. NOTE this compares a Go value to a\n"+
			"Go literal: it pins the derivation, and says NOTHING about whether the Swift shell agrees (it does not —\n"+
			"the app sandbox redirects HOME; 24BUNDLE-P1, CONTRACT change log row 3).", lay.RunDir, wantRun)
	}
	want := []string{nested, "--run-dir", wantRun}
	if len(lay.Target) != len(want) {
		t.Fatalf("G-SRES-i FAILED: Target = %v, want %v (the argv Anchors.swift composed and scripts/run.sh uses).",
			lay.Target, want)
	}
	for i := range want {
		if !samePath(lay.Target[i], want[i]) && lay.Target[i] != want[i] {
			t.Fatalf("G-SRES-i FAILED: Target[%d] = %q, want %q (full: %v).", i, lay.Target[i], want[i], lay.Target)
		}
	}
	if strings.HasSuffix(filepath.Dir(lay.Target[0]), "/MacOS") && !strings.Contains(lay.Target[0], "scd.app") {
		t.Fatalf("G-SRES-i FAILED: Target[0] = %q resolves to the BARE helper. A bare nested Mach-O carrying the\n"+
			"keychain entitlement is AMFI-SIGKILLed at exec (Finding A, proven on the box) — that child dies on\n"+
			"every spawn.", lay.Target[0])
	}

	// Refuses rather than guesses: not a bundle at all...
	plain := filepath.Join(root, "plain", "superd")
	touchExec(t, plain)
	if _, err := bundlepath.Resolve(plain, home); !errors.Is(err, bundlepath.ErrNotBundled) {
		t.Fatalf("G-SRES-i FAILED: Resolve on a non-bundle path %q returned err=%v; want ErrNotBundled. Guessing is\n"+
			"how a supervisor supervises the wrong binary and reports success.", plain, err)
	}
	// ...and bundle-SHAPED but the nested scd is absent (a broken/partial install) is equally a refusal:
	// the shape is not the evidence, the target existing is.
	empty := filepath.Join(root, "Empty.app")
	emptyExe := filepath.Join(empty, "Contents", "MacOS", "superd")
	touchExec(t, emptyExe)
	if _, err := bundlepath.Resolve(emptyExe, home); !errors.Is(err, bundlepath.ErrNotBundled) {
		t.Fatalf("G-SRES-i FAILED: Resolve on a bundle-shaped path whose nested scd does NOT exist (%q) returned\n"+
			"err=%v; want ErrNotBundled. A path that looks right and points at nothing is precisely the guess this\n"+
			"unit exists to refuse.", emptyExe, err)
	}
}

// =============================================================================
// Harness — a real bundle tree on disk, a real superd, real decoys, real kills.
// =============================================================================

// worker is a real executable that records every (re)start: its PID, and the argv it was given. A new PID
// line is a new real process — the double-Wait lie cannot forge it (gates/superd/CONTRACT.md).
type worker struct {
	path string // where the executable lives
	inc  string // one PID per (re)start
	args string // one argv element per line, ARGV0 marking each start
}

func plantWorker(t *testing.T, path, evidence, tag string) *worker {
	t.Helper()
	w := &worker{
		path: path,
		inc:  filepath.Join(evidence, tag+".incarnations"),
		args: filepath.Join(evidence, tag+".args"),
	}
	mkdirAll(t, filepath.Dir(path))
	// printf/exec only: no dependence on the caller's shell. `exec sleep` means the recorded PID IS the
	// process superd waits on and kills.
	//
	// THE ARGV RECORD IS COMPLETED BEFORE THE INCARNATION LINE IS WRITTEN, AND THAT ORDER IS THE FIX FOR A
	// MEASURED RACE (builder, REPORT-24COST-P7-builder.md §4.4 — his finding, his diagnosis, and this file
	// is the reviewer's). The stub used to write the PID first and then append ONE line PER ARGUMENT.
	// `waitIncarnations` is a happens-before edge for the INCARNATIONS file only, so a gate that had seen
	// the PID could read `.args` between `--run-dir` and its value: `runDirArg()` found `--run-dir` as the
	// last element, `i+1 < len(a)` was false, and it returned "". The failure message printed by that path
	// then called `argv()` a second time, by which point the file was complete — so the gate accused superd
	// of spawning the child with NO --run-dir argument and printed the argument in the same line.
	//
	//   --- FAIL: TestGSResB_RunDirIsTheSharedRealOneNotCWD
	//       G-SRES-b FAILED: superd spawned the bundled scd with NO --run-dir argument
	//       (argv seen: [--run-dir /var/…/run])
	//
	// **A SELF-CONTRADICTORY FAILURE MESSAGE IS A RACE**, and this one could only ever produce a FALSE RED
	// (a truncated read cannot invent the right run dir), so no past acceptance is undermined by it. It is
	// fixed anyway, and by ORDER rather than by polling: a reader that has seen the PID is now guaranteed a
	// complete argv record, because the shell wrote it before the line the reader waits on. Three call
	// sites (:102, :297, :393) shared the exposure and none of them needs to change.
	script := "#!/bin/sh\n" +
		"rec='ARGV0'\n" +
		"for a in \"$@\"; do rec=\"${rec}\n$a\"; done\n" +
		"printf '%s\\n' \"$rec\" >> " + shQuote(w.args) + "\n" +
		"printf '%s\\n' \"$$\" >> " + shQuote(w.inc) + "\n" +
		"exec sleep 3600\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("harness: planting worker %s: %v", path, err)
	}
	return w
}

func (w *worker) ran() bool { return len(w.incarnations()) > 0 }

func (w *worker) incarnations() []int {
	b, err := os.ReadFile(w.inc)
	if err != nil {
		return nil
	}
	var pids []int
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if pid, err := strconv.Atoi(strings.TrimSpace(line)); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}

func (w *worker) waitIncarnations(want int, budget time.Duration) int {
	deadline := time.Now().Add(budget)
	for {
		if n := len(w.incarnations()); n >= want {
			return n
		}
		if time.Now().After(deadline) {
			return len(w.incarnations())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (w *worker) currentPID(t *testing.T) int {
	t.Helper()
	pids := w.incarnations()
	if len(pids) == 0 {
		t.Fatalf("harness: %s has not started yet", w.path)
	}
	return pids[len(pids)-1]
}

// argv returns the argument list of the MOST RECENT start (excluding argv[0], which the shell does not
// pass through "$@").
func (w *worker) argv() []string {
	b, err := os.ReadFile(w.args)
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	start := -1
	for i, l := range lines {
		if l == "ARGV0" {
			start = i
		}
	}
	if start < 0 {
		return nil
	}
	return lines[start+1:]
}

// runDirArg returns the value passed to --run-dir on the most recent start, or "".
func (w *worker) runDirArg() string {
	a := w.argv()
	for i, v := range a {
		if v == "--run-dir" && i+1 < len(a) {
			return a[i+1]
		}
		if strings.HasPrefix(v, "--run-dir=") {
			return strings.TrimPrefix(v, "--run-dir=")
		}
	}
	return ""
}

type box struct {
	t             *testing.T
	root          string
	home          string
	cwd           string
	evidence      string
	bundle        string // "" when unbundled
	superd        string
	derivedRunDir string
	logPath       string

	nested *worker // the one that must run (bundled cases)
	decoys map[string]*worker
}

// newBox builds a real bundle tree: superd at <bundle>/Contents/MacOS/superd, the nested scd.app target,
// and three decoys that record themselves if a wrong resolver picks them.
func newBox(t *testing.T, bundleName string) *box {
	t.Helper()
	b := newBoxCommon(t)
	b.bundle = filepath.Join(b.root, bundleName)
	b.superd = filepath.Join(b.bundle, "Contents", "MacOS", "superd")
	buildSuperd(t, b.superd)

	b.nested = plantWorker(t, filepath.Join(b.bundle, "Contents", "MacOS", "scd.app", "Contents", "MacOS", "scd"),
		b.evidence, "nested")
	b.decoys["bare-sibling"] = plantWorker(t, filepath.Join(b.bundle, "Contents", "MacOS", "scd"), b.evidence, "bare")
	b.decoys["cwd-plain"] = plantWorker(t, filepath.Join(b.cwd, "scd"), b.evidence, "cwdplain")
	b.decoys["cwd-bundle-shaped"] = plantWorker(t,
		filepath.Join(b.cwd, "Contents", "MacOS", "scd.app", "Contents", "MacOS", "scd"), b.evidence, "cwdbundled")
	return b
}

// newBoxUnbundled puts superd somewhere with no bundle shape at all, with decoys beside it and in the CWD.
func newBoxUnbundled(t *testing.T) *box {
	t.Helper()
	b := newBoxCommon(t)
	b.superd = filepath.Join(b.root, "plain", "superd")
	buildSuperd(t, b.superd)

	b.decoys["sibling"] = plantWorker(t, filepath.Join(b.root, "plain", "scd"), b.evidence, "sibling")
	b.decoys["sibling-app"] = plantWorker(t,
		filepath.Join(b.root, "plain", "scd.app", "Contents", "MacOS", "scd"), b.evidence, "siblingapp")
	b.decoys["cwd-plain"] = plantWorker(t, filepath.Join(b.cwd, "scd"), b.evidence, "cwdplain")
	return b
}

func newBoxCommon(t *testing.T) *box {
	t.Helper()
	root := t.TempDir()
	b := &box{
		t:        t,
		root:     root,
		home:     filepath.Join(root, "home"),
		cwd:      filepath.Join(root, "cwd"),
		evidence: filepath.Join(root, "evidence"),
		logPath:  filepath.Join(root, "superd.log"),
		decoys:   map[string]*worker{},
	}
	mkdirAll(t, b.home)
	mkdirAll(t, b.cwd)
	mkdirAll(t, b.evidence)
	b.derivedRunDir = filepath.Join(b.home, "Library", "Application Support", "superConductor", "run")
	return b
}

type launch struct {
	cmd  *exec.Cmd
	done chan error
}

// start launches the REAL superd. The environment is built from scratch, not inherited: a stray
// SUPERD_* in the developer's shell would make these gates lie.
func (b *box) start(t *testing.T, extra map[string]string, argv0 string) *launch {
	t.Helper()
	env := []string{
		"HOME=" + b.home,
		"PATH=/usr/bin:/bin:/usr/sbin:/sbin",
		"SUPERD_TICK=" + tick,
		"SUPERD_HYST_N=1000", // one injected kill must never escalate mid-gate
		"SUPERD_HYST_WINDOW=1h",
	}
	for k, v := range extra {
		env = append(env, k+"="+v)
	}

	logf, err := os.Create(b.logPath)
	if err != nil {
		t.Fatalf("harness: creating superd log: %v", err)
	}
	cmd := &exec.Cmd{
		Path:        b.superd,
		Args:        []string{argv0},
		Env:         env,
		Dir:         b.cwd,
		Stdout:      logf,
		Stderr:      logf,
		SysProcAttr: &syscall.SysProcAttr{Setpgid: true}, // own group, so cleanup reaps the children too
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("harness: could not start superd (%s): %v", b.superd, err)
	}
	l := &launch{cmd: cmd, done: make(chan error, 1)}
	go func() { l.done <- cmd.Wait() }()
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		_ = logf.Close()
	})
	return l
}

// waitExit reports the exit code, and whether the process exited at all within the budget.
func (l *launch) waitExit(budget time.Duration) (int, bool) {
	select {
	case err := <-l.done:
		if err == nil {
			return 0, true
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode(), true
		}
		return -1, true
	case <-time.After(budget):
		return 0, false
	}
}

func (b *box) spawnedDecoys() []string {
	var out []string
	for name, w := range b.decoys {
		if w.ran() {
			out = append(out, fmt.Sprintf("%s(%s)", name, w.path))
		}
	}
	return out
}

func (b *box) assertDecoysCold(t *testing.T, gate string) {
	t.Helper()
	if got := b.spawnedDecoys(); len(got) > 0 {
		t.Fatalf("%s FAILED: superd spawned a decoy: %v.\nEach decoy sits where a WRONG resolver would look — the\n"+
			"bare Contents/MacOS/scd sibling (AMFI-SIGKILLed at exec with the keychain entitlement, Finding A), or a\n"+
			"CWD-relative path (launchd's CWD is `/`). Resolving to any of them is a supervisor that supervises the\n"+
			"wrong binary.", gate, got)
	}
}

func (b *box) log() string { return readFile(b.logPath) }

// buildSuperd builds the REAL cmd/superd to the given path. A build failure is a legitimate RED: before Q3
// lands, core/bundlepath does not exist, so this package does not even compile.
func buildSuperd(t *testing.T, dst string) {
	t.Helper()
	mkdirAll(t, filepath.Dir(dst))
	build := exec.Command("go", "build", "-o", dst, "./cmd/superd")
	build.Dir = repoRoot(t)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-SRES: `go build ./cmd/superd` failed:\n%s", out)
	}
}

// =============================================================================
// The plist scanner (G-SRES-g) — proven in both directions at its call site.
// =============================================================================

var (
	xmlComment  = regexp.MustCompile(`(?s)<!--.*?-->`)
	plistString = regexp.MustCompile(`<string>(.*?)</string>`)
)

func stripXMLComments(s string) string { return xmlComment.ReplaceAllString(s, "") }

// machineSpecific returns every reason the plist body is not install-location agnostic. It scans <string>
// VALUES (so the DOCTYPE URL is not mistaken for configuration) plus the two install-location key names.
// Its limit is recorded as H-sres-g-limit: a machine identity that is not path-shaped is invisible to it.
func machineSpecific(body string) []string {
	body = stripXMLComments(body)
	var f []string
	for _, k := range []string{"SUPERD_TARGET_CMD", "SUPERD_RUN_DIR"} {
		if strings.Contains(body, k) {
			f = append(f, "install-location env var baked in: "+k)
		}
	}
	for _, m := range plistString.FindAllStringSubmatch(body, -1) {
		v := strings.TrimSpace(m[1])
		switch {
		case strings.HasPrefix(v, "/"):
			f = append(f, "absolute path: "+v)
		case strings.HasPrefix(v, "~"), strings.Contains(v, "$HOME"):
			f = append(f, "home-relative path: "+v)
		case strings.Contains(v, "Application Support"):
			f = append(f, "machine-specific location: "+v)
		}
	}
	return f
}

// =============================================================================
// Small helpers
// =============================================================================

func mkdirAll(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("harness: mkdir %s: %v", dir, err)
	}
}

func touchExec(t *testing.T, path string) {
	t.Helper()
	mkdirAll(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexec sleep 3600\n"), 0o755); err != nil {
		t.Fatalf("harness: touch %s: %v", path, err)
	}
}

func waitFor(path string, budget time.Duration) bool {
	deadline := time.Now().Add(budget)
	for {
		if _, err := os.Stat(path); err == nil {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func readFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return "(unreadable: " + err.Error() + ")"
	}
	return string(b)
}

func lsDir(dir string) []string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return []string{"(absent: " + err.Error() + ")"}
	}
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return out
}

// canon resolves symlinks as far up the path as exists, so a comparison is not defeated by macOS's
// /var -> /private/var. t.TempDir() lives under /var/folders, and an implementation that (correctly)
// EvalSymlinks its own executable path would otherwise never string-match the gate's expectations.
func canon(p string) string {
	p = filepath.Clean(p)
	rest := ""
	cur := p
	for {
		if r, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(r, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return p
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return canon(a) == canon(b)
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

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
