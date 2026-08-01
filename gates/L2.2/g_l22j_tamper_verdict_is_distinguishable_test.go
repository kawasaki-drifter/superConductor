//go:build gate

// Gate G-L2.2j — AN APPEND'S REFUSAL MUST SAY WHETHER IT IS A STATEMENT ABOUT THE RECORD.
//
// `REPORT-24REC-P8-builder.md` `H-b47-1`, routed to the reviewer by the builder in those words: *"an
// `Append` that fails because its context was cancelled must not return an error satisfying
// `errors.Is(…, ErrRecordUnattested)`, and one that fails because the record disagrees with its anchor
// must. Both directions, in the package that owns the mechanism."*
//
// WHY IT IS HERE AND NOT IN `gates/record-wiring`, WHICH IS WHERE THE CONSEQUENCE LIVES. `record-wiring`'s
// §0 forbids that package from constructing a `knowledge.Store`, for reasons that are right; and its
// `G-REC-e` arm 1 asserts the consequence — an untampered appliance must not fault when a client hangs up
// — which its own `CONTRACT.md` §3.1 already declared *"a control in the green direction"*. THAT LIMIT IS
// NO LONGER A NOTE, IT IS MEASURED: a mutant widening `cmd/scd`'s publish to `err != nil` (the cheapest
// thing that satisfies G-REC-e's other two arms, and precisely the defect arm 1 names) left G-REC-e GREEN.
// The aborted request's cancellation never produces a failing `Append` on that path, so there was nothing
// to over-publish and nothing for the arm to see. `sh scripts/mutants.sh --apply-all gates/record-wiring`,
// 2026-08-01, verdict VACUOUS; the mutant was withdrawn and this gate is what replaces it.
//
// WHAT MAKES THIS DIFFERENT FROM A LIST OF BRANCHES, AND IT IS THE WHOLE DESIGN. The obvious gate here
// enumerates the refusals that ought to carry the sentinel and checks each — and it is worth exactly as
// much as the enumeration, which is a copy of the implementation made at one instant. A seventh refusal
// added next round satisfies it by not being on the list. So the classification is asked against an
// ORACLE THE PRODUCT ALREADY SHIPS AND THIS GATE DOES NOT AUTHOR: `VerifyRecord`, the appliance's own
// verdict on whether a record attests.
//
//	FOR EVERY WAY AN APPEND CAN FAIL:
//	  the record does NOT attest (VerifyRecord refuses it) ⇒ the error MUST carry ErrRecordUnattested
//	  the record DOES attest    (VerifyRecord accepts it) ⇒ the error MUST NOT carry it
//
// Both halves are load-bearing and they fail in opposite directions. Too NARROW and a real tamper verdict
// reaches nobody: `cmd/scd`'s `recordEnvelope` publishes on this sentinel and nothing else, so the audit
// surfaces keep serving the attacker's rows and the operator's log stays silent (24REC-P8, HIGH, fixed at
// `112712a1` — this is the half that keeps it fixed). Too WIDE and a closed browser tab refuses
// /v1/transparency, /v1/worthalook and all three verbs for the rest of the boot on a box with no terminal
// (24REC-P7, OPEN and measured on the other caller of the same detector). One symbol stands between an
// operator and each of those, and until this gate nothing in `gates/` looked at it.
//
// WHAT IT DOES NOT ASSERT.
//   - It does not require an Append to FAIL whenever VerifyRecord would refuse. That is the converse and it
//     is FALSE at HEAD by measurement, not by oversight: `24REC-P9` (HIGH, OPEN) records a tamper class the
//     boot verifier names and the writer's own check cannot see, so Append succeeds. Folding it in here
//     would make this gate red for that finding's reason and certify neither. `G-REC-f` owns it.
//   - It does not pin WHICH branches exist, what they say, or where the sentinel is declared. It reads one
//     exported symbol and the product's own verdict.
//   - It says nothing about what a caller then DOES with the classification. That is `G-REC-e`.
//
// ANTI-VACUITY, and it is not decoration. The rule above is satisfiable by a `VerifyRecord` that refuses
// everything (every failure is then a verdict) or accepts everything (no failure is), and by an Append that
// never fails at all. So the matrix is required to be NON-DEGENERATE — at least one case must land in each
// bucket, and the untampered control must succeed — and the gate reports INCONCLUSIVE rather than passing
// if it does not.
package l22

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"

	_ "modernc.org/sqlite"
)

// l22jCase is one way an Append can fail (or not). `setup` prepares the store on disk and returns the
// store the Append goes through; the CLASSIFICATION is never declared by the case — it is read from
// VerifyRecord afterwards, which is the point of the gate.
type l22jCase struct {
	name string
	// setup returns the store to append through and the context to append with. Anything it cannot do
	// must t.Fatal — a tamper that silently did not apply is a mutant that mutates nothing.
	setup func(t *testing.T, path string) (*knowledge.Store, context.Context)
	// wantErr is the ONLY expectation a case states, and it is about the DRIVE, not the property: a case
	// built to make an Append fail that then succeeds has measured nothing and must say so.
	wantErr bool
}

func TestGL22j_ATamperVerdictIsDistinguishableFromEveryOtherFailure(t *testing.T) {
	cases := []l22jCase{
		// --- the record still attests: NOT verdicts, whatever else they are ---------------------------
		{
			name:    "an untampered append (the control — it must simply work)",
			wantErr: false,
			setup: func(t *testing.T, path string) (*knowledge.Store, context.Context) {
				return l22jSeed(t, path, 2), context.Background()
			},
		},
		{
			name:    "a client that hung up: the context is cancelled",
			wantErr: true,
			setup: func(t *testing.T, path string) (*knowledge.Store, context.Context) {
				s := l22jSeed(t, path, 2)
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return s, ctx
			},
		},
		{
			name:    "a client that waited too long: the deadline is already past",
			wantErr: true,
			setup: func(t *testing.T, path string) (*knowledge.Store, context.Context) {
				s := l22jSeed(t, path, 2)
				// DEADLINE, not CANCEL. They are different errors and a guard written against
				// context.Canceled alone passes the case above and fails this one — a discrimination is
				// only as good as the failures it has actually been shown.
				ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
				t.Cleanup(cancel)
				return s, ctx
			},
		},
		{
			name:    "the store is closed under the writer",
			wantErr: true,
			setup: func(t *testing.T, path string) (*knowledge.Store, context.Context) {
				s := l22jSeed(t, path, 2)
				if err := s.Close(); err != nil {
					t.Fatalf("G-L2.2j INCONCLUSIVE: closing the store: %v", err)
				}
				return s, context.Background()
			},
		},

		// --- the record no longer attests: VERDICTS, and the product's own verifier says so -----------
		{
			name:    "the newest rows were deleted (tail truncation)",
			wantErr: true,
			setup: func(t *testing.T, path string) (*knowledge.Store, context.Context) {
				s := l22jSeed(t, path, 3)
				l22jRawSQL(t, path, `DELETE FROM record WHERE seq = (SELECT MAX(seq) FROM record)`)
				return s, context.Background()
			},
		},
		{
			name:    "a row was deleted from the middle",
			wantErr: true,
			setup: func(t *testing.T, path string) (*knowledge.Store, context.Context) {
				s := l22jSeed(t, path, 3)
				l22jRawSQL(t, path, `DELETE FROM record WHERE seq = 2`)
				return s, context.Background()
			},
		},
		{
			name:    "the high-water anchor was removed from under rows that exist",
			wantErr: true,
			setup: func(t *testing.T, path string) (*knowledge.Store, context.Context) {
				s := l22jSeed(t, path, 2)
				l22jRawSQL(t, path, `DELETE FROM record_anchor`)
				return s, context.Background()
			},
		},
		{
			name:    "a keyed store whose record AND anchor were wiped (the wipe that reads cold)",
			wantErr: true,
			setup: func(t *testing.T, path string) (*knowledge.Store, context.Context) {
				s := l22jSeedKeyed(t, path, 2)
				l22jRawSQL(t, path, `DELETE FROM record`, `DELETE FROM record_anchor`)
				return s, context.Background()
			},
		},
		{
			name:    "the anchor itself was rewritten (its MAC no longer verifies)",
			wantErr: true,
			setup: func(t *testing.T, path string) (*knowledge.Store, context.Context) {
				s := l22jSeedKeyed(t, path, 2)
				l22jRawSQL(t, path, `UPDATE record_anchor SET mac = '00' WHERE id = 0`)
				return s, context.Background()
			},
		},
	}

	var verdicts, nonVerdicts int
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "store.db")
			s, ctx := tc.setup(t, path)

			err := s.Append(ctx, l22jEnvelope(t, "after-the-setup"))
			_ = s.Close() // the oracle below reads the FILE through a fresh store; this one has served.

			if tc.wantErr && err == nil {
				t.Fatalf("G-L2.2j INCONCLUSIVE: this case exists to make an Append FAIL and the Append\n" +
					"SUCCEEDED, so nothing was classified and nothing was measured. Either the setup no longer\n" +
					"produces the failure it names or the writer's behaviour has moved; re-author the case\n" +
					"rather than letting it read as a pass.")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("G-L2.2j FAILED: an ordinary append onto an untampered record was REFUSED (%v).\n"+
					"This is the control. Without it every 'the error must not be a verdict' case below is\n"+
					"satisfiable by a writer that refuses nothing and a writer that refuses everything alike.", err)
			}
			if err == nil {
				nonVerdicts++ // a success is not a verdict either; the bucket accounting stays honest.
				return
			}

			// THE ORACLE. Not this gate's opinion of the record — the product's own, read from a fresh
			// store over the same file, exactly as the appliance reads it at a store-install seam.
			attests := l22jVerifies(t, path)
			carries := errors.Is(err, knowledge.ErrRecordUnattested)

			switch {
			case !attests && !carries:
				verdicts++
				t.Fatalf("G-L2.2j FAILED (24REC-P8): the appliance's own VerifyRecord REFUSES this record — it\n"+
					"does not attest — and yet the Append that met it returned an error that does NOT carry\n"+
					"knowledge.ErrRecordUnattested.\n\n"+
					"cmd/scd's recordEnvelope publishes a record fault on that sentinel AND ON NOTHING ELSE. An\n"+
					"untagged verdict is therefore a verdict that reaches nobody: /v1/transparency and\n"+
					"/v1/worthalook keep serving the tampered record 200 as fact on the running box, and\n"+
					".run/scd.log — the only operator channel on a box with no terminal — carries nothing, until\n"+
					"a reboot that may never come. That is 24REC-P8 exactly, re-opened one refusal branch over.\n\n"+
					"append error: %v\nVerifyRecord: refuses", err)
			case attests && carries:
				nonVerdicts++
				t.Fatalf("G-L2.2j FAILED (24REC-P7): the record ATTESTS — the appliance's own VerifyRecord accepts\n"+
					"it — and yet an Append that failed for some OTHER reason returned an error carrying\n"+
					"knowledge.ErrRecordUnattested.\n\n"+
					"This failure says nothing about the record, and cmd/scd cannot know that: it publishes a\n"+
					"record fault on this sentinel, which refuses both audit surfaces and all three verbs for the\n"+
					"REST OF THE BOOT, cleared only by a reboot or a re-provision. An operator's appliance taken\n"+
					"down by a closed laptop, a slow request or a disk hiccup, on a box with no terminal.\n\n"+
					"append error: %v\nVerifyRecord: accepts", err)
			case !attests:
				verdicts++
				t.Logf("verdict, correctly tagged: %v", err)
			default:
				nonVerdicts++
				t.Logf("not a verdict, correctly untagged: %v", err)
			}
		})
	}

	// --- NON-DEGENERACY. The rule above is satisfied trivially by a VerifyRecord that always refuses or
	// always accepts, and by an Append that never fails. A gate green on a matrix that landed entirely in
	// one bucket has agreed with the product rather than tested it.
	if verdicts == 0 || nonVerdicts == 0 {
		t.Fatalf("G-L2.2j INCONCLUSIVE: the matrix is DEGENERATE — %d case(s) where the record does not\n"+
			"attest and %d where it does. Every case fell on one side, so the discrimination was never\n"+
			"asked to discriminate: a sentinel on everything and a sentinel on nothing both pass a matrix\n"+
			"like this one. Re-author the cases until both buckets are occupied.", verdicts, nonVerdicts)
	}
	t.Logf("matrix non-degenerate: %d verdict(s), %d non-verdict(s)", verdicts, nonVerdicts)
}

// --- this gate's own readers -------------------------------------------------------------------------
//
// They are local rather than added to helpers_test.go: a shared helper edited for a new gate is how a
// mutant goes vacuous on a refactor that changed no behaviour (b42), and helpers_test.go is shared with
// every accepted gate in this unit.

func l22jEnvelope(t *testing.T, id string) envelope.Envelope {
	t.Helper()
	e, err := envelope.New(id, time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("body"))
	if err != nil {
		t.Fatalf("G-L2.2j INCONCLUSIVE: building an envelope: %v", err)
	}
	return e
}

// l22jSeed opens a store at path and puts n genuine rows in it THROUGH THE PRODUCT'S OWN WRITER, then
// asserts the result attests. Seeding by hand would let a broken seed masquerade as a tamper.
func l22jSeed(t *testing.T, path string, n int) *knowledge.Store {
	t.Helper()
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("G-L2.2j INCONCLUSIVE: opening the store: %v", err)
	}
	for i := 0; i < n; i++ {
		if aerr := s.Append(context.Background(), l22jEnvelope(t, fmt.Sprintf("genuine-%d", i))); aerr != nil {
			t.Fatalf("G-L2.2j INCONCLUSIVE: seeding row %d: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("G-L2.2j INCONCLUSIVE: the record does not attest BEFORE anything was done to it (%v). Every\n"+
			"case is read against this; a setup that starts broken measures nothing.", verr)
	}
	return s
}

func l22jSeedKeyed(t *testing.T, path string, n int) *knowledge.Store {
	t.Helper()
	s, err := knowledge.Open(path)
	if err != nil {
		t.Fatalf("G-L2.2j INCONCLUSIVE: opening the store: %v", err)
	}
	if kerr := s.InstallAnchorKey([]byte("a-mission-key-the-attacker-does-not-have")); kerr != nil {
		t.Fatalf("G-L2.2j INCONCLUSIVE: installing the anchor key: %v", kerr)
	}
	for i := 0; i < n; i++ {
		if aerr := s.Append(context.Background(), l22jEnvelope(t, fmt.Sprintf("genuine-%d", i))); aerr != nil {
			t.Fatalf("G-L2.2j INCONCLUSIVE: seeding row %d into the keyed store: %v", i, aerr)
		}
	}
	if verr := s.VerifyRecord(context.Background()); verr != nil {
		t.Fatalf("G-L2.2j INCONCLUSIVE: the keyed record does not attest before anything was done to it: %v", verr)
	}
	return s
}

// l22jRawSQL is the attacker's door: a SECOND connection to the store FILE, with the append-only triggers
// dropped first. The store's own schema comment discloses this route — *"the triggers refuse UPDATE and
// DELETE and do not refuse INSERT … DDL is different: DROP TRIGGER+DELETE or DROP TABLE can still destroy
// the trail"* — and two of the cases above are only reachable through it, so a gate that declined to take
// the disclosed route would simply not test them.
//
// It asserts the triggers WERE there before dropping them. If they are not, the append-only surface has
// changed and every tamper below lands for a different reason than the one it names.
func l22jRawSQL(t *testing.T, path string, stmts ...string) {
	t.Helper()
	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("G-L2.2j INCONCLUSIVE: opening the store file directly: %v", err)
	}
	defer raw.Close()

	var triggers int
	if qerr := raw.QueryRow(
		`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND tbl_name='record'`).Scan(&triggers); qerr != nil {
		t.Fatalf("G-L2.2j INCONCLUSIVE: counting the record's triggers: %v", qerr)
	}
	if triggers == 0 {
		t.Fatalf("G-L2.2j INCONCLUSIVE: the `record` table carries NO triggers. The append-only surface this\n" +
			"gate tampers behind does not exist, so a successful DELETE below would prove nothing about DDL\n" +
			"bypass — it would be an ordinary write. G-L2.2g owns that property; re-author against it.")
	}
	for _, trg := range []string{"record_no_delete", "record_no_update"} {
		if _, derr := raw.Exec("DROP TRIGGER IF EXISTS " + trg); derr != nil {
			t.Fatalf("G-L2.2j INCONCLUSIVE: dropping %s: %v", trg, derr)
		}
	}
	for _, q := range stmts {
		res, xerr := raw.Exec(q)
		if xerr != nil {
			t.Fatalf("G-L2.2j INCONCLUSIVE: the tamper %q was refused (%v). A tamper that did not apply is a\n"+
				"mutation that mutates nothing and reports success — the defect this exam exists to catch.", q, xerr)
		}
		n, aerr := res.RowsAffected()
		if aerr == nil && n == 0 {
			t.Fatalf("G-L2.2j INCONCLUSIVE: the tamper %q affected ZERO rows. It did not apply, and a case\n"+
				"that tampered with nothing must never read as a case that found nothing wrong.", q)
		}
	}
}

// l22jVerifies asks the PRODUCT whether the record on disk attests, through a FRESH store over the same
// file — the same question `cmd/scd` asks at a store-install seam. It is the oracle this gate classifies
// against, and it is deliberately not re-implemented here: a gate that authored its own notion of "the
// record is intact" would be comparing the product against the reviewer rather than against itself.
func l22jVerifies(t *testing.T, path string) bool {
	t.Helper()
	s, err := knowledge.Open(path)
	if err != nil {
		// A record so damaged the store will not open is not "attests" — treat it as a refusal and say so.
		t.Logf("G-L2.2j: the store would not re-open over this record (%v); read as DOES NOT ATTEST.", err)
		return false
	}
	defer s.Close()
	verr := s.VerifyRecord(context.Background())
	if verr != nil {
		t.Logf("G-L2.2j oracle: VerifyRecord REFUSES — %v", verr)
		return false
	}
	return true
}
