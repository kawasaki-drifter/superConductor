// Package repair is the recovery decision core's second half: the playbook selector (L0.2, select side)
// and the allow-listed repair broker (L0.3). The selector reads the CLASS the supervisor already
// computed — it does not re-derive the failure — so it cannot "helpfully" restart a throttle it was told
// not to (docs/01-ARCHITECTURE.md §5.2). The broker's allow-list is the SECOND line of defence behind
// the schema enum on the AI-emitted playbook_id (§5.4); it refuses any id not on the list, INCLUDING an
// id that is present in the playbook map — presence is capability, the allow-list is permission. This is
// the exact fix for v1's vacuous empty-map guard: nine days live, guarding nothing (docs/04 #9).
//
// The directory is core/repair-broker; imported as: repair "superconductor/core/repair-broker".
// Implemented to gates/L0/CONTRACT.md, written without reading this file. core/ is Python-free.
package repair

import (
	"context"
	"fmt"

	"superconductor/core/supervisor"
)

// PlaybookID identifies a remediation. In production it is a schema enum on the AI-emitted object
// (§5.4) — the first line of defence. This package is the second.
type PlaybookID string

// Restart and ThermalGovern are the two remediation ids this pass constrains by name (the full playbook
// set is a broker's map). They are distinct PlaybookIDs.
const (
	Restart       PlaybookID = "restart"
	ThermalGovern PlaybookID = "thermal-govern"
)

// Select maps a classified failure to the playbook that addresses it. A DegenerateByThrottle failure
// selects ThermalGovern and NEVER Restart (docs/02 L0.2 verbatim: "a throttle-classified failure must
// not be able to select restart"): a restart does not cool the chip. A Down failure selects Restart —
// the prohibition on restarting a throttle must not become a prohibition on restarting a crashed
// process. Selection reads the class the supervisor computed; it does not re-derive it.
func Select(c supervisor.Class) PlaybookID {
	if c == supervisor.DegenerateByThrottle {
		return ThermalGovern
	}
	return Restart
}

// Playbook is one remediation. Run performs the action; the broker gates it behind the allow-list. Run's
// side effect is what the gate observes: a refusal that returns an error but STILL runs the action is a
// silent-effect lie (docs/04 #14), not a refusal.
type Playbook struct {
	Run func(ctx context.Context) error
}

// Broker holds the KNOWN playbooks and the allow-list of ids permitted to execute. Both are supplied
// explicitly at construction — there is no path that ships an empty map, which is exactly what made v1's
// guard vacuous (docs/04 #9). Fields are unexported so New is the only door; the allow-list cannot be
// widened from the field after construction.
type Broker struct {
	playbooks map[PlaybookID]Playbook
	allow     map[PlaybookID]bool
}

// New builds a broker over a playbook map and an allow-list. Both are copied in, so a later mutation of
// the caller's map or slice cannot silently widen what the broker will run.
func New(playbooks map[PlaybookID]Playbook, allow []PlaybookID) *Broker {
	b := &Broker{
		playbooks: make(map[PlaybookID]Playbook, len(playbooks)),
		allow:     make(map[PlaybookID]bool, len(allow)),
	}
	for id, p := range playbooks {
		b.playbooks[id] = p
	}
	for _, id := range allow {
		b.allow[id] = true
	}
	return b
}

// Execute runs the playbook for id and REFUSES — returns an error and runs NOTHING — any id that is not
// on the allow-list, INCLUDING an id that is present in the playbook map. Presence in the map is
// capability, not permission; the allow-list is permission (§5.4). The allow-list check comes FIRST, so
// a non-allow-listed id never reaches its Run. An allow-listed, present id runs normally.
func (b *Broker) Execute(ctx context.Context, id PlaybookID) error {
	if !b.allow[id] {
		return fmt.Errorf("repair: playbook %q is not on the allow-list — refused before execution "+
			"(presence in the playbook map is capability, the allow-list is permission; docs/01 §5.4, "+
			"docs/04 #9)", id)
	}
	p, ok := b.playbooks[id]
	if !ok {
		return fmt.Errorf("repair: playbook %q is allow-listed but not in the playbook map — no action "+
			"to run", id)
	}
	if p.Run == nil {
		return fmt.Errorf("repair: playbook %q has no Run action", id)
	}
	return p.Run(ctx)
}
