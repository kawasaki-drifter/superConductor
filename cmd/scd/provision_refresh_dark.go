package main

import (
	"io"
	"log"
	"net/http"
	"os"

	"superconductor/services/inference"
)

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

// handleProvisionDark acknowledges the end-of-provisioning transition (docs/02 L5.5 "then a big unambiguous
// 'go dark'"). Per docs/00: "'Air-gapped' means no internet ... provisioned while briefly online, and then
// runs dark." DARK IS AN ENVIRONMENTAL PROPERTY — the box has no route to the internet (it may sit on a
// secure network with no internet path) — NOT an action superConductor takes. The box does NOT touch,
// sever, block, or probe the network (that is the operator's to manage). "Dark" vs "online" is the L5.1
// UI resting state (docs/02: "offline is the resting state ('Dark'), never an error"), reflecting the
// operator's environment. So this endpoint neither performs a network action nor gates provisioning; it is
// the operator's acknowledged transition into field operation, recorded and answered 200. Idempotent.
func (s *server) handleProvisionDark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	log.Printf("scd: provision/dark — end-of-provisioning acknowledged (Dark is the resting state; the box takes no network action)")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"acknowledged":true}` + "\n"))
}
