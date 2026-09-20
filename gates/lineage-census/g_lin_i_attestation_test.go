//go:build gate

// G-LIN-i (CONTRACT.md §9) — the census can catch an excluded NAME; it cannot see an excluded-taught
// model wearing a clean one (`24LINEAGE-P1`/`24LINEAGE-P5` item 5). D-10 (ops/conductor/DECISIONS-LOG.md,
// delegated 2026-09-20) rules the fix: a lane-writable attestation manifest, one `ATTESTED: <name>` marker
// line per rostered model, and a new census arm reporting any clean JSON binding with no matching marker
// as un-attested — a visible class, never folded into `violations`.
//
// Authored gate-first (D-9's bind): verified RED against the live scripts/lineage.sh before this file was
// written — no `ATTESTED:`-reading code and no ops/conductor/MBOM-ATTESTATION.md exist in the tree today.
// No mutant here; owed once the builder's fix lands and this gate goes green (CONTRACT §9, same sequence
// as G-CIT-l).
//
// ONE top-level test, deliberately (24TRIP-P6/P7's own count discipline, `gates/D0/g10_tripwire_
// membership_test.go`'s `lineage-census-reach` line, `--want 18`): this unit is enrolled in `just
// tripwire`'s membership sweep, which counts PASSING top-level `TestGLin_` tests and requires an EXACT
// match to the declared count. Landing several new top-level functions where even one passes today
// (vacuously — no UNATTESTED- mechanism exists yet to violate) would silently bump the observed count
// before the declared one is bumped, breaking `just tripwire` for every lane's commits (measured: it
// did, before this was collapsed). A single top-level test whose subtests include at least one genuine
// RED reports `fail` as a whole and contributes NOTHING to the count — the same shape `TestGLin_e_
// FloorsAndBadRoot` already uses. The declared count moves to 19 only when this gate is accepted
// (CONTRACT §9's change log), together with the fix and the mutant, per D-9.
package lineagecensus

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var unattestedSummaryRe = regexp.MustCompile(`(?m)^LINEAGE: un-attested=(\d+)$`)

// hasUnattested reports an `UNATTESTED-JSON <rel>:<name>` line naming rel.
func hasUnattested(out, rel string) bool {
	return regexp.MustCompile(`(?m)^UNATTESTED-JSON ` + regexp.QuoteMeta(rel) + `:`).MatchString(out)
}

func parseUnattested(t *testing.T, out string) int {
	t.Helper()
	m := unattestedSummaryRe.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no `LINEAGE: un-attested=<n>` summary line in:\n%s", out)
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func manifest(t *testing.T, root string, lines ...string) {
	t.Helper()
	body := "# MBOM-ATTESTATION — feeds a future signed MBOM; is NOT the sign-off.\n\n"
	for _, l := range lines {
		body += "ATTESTED: " + l + "\n"
	}
	write(t, root, "ops/conductor/MBOM-ATTESTATION.md", body)
}

// manifestRaw writes the manifest's exact literal body -- unlike manifest(), it does not prepend
// "ATTESTED: " to each line, so a caller can construct a marker wrapped in surrounding syntax (a table
// cell, a bullet, backticks) to prove CONTRACT §9's strict `^ATTESTED:` anchoring is enforced, not accidental.
func manifestRaw(t *testing.T, root, body string) {
	t.Helper()
	write(t, root, "ops/conductor/MBOM-ATTESTATION.md", body)
}

func TestGLin_i_Attestation(t *testing.T) {
	// G-LIN-i.1 — a clean binding with NO manifest anywhere is un-attested: the honest default, exit 0
	// (not a lineage violation), not CANNOT ANSWER (absence of a ledger is a fact, not an unreadable file).
	t.Run("no_manifest_is_unattested", func(t *testing.T) {
		root := newBase(t)
		baseClean(t, root)
		r := probe(t, root, "provisioning/loadout2.json", "{\n  \"ollama_tag\": \"gpt-oss:20b\"\n}\n")
		if r.code != 0 {
			t.Fatalf("want exit 0 (un-attested is not a violation), got %d:\n%s", r.code, r.out)
		}
		if !hasUnattested(r.out, "provisioning/loadout2.json") {
			t.Errorf("NOT REPORTED: a clean binding with no manifest at all must print `UNATTESTED-JSON provisioning/loadout2.json:…`, got:\n%s", r.out)
		}
		if n := parseUnattested(t, r.out); n < 1 {
			t.Errorf("`un-attested=%d`, want >=1 (this probe's own binding, plus newBase's own olmo3:7b)", n)
		}
	})

	// G-LIN-i.2 — an ATTESTED: line silences exactly the name it names, nothing else: no prefix credit,
	// no credit for a sibling tag, and the summary line prints even at zero (evidence-zone precedent).
	t.Run("manifest_attests_exact_name_only", func(t *testing.T) {
		t.Run("exact_match_is_silent", func(t *testing.T) {
			root := newBase(t)
			manifest(t, root, "gpt-oss:20b — origin: US (OpenAI, Apache-2.0) — teacher: none — sighted: model card — by: operator — date: 2026-09-20")
			r := probe(t, root, "provisioning/loadout2.json", "{\n  \"ollama_tag\": \"gpt-oss:20b\"\n}\n")
			if r.code != 0 {
				t.Fatalf("want exit 0, got %d:\n%s", r.code, r.out)
			}
			if hasUnattested(r.out, "provisioning/loadout2.json") {
				t.Errorf("FALSE POSITIVE: `gpt-oss:20b` has a matching ATTESTED: line and must not be reported:\n%s", r.out)
			}
		})
		t.Run("no_prefix_credit", func(t *testing.T) {
			root := newBase(t)
			manifest(t, root, "gpt-oss:20b — origin: US (OpenAI, Apache-2.0) — teacher: none — sighted: model card — by: operator — date: 2026-09-20")
			// A different tag under the same family name must NOT be silenced by the sibling's attestation.
			r := probe(t, root, "provisioning/loadout2.json", "{\n  \"ollama_tag\": \"gpt-oss:120b\"\n}\n")
			if r.code != 0 {
				t.Fatalf("want exit 0, got %d:\n%s", r.code, r.out)
			}
			if !hasUnattested(r.out, "provisioning/loadout2.json") {
				t.Errorf("PREFIX CREDIT: `gpt-oss:20b`'s attestation must not silence the different tag `gpt-oss:120b`:\n%s", r.out)
			}
		})
		// A LONGER attested line whose text happens to contain a SHORTER binding's name as a literal
		// substring is the direction a `grep -Fxq` -> `grep -Fq` regression actually breaks (the lookup
		// searches for the binding's name WITHIN each attested line, so a longer haystack line can wrongly
		// "contain" a shorter needle even though the whole-line names differ). The sibling-tag case above
		// tests the opposite, unreachable direction (a shorter attested line can never contain a longer
		// binding's name as a substring) and stays green under that mutation either way -- this case is the
		// one that must go red.
		t.Run("longer_attested_line_does_not_credit_a_shorter_binding_it_contains", func(t *testing.T) {
			root := newBase(t)
			manifest(t, root, "gpt-oss:20b-preview — origin: US (OpenAI, Apache-2.0) — teacher: none — sighted: model card — by: operator — date: 2026-09-20")
			r := probe(t, root, "provisioning/loadout2.json", "{\n  \"ollama_tag\": \"gpt-oss:20b\"\n}\n")
			if r.code != 0 {
				t.Fatalf("want exit 0, got %d:\n%s", r.code, r.out)
			}
			if !hasUnattested(r.out, "provisioning/loadout2.json") {
				t.Errorf("PREFIX CREDIT: the longer attested line `gpt-oss:20b-preview` must not silence the shorter binding `gpt-oss:20b` it happens to contain as a substring:\n%s", r.out)
			}
		})
		t.Run("count_prints_at_zero", func(t *testing.T) {
			root := newBase(t) // newBase's own binding is olmo3:7b
			manifest(t, root, "olmo3:7b — origin: sighted per docs/00 §6 — by: operator — date: 2026-09-20")
			r := census(t, root, nil)
			if r.code != 0 {
				t.Fatalf("want exit 0, got %d:\n%s", r.code, r.out)
			}
			if n := parseUnattested(t, r.out); n != 0 {
				t.Errorf("want `un-attested=0` once the base's own binding is attested, got %d:\n%s", n, r.out)
			}
		})
	})

	// G-LIN-i.3 — an excluded-family binding is caught by DENY already; it must not ALSO be reported
	// un-attested (the two classes are disjoint — attestation is only evaluated over what DENY let through).
	t.Run("excluded_binding_not_double_counted", func(t *testing.T) {
		root := newBase(t)
		baseClean(t, root)
		r := probe(t, root, "provisioning/hostile.json", "{\n  \"ollama_tag\": \"qwen3:14b\"\n}\n")
		wantCaught(t, r, "provisioning/hostile.json")
		if hasUnattested(r.out, "provisioning/hostile.json") {
			t.Errorf("DOUBLE-COUNTED: an excluded binding is already a BOUND-JSON violation and must not also print UNATTESTED-JSON:\n%s", r.out)
		}
	})

	// G-LIN-i.3b (`24LINEAGE-P6`, prover pass 182) — the marker must be the first token on its own line;
	// wrapping it in any surrounding markdown syntax is NOT recognized, same as no marker at all. CONTRACT
	// §9 used to promise the opposite ("regardless of ... surrounding markdown table syntax"), which the
	// shipped `grep -Ei '^ATTESTED:[[:space:]]'` never implemented -- no fixture in this unit's history
	// exercised a wrapped marker (manifest()/manifestRaw() before this only ever emit the bare form), and
	// the two already-committed real MBOM-ATTESTATION.md rows were themselves written backtick-wrapped and
	// silently stopped attesting anything until the builder caught it as a side effect of an unrelated fix.
	// The CONTRACT text is now corrected to match the code; these cases prove the strict reading is
	// enforced, not merely undocumented.
	t.Run("wrapped_marker_is_not_recognized", func(t *testing.T) {
		const body = "# MBOM-ATTESTATION — feeds a future signed MBOM; is NOT the sign-off.\n\n"
		cases := []struct {
			name string
			line string
		}{
			{"backtick_wrapped", "`ATTESTED: gpt-oss:20b` — origin: US (OpenAI, Apache-2.0)"},
			{"table_cell", "| ATTESTED: gpt-oss:20b | origin: US (OpenAI, Apache-2.0) |"},
			{"bullet", "- ATTESTED: gpt-oss:20b — origin: US (OpenAI, Apache-2.0)"},
			{"blockquote", "> ATTESTED: gpt-oss:20b — origin: US (OpenAI, Apache-2.0)"},
			{"leading_whitespace", "  ATTESTED: gpt-oss:20b — origin: US (OpenAI, Apache-2.0)"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				root := newBase(t)
				manifestRaw(t, root, body+c.line+"\n")
				r := probe(t, root, "provisioning/loadout2.json", "{\n  \"ollama_tag\": \"gpt-oss:20b\"\n}\n")
				if r.code != 0 {
					t.Fatalf("want exit 0, got %d:\n%s", r.code, r.out)
				}
				if !hasUnattested(r.out, "provisioning/loadout2.json") {
					t.Errorf("SILENTLY ACCEPTED WRAPPING: a manifest row of %q must not attest `gpt-oss:20b` -- the marker must be the first token on its own line:\n%s", c.line, r.out)
				}
			})
		}
	})

	// G-LIN-i.4 — the manifest exists but cannot be read: CANNOT ANSWER, never a silent `un-attested=0`.
	// A permissions bug that made the ledger unreadable must not report as if every binding were attested.
	t.Run("unreadable_manifest_cannot_answer", func(t *testing.T) {
		root := newBase(t)
		baseClean(t, root)
		manifest(t, root, "olmo3:7b — sighted — by: operator — date: 2026-09-20")
		denyRead(t, filepath.Join(root, "ops", "conductor", "MBOM-ATTESTATION.md"), false)
		r := census(t, root, nil)
		wantCannotAnswer(t, r, "an unreadable ops/conductor/MBOM-ATTESTATION.md")
		// The dedicated manifest-readability check (CONTRACT §9) must be what actually fires -- not the
		// generic downstream `grep` rc>1 guard, which would ALSO produce CANNOT ANSWER for this same
		// unreadable file (grep itself fails to open it) and would mask the dedicated check's removal.
		// Message text is the only observable difference between the two routes; asserting on it is what
		// makes this a test of the dedicated check rather than of the backstop behind it.
		if !strings.Contains(r.out, "exists but is not readable") {
			t.Errorf("CANNOT ANSWER fired by the generic grep-failure backstop, not the dedicated manifest-readability check (CONTRACT §9's own message is missing):\n%s", r.out)
		}
	})
}
