# REPORT — SPINE S.4 · Operator auth: domain separation & payload binding · 2026-07-17

Built `core/auth` against `gates/SPINE/CONTRACT.md` §S.4. The `s4` gate is **green**. This is a hand-back for
the reviewer's mutant pass — I cannot declare a unit done (`docs/03` §2).

## Unit selection

`REVIEW-SPINE-accept-s2s3.md` accepted S.2/S.3 and named S.4 (`core/auth`) and S.6 (`api/prompts`) as
authored-and-frozen gates awaiting an implementation, else L3. I took **S.4** — the next un-built S-unit in
`docs/02` §D-SPINE order with a gate dir.

The review's parenthetical "(S.4 is SE/LIVE-blocked per CONTRACT)" is imprecise, and I want to be explicit
that I did not route around anything: the **SE identity binding** is LIVE and CONTRACT §S.4 + the gate file's
own header both state it is **NOT gated**. The **gated** property is key-independent — the *signed bytes* are
domain-separated per gate and payload/nonce-bound. `gates/SPINE/s4/g_s4_operator_auth_test.go` imports only
`superconductor/core/auth` and exercises `SigningInput` (G-S4a..d): no key, no hardware. I read the gate; it
observes an effect producible in pure Go, so S.4-the-gate is buildable now.

## What I built

`core/auth/auth.go` (pure stdlib; `go list -deps` shows no internal deps → layer-pure `core/`, Python-free):

- `type Gate string` + consts `Zeroize`, `OpAccess`; `type Grant{ Gate; Payload []byte; Nonce []byte }`.
- `SigningInput(g Grant) []byte` — a **length-delimited, domain-tagged** encoding. Fixed scheme label
  (`superconductor/core/auth:grant-v1`) then gate, payload, nonce, each as `uint64 big-endian length ‖ bytes`.
  Fixed-width length prefixes make the field boundaries unambiguous and un-re-splittable; because the gate is
  one of those fields, two gates with identical payload/nonce necessarily differ.
- `Verify(pub []byte, g Grant, sig []byte) error` — `ed25519.Verify(pub, SigningInput(g), sig)`; `ErrBadSignature`
  on wrong key size or bad sig. **Honest, full implementation, not a stub:** it is pure crypto given the
  caller's `pub`. The SE is only the *production key holder* (LIVE, ungated); `Verify` takes `pub` as a param,
  so it needs no hardware and no key ceremony.

`core/auth/auth_test.go` — **my own tests; they do not count as gates.** They prove the encoding is injective
across adversarial adjacent-field re-splits (beyond the one pair the gate names), that `Verify` round-trips a
real ed25519 signature, and that it **rejects** a signature replayed against a tampered gate/payload/nonce and
a malformed key. I ran these to prove the checks bite on real violations before trusting green.

## Gate state — the commands, not my word

```
$ go test -tags gate ./gates/SPINE/s4/                  ok
    TestGS4a_GatesAreDomainSeparated        (domain separation)
    TestGS4b_BoundToPayloadNotBareNonce      (payload binding)
    TestGS4c_BoundToNonce                    (nonce/freshness binding)
    TestGS4d_EncodingIsUnambiguous           (('a','bc') != ('ab','c'))

$ go test -tags gate ./gates/SPINE/s1 s2 s3 s4 s5/      ok ok ok ok ok   (no cross-unit breakage)
$ go test -tags gate ./gates/D0/ ./gates/L2.1/ ./gates/L2.2/  ok ok ok   (regression)
$ go vet ./core/auth/                                    exit 0
$ go build ./...                                          exit 0
$ gofmt -l core/auth/                                     (clean)
$ go test ./core/auth/                                    ok            (own tests)
```

`mutants/` is empty for s4 — correct; the reviewer writes mutants at acceptance (`docs/03` §3, and the pattern
in the two prior SPINE acceptances). I did not write them.

**Not done:** the reviewer's mutant pass has not run, and `/v1/status` does not report `exercised` (H1). Green
is necessary, not sufficient.

## `## HOLES`

- **H1 — no `exercised` consumer; `core/auth` is a pure crypto/governance layer, its caller unbuilt.** Its
  real callers are the SE signer path and the zeroize / op-access confirm boundary (L2.3 seal-at-rest, L5.6
  recovery UX) — none built. Flipping `/v1/status` to `exercised` now would require a ceremonial registration,
  i.e. a stub (`docs/04` #11/#12), which the reviewer has correctly refused for S.1/S.2/S.3/S.5. Same posture,
  fifth time. Deferred to the caller site; the per-unit mutant pass is what certifies these functions now.

  **A subtlety I verified and hand to you, because A03 is your gate and I will not touch it:** I expected A03
  (`TestA03_NoTestOnlyExports`) to be RED for `SigningInput`/`Verify` as it is for `Screen`/`Active`/`Derive`/
  `CanCiteAs`. **It is green for core/auth**, and the reason is a heuristic false-negative, not real wiring:
  - A03 records a symbol as "called" by **bare name** (Ident, or `SelectorExpr.Sel.Name`).
  - `SigningInput` is genuinely called by `Verify` inside production `auth.go` — legitimately "called".
  - `Verify` is **name-masked**: `auth.go` contains `ed25519.Verify(...)`, a selector whose `.Sel.Name` is
    `"Verify"`, so A03 sets `called["Verify"]=true` from the *stdlib* call and never flags my `Verify`.

  So the package has **no real production caller** — the `exercised` deferral is genuinely the same as the
  four accepted S-units — but A03's name-only matching does not surface it. This means A03 can be silently
  evaded by any exported function that shares a bare name with a called stdlib/third-party method (`Verify`,
  `Get`, `Close`, `Read`, `Write`, `Sign`…). That is a real gap in A03's coverage of `docs/04` #11/#12, and
  S.6's contract exports a `Get` and a `Names` that would hit the same masking. I am **not** fixing it — it is
  a reviewer-authored gate. Diagnosed precisely and handed back (`docs/03` §3).

- **H2 — signature algorithm for `Verify` is unpinned.** CONTRACT §S.4 names no concrete scheme; `docs/05` §5
  gives an SE-held production key (Team ID `AJSNGY33QQ`) but no API surface, and L2.3's DEK-wrapping key is
  **P-256**. I chose **ed25519** for the software `Verify` (deterministic, stdlib, 32-byte pub). If the SE
  path mandates ECDSA P-256 for consistency with the DEK key, `Verify`'s algorithm swaps — but `SigningInput`,
  the gated key-independent part, is unaffected (the SE signs whatever bytes it is given). A design point for
  Dave / L2.3, not frozen by the gate. Recorded, not routed around.

- **H3 — no `Signer` built, deliberately.** CONTRACT §S.4 mentions "a production Signer signs `SigningInput(g)`
  with an SE-held key" but declares no `Signer` type or function. I did **not** invent one: that is the LIVE
  SE surface, unspecified in `docs/`. A software `Sign` would be a fake control for a key that must live in the
  Secure Enclave — absence is the honest representation here (`docs/03` §6). `Verify` (which needs only a
  public key) is sufficient for the gate and for any real verifier; the private-side `Sign` lands with L2.3's
  SE work, where its LIVE gate belongs (CONTRACT §S.4 says exactly this).

## Anything in GATES/CONTRACT I think is wrong

Nothing wrong. Two notes for the record:

- **The gate observes only `SigningInput`, and that is the right call** — it is the entire key-independent
  effect, and it maps to the v1 defect verbatim (one scheme shared across two gates; only separate maps
  prevented cross-gate replay). Gating `Verify` would have dragged in a key/signature scheme the CONTRACT
  deliberately leaves to the SE. I built `Verify` anyway as the honest completion of the contract signature,
  but I agree it should not be gated here.
- **The CONTRACT's §S.4 home (`core/auth`) stands** and matches `docs/05` §2 (operator auth, security-critical,
  Python-free → `core/`). No argument to bring.

## Still ready, not taken this pass

**S.6 (`api/prompts`)** is authored, frozen, and equally buildable in pure Go (`VersionOf`/`Get`/`Names`; no
LIVE, no hardware). I stopped at S.4's green per `docs/03` §7 (one unit → REPORT → your mutant pass) rather
than landing a second unit inside one acceptance boundary. S.6 is the obvious next builder pass; note its
`Get`/`Names` exports will hit the same A03 name-masking described in H1.
