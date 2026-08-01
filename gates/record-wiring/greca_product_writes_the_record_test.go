//go:build gate

// Gate G-REC-a — THE PRODUCT WRITES THE RECORD.
//
// OPEN-FINDINGS 24REC-P4 (HIGH), fix properties 1, 2 and 3. gates/record-wiring/CONTRACT.md.
//
// THE DEFECT. `docs/01` specifies the record as *"what the system has done — every question, answer,
// citation set, computation and report"* and *"the memory and the audit trail at once"*. The appliance
// records nothing it does: `Store.Append` is the only INSERT into `record` and it has no production caller,
// so `GET /v1/transparency` and `GET /v1/worthalook` are permanently `[]` and no provisioning or amount of
// use can ever put a row in either.
//
// WHY EVERY EXISTING GATE MISSED IT, and therefore what this one must not do. Eight `.Append(` sites across
// seven gate files in four units SEED the rows whose properties they then prove. Every property ever gated
// about the record was gated over rows the TEST put there. So the first clause of this unit's contract is a
// prohibition: this package never constructs a Store and never calls Append. The rows it asks about must be
// rows the PRODUCT wrote, in response to work driven over the wire, or the gate is measuring its own harness
// (24REC-P4 fix property 2 verbatim).
//
// AND WHY THE CORRELATION IS CONTENT, NOT A COUNT. `H-b44-1` held that *"the row whose envelope is the one
// that was served"* is unassertable, because the terminal `result` event carries no `id` and two answers in a
// session share `kind`/`class`/`producer` exactly. That structural half is true. The conclusion is not:
// `envelope.Envelope.Body` is served by /v1/transparency, and the committed fixture proposes a further claim
// ONLY for a question that mentions `convoy` (CONTRACT.md §4). So two answers that are identical in every
// field `H-b44-1` enumerated differ in content, and the gate asks which row carries which — the thing a row
// count cannot do. MEASURED by the reviewer at 93db1454 before this gate was written: convoy ask -> 5 claims
// including the discriminator, ordinary ask -> 4 without it, both `answer`/`ungrounded`/`fixture-reason`.
//
// It is RED at authoring time, measured against the real binary from a clean clone: three verbs completed
// and served, `/v1/transparency` `[]` before and `[]` after. That is the correct starting state.
package recordwiring

import (
	"encoding/json"
	"strings"
	"testing"
)

// discriminator is the claim the committed //go:build gate fixture proposes ONLY for a question mentioning
// `convoy` (cmd/scd/verbs_gate.go `gateAskedAbout`, frozen for gates/verb-cite G-GO-cite-b). Frozen in
// CONTRACT.md §4. The gate asserts this premise against the served stream before relying on it.
const discriminator = "The unit moved north early and stopped short of the crossing."

// The three operations driven. Each must complete and be SERVED: the blocked and errored paths are design
// forks this unit deliberately does not decide (CONTRACT.md §5 F1/F2).
const (
	convoyQuestion   = `{"question":"what did the convoy do at the second bridge"}`
	ordinaryQuestion = `{"question":"how does the appliance serve its answers"}`
	reportRequest    = `{"request":"summarise the current state"}`
	drivenOperations = 3
)

// docs/07 §3+§4: the transparency log is an ordered array of envelopes of the §4 shape.
var envelopeKeys = []string{"id", "time", "kind", "class", "producer", "body"}

func TestGRECa_ProductWritesTheRecord(t *testing.T) {
	_, base, token := bootFixtureBinary(t)

	before := getRows(t, base, "/v1/transparency", token)

	convoy := terminalResult(t, postSSE(t, base, "/v1/ask", token, convoyQuestion), "/v1/ask (convoy)")
	ordinary := terminalResult(t, postSSE(t, base, "/v1/ask", token, ordinaryQuestion), "/v1/ask (ordinary)")
	report := terminalResult(t, postSSE(t, base, "/v1/report", token, reportRequest), "/v1/report")

	// --- THE PREMISE, asserted rather than assumed. -------------------------------------------------
	//
	// If the fixture stops discriminating, the correlation below silently degrades into a row count and
	// this gate becomes the proxy H-b44-1 said was all that was available. It must red LOUDLY for that,
	// and it must not red as a RECORD failure — the record is not what broke.
	if !strings.Contains(convoy, discriminator) {
		t.Fatalf("G-REC-a INCONCLUSIVE (premise): the convoy answer did NOT carry the discriminating claim\n"+
			"%q, so there is nothing to correlate rows against and this run says nothing about the record.\n"+
			"CONTRACT.md §4 freezes that fixture requirement (cmd/scd/verbs_gate.go gateAskedAbout).\nserved: %s",
			discriminator, convoy)
	}
	if strings.Contains(ordinary, discriminator) {
		t.Fatalf("G-REC-a INCONCLUSIVE (premise): the ORDINARY answer also carried %q, so it does not\n"+
			"distinguish the two answers and the correlation below would be satisfied by either row.\nserved: %s",
			discriminator, ordinary)
	}
	if !strings.Contains(report, `"kind":"report"`) {
		t.Fatalf("G-REC-a INCONCLUSIVE (premise): /v1/report's terminal envelope did not declare\n"+
			"`\"kind\":\"report\"`, so the kind assertion below is not asking what it says.\nserved: %s", report)
	}

	after := getRows(t, base, "/v1/transparency", token)

	// --- a1 — one completed operation leaves exactly one row OF ITS OWN KIND (24REC-P4 fix property 1). --
	//
	// AMENDED AT ACCEPTANCE, and it is a correction of the REVIEWER's error, found by the builder (H-b45-2;
	// he is right, and he built to the gate as written rather than routing around it, which is the channel
	// working). This was `len(after)-len(before) != drivenOperations` — a bare TOTAL — while CONTRACT.md §5
	// said in writing that F5 (*is the QUESTION in the row?*) was NOT GATED and was the operator's fork.
	// It was gated, in the negative: an ask that recorded its question AND its answer reds a bare-total
	// equality, so this assertion RED-ED THE PRODUCT FOR DOING WHAT docs/01 ASKS FOR — *"every question,
	// answer, citation set, computation and report"* — and that is measurably what stopped F5 being built
	// this round. docs/01 outranks this gate and the contract both.
	//
	// THE EQUALITY IS NOT WEAKENED, IT IS SCOPED. It is what catches a best-effort writer that silently
	// drops a row, and a writer that leaves several rows per operation, so it stays an equality — now over
	// the kinds the driven operations actually produce. The escape it opens is exactly one kind wide:
	// `question`, which `envelope.Kind`'s closed set already reserves (api/envelope/envelope.go:31 — *"what
	// it was asked, what it answered, what it reported, what it computed"*), so no wire or envelope field
	// need be invented for F5 after all. A row of ANY OTHER kind still reds, which is what stops this being
	// a smaller gate wearing a repair's clothes.
	t.Run("GRECa1_one_row_per_completed_operation", func(t *testing.T) {
		for i, row := range after {
			switch k := kindOf(row); k {
			case "answer", "report", "question":
			default:
				t.Fatalf("G-REC-a1 FAILED: transparency row #%d carries kind %q, which is not one of the kinds\n"+
					"the driven operations can legitimately produce (`answer`, `report`, or the `question` row\n"+
					"docs/01 names for an ask). envelope.Kind is a CLOSED set of four in the core and a pack\n"+
					"extends it deliberately rather than passing any string (api/envelope). A row whose kind is\n"+
					"none of these is the audit surface asserting something the appliance did not do.\nrow: %s",
					i, k, rowText(row))
			}
		}
		servedBefore := countKind(before, "answer") + countKind(before, "report")
		servedAfter := countKind(after, "answer") + countKind(after, "report")
		if grew := servedAfter - servedBefore; grew != drivenOperations {
			t.Fatalf("G-REC-a1 FAILED: %d operations completed and were SERVED over the wire, and the record\n"+
				"grew by %d `answer`/`report` rows (%d -> %d).\n\n"+
				"docs/01: the record is *what the system has done* — *every question, answer, citation set,\n"+
				"computation and report* — and *the memory and the audit trail at once*. An appliance that\n"+
				"answers and records nothing has an audit trail that can never be anything but empty: with no\n"+
				"production writer, EMPTY IS THE RECORD'S FIXED POINT. Two authenticated operator surfaces are\n"+
				"permanently [], and four rounds of tamper-evidence protect a table with no rows.\n\n"+
				"Until a production path appends the served envelope, this is correctly RED (24REC-P4).",
				drivenOperations, grew, servedBefore, servedAfter)
		}
	})

	// --- a2 — the row is the envelope that was SERVED, correlated by content, never by count. --------
	t.Run("GRECa2_the_row_is_the_envelope_served", func(t *testing.T) {
		var carrying int
		for _, row := range after {
			if strings.Contains(rowText(row), discriminator) {
				carrying++
			}
		}
		if carrying != 1 {
			t.Fatalf("G-REC-a2 FAILED: %d recorded row(s) carry the claim the convoy answer SERVED, want\n"+
				"exactly 1.\n\n  %q\n\n"+
				"Two answers in this session are identical in kind, class and producer — the three fields\n"+
				"H-b44-1 enumerated — and differ only in this claim. 0 means the served envelope did not reach\n"+
				"the record (either nothing was appended, or something else was: a row minted beside the answer\n"+
				"rather than the answer itself). More than 1 means one operation left several rows.\n\n"+
				"NOTE FOR A FUTURE READER: `body` is []byte and therefore base64 on the wire; this assertion\n"+
				"decodes it (rowText). A substring test over the raw JSON alone would never match and would go\n"+
				"green the day the record was correct.\n\nrows served: %d", carrying, discriminator, len(after))
		}
	})

	// --- a3 — the record's kinds are the operations' kinds. -----------------------------------------
	t.Run("GRECa3_kinds_match_the_operations_driven", func(t *testing.T) {
		kinds := map[string]int{}
		for _, row := range after {
			var k string
			if raw, ok := row["kind"]; ok {
				_ = json.Unmarshal(raw, &k)
			}
			kinds[k]++
		}
		if kinds["answer"] < 2 || kinds["report"] < 1 {
			t.Fatalf("G-REC-a3 FAILED: the record holds %d `answer` and %d `report` rows after two answers and\n"+
				"one report were served; want at least 2 and 1.\n\n"+
				"docs/01 names BOTH: *every question, answer, citation set, computation and report*. A writer\n"+
				"wired into one verb and not the others records half of what the appliance did, and the half it\n"+
				"omits is invisible on the operator's own audit surface.\n\nkinds seen: %v", kinds["answer"], kinds["report"], kinds)
		}
	})

	// --- a4 — the SHAPE assertion is REACHED, on rows the product wrote (fix property 3). ------------
	//
	// docs/07 §3's shape is asserted by G-WIRE-d, whose empty-array escape clause skips all three of its
	// cases at HEAD — 100% vacuous and green. The distinguisher a shape gate needs is not a cleverer escape
	// clause; it is having CAUSED the rows to exist before asking about their shape. There is no skip here:
	// an empty array is a4's loudest failure, because this gate did the work first.
	t.Run("GRECa4_shape_asserted_on_rows_the_product_wrote", func(t *testing.T) {
		if len(after) == 0 {
			t.Fatalf("G-REC-a4 FAILED: /v1/transparency is EMPTY after %d served operations, so the docs/07 §3\n"+
				"shape assertion cannot be reached at all.\n\n"+
				"This is 24REC-P4 fix property 3 stated as an effect: G-WIRE-d's escape clause reads this exact\n"+
				"state as *a legitimately cold appliance* and logs a skip, which is indistinguishable from\n"+
				"*no producer exists* — and it has been the permanent state, not an edge case.", drivenOperations)
		}
		for i, row := range after {
			for _, key := range envelopeKeys {
				if _, ok := row[key]; !ok {
					t.Fatalf("G-REC-a4 FAILED: transparency row #%d is missing required key %q (docs/07 §3/§4:\n"+
						"an ordered array of envelopes). The chrome cannot render a shape it cannot parse, and an\n"+
						"audit row missing its provenance is not an audit row.\nrow: %s", i, key, rowText(row))
				}
			}
			var id string
			if err := json.Unmarshal(row["id"], &id); err != nil || strings.TrimSpace(id) == "" {
				t.Fatalf("G-REC-a4 FAILED: transparency row #%d has an empty/undecodable `id`. envelope.New\n"+
					"REFUSES an empty ID, so a row without one did not come through the record's only door.\nrow: %s",
					i, rowText(row))
			}
			var ts string
			if err := json.Unmarshal(row["time"], &ts); err != nil || strings.HasPrefix(ts, "0001-01-01") {
				t.Fatalf("G-REC-a4 FAILED: transparency row #%d carries a zero/undecodable `time` (%q). A record\n"+
					"entry is *timestamped* (docs/01); a zero time is docs/04 #14's timestamp lie on the audit\n"+
					"surface itself.\nrow: %s", i, ts, rowText(row))
			}
		}
	})

	// --- a5 — the Tier-2 attention list is drawn from a record that has something in it. -------------
	//
	// gates/worthalook proves the ranker over rows IT seeds (ok 4.345s over fixtures it supplies itself).
	// A whole built-and-gated unit that only ever runs on empty input in production is the same finding
	// wearing a different surface, and this is the one place it is observable.
	t.Run("GRECa5_worthalook_surfaces_what_the_product_did", func(t *testing.T) {
		rows := getRows(t, base, "/v1/worthalook", token)
		if len(rows) == 0 {
			t.Fatalf("G-REC-a5 FAILED: /v1/worthalook is EMPTY after %d served operations. The Tier-2 pulled\n"+
				"list (docs/01 §2.4, docs/02 L5.2) reads the record; with no production writer it is permanently\n"+
				"[] and services/agent.Rank runs only on empty input in the field.", drivenOperations)
		}
		for i, row := range rows {
			for _, key := range []string{"id", "why"} {
				var v string
				raw, ok := row[key]
				if ok {
					_ = json.Unmarshal(raw, &v)
				}
				if !ok || strings.TrimSpace(v) == "" {
					t.Fatalf("G-REC-a5 FAILED: worthalook entry #%d has an empty %q. docs/01 §2.4: each entry\n"+
						"carries WHY it surfaced — a reason-less entry is a Tier-3 alarm wearing a Tier-2 badge,\n"+
						"and an entry with no id names nothing the operator can go and read.\nentry: %s",
						i, key, rowText(row))
				}
			}
		}
	})
}

// kindOf reads a served row's `kind`. An undecodable or absent kind returns "", which a1's closed-set
// switch reds — an audit row whose kind cannot be read is not an audit row, and must never fall through
// as "some kind I am not checking".
func kindOf(row map[string]json.RawMessage) string {
	raw, ok := row["kind"]
	if !ok {
		return ""
	}
	var k string
	if err := json.Unmarshal(raw, &k); err != nil {
		return ""
	}
	return k
}

func countKind(rows []map[string]json.RawMessage, kind string) int {
	var n int
	for _, row := range rows {
		if kindOf(row) == kind {
			n++
		}
	}
	return n
}
