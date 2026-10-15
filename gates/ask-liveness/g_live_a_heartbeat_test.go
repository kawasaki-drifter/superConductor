//go:build gate

// Gate G-LIVE-a — `gates/ask-liveness/CONTRACT.md` §3, against `OPEN-FINDINGS.md` `R3-5` part (a): the
// SSE wire goes silent for the whole drafting stage, with nothing to show the appliance is still working.
//
// Tier is `gate`, not `livegate`, for the same reason `gates/worthalook-resolve` picked it: the property
// under test is the SSE encoder's own timing/shape discipline, not grounding quality, so the deterministic
// scripted-model/fixture-corpus composition (`docs/08 §3`'s NATSEC invariant) is the correct cheap tier.
// Written WITHOUT reading any change to `cmd/scd/verbs.go`'s streaming path — none exists at authoring
// time (`grep -n 'sw.event' cmd/scd/verbs.go` is the full inventory: three `stage` markers, nothing else).
package live

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func lvRepoRoot(t *testing.T) string {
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
			t.Fatal("G-LIVE-a: go.mod not found above the test dir")
		}
		dir = parent
	}
}

// lvCloneHEAD mirrors gates/worthalook-resolve's gcCloneHEAD: an uncommitted file that makes the surface
// work is exactly the drift the exam exists to catch (gates/D0).
func lvCloneHEAD(t *testing.T) string {
	t.Helper()
	root := lvRepoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	cmd := exec.Command("git", "clone", "--quiet", "--no-hardlinks", root, clone)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-LIVE-a: git clone failed: %v\n%s", err, out)
	}
	return clone
}

// lvBoot boots the //go:build gate fixture daemon (SCD_BUILD_TAGS=gate) from a clean clone, mirroring
// gates/worthalook-resolve's gcBoot.
func lvBoot(t *testing.T) (base, token string) {
	t.Helper()
	clone := lvCloneHEAD(t)
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	cmd := exec.Command("just", "run")
	cmd.Dir = clone
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G-LIVE-a: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() {
		stop := exec.Command("just", "run-stop")
		stop.Dir = clone
		_ = stop.Run()
	})
	addr, err := os.ReadFile(filepath.Join(clone, ".run", "address"))
	if err != nil {
		t.Fatalf("G-LIVE-a: no .run/address after boot: %v", err)
	}
	base = strings.TrimSpace(string(addr))
	tok, err := os.ReadFile(filepath.Join(clone, ".run", "token"))
	if err != nil {
		t.Fatalf("G-LIVE-a: no .run/token after boot: %v", err)
	}
	token = strings.TrimSpace(string(tok))
	return base, token
}

// lvEvent is one parsed `event: X\ndata: Y` SSE block, stamped with the wall-clock time its terminating
// blank line was read off the wire — an arrival timestamp, not a post-hoc estimate from a whole-body read
// (CONTRACT.md §3: "per-event arrival timestamps, not a post-hoc whole-body read").
type lvEvent struct {
	name string
	data string
	at   time.Time
}

// lvStreamAsk POSTs /v1/ask and reads the SSE response incrementally, line by line, recording each
// event's arrival time as it is actually read off the socket. http.Client has no overall deadline here;
// the test itself bounds total runtime via t.Deadline()-aware context would be the production idiom, but
// a plain generous client timeout matches gates/worthalook-resolve's own gcAsk idiom and keeps this gate
// self-contained.
func lvStreamAsk(t *testing.T, base, token, question string) []lvEvent {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"question": question})
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+"/v1/ask", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("G-LIVE-a: building request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("G-LIVE-a: POST /v1/ask: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-LIVE-a: POST /v1/ask returned %d", resp.StatusCode)
	}

	var events []lvEvent
	var name string
	var data []string
	reader := bufio.NewReader(resp.Body)
	flush := func() {
		if name == "" && len(data) == 0 {
			return
		}
		events = append(events, lvEvent{name: name, data: strings.Join(data, "\n"), at: time.Now()})
		name, data = "", nil
	}
	for {
		line, rerr := reader.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			flush()
		} else if field, val, ok := strings.Cut(line, ":"); ok {
			val = strings.TrimPrefix(val, " ")
			switch field {
			case "event":
				name = val
			case "data":
				data = append(data, val)
			}
		}
		if rerr != nil {
			flush()
			break
		}
	}
	return events
}

// TestGLIVEa_LivenessDuringDraftingStage is G-LIVE-a (CONTRACT.md §3).
func TestGLIVEa_LivenessDuringDraftingStage(t *testing.T) {
	base, token := lvBoot(t)

	// "glacial" is the scripted-model trigger CONTRACT.md §2 names: scriptedModel.Turn sleeps 11s before
	// replying when asked about it, so the retrieved->drafted gap is real wall-clock time, not fixture
	// noise. The question's ordinary content is irrelevant — gateAskedAbout reads only the "\nQuestion: "
	// seam for the substring.
	events := lvStreamAsk(t, base, token, "Please answer this at a glacial pace and explain the appliance.")

	type stageEvt struct {
		idx int
		at  time.Time
	}
	var retrieved, drafted *stageEvt
	for i, e := range events {
		if e.name != "stage" {
			continue
		}
		var s struct {
			Stage string `json:"stage"`
		}
		if err := json.Unmarshal([]byte(e.data), &s); err != nil {
			continue
		}
		switch s.Stage {
		case "retrieved":
			if retrieved == nil {
				v := stageEvt{idx: i, at: e.at}
				retrieved = &v
			}
		case "drafted":
			if drafted == nil {
				v := stageEvt{idx: i, at: e.at}
				drafted = &v
			}
		}
	}
	if retrieved == nil || drafted == nil {
		names := make([]string, len(events))
		for i, e := range events {
			names[i] = e.name
		}
		t.Fatalf("G-LIVE-a INCONCLUSIVE: did not see both stage:retrieved and stage:drafted on the stream. "+
			"Events: [%s]", strings.Join(names, " "))
	}

	totalGap := drafted.at.Sub(retrieved.at)
	const preconditionFloor = 8 * time.Second
	if totalGap < preconditionFloor {
		t.Fatalf("G-LIVE-a INCONCLUSIVE: the retrieved->drafted gap was only %s (want >= %s). "+
			"CONTRACT.md §2's scripted-fixture delay (gateAskedAbout(msgs, \"glacial\") sleeping 11s in "+
			"cmd/scd/verbs_gate.go's scriptedModel.Turn) is not wired yet, or has regressed — this gate's own "+
			"precondition for testing liveness is not met, independent of whether any liveness mechanism exists.",
			totalGap, preconditionFloor)
	}

	// The real property: no gap between consecutive event arrivals from `retrieved` through `drafted`
	// (inclusive of both boundary events) may exceed maxSilenceSeconds. Every `liveness` event in that
	// window must carry the empty object, {} — no field to leak draft content into.
	const maxGap = 5 * time.Second
	livenessCount := 0
	prev := retrieved.at
	for i := retrieved.idx + 1; i <= drafted.idx; i++ {
		e := events[i]
		gap := e.at.Sub(prev)
		if gap > maxGap {
			t.Fatalf("G-LIVE-a FAILED: a %s gap (> %s bound) opened on the SSE wire between event %d (%q, "+
				"at %s) and event %d (%q, at %s) while the drafting stage was in flight for %s total — the "+
				"operator would see the stream go silent exactly as measured in R3-5.",
				gap, maxGap, i-1, events[i-1].name, prev.Format(time.RFC3339Nano), i, e.name,
				e.at.Format(time.RFC3339Nano), totalGap)
		}
		if e.name == "liveness" {
			livenessCount++
			trimmed := strings.TrimSpace(e.data)
			if trimmed != "{}" {
				t.Fatalf("G-LIVE-a FAILED: a `liveness` event carried a non-empty payload (%q) — the marker "+
					"must be structurally incapable of carrying content, not merely empty by convention.",
					e.data)
			}
		}
		prev = e.at
	}
	if livenessCount < 2 {
		t.Fatalf("G-LIVE-a FAILED: only %d `liveness` event(s) arrived between retrieved and drafted during "+
			"an %s delay with a %s max-gap bound (ceil(11/5)-1 = 2 are required for every consecutive gap to "+
			"stay within bound) — a one-shot heartbeat is not what this gate measures.",
			livenessCount, totalGap, maxGap)
	}
}
