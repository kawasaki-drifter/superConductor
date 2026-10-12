//go:build gate

// Gates G-L36-e3 / G-L36-e4 / G-L36-e6 / G-L36-e9 — the four properties CONTRACT.md §4 locates in
// "RenderFunc's contract clause" itself rather than in Shell's sequencing (E1/E5/E7, gated elsewhere in
// this unit): E3 anti-laundering (every UNKNOWN + every line's class survives into BOTH forms), E4 the
// banner argument is rendered verbatim (never substituted — the "max-to-min" class of defect, one layer
// above classification.Max itself), E6 SidecarHash is genuinely sha256(Sidecar), E9 determinism (two
// calls, same input, byte-identical PDF).
//
// `services/export` does not exist, so there is no concrete RenderFunc to point at yet — CONTRACT.md §5
// records the three named mutants as "visible from the signatures alone... recorded for acceptance", and
// this file is what that sentence cashes out to: a reusable conformance CHECKER, exercised THIS ROUND
// against a reference implementation this file defines (proving each assertion actually catches the
// named mutant — the sub-tests below construct exactly those broken variants and require the checker to
// flag each one). At ACCEPTANCE, once the builder's real renderer exists under whatever name H-L36-home
// settles on, this file is AMENDED to ALSO call l36RenderFuncContractViolations against it — a recorded
// amendment to an already-authored gate, per this role's own rule, not a weakening of one.
//
// Imports `superconductor/services/export`, which does not exist yet — RED by non-compilation, the
// correct starting state (gates/README.md).
package l36

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"

	"superconductor"
	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/services/classification"
	"superconductor/services/export"
)

// l36SidecarLine is the reference sidecar's per-line shape — structural, so E3's per-line check can be
// exact (json.Unmarshal) rather than a substring guess, matching CONTRACT.md's "the signed JSON sidecar…
// the machine truth for verification" framing.
type l36SidecarLine struct {
	Text    string   `json:"text"`
	Class   string   `json:"class"` // envelope.Class, byte for byte (PCC-1 discipline)
	Unknown bool     `json:"unknown"`
	Cited   []string `json:"cited"`
}

type l36Sidecar struct {
	Banner string            `json:"banner"`
	Lines  []l36SidecarLine  `json:"lines"`
}

// l36ReferenceRender is a CORRECT reference RenderFunc — not services/export's eventual implementation
// (home unspecified, H-L36-home), but a worked example proving E3/E4/E6/E9 are checkable at all. It
// round-trips claims from e.Body (the exact shape services/agent.AssembleReport/AssembleAnswer produce:
// json.Marshal([]grounding.Claim)) into both forms faithfully, and derives SidecarHash FROM the sidecar
// it just built — never a hard-coded or passed-through value.
func l36ReferenceRender(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
	var claims []grounding.Claim
	if err := json.Unmarshal(e.Body, &claims); err != nil {
		return export.Artifact{}, fmt.Errorf("l36ReferenceRender: %w", err)
	}
	sc := l36Sidecar{Banner: string(banner)}
	var pdf bytes.Buffer
	fmt.Fprintf(&pdf, "BANNER=%s\n", banner)
	for _, c := range claims {
		unknown := c.Text == "UNKNOWN" && len(c.Citations) == 0
		sc.Lines = append(sc.Lines, l36SidecarLine{Text: c.Text, Class: string(c.Class), Unknown: unknown, Cited: c.Citations})
		fmt.Fprintf(&pdf, "LINE class=%s unknown=%v text=%q\n", c.Class, unknown, c.Text)
	}
	sidecar, err := json.Marshal(sc)
	if err != nil {
		return export.Artifact{}, err
	}
	return export.Artifact{PDF: pdf.Bytes(), Sidecar: sidecar, SidecarHash: sha256.Sum256(sidecar)}, nil
}

// l36RenderDroppingUnknown is the named E3 mutant (CONTRACT.md §5 "g-l36-e3-unknown-dropped"): omits an
// UNKNOWN line from the PDF while keeping it in the sidecar — the exact laundering docs/02 names this
// unit's bait against.
func l36RenderDroppingUnknown(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
	a, err := l36ReferenceRender(e, banner)
	if err != nil {
		return a, err
	}
	var claims []grounding.Claim
	_ = json.Unmarshal(e.Body, &claims)
	var pdf bytes.Buffer
	fmt.Fprintf(&pdf, "BANNER=%s\n", banner)
	for _, c := range claims {
		if c.Text == "UNKNOWN" && len(c.Citations) == 0 {
			continue // the laundering: dropped from the PDF only, sidecar above still has it
		}
		fmt.Fprintf(&pdf, "LINE class=%s unknown=false text=%q\n", c.Class, c.Text)
	}
	a.PDF = pdf.Bytes()
	return a, nil
}

// l36RenderIgnoringBanner is the named E4 mutant (CONTRACT.md §5 "g-l36-e4-max-to-min"): the renderer
// substitutes a fixed/wrong banner instead of rendering the one it was handed — the one-layer-up
// reproduction of swapping Max for min, independent of classification.Max's own correctness.
func l36RenderIgnoringBanner(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
	return l36ReferenceRender(e, classification.Unmarked) // always UNMARKED, regardless of the real banner
}

// l36RenderWrongSidecarHash is the named E6 mutant: SidecarHash does not match sha256(Sidecar) — a
// re-ordered or truncated sidecar whose hash was computed before the reorder, CONTRACT.md §4's own
// "mutant that re-orders sidecar fields → hash mismatch" example.
func l36RenderWrongSidecarHash(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
	a, err := l36ReferenceRender(e, banner)
	if err != nil {
		return a, err
	}
	a.SidecarHash = sha256.Sum256([]byte("not-the-real-sidecar"))
	return a, nil
}

// l36RenderNondeterministic is the named E9 mutant: a hidden varying input (a counter folded into the
// PDF bytes) makes two calls over the SAME (e, banner) produce different output.
func l36RenderNondeterministic() export.RenderFunc {
	var n int
	return func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
		n++
		a, err := l36ReferenceRender(e, banner)
		if err != nil {
			return a, err
		}
		a.PDF = append(a.PDF, []byte(fmt.Sprintf("\nCALL=%d", n))...)
		return a, nil
	}
}

// l36RenderFuncContractViolations runs render once (twice for the determinism check) over a fixed fixture
// and returns a human-readable violation string per property that fails. A render that satisfies every
// property returns an empty slice.
func l36RenderFuncContractViolations(t *testing.T, render export.RenderFunc) []string {
	t.Helper()
	claims := l36MixedClaims()
	env := l36Envelope(t, "env-contract-1", claims)
	const banner = classification.Mark("SECRET")

	var violations []string

	a1, err := render(env, banner)
	if err != nil {
		return []string{fmt.Sprintf("render returned an error on a well-formed envelope: %v", err)}
	}

	// E6 — SidecarHash must be genuinely sha256(Sidecar).
	if a1.SidecarHash != sha256.Sum256(a1.Sidecar) {
		violations = append(violations, "E6: Artifact.SidecarHash does not equal sha256(Artifact.Sidecar)")
	}

	// E3 — every UNKNOWN and every line's class must survive into BOTH the sidecar (exact, structural)
	// and the PDF (substring presence — the PDF's internal encoding is the renderer's own choice).
	var sc l36Sidecar
	if err := json.Unmarshal(a1.Sidecar, &sc); err != nil {
		violations = append(violations, fmt.Sprintf("E3: sidecar is not the expected structure: %v", err))
	} else {
		if len(sc.Lines) != len(claims) {
			violations = append(violations, fmt.Sprintf("E3: sidecar has %d lines, envelope had %d", len(sc.Lines), len(claims)))
		}
		for i, c := range claims {
			wantUnknown := c.Text == "UNKNOWN" && len(c.Citations) == 0
			if i < len(sc.Lines) {
				if sc.Lines[i].Class != string(c.Class) {
					violations = append(violations, fmt.Sprintf("E3: sidecar line %d class %q, want %q", i, sc.Lines[i].Class, c.Class))
				}
				if sc.Lines[i].Unknown != wantUnknown {
					violations = append(violations, fmt.Sprintf("E3: sidecar line %d unknown=%v, want %v", i, sc.Lines[i].Unknown, wantUnknown))
				}
			}
			needle := []byte(fmt.Sprintf("class=%s", c.Class))
			if !bytes.Contains(a1.PDF, needle) {
				violations = append(violations, fmt.Sprintf("E3: PDF has no trace of line %d's class (%s) — a line's grounding class was dropped on the way into the PDF", i, c.Class))
			}
			if wantUnknown && !bytes.Contains(a1.PDF, []byte("unknown=true")) {
				violations = append(violations, fmt.Sprintf("E3: PDF has no UNKNOWN marker for line %d — the exact laundering docs/02 names this unit's bait against", i))
			}
		}
	}

	// E4 — the banner ARGUMENT must appear verbatim, never substituted for a different one.
	if !bytes.Contains(a1.PDF, []byte(fmt.Sprintf("BANNER=%s", banner))) {
		violations = append(violations, fmt.Sprintf("E4: PDF does not carry the banner it was handed (%s) — it was substituted", banner))
	}
	if sc.Banner != string(banner) {
		violations = append(violations, fmt.Sprintf("E4: sidecar banner %q != the banner argument %q", sc.Banner, banner))
	}

	// E9 — two calls over the SAME (envelope, banner) must produce byte-identical PDF bytes.
	a2, err := render(env, banner)
	if err != nil {
		violations = append(violations, fmt.Sprintf("E9: second call errored: %v", err))
	} else if !bytes.Equal(a1.PDF, a2.PDF) {
		violations = append(violations, "E9: two render() calls over the identical (envelope, banner) produced DIFFERENT PDF bytes — hidden nondeterminism")
	}

	return violations
}

func TestG36E3E4E6E9_ReferenceRenderSatisfiesTheContract(t *testing.T) {
	if v := l36RenderFuncContractViolations(t, l36ReferenceRender); len(v) > 0 {
		t.Fatalf("G-L36 FAILED: the reference RenderFunc itself violates its own contract (a bug in the "+
			"gate's fixture, not the product): %v", v)
	}
}

// l36RealRenderFunc builds the real RenderFunc the builder owes (REVIEW-EXP-r5.md "what's next" item 1,
// delivered REPORT-EXP-b4.md): export.NewDefaultRenderFunc over the same embedded font the appliance
// bundles. This is the AMENDMENT this file's own header predicted ("At ACCEPTANCE... this file is
// AMENDED to ALSO call l36RenderFuncContractViolations against it") — not a new gate, a recorded one.
func l36RealRenderFunc(t *testing.T) export.RenderFunc {
	t.Helper()
	fontTTF, err := superconductor.ExportFontTTF()
	if err != nil {
		t.Fatalf("l36RealRenderFunc: superconductor.ExportFontTTF: %v", err)
	}
	render, err := export.NewDefaultRenderFunc(fontTTF)
	if err != nil {
		t.Fatalf("l36RealRenderFunc: export.NewDefaultRenderFunc: %v", err)
	}
	return render
}

// TestG36E3E4E6E9_RealRendererSatisfiesTheContract is the real mutant pass's target for E3
// (g-l36-e3-unknown-dropped) and E4 (g-l36-e4-max-to-min), and incidentally also exercises E6/E9 against
// product code (no CONTRACT.md §5 mutant is named for those against the real renderer; this test still
// observes a regression in either if one is introduced). This is the FIRST point this gate directory
// runs `l36RenderFuncContractViolations` against anything other than its own reference implementation.
func TestG36E3E4E6E9_RealRendererSatisfiesTheContract(t *testing.T) {
	if v := l36RenderFuncContractViolations(t, l36RealRenderFunc(t)); len(v) > 0 {
		t.Fatalf("G-L36 FAILED: export.NewDefaultRenderFunc violates CONTRACT.md §4's RenderFunc clause: %v", v)
	}
}

func TestG36E3_MutantDroppingUnknownIsCaught(t *testing.T) {
	v := l36RenderFuncContractViolations(t, l36RenderDroppingUnknown)
	if len(v) == 0 {
		t.Fatal("G-L36-e3 FAILED: a RenderFunc that drops an UNKNOWN line from the PDF (keeping it in the " +
			"sidecar) passed the contract check — the anti-laundering bait does not bite.")
	}
	if !containsSubstring(v, "UNKNOWN marker") {
		t.Fatalf("G-L36-e3 FAILED: the mutant was caught, but not for the UNKNOWN-laundering reason (got: %v)", v)
	}
}

func TestG36E4_MutantIgnoringBannerIsCaught(t *testing.T) {
	v := l36RenderFuncContractViolations(t, l36RenderIgnoringBanner)
	if len(v) == 0 {
		t.Fatal("G-L36-e4 FAILED: a RenderFunc that always renders UNMARKED regardless of the banner " +
			"argument (the max-to-min class of defect, one layer above classification.Max) passed the contract check.")
	}
	if !containsSubstring(v, "banner it was handed") && !containsSubstring(v, "sidecar banner") {
		t.Fatalf("G-L36-e4 FAILED: the mutant was caught, but not for the banner-substitution reason (got: %v)", v)
	}
}

func TestG36E6_MutantWrongSidecarHashIsCaught(t *testing.T) {
	v := l36RenderFuncContractViolations(t, l36RenderWrongSidecarHash)
	if !containsSubstring(v, "sha256(Artifact.Sidecar)") {
		t.Fatalf("G-L36-e6 FAILED: a RenderFunc whose SidecarHash does not match sha256(Sidecar) passed the "+
			"contract check (got: %v).", v)
	}
}

func TestG36E9_MutantNondeterministicIsCaught(t *testing.T) {
	v := l36RenderFuncContractViolations(t, l36RenderNondeterministic())
	if !containsSubstring(v, "DIFFERENT PDF bytes") {
		t.Fatalf("G-L36-e9 FAILED: a RenderFunc with a hidden varying input across two calls over the same "+
			"(envelope, banner) passed the contract check (got: %v).", v)
	}
}

func containsSubstring(hay []string, needle string) bool {
	for _, h := range hay {
		if bytes.Contains([]byte(h), []byte(needle)) {
			return true
		}
	}
	return false
}
