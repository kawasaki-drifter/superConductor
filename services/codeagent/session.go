package codeagent

import (
	"fmt"
	"sync"
)

// Turn is one entry of a session's capped history.
type Turn struct {
	Role string
	Text string
}

// Session couples one open Workspace + Mirror + ChangeSet + capped turn history under a single
// bound. It does not run the agent loop itself.
type Session struct {
	mu       sync.Mutex
	ws       Workspace
	mirror   *Mirror
	changes  *ChangeSet
	maxTurns int
	turns    []Turn
}

func (s *Session) Mirror() *Mirror       { return s.mirror }
func (s *Session) ChangeSet() *ChangeSet { return s.changes }

// AppendTurn appends to the capped history, evicting the OLDEST turn the instant len would
// exceed maxTurns.
func (s *Session) AppendTurn(role, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turns = append(s.turns, Turn{Role: role, Text: text})
	if over := len(s.turns) - s.maxTurns; over > 0 {
		s.turns = s.turns[over:]
	}
}

func (s *Session) Turns() []Turn {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Turn, len(s.turns))
	copy(out, s.turns)
	return out
}

// Sessions is the ONE-OPEN-SESSION-PER-WORKSPACE registry. The caller (cmd/scd) holds exactly one
// Sessions value; Open enforces the one-per-root rule in this one place.
type Sessions struct {
	mu   sync.Mutex
	open map[string]*Session // keyed by the workspace root's REAL (EvalSymlinks-resolved) path —
	// Workspace.Root() is already resolved at NewWorkspace time, so two spellings of the same real
	// directory arrive here as the identical string; os.SameFile identity is not needed again on
	// top of that normalization, which NewWorkspace already performed once, soundly.
}

// NewSessions returns an empty registry.
func NewSessions() *Sessions {
	return &Sessions{open: map[string]*Session{}}
}

// Open builds a fresh Mirror+ChangeSet for ws and returns a bound Session, UNLESS a session
// already open for the SAME root exists, in which case it refuses.
func (ss *Sessions) Open(ws Workspace, base string, maxBytes int64, maxTurns int) (*Session, error) {
	ss.mu.Lock()
	if _, exists := ss.open[ws.Root()]; exists {
		ss.mu.Unlock()
		return nil, fmt.Errorf("codeagent: a session is already open for workspace %q — close it first", ws.Root())
	}
	ss.mu.Unlock()

	m, err := NewMirror(ws, base, maxBytes)
	if err != nil {
		return nil, fmt.Errorf("codeagent: Sessions.Open: %w", err)
	}
	cs, err := NewChangeSet(ws)
	if err != nil {
		_ = m.Close()
		return nil, fmt.Errorf("codeagent: Sessions.Open: %w", err)
	}
	s := &Session{ws: ws, mirror: m, changes: cs, maxTurns: maxTurns}

	ss.mu.Lock()
	defer ss.mu.Unlock()
	if _, exists := ss.open[ws.Root()]; exists {
		// Lost a race between the unlock above and here — refuse the second winner, leaving its
		// mirror to close rather than orphaning the FIRST session's.
		_ = m.Close()
		return nil, fmt.Errorf("codeagent: a session is already open for workspace %q — close it first", ws.Root())
	}
	ss.open[ws.Root()] = s
	return s, nil
}

// Close ends s: closes its Mirror (removed, not resumable) and clears the one-session marker for
// its root so a later Open on the SAME workspace succeeds. Idempotent.
func (ss *Sessions) Close(s *Session) error {
	if s == nil {
		return nil
	}
	if err := s.mirror.Close(); err != nil {
		return fmt.Errorf("codeagent: Sessions.Close: %w", err)
	}
	ss.mu.Lock()
	if cur, ok := ss.open[s.ws.Root()]; ok && cur == s {
		delete(ss.open, s.ws.Root())
	}
	ss.mu.Unlock()
	return nil
}
