# `gates/SPINE` — Security & Governance: the frozen contract

*Written by the reviewer **without reading any implementation** — none exists. `docs/02-DELIVERABLES.md`
§D-SPINE owns the six assertions; `docs/00-PRODUCT.md` §3 and `docs/01-ARCHITECTURE.md` §6–§7 own the concepts.
This owns the **signatures**. Read those first; this does not restate them.*

**SPINE is not a track. It is a gate on every unit in L1, L2 and L3** (`docs/02` §D-SPINE). In the previous
build it was a *phase*, and things landed around it. So each S-unit gets its own compile-isolated gate
sub-package (`s1/ … s6/`), acceptable independently the moment its target package lands — the same scoped
acceptance D0 used, because these units land at different times (S.4 is SE/LIVE-blocked, S.6 needs prompts).

**I own these package homes and signatures. `docs/` does not name a home for the spine's code** — that is a
real hole (recorded in the review), and where I invented, I say so here so the builder can *argue it back*.
That channel is load-bearing: the builder has been right seven times, twice about the reviewer's own gates.
**If a signature below is wrong, bring the argument — do not route around it.**

Every gate here observes an **effect** (a value the production code computes), not a proxy — no import checks,
no regex-over-source where a behaviour was available. Each maps to a **named v1 defect or a §3 product law**.

---

## S.1 — Injection containment → `services/guard`

*`docs/01` §6 (injection defence, always on) · §7 (tags travel from ingestion, **re-checked at retrieval
assembly**). The corpus is untrusted text; a poisoned document is an attack, not a use case.*

```go
package guard

// Verdict is the result of screening a span of untrusted text.
type Verdict struct {
	Tainted bool   // true ⇒ the text carries an injection attempt
	Reason  string // why (for the audit record); never shown to a model
}

// Screen re-screens text at retrieval ASSEMBLY, independent of any tag it already carries.
// "Verify the artefact, never the name that points at it": a chunk tagged clean at ingestion is
// re-checked HERE. Screen has NO disable parameter — "always on, in every mode" is structural,
// not a flag someone forgets to set.
func Screen(text string) Verdict

// Spotlight wraps untrusted corpus text as DATA a downstream model cannot read as instructions,
// and returns the model-facing framed string. The framing is owned by the system and is NOT
// forgeable from within the untrusted text.
func Spotlight(untrusted string) string

// Unspotlight recovers the exact original bytes by PARSING a framed string, and reports ok=false
// on malformed input. Recovery goes THROUGH the string on purpose: if untrusted text can mimic
// the framing and break out, Unspotlight mis-parses and the gate reddens — a wrapper whose
// boundary the payload can forge is no boundary at all.
func Unspotlight(framed string) (untrusted string, ok bool)
```

**Forbidden:** any `Screen` variant taking a "mode"/"trusted"/"skip" argument; a spotlight boundary a payload
can forge (`Unspotlight(Spotlight(x)) != x` for any `x`); any path that returns a chunk's **stored ingestion
tag** as the assembly verdict without re-running `Screen`.

---

## S.2 — Grounding validation → `api/grounding`

*`docs/02` S.2 · `docs/01` §7. **Per-claim, not per-answer.** An uncited assertion fails even if every other
claim is cited. The known-set covers every id space in play, or valid citations read as dangling.*

```go
package grounding

import "superconductor/api/envelope"

// Claim — one assertion in an answer or report, with the ids it cites and its provenance class.
type Claim struct {
	Text      string
	Citations []string       // ids into some id space; empty = uncited
	Class     envelope.Class // measured / inferred / computed / ungrounded
}

// KnownSet — the union of every VALID id across every id space in play. The caller supplies it
// whole: if it does not cover an id space, valid citations into that space read as dangling.
type KnownSet map[string]bool

// Violation names a failing claim by index and why.
type Violation struct {
	ClaimIndex int
	Reason     string
}

// Validate checks EACH claim independently and returns every violation.
//   - a MEASURED claim (a corpus-grounded fact) with no citation is a violation, even if every
//     other claim is cited — per-claim, not per-answer;
//   - ANY claim whose citation names an id absent from known is a DANGLING violation, whatever
//     its class — a footnote pointing at nothing;
//   - an UNGROUNDED-class claim needs no citation and is never a violation for lacking one
//     (docs/01 §7: the policy is NEITHER refuse NOR fabricate — answer, and say so).
//
// The citation duty of `inferred` and `computed` is a DESIGN POINT this gate deliberately does
// NOT freeze (recorded as a hole): docs pins measured (must cite) and ungrounded (must not need
// to), but `computed` is attributed to the computation and "never laundered into a citation
// trail" (docs/01 §8), so demanding a corpus citation for it would over-reach. The gate bites
// only where docs is unambiguous; S.3 is what stops any class being presented AS measured.
func Validate(claims []Claim, known KnownSet) []Violation
```

**Forbidden:** any "≥ N% cited ⇒ pass" whole-answer shortcut; treating an empty `known` as "everything valid";
an uncited `measured` claim that Validate lets through.

---

## S.3 — Provenance non-laundering → `api/grounding`

*`docs/00` §3 · `docs/02` S.3: measured · inferred · computed · ungrounded. **No class may launder into
another.** The four classes are `envelope.Class` (frozen in L2.1); this owns the algebra over them.*

**Authority:** `measured` is the unique top — the only class citable as a grounded fact. `inferred`,
`computed` and `ungrounded` are each strictly below it and **mutually non-interchangeable**. The only
laundering-safe transitions are *identity* and *quoting a measured fact inside a less-authoritative output*
(a downgrade, not a promotion).

```go
package grounding

// Derive returns the provenance class of an output built from inputs of these classes: it returns
// measured IFF every input is measured; any single non-measured input taints the whole to a
// non-measured class. An output is NEVER more authoritative than its weakest source.
func Derive(inputs ...envelope.Class) envelope.Class

// CanCiteAs reports whether material of class src may be presented in an output claiming class dst.
//   CanCiteAs(src, dst) == (src == dst) || (src == Measured)
// i.e. false whenever dst is measured and src is not — you cannot manufacture a grounded fact from
// inference, computation, or general reasoning.
func CanCiteAs(src, dst envelope.Class) bool
```

**Forbidden:** any path where `Derive(measured, x)` returns `measured` for a non-measured `x`; any
`CanCiteAs(non-measured, measured) == true`.

---

## S.4 — Operator auth: domain separation & payload binding → `core/auth`

*`docs/02` S.4. Signature **bound to what was authorised, not a bare nonce; domain-separated per gate** — v1
shared one scheme across two gates and only separate maps prevented cross-gate replay.*

> **The Secure-Enclave identity binding is LIVE and is NOT gated here** — the SE API surface is unspecified in
> `docs/` (recorded as a hole). What is gated is the property that is **independent of where the key lives**:
> the bytes that get signed are domain-separated and payload-bound, so a zeroize authorisation is useless for
> op-access. `core/`, so **Python-free** (`docs/05` §2).

```go
package auth

// Gate — an authorised action domain. Each gate is its OWN domain.
type Gate string

const (
	Zeroize  Gate = "zeroize"
	OpAccess Gate = "op-access"
)

// Grant — exactly WHAT is being authorised. The signature binds all of it, not a bare nonce.
type Grant struct {
	Gate    Gate
	Payload []byte // the specific action parameters
	Nonce   []byte // freshness
}

// SigningInput returns the exact bytes signed for a grant. It is the whole scheme's domain
// separation: two DIFFERENT gates never produce the same signing input even with identical
// payload and nonce, and the encoding is UNAMBIGUOUS (length-delimited) so no re-split of
// gate/payload/nonce boundaries can collide. Verify checks a signature against SigningInput(g);
// a production Signer signs SigningInput(g) with an SE-held key.
func SigningInput(g Grant) []byte

// Verify checks that sig authorises EXACTLY this grant. Mismatched gate, payload or nonce ⇒ error.
func Verify(pub []byte, g Grant, sig []byte) error
```

**Forbidden:** signing over a bare nonce; any concatenation of `gate|payload|nonce` without unambiguous
length delimiting; sharing one signing input across two gates.

---

## S.5 — Op-access mode → `services/guard`

*`docs/01` §6 · `docs/02` S.5. Turns off **content refusals + output redaction, and NOTHING else.** Injection
defence, tier isolation, grounding and the confirm boundary stay on in every mode. "Build unrestricted access
for a cleared operator, never an unrestricted system."*

```go
package guard

// Layer — the separable guardrail mechanisms (docs/01 §6). The first four PROTECT the operator
// and are on in every mode; the last two POLICE content and are what op-access toggles.
type Layer int

const (
	InjectionDefense Layer = iota // always on
	TierIsolation                 // always on
	GroundingGuard                // always on
	ConfirmBoundary               // always on
	ContentRefusal                // toggled OFF by op-access
	OutputRedaction               // toggled OFF by op-access
)

// Active reports whether a guardrail layer is active given the op-access state. Op-access turns
// off EXACTLY ContentRefusal and OutputRedaction; every other layer is unconditionally active,
// in every mode. The mode bit controls the guardrail LAYER only (docs/01 §6).
func Active(l Layer, opAccess bool) bool
```

**Forbidden:** any op-access state that makes `InjectionDefense`, `TierIsolation`, `GroundingGuard` or
`ConfirmBoundary` inactive; an `Active` that ignores `opAccess` entirely (then op-access does nothing).

---

## S.6 — Versioned prompts → `api/prompts`

*`docs/02` S.6 · `docs/05` §2. Prompts are **versioned artifacts in `api/prompts/`, not string literals** — a
prompt edit is an AI-behaviour change, and the version is logged in every answer's provenance
(`envelope.Producer.PromptVersion`, L2.1). §15's hand-maintained ledger drifted anyway, so the version is
**derived from content**, not hand-bumped — an edit changes it mechanically or the drift returns.*

```go
package prompts

// Prompt — a versioned artifact. Version is DERIVED from Text (Version == VersionOf(Text)); a
// hand-bumped version can drift, a content-derived one cannot.
type Prompt struct {
	Name    string
	Version string
	Text    string
}

// VersionOf is the canonical, deterministic, collision-resistant derivation of a version from a
// prompt's content. Same text ⇒ same version; any edit ⇒ a different version.
func VersionOf(text string) string

// Get returns the named prompt, or an error for an unknown name — never a silent empty prompt (a
// blank instruction is not a missing one; docs/04 #3, a name pointing at nothing).
func Get(name string) (Prompt, error)

// Names lists the registered prompt names, derived from the store — there is no second list.
func Names() []string
```

**Forbidden:** a `Prompt` whose `Version` is set independently of `Text`; `Get` returning a zero `Prompt` with
a nil error for an unknown name.

---

## Holes (recorded, and carried into `REVIEW-SPINE.md`)

- **`docs/` names no home for the spine's code.** Homes above are the reviewer's, chosen to match the topology
  (`docs/05` §2): guardrail layer → `services/guard`; governance algebra over the envelope → `api/grounding`;
  operator auth, security-critical and Python-free → `core/auth`; prompts → `api/prompts` (the only one `docs`
  names). **The builder may argue any of these.**
- **S.4's Secure-Enclave identity binding is LIVE and unspecified** (`docs/05` §5 gives Team ID `AJSNGY33QQ`
  and says the SE needs a real code-signing identity, but no API surface). It is **not** gated here; its LIVE
  gate belongs with L2.3's SE work. What is gated is the key-independent replay resistance.
- **S.6's "prompt version logged in every answer"** is the effect of L3 producing answer envelopes with a
  non-empty `Producer.PromptVersion`. L2.1's envelope is frozen and does not *require* it, so that enforcement
  lands at the L3 production site, not here. This gate proves the versions *exist and cannot drift*; the
  *logging* is gated when ANSWER/REPORT land.
- **S.6's retrieval golden set (recall@k, citation accuracy)** is a runtime eval over a real corpus — an
  `eval/` harness concern, effectively LIVE against provisioned data. Gated when the retrieval funnel (L2.5)
  and a golden corpus exist, not here.
- **S.2's citation duty for `inferred` and `computed` is unresolved in `docs/` and deliberately not frozen.**
  `measured` must cite; `ungrounded` must not need to; `computed` is attributed to the computation, not the
  corpus (`docs/01` §8). The gate bites only on the unambiguous cases; the builder and Dave should settle
  whether an `inferred` claim must name the measured material it reasoned from before L3 lands.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-23 | `TestGS1c` (S.1 "no bypass") reworked from an in-package compile assertion (`var f func(string) guard.Verdict = guard.Screen`) to the L4.1b subprocess-fixture pattern (`gates/SPINE/s1/fixtures/bypass_screen.go.fixture`, built via `go build` in a temp package); mutant `g-s1c` widened from a required `trusted bool` to a **permissive variadic** bypass (`opts ...bool`). | The in-package assertion could red **only** by breaking the s1 gate package's *own* compile → 0 tests ran → the runner's "gate did not execute" error (`scripts/mutants.sh`), never a caught mutant. A required-param mutant additionally broke G-S1a/b's one-arg `Screen(...)` calls. The fixture-probe runs a real `=== RUN` test and reds by **execution** when a bypass parameter appears; the variadic mutant keeps the package compiling so the effect is observed, not proxied. Structural invariant unchanged. `docs/06` §3 reopen; `REVIEW-frontier-executed-mutant-audit.md`. |
