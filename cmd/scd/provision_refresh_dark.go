package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"superconductor/core/artefact"
	"superconductor/services/inference"
	"superconductor/services/router"
)

// handleProvisionRefresh atomically swaps the loadout manifest (Phase 4, docs/07 §3 "loadout refresh
// atomicity"). Token-gated. The incoming loadout is written to a temp path and VALIDATED by the exact
// production loader (inference.LoadManifest — parses + rejects empty/malformed); only on success is it
// atomically renamed over the live loadout. A malformed loadout is REFUSED and the previous loadout
// survives intact — never a half-swapped portfolio.
//
// ⚠️ IT IS NOT GATED ON THE DARK TRANSITION, AND THIS SENTENCE REPLACES ONE THAT SAID IT WAS. The comment
// used to end "Refused once the provisioning window is closed (dark)". No such refusal exists here or in
// handleProvisionDark below, and none may be added: G-PROV-c (gates/provision) drives a post-dark refresh
// and REQUIRES 200. Dark is the environmental RESTING STATE (docs/00, docs/02 L5.1) and no document gives
// it a server-side behavioural effect; an earlier implementation did close a provisioning window here and
// that was corrected on 2026-07-27, which is what the mutant recorded against that gate reproduces.
//
// THE CODE WAS RIGHT AND THE COMMENT DESCRIBED THE DEFECT ITS OWN GATE FORBIDS (REVIEW-r67 §5), which is a
// standing invitation to a future reader to "fix" the code to match its documentation. It is worth this
// many lines because the only thing that would catch that edit — G-PROV-c — is `//go:build gate &&
// livegate` and runs ONLY on hardware, so on every ordinary exam run there is nothing between the invitation
// and the regression. docs/04 #5 is the antipattern with no mechanical check; this is it, aimed at a
// behaviour the product deliberately removed.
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
	// Q2 (24PROV-P1): the refresh is not complete until the SERVED loadout is REOPENED in this process —
	// otherwise the file swap is a docs/04 timestamp-lie ("refreshed" is true only next boot). Build the
	// served roster manifest from the just-promoted loadout and atomically swap the pointer handleRoster
	// reads, so GET /v1/roster reflects the new portfolio with NO restart. This runs only on the success
	// path — a malformed loadout was already refused above (fail-closed), so s.loadout is never touched by
	// a bad refresh (G-REOPEN-b). The swap is a whole-pointer replace, so an in-flight roster read keeps
	// the prior snapshot (never a half-swapped portfolio).
	served, err := rosterManifestFromLoadout(s.loadoutPath)
	if err != nil {
		// The file validated via LoadManifest above; a parse failure here is an internal inconsistency,
		// not an operator error — the loadout is promoted but the served roster could not be reopened.
		log.Printf("scd: provision/refresh promoted but could not reopen served roster: %v", err)
		http.Error(w, "loadout promoted but the served roster could not be reopened: "+err.Error(), http.StatusInternalServerError)
		return
	}
	s.loadout.Store(&served)
	log.Printf("scd: provision/refresh OK — loadout atomically swapped at %s and served roster reopened (%d entries)", s.loadoutPath, len(served.Entries))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"refreshed":true}` + "\n"))
}

// rosterManifestFromLoadout builds the SERVED roster manifest from a validated loadout file. The roster is
// a DISPLAY of the operator-provisioned portfolio (docs/07 §3), read only by handleRoster; its `name` is
// the operator-facing loadout entry NAME. This is deliberately NOT inference.LoadManifest: that loader
// maps router.Entry.Name from the OLLAMA TAG (the served-model identity the verbs' router pins for
// provenance, §2.3), which is a different concern from the roster's human-facing portfolio view — and two
// entries with distinct names but the same tag would otherwise collapse to one roster name. The loadout
// file was already validated by inference.LoadManifest before this is reached (fail-closed).
func rosterManifestFromLoadout(path string) (router.Manifest, error) {
	// BOUNDED BEFORE IT IS ATTEMPTED (gates/bounded-read/CONTRACT.md §1 site 7, BR-3). This file is where the
	// product already knew the idiom and the row measured the gap: the handler above reads the INBOUND loadout
	// as `io.ReadAll(io.LimitReader(r.Body, 1<<20))` under the comment "1 MiB cap — a loadout manifest is
	// small", and this read of the SAME DOCUMENT off disk, fifty lines later, had no cap at all. The bound is
	// the same figure, from the same place, for the same reason.
	raw, err := artefact.ReadWhole(path, artefact.ControlFileMax)
	if err != nil {
		return router.Manifest{}, err
	}
	var lo inference.Loadout
	if err := json.Unmarshal(raw, &lo); err != nil {
		return router.Manifest{}, err
	}
	entries := make([]router.Entry, 0, len(lo.Entries))
	for _, e := range lo.Entries {
		entries = append(entries, router.Entry{
			Name:          e.Name, // operator-facing roster name, NOT the ollama tag
			Capability:    router.Capability(e.Capability),
			Tier:          router.Tier(e.Tier),
			Origin:        e.Origin,
			License:       e.License,
			Digest:        e.Digest,
			Priority:      e.Priority,
			Resident:      e.Resident,
			ResidentBytes: e.ResidentBytes,
		})
	}
	return router.Manifest{Entries: entries}, nil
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
	log.Printf("scd: provision/dark — end-of-provisioning acknowledged; restarting so the new " +
		"corpus is live in provisionedCorpus() on the next boot (superd will respawn within ~1s)")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"acknowledged":true}` + "\n"))
	// Flush the response so the client receives it before we exit.
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	// Exit after a brief pause so the response drains through any intermediate buffers.
	// superd's KeepAlive respawns scd within ~1s; the new boot calls wireVerbs() which
	// runs provisionedCorpus() against the now-populated store → grounded answers live.
	go func() {
		time.Sleep(150 * time.Millisecond)
		os.Exit(0)
	}()
}
