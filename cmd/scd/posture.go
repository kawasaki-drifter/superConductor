package main

import "net/http"

// postureDoc is the wire shape docs/07-APP-API.md's `GET /v1/posture` row names, frozen by
// gates/posture CONTRACT.md: the seal's custody state, the persisted go-dark state, the open mission
// id, and the model server's own verdict, re-presented — never decided here (D-15).
type postureDoc struct {
	Custody     string `json:"custody"`
	Network     string `json:"network"`
	MissionID   string `json:"mission_id"`
	ModelServer string `json:"model_server"`
}

// handlePosture serves H-L57-1's P2 (rail/status-strip) and P9 (post-dark readback) read. custody and
// missionID are set once at boot (main.go) by the SAME branch that decided recordRepairStore; network
// is "unknown" until a persisted POST /v1/provision/dark acknowledgment flips darkAcknowledged — never
// "online", which no code path in this appliance can honestly measure (handleProvisionDark's own doc
// comment: the box never touches, severs, blocks, or probes the network). model_server is probed fresh
// on every read (24SERVE-P1 verdict half, gates/posture's amendment) — never cached — so it reflects the
// model server's CURRENT state, not its state at boot.
func (s *server) handlePosture(w http.ResponseWriter, _ *http.Request) {
	network := "unknown"
	if s.darkAcknowledged.Load() {
		network = "dark"
	}
	writeJSON(w, postureDoc{
		Custody:     s.custody,
		Network:     network,
		MissionID:   s.missionID,
		ModelServer: probeModelServer(),
	})
}
