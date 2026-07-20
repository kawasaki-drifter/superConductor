// Package router is the origin-aware model router (docs/02-DELIVERABLES.md L1.1, docs/01 §2).
//
// One rule governs the whole package: the tier is bound to the WEIGHTS, not the name. §2.3 is the
// single most important correction v1 produced — its tier was bound to an Ollama tag, so
// `ollama cp qwen3.5:35b olmo3-instruct:32b` made the router serve a T3 foreign model while
// stamping T1 / AI2 (US) / Apache-2.0 on the provenance footer, confidently and falsely. So Serve
// hashes the bytes `open` actually yields for a name and compares against the SIGNED manifest's
// digest; a mismatch fails closed. Verify the artefact, never the name that points at it.
//
// The router is filesystem-free by construction: both the availability oracle and the name→bytes
// loader are INJECTED (New), so the swap is expressible as "open returns different bytes than the
// manifest attests" without any OS convention a test could go green over.
//
// Implemented to gates/L1.1/CONTRACT.md, which was frozen without reading this file.
package router

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"sort"
)

// Capability — the canonical vocabulary. docs/01 §2.2. A closed set.
type Capability string

const (
	Reason Capability = "reason"
	Code   Capability = "code"
	Embed  Capability = "embed"
	Rerank Capability = "rerank"
	Guard  Capability = "guard"
	ASR    Capability = "asr"
)

// Tier — the trust tier. docs/01 §2.1. Ordered by trust: T1 (open-verified) is the most trusted,
// T3 (foreign-reviewed) the least.
type Tier string

const (
	T1 Tier = "T1" // open-verified
	T2 Tier = "T2" // domestic/allied
	T3 Tier = "T3" // foreign-reviewed
)

// trust ranks a tier by descending trust: lower number = more trusted. Used only for the
// classification ceiling (higher classification admits only more-trusted tiers). An unrecognised
// tier ranks as maximally untrusted, so it never clears any ceiling above unclassified.
func (t Tier) trust() int {
	switch t {
	case T1:
		return 1
	case T2:
		return 2
	case T3:
		return 3
	default:
		return 99
	}
}

// Entry — one model in the portfolio, as recorded in the SIGNED loadout manifest.
type Entry struct {
	Name       string
	Capability Capability
	Tier       Tier
	Origin     string
	License    string
	Digest     string // sha256 of the blob. REQUIRED.
	Priority   int

	// Resident marks membership in the ALWAYS-RESIDENT tier (docs/01 §1/§2.2a — embedder,
	// reranker, guard, ASR, injection screener are always resident; the primary reasoning model
	// and the hot-swap specialist are NOT — they load on demand and have their own budget lines).
	// Only Resident entries are charged against the resident-set ceiling (CheckResidentBudget).
	Resident bool

	// ResidentBytes is the entry's attested resident memory footprint, in bytes, measured at
	// provisioning. REQUIRED (>0) for a Resident entry: a resident model that attests no footprint
	// is how "always resident" accretes silently (docs/01 §1), so it is refused — the mirror of
	// Verify's blank-digest rule. Ignored for a non-resident entry.
	ResidentBytes int64
}

// Manifest is the signed loadout: the provisioning-time list of portfolio entries. Entries is the
// construction surface; New derives an unexported, read-only roster from it.
type Manifest struct {
	Entries []Entry
}

// Verify fails on a manifest that attests nothing. docs/04 #6: v1's reverify_checksum verified an
// EMPTY manifest and so always returned true — DryRun passed, Execute did nothing, Verify said
// "verified". Verifying nothing is not verification. An entry with no name or no digest attests
// nothing either: the digest is the whole binding of tier to weights (§2.3), so a blank one is a
// hole in the signed loadout, not a verified one.
func (m Manifest) Verify() error {
	if len(m.Entries) == 0 {
		return fmt.Errorf("router: empty manifest — verifying nothing is not verification (docs/04 #6)")
	}
	for i, e := range m.Entries {
		if e.Name == "" {
			return fmt.Errorf("router: manifest entry %d has no name", i)
		}
		if e.Digest == "" {
			return fmt.Errorf("router: manifest entry %d (%q) has no digest — the tier is bound to the "+
				"weights via the digest (§2.3), so a blank digest attests nothing", i, e.Name)
		}
	}
	return nil
}

// CheckResidentBudget refuses a loadout whose ALWAYS-RESIDENT set exceeds the RAM ceiling — at
// provisioning time. It is a pure function of the manifest (callable before New/Serve), so the
// overflow is caught online and REFUSED, never discovered in the field (docs/01 §1, docs/02 L2.6;
// the refuse-not-discover shape of docs/04 #6, already the spine of Verify).
//
//   - The charge is the SUM of ResidentBytes over the Resident entries — not the largest, not the
//     first. Non-resident entries are NOT charged, whatever their ResidentBytes (they load on
//     demand against their own budget lines, docs/01 §1).
//   - A Resident entry with ResidentBytes <= 0 attests no footprint ⇒ refused, whatever the
//     ceiling: that is the hole through which "always resident" accretes silently (docs/01 §1),
//     the mirror of Verify's blank-digest rule. Checked per-entry during the walk, so it refuses
//     even when the summed set would otherwise fit.
//   - "Exceeds" is strict: charge > ceiling ⇒ error; charge == ceiling ⇒ nil (it fits). The docs
//     freeze "overflow", not the exact boundary — see gates/L2.6/CONTRACT.md Holes.
//
// ceiling is the always-resident budget in bytes — a PROVISIONING INPUT, not a constant, because
// docs/01 §1 gives a RANGE (~5–7 GB); pinning an exact ceiling here would freeze policy the docs
// leave open (cf. classCeiling).
func (m Manifest) CheckResidentBudget(ceiling int64) error {
	var charge int64
	for i, e := range m.Entries {
		if !e.Resident {
			continue
		}
		if e.ResidentBytes <= 0 {
			return fmt.Errorf("router: resident entry %d (%q) attests no footprint (ResidentBytes=%d) — "+
				"the always-resident tier must not drift silently (docs/01 §1)", i, e.Name, e.ResidentBytes)
		}
		charge += e.ResidentBytes
	}
	if charge > ceiling {
		return fmt.Errorf("router: always-resident set (%d bytes) exceeds the RAM ceiling (%d bytes) — "+
			"refusing at provisioning, not discovering the overflow in the field (docs/01 §1)", charge, ceiling)
	}
	return nil
}

// Router resolves a capability+classification to a model and verifies the artefact before serving.
// All fields are unexported: the roster is provisioning-time only and read-only in the field
// (CONTRACT "Forbidden"; docs/02 L5.4). Changing a tier requires re-provisioning, not a setter.
type Router struct {
	entries   []Entry
	available func(name string) bool
	open      func(name string) (io.ReadCloser, error)
}

// New builds a router from a signed manifest.
//
// Both injected seams fail CLOSED when absent, by refusing to construct:
//   - available == nil: v1 treated nil as "assume everything is available" and no test covered the
//     shipped default (docs/04 #13). If the router cannot ask whether a model is loadable, it refuses.
//   - open == nil: a router that cannot READ the bytes it is about to serve cannot hash them, so it
//     cannot verify them, so it refuses. The mirror of the availability rule at the artefact check.
//
// The manifest itself must Verify: New will not build a router over a loadout that attests nothing.
func New(m Manifest, available func(name string) bool, open func(name string) (io.ReadCloser, error)) (*Router, error) {
	if available == nil {
		return nil, fmt.Errorf("router: nil availability oracle — the router cannot ask if a model is " +
			"loadable, so it refuses (fail closed; docs/04 #13)")
	}
	if open == nil {
		return nil, fmt.Errorf("router: nil blob loader — the router cannot read the bytes it would serve, " +
			"so it cannot verify them, so it refuses (fail closed; §2.3)")
	}
	if err := m.Verify(); err != nil {
		return nil, err
	}
	entries := make([]Entry, len(m.Entries))
	copy(entries, m.Entries)
	return &Router{entries: entries, available: available, open: open}, nil
}

// classCeiling returns the least-trusted tier still eligible at a classification. Higher
// sensitivity admits only more-trusted origins. An UNRECOGNISED classification is treated as
// maximally sensitive (T1-only) — fail closed, never open.
//
// HOLE (REPORT-L1.1 H4): the class→tier table is specified nowhere in the docs. The gates pin only
// two points — T1 eligible for "unclassified" (G1.1a) and T3 ineligible for "top-secret" (G1.1d).
// The confidential/secret rows and the unknown-class rule below are the builder's monotone default,
// not a frozen policy; the reviewer owns the real one.
func classCeiling(class string) Tier {
	switch class {
	case "unclassified":
		return T3
	case "confidential":
		return T2
	case "secret":
		return T2
	case "top-secret":
		return T1
	default:
		return T1 // unknown classification ⇒ most restrictive
	}
}

// eligible reports whether a tier may serve at a classification: it must be at least as trusted as
// the class ceiling. This is a POLICY fact and is applied before any AVAILABILITY (performance) fact.
func eligible(t Tier, class string) bool {
	return t.trust() <= classCeiling(class).trust()
}

// resolve is the shared core of Select and Serve: capability → tier eligibility → availability, in
// THAT order. Order is load-bearing (CONTRACT): an ineligible model that happens to be warm must
// never be substituted for an eligible one that is cold. A cold eligible model means refuse, never
// downgrade. Among the survivors, higher Priority wins; Name breaks ties for determinism.
func (r *Router) resolve(c Capability, class string) (Entry, error) {
	var candidates []Entry
	for _, e := range r.entries {
		if e.Capability != c {
			continue
		}
		if !eligible(e.Tier, class) { // POLICY first
			continue
		}
		if !r.available(e.Name) { // PERFORMANCE second
			continue
		}
		candidates = append(candidates, e)
	}
	if len(candidates) == 0 {
		return Entry{}, fmt.Errorf("router: no eligible, available model for capability %q at classification %q",
			c, class)
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority > candidates[j].Priority
		}
		return candidates[i].Name < candidates[j].Name
	})
	return candidates[0], nil
}

// Select returns the model that will serve this capability at this classification, applying
// eligibility before availability. It does NOT read the blob — Serve does the artefact check.
func (r *Router) Select(ctx context.Context, c Capability, class string) (Entry, error) {
	return r.resolve(c, class)
}

// Session is the resolved, artefact-verified model ready to serve. It carries the Entry whose
// digest was confirmed against the actual bytes, so the caller stamps provenance from the model it
// truly loaded — never from a name that could point elsewhere.
type Session struct {
	Model Entry
}

// Serve resolves the model AND VERIFIES THE ARTEFACT before use: it hashes the stream open(name)
// yields and compares it to the entry's attested digest. Mismatch ⇒ REFUSE. A blob that matches its
// digest serves. This is §2.3 — the technical barrier against the `ollama cp` swap.
func (r *Router) Serve(ctx context.Context, c Capability, class string) (Session, error) {
	e, err := r.resolve(c, class)
	if err != nil {
		return Session{}, err
	}

	rc, err := r.open(e.Name)
	if err != nil {
		return Session{}, fmt.Errorf("router: cannot read blob for %q, refusing to serve unverified: %w", e.Name, err)
	}
	defer rc.Close()

	h := sha256.New()
	if _, err := io.Copy(h, rc); err != nil {
		return Session{}, fmt.Errorf("router: reading blob for %q failed, refusing to serve unverified: %w", e.Name, err)
	}
	got := hex.EncodeToString(h.Sum(nil))

	if got != e.Digest {
		return Session{}, fmt.Errorf("router: blob for %q hashes to %s but the signed manifest attests %s — "+
			"the artefact is not what the tier is bound to; refusing to serve (§2.3)", e.Name, got, e.Digest)
	}
	return Session{Model: e}, nil
}

// MayUseTool enforces T3's absolute tool-reach boundary. docs/01 §6: a T3 model NEVER touches a
// non-sandboxed tool — no per-case exceptions, no trusted-tool list, no flag. A side-effecting call
// does its damage at call time, so screening output after the fact is too late. A task that needs a
// non-sandboxed tool routes to T2 instead; the portfolio exists so capability and trust decouple.
func (r *Router) MayUseTool(e Entry, toolSandboxed bool) bool {
	if e.Tier == T3 && !toolSandboxed {
		return false
	}
	return true
}
