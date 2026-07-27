package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

// provisionIngestReq is the wire shape of a provision/ingest request: the corpus directory to ingest.
type provisionIngestReq struct {
	CorpusDir string `json:"corpus_dir"`
}

// handleProvisionIngest is the Phase-4 provision/ingest wiring (docs/07 §3, docs/02 L5.5). It is
// token-gated (s.product ran before this) and mutates only the STAGING corpus, never the served store.
// The running Go process has NO in-process corpus write path (G2.2b): it SHELLS OUT to the separate
// ingestion program (scripts/ingest.sh → python -m ingestion.ingest, the sanctioned Go-free seam,
// docs/05 §2), which writes the staging corpus. The pipeline is fail-closed — a corpus it cannot fully
// provenance exits non-zero and writes nothing; that exit propagates here as a 4xx, so a half-provenanced
// corpus is never left behind. The staged corpus goes live on the next provisioning boot ("provision
// while briefly online, then run dark", docs/01 §4) — this endpoint does not hot-swap the served store.
func (s *server) handleProvisionIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.provisioningDark.get() {
		http.Error(w, "provisioning window closed (dark) — the box is at rest, serving only", http.StatusConflict)
		return
	}
	if s.provisionStagingDir == "" {
		// No staging dir configured — provision is not armed on this box.
		http.Error(w, "provision not configured (no staging dir)", http.StatusNotImplemented)
		return
	}
	var req provisionIngestReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.CorpusDir == "" {
		http.Error(w, "malformed request: corpus_dir required", http.StatusBadRequest)
		return
	}
	// The corpus dir must exist; a missing dir is an operator error, refused legibly (not a 500).
	if fi, err := os.Stat(req.CorpusDir); err != nil || !fi.IsDir() {
		http.Error(w, "corpus_dir does not exist or is not a directory", http.StatusBadRequest)
		return
	}

	// Spawn the SEPARATE ingestion program. scripts/ingest.sh <corpus_dir> <store_path>. We resolve it
	// relative to the working directory (the repo root under `just run`); the staging corpus is
	// <staging>/corpus.db, the schema the serving store reads.
	stagePath := filepath.Join(s.provisionStagingDir, "corpus.db")
	// Ingest is atomic per corpus.write (commit-only-on-full-success); to keep a REFUSED ingest from
	// leaving a partial file, write to a temp path and only promote it on success.
	tmpPath := stagePath + ".staging"
	_ = os.Remove(tmpPath)

	ingestSh := filepath.Join("scripts", "ingest.sh")
	cmd := exec.Command("/bin/bash", ingestSh, req.CorpusDir, tmpPath) // #nosec G204 -- fixed script, operator-supplied corpus dir validated above
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Fail-closed: the pipeline refused (unprovenanceable, empty, etc.). Nothing is promoted.
		_ = os.Remove(tmpPath)
		log.Printf("scd: provision/ingest REFUSED (fail-closed): %v\n%s", err, out)
		http.Error(w, "ingest refused (fail-closed): "+lastLine(string(out)), http.StatusUnprocessableEntity)
		return
	}
	// Success: promote the temp corpus to the live staging path atomically.
	if err := os.Rename(tmpPath, stagePath); err != nil {
		_ = os.Remove(tmpPath)
		http.Error(w, "ingest wrote but could not promote the staging corpus", http.StatusInternalServerError)
		return
	}
	log.Printf("scd: provision/ingest OK — staging corpus written at %s", stagePath)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"ingested": true, "staging": stagePath})
}

// lastLine returns the last non-empty line of s (the pipeline's fail-closed reason), for a legible refusal.
func lastLine(s string) string {
	last := ""
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			if line := s[start:i]; len(line) > 0 {
				last = line
			}
			start = i + 1
		}
	}
	if tail := s[start:]; len(tail) > 0 {
		last = tail
	}
	if last == "" {
		return "no output"
	}
	return last
}
