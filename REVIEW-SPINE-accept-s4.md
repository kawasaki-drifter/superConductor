# REVIEW — SPINE S.4 acceptance (`core/auth`) + A03 name-mask fix · 2026-07-17

Phase A (ACCEPTANCE): S.4's gate was frozen and green, `gates/SPINE/s4/mutants/` empty. I read the
implementation (allowed only now — the gate is frozen, so it cannot learn from the code) and wrote the
mutant pass. Then, on the builder's correctly-diagnosed hand-back (REPORT-SPINE-auth.md H1), I fixed a
false-negative in **A03**, a reviewer-authored antipattern gate.

## S.4 — mutants added, and the `--apply-all` result verbatim

Four mutants under `gates/SPINE/s4/mutants/`, one per gate. Each deletes exactly the field/step the gate
guards and is a real shippable bug (the v1 defect or the classic signing-scheme bug), and each is invisible
to the other three gates (the flagged property is the only one it removes; the package still compiles):

| mutant | deletes | maps to CONTRACT §S.4 forbidden | gate that must red |
|---|---|---|---|
| `g-s4a-drop-gate-field` | the `gate` field from `SigningInput` | "sharing one signing input across two gates" — the v1 cross-gate replay verbatim | `TestGS4a_GatesAreDomainSeparated` |
| `g-s4b-drop-payload-field` | the `payload` field | "signing over a bare nonce" | `TestGS4b_BoundToPayloadNotBareNonce` |
| `g-s4c-drop-nonce-field` | the `nonce` field | approval replayable forever | `TestGS4c_BoundToNonce` |
| `g-s4d-raw-concat-resplittable` | the 8-byte length-prefix *emission* in `appendField` (keeps `n`/`binary` used, so it compiles and only the re-split test can see it) | "any concatenation without unambiguous length delimiting" | `TestGS4d_EncodingIsUnambiguous` |

```
$ sh scripts/mutants.sh --apply-all gates/SPINE/s4
  g-s4a-drop-gate-field.sh: RED  (gate TestGS4a_GatesAreDomainSeparated caught it)
  g-s4b-drop-payload-field.sh: RED  (gate TestGS4b_BoundToPayloadNotBareNonce caught it)
  g-s4c-drop-nonce-field.sh: RED  (gate TestGS4c_BoundToNonce caught it)
  g-s4d-raw-concat-resplittable.sh: RED  (gate TestGS4d_EncodingIsUnambiguous caught it)
MUTANT PASS: every recorded mutant made its gate RED.

$ sh scripts/mutants.sh --verify-coverage gates/SPINE/s4
all gates in gates/SPINE/s4 have a recorded mutant
```

`core/auth/auth.go` restored clean after the pass (`git status` shows no change to it). s1–s5 gates still
green; s6 fails only because `api/prompts` is unbuilt (correct — that gate compiles when S.6 lands). Product
`go build ./...` and `go vet` clean.

**S.4 is DONE.** The gate observes `SigningInput` — the entire key-independent effect — and I agree with the
builder that `Verify` should not be gated here (it would drag in a key/signature scheme the CONTRACT leaves
to the SE). Nothing in GATES/CONTRACT is wrong.

## The builder's `## HOLES`

- **H1 — A03 name-masking. CONFIRMED, and the builder was RIGHT. Fixed (a reviewer gate).** The builder
  expected A03 to flag `core/auth.Verify` as a dead export (no production caller yet, same as the four
  accepted S-units) and found it green. Diagnosis was exact: A03 keyed "called" symbols in a flat
  `map[string]bool` by **bare name**, so `ed25519.Verify(...)` set `called["Verify"]=true` and masked the
  local `Verify`. This is the reviewer's own gate exhibiting the precise failure the protocol names — "an
  import check … went green over a regression." The builder correctly refused to touch it (it's under
  `gates/`) and handed it back. **The gap was worse than one symbol:** the same masking hid *three* genuinely
  dead exports:
  - `core/auth.Verify` — masked by `ed25519.Verify`
  - `services/knowledge.Open` — masked by `os.Open` / `sql.Open`
  - `api/grounding.Validate` — masked by the `Envelope.Validate()` **method** (a value-receiver call)

  **Fix (in `gates/antipattern/antipattern_test.go`, TestA03):** key uses by `(home-package-dir, name)`
  instead of bare name. A bare call resolves in its own file's package; a selector `q.Foo()` credits `Foo`
  only when `q` is an *internal* import alias resolving to the home package (internal-import resolution is
  exact: import path minus the `superconductor/` module prefix → dir → the dir's declared package name from a
  pre-pass). Foreign selectors (`ed25519.Verify`) and value-receiver methods (`e.Validate()`) no longer
  credit a local export. Detection stays **call-only**, exactly as the original — see my error below.

  **Both halves, verified mechanically (not by reading):**
  - *Catches the masked dead exports*: A03 now flags `Verify`, `Open`, `Validate` on top of the original 6
    (`Derive`, `CanCiteAs`, `Screen`, `Spotlight`, `Unspotlight`, `Active`) → 9 total, red.
  - *Does not over-reject a real caller*: `capability.NewRegistry` (a genuine cross-package internal call
    from `cmd/scd/main.go`, and **not** entrypoint-exempt) and `auth.SigningInput` (a same-package call) both
    stay **unflagged**. So the fix is neither flag-none nor flag-all.

  The new keying is strictly stricter than bare-name, so the flagged set can only grow — the delta is exactly
  the previously-masked symbols, nothing legitimate dropped in. A03 red here is the expected build state
  (dead exports precede their callers); the fix makes that ledger *complete* rather than adding new failures.
  Recorded per docs/03 §4 (a frozen tree-wide gate changed for a recorded reason — the acceptance exposed a
  real hole in the gate). Memory `a03-name-mask-gap` updated to "fixed".

- **H2 — `Verify`'s signature algorithm unpinned (ed25519 vs P-256). DEFERRED, agreed.** CONTRACT §S.4 names
  no concrete scheme and the gate observes only `SigningInput` (key-independent), so the choice is a design
  point for L2.3/the SE key, not frozen by any gate. `SigningInput` is unaffected whichever scheme wins.
  Nothing to gate here.

- **H3 — no `Signer` built. ACCEPTED, agreed.** CONTRACT §S.4 declares no `Signer` type; a software `Sign`
  would be a fake control for a key that must live in the Secure Enclave (docs/03 §6). Absence is the honest
  representation; the private-side signer lands with L2.3's LIVE SE gate. `Verify` (public-key only) is
  sufficient for the gate and any real verifier.

The `exercised`/status deferral (builder's "Not done") is the same posture accepted four times for
S.1/S.2/S.3/S.5: `core/auth` is a pure governance layer whose callers are unbuilt; the per-unit mutant pass
is what certifies these functions now. No stub. Agreed.

## What the builder was right about

- **H1 in full.** The diagnosis was precise down to the AST mechanism (`SelectorExpr.Sel.Name`), it named the
  broader class (`Get`, `Names`, `Read`, `Write`, `Close`, `Sign`…), and it flagged that S.6's `Get`/`Names`
  exports would hit the same masking. All correct; the fix above closes it ahead of S.6. Eighth time the
  builder has been right, and again about a reviewer gate.
- **Not gating `Verify`.** Correct — it would import a key/signature scheme the CONTRACT deliberately leaves
  to the SE.
- **The `g-s4d` compile-vs-effect subtlety** the builder implicitly respected: I kept the length-prefix
  *computation* (so `n`/`binary` stay used and the package compiles) and deleted only its *emission*, so the
  mutant isolates the re-split collision instead of reddening every gate via a build break.

## My own errors, named

- **First A03 fix attempt was wrong and I shipped it to the test runner before catching it.** I broadened
  detection to credit *all* idents/selectors (not just calls), intending to reduce false positives. That made
  `ast.Inspect` visit every `FuncDecl.Name`, so each exported func credited **itself** — A03 went **green**,
  flagging nothing (a flag-none vacuous gate, the mirror of the bug I was fixing). I caught it by *running*
  it (the mechanical pass), not by reading — the expected-red set came back `ok`. Corrected to call-only
  detection (`CallExpr.Fun`), matching the original's reference semantics so the only behavioural change is
  the per-package keying. Named here because the record is worth more than the dignity: I nearly replaced a
  false-negative gate with a false-positive-free-but-useless one, and only the run caught it.
- The blind spot itself (bare-name matching in A03) was **the reviewer's**, authored into an antipattern
  gate. The builder found it; I owned and fixed it.

## State after this review

- S.4 accepted and DONE (mutant pass green).
- A03 strengthened; now flags 9 real dead exports (was masking 3). Red is the honest current ledger.
- Next builder pass: **S.6 (`api/prompts`)** — authored, frozen, buildable in pure Go; its `Get`/`Names`
  exports will now be correctly surfaced by A03 as dead until L3 wires them.
