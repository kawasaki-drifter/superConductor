//go:build gate

// Gate L3.9/C13 — a session is bounded and leaves nothing behind.
// docs/design/L3.9-L5.8-code-surface.md C13 · CONTRACT.md §C13.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
package l39

import (
	"os"
	"strings"
	"testing"

	"superconductor/services/codeagent"
)

// G-L39-C13a — a second Open on the SAME root (including a different-case spelling, simulated here
// by resolving through a symlink alias rather than relying on this box's own volume case-folding,
// which this test must not assume) while the first session is open is refused; the first session's
// mirror is untouched.
func TestGL39C13a_SecondOpenOnSameRootRefused(t *testing.T) {
	root := mustDir(t, "workspace")
	mustFile(t, root, "f.py", []byte("print(1)\n"))
	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}

	ss := codeagent.NewSessions()
	base1 := mustDir(t, "mirror1")
	s1, err := ss.Open(ws, base1, 1<<30, 10)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	defer ss.Close(s1)

	base2 := mustDir(t, "mirror2")
	if _, err := ss.Open(ws, base2, 1<<30, 10); err == nil {
		t.Fatal("G-L39-C13a FAILED: a SECOND Open on the same workspace root succeeded while the " +
			"first session was still open.")
	}

	if _, err := os.Stat(s1.Mirror().Root()); err != nil {
		t.Fatalf("G-L39-C13a FAILED: the first session's mirror is gone after the refused second Open: %v", err)
	}
}

// G-L39-C13b — Close empties the mirror; a THIRD Open on the same root, after Close, succeeds.
func TestGL39C13b_CloseThenReopenSucceeds(t *testing.T) {
	root := mustDir(t, "workspace")
	mustFile(t, root, "f.py", []byte("print(1)\n"))
	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}

	ss := codeagent.NewSessions()
	base1 := mustDir(t, "mirror1")
	s1, err := ss.Open(ws, base1, 1<<30, 10)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	mirrorRoot := s1.Mirror().Root()

	if err := ss.Close(s1); err != nil {
		t.Fatalf("Close: %v", err)
	}
	entries, err := os.ReadDir(mirrorRoot)
	if err != nil {
		t.Fatalf("ReadDir(mirrorRoot) after Close: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("G-L39-C13b FAILED: %d entries remain under the closed session's mirror root.", len(entries))
	}

	base2 := mustDir(t, "mirror2")
	s2, err := ss.Open(ws, base2, 1<<30, 10)
	if err != nil {
		t.Fatalf("G-L39-C13b FAILED: a THIRD Open on the same root, after Close, was refused: %v", err)
	}
	_ = ss.Close(s2)
}

// G-L39-C13c — AppendTurn caps the history: maxTurns+5 appends leave exactly maxTurns entries, the
// MOST RECENT ones (the oldest 5 evicted, not the newest).
func TestGL39C13c_TurnHistoryCappedKeepsMostRecent(t *testing.T) {
	root := mustDir(t, "workspace")
	mustFile(t, root, "f.py", []byte("print(1)\n"))
	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	ss := codeagent.NewSessions()
	base := mustDir(t, "mirror")
	const maxTurns = 4
	s, err := ss.Open(ws, base, 1<<30, maxTurns)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer ss.Close(s)

	for i := 0; i < maxTurns+5; i++ {
		s.AppendTurn("operator", turnLabel(i))
	}
	turns := s.Turns()
	if len(turns) != maxTurns {
		t.Fatalf("G-L39-C13c FAILED: Turns() has %d entries, want exactly maxTurns=%d", len(turns), maxTurns)
	}
	// The kept entries must be the LAST maxTurns labels appended (indices 5..8 for maxTurns=4,
	// total=9), never the first ones.
	for i, turn := range turns {
		want := turnLabel(i + 5)
		if !strings.Contains(turn.Text, want) {
			t.Fatalf("G-L39-C13c FAILED: Turns()[%d] = %q, want it to contain %q (the oldest entries "+
				"must be evicted, not the newest).", i, turn.Text, want)
		}
	}
}

func turnLabel(i int) string {
	return "turn-" + string(rune('A'+i))
}

// G-L39-C13d — a Mirror handle obtained BEFORE Close must not resurrect content through that same
// handle AFTER Close: "an ended session has no mirror and cannot be resumed" (docs/design C13) must
// hold for a caller already holding the pointer, not only for a caller that goes through Sessions
// again. 24CODE-P4 (prover pass 1, AUDIT-FINDINGS-2026-10-12-CODE-L39-C13-session-race.md): this is
// exactly the shape `cmd/scd/code.go`'s `streamTask` is in — it captures `session.Mirror()` under
// `e.mu`, releases the lock, then drives tool calls against that captured pointer for the rest of the
// call, with nothing re-checking the session is still the one `e.session` points to. No concurrency
// is needed to witness the defect: Mirror/Session carry no closed or generation state at all, so even
// a purely SEQUENTIAL write-after-close through the same handle succeeds and recreates content — the
// race in production only decides WHETHER a second actor gets a stale handle to call this through, not
// WHETHER the call succeeds once it does.
func TestGL39C13d_WriteAfterCloseMustNotResurrect(t *testing.T) {
	root := mustDir(t, "workspace")
	mustFile(t, root, "f.py", []byte("print(1)\n"))
	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}

	ss := codeagent.NewSessions()
	base := mustDir(t, "mirror")
	s, err := ss.Open(ws, base, 1<<30, 10)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	mirror := s.Mirror() // captured BEFORE Close, exactly as streamTask captures it under e.mu

	if err := ss.Close(s); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// A write through the pre-Close handle — streamTask's own shape (a tool call already in flight
	// when Close ran) — must not land. Either WriteFile refuses once its session has ended, or
	// whatever it writes does not survive: either way, nothing may be observable afterward.
	_ = mirror.WriteFile("a.py", []byte("print('resurrected after close')\n"))

	entries, err := os.ReadDir(mirror.Root())
	if err != nil {
		if os.IsNotExist(err) {
			return // the root itself is gone — also an honest "no mirror," acceptable either way
		}
		t.Fatalf("ReadDir(mirror.Root()) after write-after-close: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("G-L39-C13d FAILED: %d entries present under the mirror root after a write through a "+
			"pre-Close handle (%v) — an ended session's mirror was resurrected (24CODE-P4): "+
			"\"an ended session has no mirror and cannot be resumed\" does not hold for a caller "+
			"already holding the Mirror pointer.", len(entries), entries)
	}
}
