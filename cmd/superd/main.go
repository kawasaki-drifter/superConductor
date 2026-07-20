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

	repair "superconductor/core/repair-broker"
	"superconductor/core/heal"
	"superconductor/core/supervisor"
)

// config is the daemon's startup wiring, read from the environment (gates/superd/CONTRACT.md's proposed
// seam — grounded in the .run/ convention, docs/05 §4). Every value is required except probe.json, whose
// absence is the honest "target is healthy" cold state.
type config struct {
	runDir     string        // reads probe.json, writes flight.jsonl
	targetCmd  []string      // the command superd spawns and keeps alive
	tick       time.Duration // health-check cadence
	hystN      int           // hysteresis threshold: n same-id firings in window trips escalation
	hystWindow time.Duration // the hysteresis window
}

func loadConfig() (config, error) {
	var c config
	c.runDir = os.Getenv("SUPERD_RUN_DIR")
	if c.runDir == "" {
		return c, fmt.Errorf("SUPERD_RUN_DIR is required (the dir superd reads probe.json / writes flight.jsonl)")
	}
	rawCmd := os.Getenv("SUPERD_TARGET_CMD")
	if strings.TrimSpace(rawCmd) == "" {
		return c, fmt.Errorf("SUPERD_TARGET_CMD is required (the supervised command superd spawns and keeps alive)")
	}
	c.targetCmd = strings.Fields(rawCmd)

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

	return c, nil
}

func main() {
	log.SetPrefix("superd: ")
	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("startup: %v", err)
	}

	sup := &supervised{cmd: cfg.targetCmd}
	gov := &governor{}

	// The playbooks the broker may run, and their REAL effects. This is the only place the loop's
	// abstract playbook ids become process actions:
	//   - Restart RE-SPAWNS the supervised child (a new, real process).
	//   - ThermalGovern engages the governor and does NOT restart (docs/02 L0.2: a throttle must never
	//     select restart, and here it must never CAUSE one either).
	// Both are on the allow-list — the allow-list is the second line of defence (docs/01 §5.4); an id
	// off it is refused before its Run (proven at core/repair-broker's own unit gate).
	playbooks := map[repair.PlaybookID]repair.Playbook{
		repair.Restart:       {Run: func(context.Context) error { return sup.spawn() }},
		repair.ThermalGovern: {Run: func(context.Context) error { gov.engage(); return nil }},
	}
	broker := repair.New(playbooks, []repair.PlaybookID{repair.Restart, repair.ThermalGovern})
	recorder := repair.NewFlightRecorder(cfg.hystN, cfg.hystWindow)
	loop := heal.NewLoop(broker, recorder, time.Now)

	flight, err := os.OpenFile(filepath.Join(cfg.runDir, "flight.jsonl"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatalf("opening flight record: %v", err)
	}
	defer flight.Close()

	// Bring the target up once on our own — a supervisor that never starts what it supervises has
	// nothing to keep alive.
	if err := sup.spawn(); err != nil {
		log.Fatalf("initial spawn of supervised target %v: %v", cfg.targetCmd, err)
	}

	run(cfg, sup, loop, flight)
}

// run is the health-check loop. Each tick it observes the target, drives one heal Step, and gives the
// outcome durable effects: a firing that actually RAN is appended to the flight record; on escalation the
// loop goes red and STOPS healing — it does not flap green-amber-green forever (docs/01 §5.6). The
// escalation stop is load-bearing for G-SUPERD-c: after it, a further death must NOT be re-spawned.
func run(cfg config, sup *supervised, loop *heal.Loop, flight *os.File) {
	ticker := time.NewTicker(cfg.tick)
	defer ticker.Stop()

	escalated := false
	for range ticker.C {
		if escalated {
			// Red: stop healing. Keep the process alive (do not orphan the child; the supervising
			// group-kill reaps it) but drive the loop no further.
			continue
		}

		outcome := loop.Step(context.Background(), observe(sup, cfg.runDir))

		if outcome.Remediated {
			appendLine(flight, firingLine{ID: string(outcome.Playbook), At: time.Now().Format(time.RFC3339Nano)})
		}
		if outcome.Escalated {
			appendLine(flight, escalatedLine{Escalated: true})
			escalated = true
			log.Printf("hysteresis tripped — escalating and halting the heal loop (docs/01 §5.6)")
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
	b, err := os.ReadFile(filepath.Join(runDir, "probe.json"))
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
	mu   sync.Mutex
	done chan struct{} // closed by the current incarnation's sole Wait goroutine when it exits
}

// spawn starts a fresh incarnation of the target and installs its sole reaping goroutine. It is the
// Restart playbook's real effect: a new, real child process. Children are left in superd's own process
// group (no Setpgid) so the supervising group-kill reaps them at teardown.
func (s *supervised) spawn() error {
	c := exec.Command(s.cmd[0], s.cmd[1:]...)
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
