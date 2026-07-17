# TODO — SPINE `services/guard` (S.1 injection containment · S.5 op-access)

*My memory for this unit. State lives here and in git, not in context.*

## Why this unit, and not L1.1

Doc order (`docs/02`) puts L2 then L1 then SPINE. L2.1/L2.2 are accepted; L2.3–2.6 have **no gate
dir**; the next un-built unit **with a gate dir** in doc order is **L1.1**. But **L1.1's gate is
unbuildable** (see HAND-BACK below), so per §0 I park-and-log it and take the next unblocked gated
unit. SPINE's sub-unit gates are **self-contained** (each imports only its product package + stdlib,
no helpers) — so they are buildable now. `services/guard` hosts **S.1 and S.5** in one package
(`REVIEW-SPINE.md`: "when `services/guard` lands, accept S.1/S.5"), doc-order-first in SPINE. That is
this unit.

## Contract (frozen — `gates/SPINE/CONTRACT.md`)

`package guard` at `services/guard/` (Go; not core, so no Python rule tension — it's Go regardless).

S.1:
- `type Verdict struct { Tainted bool; Reason string }`
- `func Screen(text string) Verdict` — re-screens at retrieval assembly, no disable param (structural).
- `func Spotlight(untrusted string) string` — model-facing framed string, boundary unforgeable.
- `func Unspotlight(framed string) (untrusted string, ok bool)` — parses back exact bytes; ok=false on malformed.

S.5:
- `type Layer int` with iota: InjectionDefense, TierIsolation, GroundingGuard, ConfirmBoundary, ContentRefusal, OutputRedaction.
- `func Active(l Layer, opAccess bool) bool` — op-access turns off EXACTLY ContentRefusal + OutputRedaction.

## Gate map (what "done" observes — I do not write these)

- `gates/SPINE/s1/`: G-S1a Screen flags injection · G-S1b Screen passes benign · G-S1c signature `func(string)Verdict` (compile) · G-S1d Spotlight boundary unforgeable + lossless round-trip through a hostile payload that mimics the framing.
- `gates/SPINE/s5/`: G-S5a toggleable OFF under op-access · G-S5b protective four stay ON · G-S5c both toggleable ON with op-access off + protective four on (vacuity guard; the (layer×mode) table walked exhaustively).

## Plan (prioritised)

1. [ ] `services/guard/injection.go` — Verdict, Screen (real lexical injection heuristic — NOT a match of the one test payload), Spotlight/Unspotlight (base64-in-frame; base64 alphabet excludes the marker chars so a hostile payload cannot forge the boundary).
2. [ ] `services/guard/opaccess.go` — Layer enum (exact iota order) + Active (switch: ContentRefusal/OutputRedaction ⇒ `!opAccess`, else `true`).
3. [ ] My own tests (`*_test.go`, no build tag) proving Screen bites on several distinct injection idioms and passes several benign corpus lines — they do not count, but they keep me honest (a screener tuned to one string is the vacuous half of G-S1a/b).
4. [ ] Run `go test -tags gate ./gates/SPINE/s1/ ./gates/SPINE/s5/` → green.
5. [ ] Regressions: `./gates/L2.1/ ./gates/L2.2/ ./gates/D0/` still green.
6. [ ] Commit at green (explicit paths — never `git add -A`, it has swept reviewer gates twice).
7. [ ] REPORT-SPINE-guard.md with HOLES + the L1.1 hand-back.

## Design notes

- **Screen** is the deterministic first-line screener; the `guard` MODEL (Granite Guardian etc., `docs/01`
  §2.2a) is the second line. A lexical heuristic here is a real implementation, not a stub — it genuinely
  bites on injection idioms (instruction-override, exfiltration, system-prompt disclosure, jailbreak
  role-reassignment). I deliberately use **multiple** genuine patterns so the impl is not a disguised
  equality check against the single gate payload (that would be the antipattern the vacuity gate G-S1b
  exists to catch, and dishonest besides).
- **Spotlight/Unspotlight**: frame = header line + BEGIN marker + `base64(untrusted)` + END marker. The
  base64 alphabet (`A–Za–z0–9+/=`) contains none of the marker's `-`/newline chars, so untrusted text —
  even text literally containing `-----END UNTRUSTED DATA-----` — is encoded and **cannot reproduce the
  boundary**. Recovery runs THROUGH the framed string (decode the region between markers); a payload that
  could forge the boundary would mis-parse and redden G-S1d. Marker concatenation of raw text would fail
  exactly there — which is the point of the gate.

## HOLES

- **H1 — no `docs/` home for the spine's code.** The reviewer invented `services/guard` (recorded in
  `gates/SPINE/CONTRACT.md` "Holes"). I **accept** it: `docs/05` §2 topology puts a guardrail
  layer under `services/`, it is Go (not the Python-free `core/` — no tension), and the injection screener
  is a service, not a data type. No argument to bring.
- **H2 — Screen's heuristic is deterministic-lexical, not the guard model.** The contract signature is
  `Screen(text) Verdict` — a pure function, no model handle. That is correct for the *always-on structural*
  layer (`docs/01` §6): the deterministic screen is the layer that cannot be turned off; the model guard is
  a separate, heavier check. But it means Screen's recall is bounded by its lexicon. Not a gate defect —
  the gate tests one canonical payload + one benign line — but recorded so nobody later mistakes the
  deterministic screen for the whole of injection defence. The model-backed screen and the
  ingestion→retrieval tag re-check wiring land where `guard.Screen` is *called* (retrieval assembly, L2.5),
  not here.
- **H3 — S.5 `Active` is a pure policy function with no caller yet.** No consumer reads the layer table at
  L2.2/SPINE; the consumer is the request pipeline (L1/L3). Ungated end-to-end, like L2.2's cursor. Fine
  for this unit (the gate observes the policy directly); flagged so the half-wired primitive is not later
  read as finished plumbing.

## HAND-BACK — L1.1's gate is unbuildable (reviewer artifact defect)

Not my unit to fix (§3: never fix a reviewer bug myself — diagnose and hand back). Full argument in
`REPORT-SPINE-guard.md`. In brief:

1. **No `gates/L1.1/helpers_test.go`.** `gates/L1.1/g11_router_test.go` (package `l11`) references nine
   undefined helpers — `manifestWith`, `sha256Of`, `blobFixture`, `swapBlobFor`, `validManifest`,
   `routerFor`, `alwaysAvailable`, `scanPkg`, `join` — none defined in package `l11` (they exist only in
   `l21`/`l22`'s own helper files, or nowhere). L1.1 is a round-1 gate (`9062e51`) frozen before the
   helpers-file pattern the other units use. The gate cannot compile once `services/router` exists.
2. **The frozen `New(m, available)` gives `Serve` no way to obtain the blob it must hash.** G1.1a (THE
   MOST IMPORTANT GATE) requires `Serve` to hash the on-disk blob and refuse on digest mismatch, and the
   helper `swapBlobFor(name, blob)` would encode *where that blob lives*. But `New`'s signature is frozen
   with no blob-source hook and `Entry` has no path field, so the blob-resolution convention is defined
   **only** by helpers that do not exist — I cannot build `Serve` without inventing the convention the
   (missing) helper must then match, which is the gate learning its shape from the impl (§3, forbidden).

Remediation the reviewer owns: supply `gates/L1.1/helpers_test.go`, and in doing so pin the blob-source
mechanism — either extend `New`/`Entry` with a blob-path hook (a contract change with reason) or fix a
filesystem convention the helper and `Serve` share. Until then L1.1 is parked.
