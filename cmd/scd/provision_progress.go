package main

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"os/exec"
)

// ingestProgressState is the CURRENT provision/ingest's per-document progress (24INGEST-P6), published as
// ingestion/ingest.py's stdout PROGRESS_MARKER lines arrive and read back by GET /v1/provision/progress.
// See server.ingestProgress's doc comment for why this is a SEPARATE, additive endpoint rather than folded
// into POST /v1/provision/ingest's own response.
type ingestProgressState struct {
	Active bool           `json:"active"` // false once the ingest that produced this state has finished
	Fields map[string]any `json:"-"`      // the raw PROGRESS_MARKER JSON: phase, index, total, file, elapsed_s
}

// MarshalJSON flattens Fields into the top level alongside Active, so the wire shape is one flat object
// (`{"active":true,"phase":"start","index":3,"total":20,"file":"foo.pdf"}`) rather than a nested `fields`
// key the UI would have to know to unwrap.
func (p ingestProgressState) MarshalJSON() ([]byte, error) {
	out := make(map[string]any, len(p.Fields)+1)
	maps.Copy(out, p.Fields)
	out["active"] = p.Active
	return json.Marshal(out)
}

// progressLinePrefix matches ingestion/ingest.py's PROGRESS_MARKER exactly — kept as a Go string literal
// rather than shared across the language boundary because the two sides already communicate by a fixed
// stdin/stdout/argv contract everywhere else in this seam (scripts/ingest.sh), not by a shared source file.
const progressLinePrefix = "@@PROGRESS@@ "

// runIngestWithProgress runs cmd exactly as cmd.CombinedOutput() would — starting it, capturing stdout AND
// stderr interleaved into one buffer, waiting for it to exit — with one addition: any stdout line prefixed
// with progressLinePrefix is ALSO published to s.ingestProgress as it arrives, live, for a poller to read.
// The returned bytes are byte-for-byte what CombinedOutput() would have returned, including the raw
// PROGRESS lines — this does not change what the existing opaque-wrap-on-failure handling (24SPILL-P1)
// sees, it only adds a side channel nothing in provision/ingest's own success/failure path depends on.
//
// s.ingestProgress is marked inactive (Active: false) when this function returns, whatever the outcome —
// a poller must not keep showing "in progress" against a request that has already answered.
func runIngestWithProgress(cmd *exec.Cmd, s *server) ([]byte, error) {
	var buf bytes.Buffer
	cmd.Stdout = &progressTee{underlying: &buf, s: s}
	cmd.Stderr = &buf
	defer func() {
		if last := s.ingestProgress.Load(); last != nil {
			done := *last
			done.Active = false
			s.ingestProgress.Store(&done)
		}
	}()
	if err := cmd.Start(); err != nil {
		return buf.Bytes(), err
	}
	err := cmd.Wait()
	return buf.Bytes(), err
}

// progressTee is an io.Writer that passes every byte through to `underlying` unchanged (so the combined-
// output capture is byte-for-byte what CombinedOutput() would have produced) while additionally splitting
// on newlines to publish any progressLinePrefix line to s.ingestProgress as soon as it arrives, rather than
// only after the whole process exits.
type progressTee struct {
	underlying io.Writer
	s          *server
	pending    []byte
}

func (t *progressTee) Write(p []byte) (int, error) {
	n, err := t.underlying.Write(p)
	t.pending = append(t.pending, p...)
	for {
		i := bytes.IndexByte(t.pending, '\n')
		if i < 0 {
			break
		}
		line := t.pending[:i]
		t.pending = t.pending[i+1:]
		if rest, ok := bytes.CutPrefix(line, []byte(progressLinePrefix)); ok {
			var fields map[string]any
			if jerr := json.Unmarshal(rest, &fields); jerr == nil {
				t.s.ingestProgress.Store(&ingestProgressState{Active: true, Fields: fields})
			}
			// An unparsable progress line is dropped from the published state, not from `underlying`: it
			// is still in the combined-output buffer for the opaque-wrap-on-failure path to carry, which
			// matters more than a live update this function cannot make sense of anyway.
		}
	}
	return n, err
}

// handleProvisionProgress serves the CURRENT ingest's progress, or {"active":false} if none has run yet on
// this process or the last one has finished. Read-only, additive, and deliberately NOT the source of truth
// for whether an ingest succeeded — that answer is still POST /v1/provision/ingest's own terminal response
// (gates/provision G-PROV-a's frozen contract); a poller that only ever checked this endpoint could observe
// "active":false during the brief window between the child exiting and the promote/reopen tail completing,
// and mistake that gap for done.
func (s *server) handleProvisionProgress(w http.ResponseWriter, _ *http.Request) {
	p := s.ingestProgress.Load()
	if p == nil {
		writeJSON(w, map[string]any{"active": false})
		return
	}
	writeJSON(w, p)
}
