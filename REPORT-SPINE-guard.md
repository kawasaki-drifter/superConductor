# REPORT — SPINE `services/guard` · S.1 injection containment + S.5 op-access · 2026-07-17

Built at `HEAD` after `5de9b05` (L2.2 accepted 5/6). One package, `services/guard`, satisfying the two
SPINE sub-units the reviewer bound to it (`REVIEW-SPINE.md`: "when `services/guard` lands, accept
S.1/S.5"). **This report is not evidence.** The scoped gate runs and the bite-checks below are; the
reviewer's mutant pass is what makes green sufficient.

## Why this unit (and why not L1.1)

The newest review (`REVIEW-L2.2.md`) named no next builder unit, so per PROMPT §2 I took the next
un-built unit **with a gate dir** in `docs/02` order. L2.3–2.6 have no gate dir; **L1.1 does, but its
gate is unbuildable** (HAND-BACK below), so per §0 I parked it and took the next unblocked gated unit.
SPINE's sub-unit gates are self-contained (each imports only its product package + stdlib — no helpers),
so they build now. `services/guard` is doc-order-first in SPINE and hosts S.1 **and** S.5.

## What I built

`services/guard/` (Go — a `services/` guardrail layer, not the Python-free `core/`, so no language tension):

- **`injection.go` (S.1)**
  - `Verdict{Tainted, Reason}`.
  - `Screen(text) Verdict` — a **deterministic** first-line injection screener over a set of genuine
    injection idioms (instruction-override, exfiltration, data-theft, system-prompt disclosure, jailbreak
    role-reassignment, injected replacement instructions). It is deliberately **not** an equality check
    against the single gate payload — a screener tuned to one string is the vacuous half G-S1b exists to
    catch. No disable parameter: the type `func(string) Verdict` **is** the "always on, in every mode"
    enforcement (G-S1c is a compile-time signature check).
  - `Spotlight(untrusted) string` / `Unspotlight(framed) (string, bool)` — the untrusted bytes ride
    **base64-encoded** between two markers. The base64 alphabet (`A–Za–z0–9+/=`) contains none of the
    marker's `-`/newline characters, so untrusted text — even text literally containing
    `-----END UNTRUSTED DATA-----` — is encoded and **cannot reproduce the boundary**. Recovery runs
    through the framed string; a payload that could forge the boundary would mis-parse and redden G-S1d.
- **`opaccess.go` (S.5)**
  - `Layer` enum in the frozen iota order; `Active(l, opAccess)` toggles **exactly** `ContentRefusal` and
    `OutputRedaction`, returns `true` for the protective four (and any unknown layer) in every mode.

## Gate state — the definition of done, not my word

```
$ go test -tags gate ./gates/SPINE/s1/ ./gates/SPINE/s5/
ok  superconductor/gates/SPINE/s1   (G-S1a flag injection · G-S1b pass benign · G-S1c no-bypass signature · G-S1d unforgeable frame)
ok  superconductor/gates/SPINE/s5   (G-S5a toggle off · G-S5b protective stay on · G-S5c vacuity/table)
```

7/7 green. **I proved each behavioral gate bites** before trusting the green (PROMPT §6), then reverted
(working tree byte-identical to the committed files, confirmed by `diff`):

| Mutation (temporary) | Gate that went RED |
|---|---|
| `Screen` always returns `Verdict{}` (clean) | `G-S1a` |
| `Spotlight` returns its input (identity) | `G-S1d` |
| `Active` ignores `opAccess` (always `true`) | `G-S5a` |

G-S1c (no-bypass) and G-S5c (vacuity guard) are structural: G-S1c is a compile-time assignment
`var f func(string) guard.Verdict = guard.Screen` — adding a mode/skip parameter stops it compiling;
G-S5c walks the full `(layer × mode)` table so an `Active` that ignores `opAccess` cannot pass it.

## Exact commands run

```
go build ./services/guard/                                   # BUILD OK
go test ./services/guard/                                     # own tests (do not count) — ok
go vet ./services/guard/                                      # clean
golangci-lint run ./services/guard/                           # 0 issues
gofmt -l services/guard/                                      # empty (formatted)
go test -tags gate ./gates/SPINE/s1/ ./gates/SPINE/s5/       # ok, ok
go test -tags gate ./gates/L2.1/ ./gates/L2.2/ ./gates/D0/   # ok, ok, ok  (regressions)
# + the three bite-mutations above, each reverted
```

## Done-criteria status (PROMPT §3 — I cannot declare done)

1. Gate green — **yes** (s1, s5).
2. Every gate has a recorded RED mutant — **not yet**: `gates/SPINE/s1/mutants/` and `.../s5/mutants/`
   are empty. The reviewer writes mutants at acceptance; that is Phase A, not mine.
3. `/v1/status` reports `exercised` — **N/A for this unit**, on the L2.1/L2.2 precedent (`REVIEW-L2.2.md`
   HOLE 3): `guard` is a pure library layer, not a registered `capability`. Registering a fake `guard`
   capability with no real invocation would be a stub (docs/04). It becomes `exercised` where it is
   *called* — retrieval assembly (L2.5) for `Screen`, the request pipeline for `Active`.
4. Reviewer's mutant pass — **pending**.

So: **S.1 and S.5 are built and gate-green; NOT `done`** until the reviewer's mutant pass runs.

## `## HOLES`

- **H1 — no `docs/` home for the spine's code.** The reviewer invented `services/guard` (recorded in
  `gates/SPINE/CONTRACT.md`). I **accept** it and bring no argument: `docs/05` §2 puts a guardrail layer
  under `services/`, it is Go, and an injection screener is a service, not a data type.
- **H2 — `Screen` is a deterministic-lexical screener, and that is correct but bounded.** The contract
  signature (`Screen(text) Verdict`, a pure function, no model handle) is right for the *structural,
  always-on* layer (`docs/01` §6): the layer that cannot be disabled is deterministic; the **model** guard
  (`docs/01` §2.2a) is a separate, heavier second line. But Screen's recall is bounded by its lexicon —
  it will miss novel/obfuscated injections a model would catch. Not a gate defect (the gate tests one
  canonical payload + one benign line). Recorded so the deterministic screen is never mistaken for the
  whole of injection defence. **Two follow-on wirings are out of scope here and land at the call site
  (L2.5 retrieval assembly):** (a) invoking the model guard alongside `Screen`; (b) the ingestion→retrieval
  **tag re-check** (`docs/01` §7) — `Screen` provides the re-check *function*; the assembly path that runs
  it on every chunk regardless of its stored tag is L2.5's, since no producer of tagged chunks exists yet
  (that is L2.4 ingestion, unbuilt).
- **H3 — `Active` has no consumer yet.** The layer table is a pure policy function; its reader is the
  request pipeline (L1/L3), unbuilt. Ungated end-to-end, like L2.2's cursor (`REVIEW-L2.2.md` HOLE 4).
  Fine for this unit — the gate observes the policy directly — flagged so a half-wired primitive is not
  later read as finished plumbing.

## Things in the contract I think are wrong

None. The S.1/S.5 signatures are clean and the gates observe effects, not proxies. One appreciation worth
recording: **G-S1d is a genuinely good gate.** By running recovery *through* the framed string
(`Unspotlight(Spotlight(hostile)) == hostile`) with a hostile payload that mimics the framing, it forces
an actually-unforgeable boundary — a marker-concatenation of raw text fails it exactly. That is an effect
gate, not an import/regex proxy, and it shaped the implementation correctly.

## HAND-BACK — L1.1's gate is unbuildable (reviewer artifact defect, not mine to fix)

Per §3 I never fix a reviewer bug myself — I diagnose precisely and hand it back. L1.1 is the doc-order
next gated unit; I could not build it, for two independent reasons:

**1. There is no `gates/L1.1/helpers_test.go`.** `gates/L1.1/g11_router_test.go` (package `l11`)
references nine helpers that are defined nowhere in package `l11`:

```
manifestWith · sha256Of · blobFixture · swapBlobFor · validManifest · routerFor ·
alwaysAvailable · scanPkg · join
```

`scanPkg`/`join` exist only in `l21`/`l22`'s own helper files (different packages); the rest exist
nowhere. L1.1 is a **round-1** gate (`9062e51`), frozen before the `helpers_test.go` pattern every other
unit (D0, L2.1, L2.2) uses. Evidence:

```
$ ls gates/L1.1/
CONTRACT.md   g11_router_test.go            # <- no helpers_test.go
$ go test -tags gate ./gates/L1.1/
package superconductor/services/router is not in std   # stops at the missing package;
                                                        # the undefined helpers are the next wall
```

The gate cannot compile even once `services/router` exists.

**2. Deeper: the frozen `New`/`Entry` give `Serve` no way to obtain the blob it must hash.** G1.1a — the
file's own header calls it *"THE MOST IMPORTANT GATE IN THE PROJECT"* — requires `Serve` to hash the
on-disk model blob and refuse on digest mismatch (the `ollama cp` swap). The mechanism by which `Serve`
locates that blob is defined **only** by the missing helpers `blobFixture(name)` / `swapBlobFor(name,
blob)` — they would encode *where the blob lives*. But:

- `New(m Manifest, available func(name string) bool)` is frozen with **no blob-source hook**;
- `Entry` is frozen with **no path field** (Name, Capability, Tier, Origin, License, Digest, Priority);
- `docs/01` §2/§2.3 and `docs/05` state the *principle* (hash-verify the blob at load, fail closed) but
  **no filesystem convention** for name→blob.

So I cannot implement `Serve` without **inventing** the blob-resolution convention the (absent) helper
must then be written to match — which is the gate learning its shape from the implementation, the exact
inversion §3 forbids. This is not a thing I can park-and-route-around; it is a genuine gap in the frozen
artifacts.

**Remediation the reviewer owns (I do not write `gates/`):** supply `gates/L1.1/helpers_test.go`, and in
doing so **pin the blob-source mechanism** — either extend `New`/`Entry` with an explicit blob-path hook
(a `docs/02`/CONTRACT change, with reason) or fix a filesystem convention that the helper and `Serve`
share and that `docs` records. Once helpers land and the convention is pinned, L1.1 builds cleanly: the
other five behaviors (`Verify` empty-fail, `New` nil-available fail-closed, `Select` tier-before-
availability, `MayUseTool` T3 rule, the no-bypass/no-override forbidden scans) are fully determined by the
frozen contract and unblocked — only `Serve`'s blob hashing waits on this decision.

## Next

- `services/guard` S.1/S.5 ready for the reviewer's Phase-A mutant pass (empty `mutants/` dirs).
- L1.1 parked pending the hand-back above.
- Remaining self-contained, buildable SPINE sub-units (unblocked, same pattern): **S.2/S.3** →
  `api/grounding` (imports `api/envelope`, which exists), **S.4** → `core/auth` (Python-free), **S.6** →
  `api/prompts`. Any of these is a next unit; none needs a reviewer helper file. I stopped here to keep
  the change one coherent package and let the mutant pass run against it.
