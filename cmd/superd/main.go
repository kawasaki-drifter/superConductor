// Command superd is the recovery supervisor daemon — the launchd-kept watchdog that health-checks the
// rest of the appliance (docs/01-ARCHITECTURE.md §5.1; docs/05-REPO.md §4: the L0 process that
// "health-checks the rest"). It is the RUNNING host for the self-heal loop composed in core/heal: on a
// cadence it observes a supervised target, builds a supervisor.Signal, drives heal.Loop.Step against it,
// and gives the selected playbook a REAL effect — Restart re-spawns the child; ThermalGovern engages the
// governor and does NOT restart. On escalation it goes red and STOPS healing rather than flapping forever.
//
// It invents NO policy. Classification, selection, the allow-list, and hysteresis all live in the frozen,
// mutant-accepted cores (core/supervisor, core/repair-broker, core/heal). superd only hosts the loop and
// gives its playbooks real process effects — the wiring that an in-process Step test (gates/heal) cannot
// prove about itself (docs/02 §4.1: "an appliance gate requires a real injected fault. Kill a real
// process.").
//
// core/ is Python-free (docs/01 §5.3); this daemon is Go, statically linkable, no terminal.
//
// Implemented to gates/superd/CONTRACT.md and the three effects in gates/superd/g_superd_test.go, both
// written without reading this file.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"superconductor/core/artefact"
	"superconductor/core/bundlepath"
	"superconductor/core/heal"
	repair "superconductor/core/repair-broker"
	"superconductor/core/supervisor"
	"superconductor/core/updater"
)

// config is the daemon's startup wiring. The two INSTALL-LOCATION-specific values — the run dir and the
// supervised command — are DERIVED from superd's own executable path (core/bundlepath; BUILD-QUEUE Q3),
// and their environment variables are optional dev OVERRIDES. The cadence values remain required env:
// they are not install-location-specific, so they stay in the committed LaunchAgent plist, which is what
// keeps that artifact path-agnostic and therefore honestly governed.
type config struct {
	runDir     string        // reads probe.json / deploy.json, writes flight.jsonl / served
	targetCmd  []string      // the command superd spawns and keeps alive
	tick       time.Duration // health-check cadence
	hystN      int           // hysteresis threshold: n same-id firings in window trips escalation
	hystWindow time.Duration // the hysteresis window
	activeSlot string        // the blue-green slot superd serves at boot (default "a")
}

// resolveLayout derives the install-location-specific values from superd's OWN executable path.
//
// os.Executable(), with symlinks resolved — not os.Args[0] and not os.Getwd(). launchd controls neither
// of those, so neither is evidence: a superd that anchored to argv[0] would supervise whatever the
// launching process claimed it was, and one that anchored to the CWD would look in `/` (a launchd agent's
// CWD). Only the real file is the truth.
func resolveLayout() (bundlepath.Layout, error) {
	exe, err := os.Executable()
	if err != nil {
		return bundlepath.Layout{}, fmt.Errorf("locating my own executable: %w", err)
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return bundlepath.Layout{}, fmt.Errorf("locating the home directory: %w", err)
	}
	return bundlepath.Resolve(exe, home)
}

func loadConfig() (config, error) {
	var c config

	// Derive first; the environment only overrides. An SMAppService-activated superd is told NOTHING —
	// the app-sandboxed shell cannot launchctl setenv (Finding B) — so requiring the env is a daemon that
	// Fatalfs and KeepAlive-thrashes on a machine nobody can attach a debugger to.
	lay, resolveErr := resolveLayout()

	// The RUN DIR is resolved BEFORE the target command is composed, and the composition below uses the
	// resolved value. The other order — compose against the derived dir, then overlay the override on
	// runDir — passes every obvious test and splits the supervisor from its child under exactly the
	// configuration a developer uses: superd supervising out of one directory while the child it spawned
	// writes to another. That is Finding B one layer down, so the ordering here is the unit.
	c.runDir = os.Getenv("SUPERD_RUN_DIR")
	if c.runDir == "" {
		c.runDir = lay.RunDir
	}
	if c.runDir == "" {
		return c, fmt.Errorf("no run dir: %w (and SUPERD_RUN_DIR is unset)", resolveErr)
	}

	rawCmd := os.Getenv("SUPERD_TARGET_CMD")
	switch {
	case strings.TrimSpace(rawCmd) != "":
		// The dev override, parsed exactly as before (scripts/run.sh and the gates/superd family drive
		// superd this way). Unchanged on purpose: Q3 demotes these variables, it does not delete them.
		c.targetCmd = strings.Fields(rawCmd)
	case resolveErr != nil:
		// Fail CLOSED, named, and naming the path it looked at. Never guess: a guess is how a supervisor
		// supervises the wrong binary and reports success.
		return c, resolveErr
	default:
		c.targetCmd = bundlepath.Compose(lay.Target[0], c.runDir)
	}

	tick, err := time.ParseDuration(os.Getenv("SUPERD_TICK"))
	if err != nil {
		return c, fmt.Errorf("SUPERD_TICK must be a Go duration (e.g. 100ms): %w", err)
	}
	c.tick = tick

	n, err := strconv.Atoi(os.Getenv("SUPERD_HYST_N"))
	if err != nil {
		return c, fmt.Errorf("SUPERD_HYST_N must be an integer: %w", err)
	}
	c.hystN = n

	win, err := time.ParseDuration(os.Getenv("SUPERD_HYST_WINDOW"))
	if err != nil {
		return c, fmt.Errorf("SUPERD_HYST_WINDOW must be a Go duration (e.g. 30s): %w", err)
	}
	c.hystWindow = win

	// The blue-green slot superd serves at boot. Optional — an unset SUPERD_ACTIVE_SLOT defaults to "a"
	// (docs/01 §5.7: exactly two slots; a is the conventional first active). This is the ONLY optional
	// value besides probe.json/deploy.json, whose absence is the honest "nothing staged" state.
	c.activeSlot = os.Getenv("SUPERD_ACTIVE_SLOT")
	if c.activeSlot == "" {
		c.activeSlot = "a"
	}

	return c, nil
}

func main() {
	log.SetPrefix("superd: ")
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("startup: %v", err)
	}

	// Every value validated — only NOW may the daemon touch the disk. A superd that mkdirs a run dir and
	// then dies leaves an operator a directory that looks like a working install; validate-before-act is
	// the ordering this project already ratified for a failed sealed reopen (24PROV-P3: no half-swap).
	if err := os.MkdirAll(cfg.runDir, 0o755); err != nil {
		log.Fatalf("creating run dir %s: %v", cfg.runDir, err)
	}
	log.Printf("supervising %v out of %s", cfg.targetCmd, cfg.runDir)

	// The supervised child's diagnostic sink (24OPLOG-P1). Opened here, before the child exists, because
	// the struct must be complete at construction: c.Stdout is an io.Writer, so a nil *os.File in that
	// field is a non-nil interface over a nil pointer and exec would call Write on it.
	//
	// WHY A FILE UNDER THE RUN DIR AND NOT superd's OWN STREAM. gates/operator-log/CONTRACT.md §5 accepts
	// either and declines to choose, but it names the trap: neither committed plist sets StandardErrorPath,
	// so under launchd superd's own fd 2 is the null device too, and forwarding the child's output into it
	// would move the discard one process up rather than end it — green gate, same lost bytes. A file the
	// daemon owns survives that. Which sink the OPERATOR finally reads is fix property 2 of the row, it
	// turns on which reading of docs/00 line 110 applies, and it is not mine: this is a copy that exists,
	// not a claim that the operator has seen it.
	//
	// Same BR-7 guard as the flight record below, for the same reason and on the same boot path: a fifo at
	// this name with no reader blocks open(2) in both directions, before there is a daemon to report it
	// (24COST-P7). The Fatalf matches the flight record's — a supervisor that cannot preserve its child's
	// diagnostics is precisely the condition this row forbids, so booting anyway would reinstate the
	// finding silently, which is the shape of the defect rather than a tolerance of it.
	targetLog, err := artefact.OpenAppend(filepath.Join(cfg.runDir, "target.log"), 0o644)
	if err != nil {
		log.Fatalf("opening supervised target log: %v", err)
	}
	defer targetLog.Close()

	sup := &supervised{cmd: cfg.targetCmd, diag: targetLog}
	gov := &governor{}

	// The blue-green slot manager, built ONCE for the daemon's lifetime (never per-deploy). Auto-revert
	// means "keep the slot known-good NOW" — only possible if the manager retains the active slot across
	// deploys, which is why G-DEPLOY-c can see a defect gates/L0/l05 (the pure component) cannot: a daemon
	// that rebuilt NewSlotManager("a") each deploy silently downgrades a healthy appliance (docs/01 §5.7).
	dep := &deployer{
		mgr:     updater.NewSlotManager(updater.SlotID(cfg.activeSlot)),
		clock:   time.Now,
		deployF: filepath.Join(cfg.runDir, "deploy.json"),
		servedF: filepath.Join(cfg.runDir, "served"),
	}

	// The playbooks the broker may run, and their REAL effects. This is the only place the loop's
	// abstract playbook ids become process actions:
	//   - Restart RE-SPAWNS the supervised child (a new, real process).
	//   - ThermalGovern engages the governor and does NOT restart (docs/02 L0.2: a throttle must never
	//     select restart, and here it must never CAUSE one either).
	//   - slotSwap promotes the freshly-validated candidate slot via the SlotManager. Routing it through
	//     the SAME allow-listed broker is Q1 property #3 (docs/01 §5.4): a slot swap is a playbook, never
	//     a free-form direct SlotManager.Deploy — the `slot-swap` firing in flight.jsonl is the proof.
	// All three are on the allow-list — the allow-list is the second line of defence (docs/01 §5.4); an id
	// off it is refused before its Run (proven at core/repair-broker's own unit gate).
	playbooks := map[repair.PlaybookID]repair.Playbook{
		repair.Restart:       {Run: func(context.Context) error { return sup.spawn() }},
		repair.ThermalGovern: {Run: func(context.Context) error { gov.engage(); return nil }},
		slotSwap:             {Run: func(context.Context) error { return dep.deploy() }},
	}
	broker := repair.New(playbooks, []repair.PlaybookID{repair.Restart, repair.ThermalGovern, slotSwap})
	// ONE recorder, shared between the liveness loop and the deploy path: it buckets firings by id, so
	// slot-swap oscillation and restart oscillation are independent, and escalation is GLOBAL — once any
	// id trips it the daemon goes red and stops ALL remediation, deploys included (H-deploy-escalation-
	// blocks-deploys; docs/01 §5.6 "escalate and stop").
	recorder := repair.NewFlightRecorder(cfg.hystN, cfg.hystWindow)
	loop := heal.NewLoop(broker, recorder, time.Now)

	// BR-7 (gates/bounded-read/CONTRACT.md §5, OPEN-FINDINGS 24COST-P7): the entry type is decided on
	// the descriptor before anything is appended. This is the BOOT path and the open used to be bare —
	// MEASURED by the reviewer, 2026-07-30, 3 s watchdog: O_CREATE|O_APPEND|O_WRONLY on a fifo with NO
	// READER did not return. open(2) blocks in both directions, so a named pipe at flight.jsonl's name
	// stops superd here, before the liveness loop exists to notice and before /v1/status can say so;
	// under launchd KeepAlive that is no crash, no restart and no log line. The refusal is a Fatalf,
	// which is the same failure this line already chose for an unopenable record — what changes is that
	// there IS one.
	flight, err := artefact.OpenAppend(filepath.Join(cfg.runDir, "flight.jsonl"), 0o644)
	if err != nil {
		log.Fatalf("opening flight record: %v", err)
	}
	defer flight.Close()

	dep.broker = broker
	dep.recorder = recorder
	dep.flight = flight

	// Publish the boot slot before the loop starts — the served file is the daemon's own report of which
	// slot is live (the analog of the incarnations file for re-spawn), and every deploy gate reads it.
	dep.writeServed()

	// Bring the target up once on our own — a supervisor that never starts what it supervises has
	// nothing to keep alive.
	if err := sup.spawn(); err != nil {
		log.Fatalf("initial spawn of supervised target %v: %v", cfg.targetCmd, err)
	}

	run(cfg, sup, dep, loop, flight)
}

// run is the health-check loop. Each tick it observes the target, drives one heal Step, and gives the
// outcome durable effects: a firing that actually RAN is appended to the flight record; on escalation the
// loop goes red and STOPS healing — it does not flap green-amber-green forever (docs/01 §5.6). The
// escalation stop is load-bearing for G-SUPERD-c: after it, a further death must NOT be re-spawned.
func run(cfg config, sup *supervised, dep *deployer, loop *heal.Loop, flight *os.File) {
	ticker := time.NewTicker(cfg.tick)
	defer ticker.Stop()

	escalated := false
	// markEscalated goes red exactly once: writes the terminal escalation line and latches the flag.
	// Either the deploy path or the liveness loop may trip it (they share the recorder), so it is guarded
	// against a double write.
	markEscalated := func(source string) {
		if escalated {
			return
		}
		appendLine(flight, escalatedLine{Escalated: true})
		escalated = true
		log.Printf("hysteresis tripped on %s — escalating and halting ALL remediation (docs/01 §5.6)", source)
	}

	for range ticker.C {
		if escalated {
			// Red: stop healing AND stop deploying. Keep the process alive (do not orphan the child; the
			// supervising group-kill reaps it) but drive nothing further — an escalated supervisor is
			// self-thrashing if it keeps acting (docs/01 §5.6, docs/02 L0.4).
			continue
		}

		// Deploy path FIRST — a staged deploy (deploy.json present) is processed and its swap dispatched
		// through the broker before this tick's liveness Step. A swap that trips slot-swap hysteresis
		// escalates and halts the rest of this tick.
		if dep.processDeploy() && dep.recorder.Escalated() {
			markEscalated("slot-swap")
			continue
		}

		outcome := loop.Step(context.Background(), observe(sup, cfg.runDir))

		if outcome.Remediated {
			appendLine(flight, firingLine{ID: string(outcome.Playbook), At: time.Now().Format(time.RFC3339Nano)})
		}
		if outcome.Escalated {
			markEscalated(string(outcome.Playbook))
		}
		if outcome.Err != nil {
			// A refusal is surfaced, never swallowed (core/heal keeps it in Outcome.Err).
			log.Printf("playbook %q refused: %v", outcome.Playbook, outcome.Err)
		}
	}
}

// observe builds the raw health Signal for one tick. Liveness is REAL — the state of the real child
// process superd spawned. The canary verdict and thermal pressure are read from the injectable probe.json
// (the CI stand-in for probing a real service; the real golden-answer canary against a live model and the
// real thermal walk are LIVE — CONTRACT.md "what this is NOT").
//
// Liveness gates the canary: you cannot get a good canary answer out of a DEAD process, so a dead child
// yields CanaryOK=false. This matters because supervisor.Classify reads CanaryOK/ThermalPressure, not
// Live directly — without this a killed child (probe absent ⇒ canary defaults golden) would classify
// Healthy and never restart. (Recorded as a HOLE: the composition, not the docs, wires Live→CanaryOK.)
func observe(sup *supervised, runDir string) supervisor.Signal {
	live := sup.alive()

	canaryMatch, thermal := true, false // absent probe ⇒ golden canary, no thermal (CONTRACT.md)
	if p, ok := readProbe(runDir); ok {
		canaryMatch = supervisor.Canary(p.Canary, time.Duration(p.LatencyMS)*time.Millisecond)
		thermal = p.Thermal
	}

	return supervisor.Signal{
		Live:            live,
		CanaryOK:        live && canaryMatch,
		ThermalPressure: thermal,
	}
}

// probe is the injected canary/thermal stand-in read each tick from SUPERD_RUN_DIR/probe.json.
type probe struct {
	Canary    string `json:"canary"`
	LatencyMS int    `json:"latency_ms"`
	Thermal   bool   `json:"thermal"`
}

// readProbe reads probe.json. Absent (the healthy cold state), unreadable, or malformed ⇒ (_, false): the
// target is treated healthy. The gate writes the probe atomically (temp+rename), so a torn read cannot
// occur here; treating a malformed probe as "no probe" is the safe default regardless.
func readProbe(runDir string) (probe, bool) {
	// BOUNDED BEFORE IT IS ATTEMPTED (gates/bounded-read/CONTRACT.md §1 site 8, BR-3). `package main` in the
	// SUPERVISOR, which is the process whose whole job is to still be running when the appliance is not: an
	// unbounded read here kills the watchdog on the artefact it polls, and a watchdog that dies of what it
	// observes is worse than no watchdog. A refused read takes this function's existing "no probe" path.
	b, err := artefact.ReadWhole(filepath.Join(runDir, "probe.json"), artefact.ControlFileMax)
	if err != nil {
		return probe{}, false
	}
	var p probe
	if err := json.Unmarshal(b, &p); err != nil {
		return probe{}, false
	}
	return p, true
}

// -----------------------------------------------------------------------------
// The supervised target — spawn, keep alive, and observe liveness with EXACTLY ONE Wait per incarnation.
//
// The v1 double-Wait believed it had restarted, silently, forever (docs/02 §4.1): a Wait called twice, or
// a "restart" that re-spawned nothing. Here each spawned process gets exactly ONE reaping goroutine that
// closes a per-incarnation `done` channel; alive() is a non-blocking read of it, never a second Wait.
// -----------------------------------------------------------------------------

type supervised struct {
	cmd  []string
	diag *os.File // fd 1 and fd 2 of EVERY incarnation (24OPLOG-P1) — see spawn
	mu   sync.Mutex
	done chan struct{} // closed by the current incarnation's sole Wait goroutine when it exits
}

// spawn starts a fresh incarnation of the target and installs its sole reaping goroutine. It is the
// Restart playbook's real effect: a new, real child process. Children are left in superd's own process
// group (no Setpgid) so the supervising group-kill reaps them at teardown.
func (s *supervised) spawn() error {
	c := exec.Command(s.cmd[0], s.cmd[1:]...)
	// 24OPLOG-P1: a nil Stdout/Stderr here is NOT "inherit" — os/exec opens /dev/null for the child, so
	// every log.Printf in the supervised service was discarded, including the honest-failure
	// self-disclosures of 24STAGE-P1 and 24ZERO-P2. A fail-safe that announces "I may have failed" into the
	// null device reports success. Measured on the production spawn: the child's inherited fd 2 stat-ed
	// byte-identical in dev+ino to /dev/null.
	//
	// s.diag is an *os.File so that exec hands the child a RAW DESCRIPTOR and no bytes ever sit in this
	// process. MEASURED, because the obvious reason to say that is wrong: hiding the concrete type behind
	// another io.Writer does NOT lose output — exec then builds a pipe and drains it with its own copying
	// goroutine, and both arms of gates/operator-log stay green. The reason that matters is narrower and
	// real: with a copy goroutine the child's bytes are in superd's address space between write and flush,
	// so a superd that is killed takes them with it, and the delivery is only as durable as the supervisor.
	// Writing to the descriptor direct makes the child's output independent of its supervisor's liveness,
	// which is the whole point of keeping a dying appliance's diagnostics.
	//
	// The failure this shape really forecloses is c.StderrPipe(): a read end the CALLER owns and never
	// drains. MEASURED at this site — the child's fd 2 is then a pipe, so a DESCRIPTOR check passes while
	// every byte written to it is lost (G-OPLOG-a green, G-OPLOG-b red on fd 2 alone). That asymmetry is
	// why the descriptor and the delivery are two gates and not one. The further consequence — a child that
	// wedges once the unread buffer fills — is NOT measured here and is not claimed: the probe wrote one
	// short line, far below the pipe buffer, so this comment stops where the measurement stopped.
	//
	// One descriptor for the daemon's lifetime, shared by every incarnation and opened O_APPEND: spawn() is
	// the Restart playbook's real effect and runs again on each restart, so restarts must accumulate rather
	// than truncate, and there is no per-spawn open left to fail halfway.
	c.Stdout, c.Stderr = s.diag, s.diag
	if err := c.Start(); err != nil {
		return fmt.Errorf("starting supervised target: %w", err)
	}
	done := make(chan struct{})
	go func() {
		_ = c.Wait() // reap this incarnation exactly once
		close(done)
	}()

	s.mu.Lock()
	s.done = done
	s.mu.Unlock()
	return nil
}

// alive reports whether the current incarnation is still running — a non-blocking check of its done
// channel. Because spawn() sets a fresh, open channel before returning, the child is observably alive the
// instant a Restart completes, so a single death produces a single Down classification, not a burst.
func (s *supervised) alive() bool {
	s.mu.Lock()
	done := s.done
	s.mu.Unlock()
	if done == nil {
		return false
	}
	select {
	case <-done:
		return false
	default:
		return true
	}
}

// governor is the ThermalGovern playbook's effect target. Engaging it throttles; it is deliberately NOT a
// restart. The real governor (clock/power limits on the target hardware) is LIVE; here it records that the
// governor path was taken, which is what keeps ThermalGovern structurally unable to re-spawn the child.
type governor struct {
	mu      sync.Mutex
	engaged bool
}

func (g *governor) engage() {
	g.mu.Lock()
	g.engaged = true
	g.mu.Unlock()
}

// -----------------------------------------------------------------------------
// The deploy path — L0.5 blue-green remediation wired into the running daemon (BUILD-QUEUE Q1;
// gates/superd-deploy/CONTRACT.md). On a staged deploy it drives the health-gated switch THROUGH THE
// allow-listed broker, records the firing so oscillation can escalate, reverts legibly on failure, and
// reports the served slot as a durable effect. It gives updater.SlotManager its first production caller
// (discharging the NewSlotManager A03-dead row).
// -----------------------------------------------------------------------------

// slotSwap is the allow-listed playbook id for a blue-green slot promotion. The gate binds this TOKEN
// STRING in the flight record, not the Go symbol, so it lives here beside the daemon's wiring rather than
// in the frozen core/repair-broker (H-deploy-playbook-id). slotSwapReverted is a flight-record token ONLY
// — a legible auto-revert runs no action, so it is not a broker playbook and never counts toward
// slot-swap hysteresis (H-deploy-oscillation-semantics).
const (
	slotSwap         repair.PlaybookID = "slot-swap"
	slotSwapReverted                   = "slot-swap-reverted"
)

// deployer owns the blue-green slot state for the daemon's lifetime and drives health-gated swaps. The
// SlotManager is created ONCE (in main) and retained here, never rebuilt per deploy — that memoisation is
// what makes auto-revert keep the CURRENT known-good slot (G-DEPLOY-c).
type deployer struct {
	mgr      *updater.SlotManager
	broker   *repair.Broker
	recorder *repair.FlightRecorder
	clock    func() time.Time
	flight   *os.File
	deployF  string // SUPERD_RUN_DIR/deploy.json — the injected deploy request (presence = "staged")
	servedF  string // SUPERD_RUN_DIR/served — the slot superd reports serving (the observed EFFECT)
	pending  bool   // the injected candidate verdict for the deploy currently being dispatched
}

// deploy is the slot-swap playbook's real effect: promote the freshly-validated candidate slot via the
// SlotManager, gated on the injected health verdict of the deploy being processed. It runs INSIDE
// broker.Execute, so a `slot-swap` firing recorded off its success is proof the swap went through the
// allow-list. In production `pending` is a real probe of the freshly-staged inactive-slot binary; here it
// is injected (docs/02 §4.1 carve-out, mirroring gates/superd's canary verdict).
func (d *deployer) deploy() error {
	return d.mgr.Deploy(func() bool { return d.pending })
}

// processDeploy consumes a staged deploy request (its PRESENCE = "a build is staged in the inactive slot")
// and drives the health-gated swap through the broker. Healthy ⇒ the promotion takes and a `slot-swap`
// firing is recorded (in the FlightRecorder for hysteresis AND in the offline flight log — proof it went
// through the allow-listed broker, not a free-form Deploy). Unhealthy ⇒ Deploy auto-reverts (Active
// unchanged) and a legible `slot-swap-reverted` is logged but NOT counted toward hysteresis. The served
// slot is republished after EVERY decision (unchanged on revert). deploy.json is consumed so each
// injection fires exactly once. Returns true iff a deploy was processed this tick.
func (d *deployer) processDeploy() bool {
	// BOUNDED BEFORE IT IS ATTEMPTED (gates/bounded-read/CONTRACT.md §1 site 8, second read, BR-3). §1's table
	// counts this site once and there are TWO reads in this file; both are bounded, because "the class is
	// enumerable by grep" is only true if the grep is the thing that enumerates it.
	b, err := artefact.ReadWhole(d.deployF, artefact.ControlFileMax)
	if err != nil {
		return false // absent (the common case) — nothing staged this tick
	}
	var dp deploy
	parseOK := json.Unmarshal(b, &dp) == nil
	_ = os.Remove(d.deployF) // consume: the request fires exactly once

	if !parseOK {
		log.Printf("deploy.json malformed — ignoring")
		return false
	}

	d.pending = dp.Healthy
	swapErr := d.broker.Execute(context.Background(), slotSwap)
	now := d.clock().Format(time.RFC3339Nano)
	if swapErr == nil {
		// The swap took. Record the firing so repeated swaps can trip hysteresis, and append it to the
		// offline-auditable flight log as a broker firing.
		d.recorder.Record(repair.Firing{ID: slotSwap, At: d.clock()})
		appendLine(d.flight, firingLine{ID: string(slotSwap), At: now})
	} else {
		// Auto-revert: Active is byte-unchanged. Make the rejection legible and offline-auditable — the
		// caller must learn the update was rejected (docs/01 §5.5/§5.7). NOT recorded to the FlightRecorder:
		// a revert is not a slot-swap firing and must not count toward slot-swap oscillation.
		appendLine(d.flight, firingLine{ID: slotSwapReverted, At: now})
	}
	d.writeServed()
	return true
}

// writeServed publishes the slot the daemon currently serves — the EFFECT every deploy gate reads. Written
// atomically (temp+rename) so a polling reader never sees a torn or empty value.
func (d *deployer) writeServed() {
	writeAtomic(d.servedF, []byte(string(d.mgr.Active())))
}

// writeAtomic writes data to path via a temp file + rename, so a concurrent reader (the gate) never
// observes a partial write. Best-effort: a failure is logged, not fatal — the daemon keeps serving.
func writeAtomic(path string, data []byte) {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		log.Printf("writing %s: %v", path, err)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		log.Printf("renaming %s: %v", path, err)
	}
}

// deploy is the injected deploy request read from SUPERD_RUN_DIR/deploy.json: the health verdict of the
// freshly-staged candidate slot (LIVE in production; injected here per docs/02 §4.1).
type deploy struct {
	Healthy bool `json:"healthy"`
}

// -----------------------------------------------------------------------------
// The flight record — the offline-auditable trail (docs/01 §5.5): one JSON object per line, either a
// firing that RAN or the terminal escalation.
// -----------------------------------------------------------------------------

type firingLine struct {
	ID string `json:"id"`
	At string `json:"at"`
}

type escalatedLine struct {
	Escalated bool `json:"escalated"`
}

// appendLine writes one JSON record as a single line. A single Write of the whole line keeps a concurrent
// reader (the gate) from seeing a torn record; only the run loop writes this file, so there is no
// writer-side race.
func appendLine(f *os.File, rec any) {
	b, err := json.Marshal(rec)
	if err != nil {
		log.Printf("marshalling flight record %v: %v", rec, err)
		return
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		log.Printf("appending to flight record: %v", err)
	}
}
