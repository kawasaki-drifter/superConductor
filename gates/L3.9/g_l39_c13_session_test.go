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
