package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"superconductor/services/inference"
)

// atomicBool is a race-free bool for the provisioning-window flag (set by dark, read by ingest/refresh).
type atomicBool struct{ v int32 }

func (b *atomicBool) set()      { atomic.StoreInt32(&b.v, 1) }
func (b *atomicBool) get() bool { return atomic.LoadInt32(&b.v) == 1 }

// handleProvisionRefresh atomically swaps the loadout manifest (Phase 4, docs/07 §3 "loadout refresh
// atomicity"). Token-gated. The incoming loadout is written to a temp path and VALIDATED by the exact
// production loader (inference.LoadManifest — parses + rejects empty/malformed); only on success is it
// atomically renamed over the live loadout. A malformed loadout is REFUSED and the previous loadout
// survives intact — never a half-swapped portfolio. Refused once the provisioning window is closed (dark).
func (s *server) handleProvisionRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.provisioningDark.get() {
		http.Error(w, "provisioning window closed (dark) — the box is at rest, serving only", http.StatusConflict)
		return
	}
	if s.loadoutPath == "" {
		http.Error(w, "refresh not configured (no loadout path)", http.StatusNotImplemented)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1 MiB cap — a loadout manifest is small
	if err != nil || len(body) == 0 {
		http.Error(w, "malformed request: loadout body required", http.StatusBadRequest)
		return
	}
	// Write to a temp path, validate with the REAL loader, then atomically promote. Fail-closed: a loadout
	// that does not parse/verify is refused and the live loadout is untouched.
	tmpPath := s.loadoutPath + ".staging"
	if err := os.WriteFile(tmpPath, body, 0o600); err != nil {
		http.Error(w, "could not stage loadout", http.StatusInternalServerError)
		return
	}
	if _, err := inference.LoadManifest(tmpPath); err != nil {
		_ = os.Remove(tmpPath)
		log.Printf("scd: provision/refresh REFUSED (fail-closed): %v", err)
		http.Error(w, "loadout refused (fail-closed): "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if err := os.Rename(tmpPath, s.loadoutPath); err != nil {
		_ = os.Remove(tmpPath)
		http.Error(w, "loadout validated but could not promote", http.StatusInternalServerError)
		return
	}
	log.Printf("scd: provision/refresh OK — loadout atomically swapped at %s", s.loadoutPath)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"refreshed":true}` + "\n"))
}

// handleProvisionDark is the unambiguous return-to-resting-state transition (docs/02 L5.5, docs/01 §4:
// "provision while briefly online, THEN run dark"). It CLOSES THE PROVISIONING WINDOW: after dark, the
// mutating provision endpoints (ingest, refresh) refuse and the box is serving-only at rest. Idempotent —
// dark on an already-dark box is still 200 (the box IS at rest). NOTE: the concrete observable effect of
// "go dark" is a docs gap (docs/02 L5.5 states the transition but not its wire effect); closing the
// provisioning window is the most defensible reading for an air-gapped appliance whose only "online"
// activity is provisioning, and is recorded as a recommendation for docs ratification (24PROV-P1).
func (s *server) handleProvisionDark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.provisioningDark.set()
	log.Printf("scd: provision/dark — provisioning window CLOSED, box at rest (serving only)")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"dark":true}` + "\n"))
}
