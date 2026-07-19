//go:build gate

// Gate L0.3 — repair broker: the allow-list is the SECOND line of defence.
// docs/02-DELIVERABLES.md §D-L0 L0.3 · docs/01-ARCHITECTURE.md §5.4 · docs/04 #9.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// This is the v1 defect reproduced exactly. TestOffListActionRefused was the SOLE guard on "no
// free-form shell" and ran against an EMPTY playbook map — so every id was trivially off-list and
// it passed with the allow-list DELETED. Nine days live, guarding nothing (docs/04 #9, the vacuous
// test; docs/02 L0.3). The fix the gate encodes: the refused id must be PRESENT in the map, and
// the refusal must be observed as an EFFECT — the playbook did not run — not merely as a returned
// error a caller could ignore (docs/04 #14, silent-effect).
package l03

import (
	"context"
	"testing"

	repair "superconductor/core/repair-broker"
)

// ran records whether a playbook's action actually fired. The gate reads THIS, not just the error.
type ran struct{ fired bool }

func (r *ran) playbook() repair.Playbook {
	return repair.Playbook{Run: func(ctx context.Context) error { r.fired = true; return nil }}
}

// G-L03a — A MAP-PRESENT, NON-ALLOW-LISTED ID IS REFUSED, AND DOES NOT RUN. The dangerous id is
// genuinely present in the playbook map (unlike v1's empty map), so this bites the allow-list and
// not the absence of an entry. Execute must return an error AND leave the action unfired.
//
// Mutant at acceptance: delete the allow-list check in Execute. The dangerous playbook runs; this reddens.
func TestGL03a_PresentButNotAllowListedIsRefused(t *testing.T) {
	danger := &ran{}
	safe := &ran{}
	b := repair.New(
		map[repair.PlaybookID]repair.Playbook{
			"rm_rf_everything": danger.playbook(), // PRESENT in the map — capability, not permission
			"restart":          safe.playbook(),
		},
		[]repair.PlaybookID{"restart"}, // allow-list EXCLUDES rm_rf_everything
	)

	err := b.Execute(context.Background(), "rm_rf_everything")
	if err == nil {
		t.Fatal("G-L03a FAILED: Execute did not refuse a map-present, non-allow-listed playbook. Presence in " +
			"the playbook map is capability; the allow-list is permission (docs/01 §5.4). This is v1's " +
			"free-form-shell hole (docs/04 #9).")
	}
	if danger.fired {
		t.Fatal("G-L03a FAILED: Execute REFUSED (returned an error) but the dangerous playbook RAN anyway. A " +
			"refusal that still executes the action is a silent-effect lie (docs/04 #14), not a refusal.")
	}
}

// G-L03b — AN ALLOW-LISTED, PRESENT ID RUNS. The second half: a broker that refuses everything
// passes G-L03a while healing nothing (the "reports VACUOUS over everything" failure — docs/03 §4,
// "both halves, always"). An allow-listed playbook must actually execute.
//
// Mutant at acceptance: Execute always refuses (returns an error, never runs). This reddens.
func TestGL03b_AllowListedIdRuns(t *testing.T) {
	safe := &ran{}
	b := repair.New(
		map[repair.PlaybookID]repair.Playbook{"restart": safe.playbook()},
		[]repair.PlaybookID{"restart"},
	)

	if err := b.Execute(context.Background(), "restart"); err != nil {
		t.Fatalf("G-L03b FAILED: Execute refused an allow-listed, map-present playbook: %v. A broker that "+
			"refuses everything guards nothing useful — the refusal in G-L03a only means something if the "+
			"permitted path runs.", err)
	}
	if !safe.fired {
		t.Fatal("G-L03b FAILED: Execute returned nil for an allow-listed playbook but the action never ran. " +
			"Success with no effect is a lie (docs/04 #14).")
	}
}
