# TODO — SPINE S.4 · Operator auth: domain separation & payload binding → `core/auth`

*Builder memory. State lives here + git, not in context.*

## Unit selection

Newest review (`REVIEW-SPINE-accept-s2s3.md`) accepted S.2/S.3 (done) and named S.4 (`core/auth`) and
S.6 (`api/prompts`) as authored-and-frozen gates awaiting an implementation, else L3. Taking **S.4** —
next un-built S-unit in `docs/02` §D-SPINE order that has a gate dir.

**Note on the review's "(S.4 is SE/LIVE-blocked per CONTRACT)":** the *SE identity binding* is LIVE and
explicitly **NOT gated** (`gates/SPINE/CONTRACT.md` §S.4, and the gate file's own header). The **gated**
property is key-independent — the *signed bytes* are domain-separated per gate and payload/nonce-bound.
`s4/g_s4_operator_auth_test.go` imports only `superconductor/core/auth` and exercises `SigningInput`
(G-S4a..d) — no key, no hardware. So S.4 the *gate* is buildable now. Not routing around anything: I read
the gate; it observes an effect I can produce in pure Go.

## Gap analysis vs `gates/SPINE/s4/g_s4_operator_auth_test.go` + CONTRACT §S.4

Package `core/auth` does not exist → gate does not compile → correct RED start (compile = signature check).

CONTRACT §S.4 signatures to implement:
- `type Gate string`; consts `Zeroize`, `OpAccess`.
- `type Grant struct { Gate Gate; Payload []byte; Nonce []byte }`.
- `func SigningInput(g Grant) []byte` — the whole scheme's domain separation; UNAMBIGUOUS (length-delimited).
- `func Verify(pub []byte, g Grant, sig []byte) error` — checks sig authorises EXACTLY this grant.

Gate assertions (all on `SigningInput`):
- **G-S4a** domain separation: same payload+nonce, different gate ⇒ different bytes.
- **G-S4b** payload binding: different payload, same gate+nonce ⇒ different bytes.
- **G-S4c** nonce binding: different nonce ⇒ different bytes.
- **G-S4d** unambiguous encoding: `('a','bc')` ≠ `('ab','c')` — no re-splittable raw concat.

Forbidden (CONTRACT): signing a bare nonce; any `gate|payload|nonce` concat without unambiguous length
delimiting; sharing one signing input across two gates.

## Plan (prioritised)

1. [ ] `core/auth/auth.go`: types + consts + `SigningInput` with length-delimited, domain-tagged encoding.
       Each field = 8-byte BE length prefix + raw bytes; leading fixed context label binds the scheme.
       This satisfies G-S4a (gate is a length-delimited field), G-S4b/c (payload/nonce are too), and
       G-S4d (length prefixes make `('a','bc')`/`('ab','c')` distinct).
2. [ ] `Verify(pub, g, sig)` — honest, full implementation: `ed25519.Verify(pub, SigningInput(g), sig)`;
       error on wrong key size or bad sig. NOT a stub — pure crypto given the caller's pub key. The SE is
       only the *production key holder* (LIVE, ungated); Verify takes `pub` as a param, so it needs no HW.
3. [ ] Own tests (do NOT count): prove the encoding is genuinely unambiguous across adversarial splits and
       that Verify round-trips a real ed25519 signature and rejects a tampered grant. Prove the checks bite.
4. [ ] `go test -tags gate ./gates/SPINE/s4/` GREEN. `go build ./...` exit 0. Regression on s1/s2/s3/s5 +
       D0/L2.1/L2.2 green.
5. [ ] Commit at green (explicit paths — never `git add -A`; reviewer's untracked gates got swept twice).
6. [ ] REPORT-SPINE-auth.md with HOLES.

## Depguard / layer notes

`core/**` must not import `superconductor/services` or `.../app`. `crypto/ed25519`, `encoding/binary`
are stdlib — fine. No Python in core.

## HOLES

- **H1 — `exercised`.** Like S.1/S.2/S.3/S.5: `core/auth` is a pure governance/crypto layer; its caller is
  the SE signer path + zeroize/op-access confirm boundary (L2.3 / recovery UX), unbuilt. `/v1/status`
  cannot report `exercised` for it now without a ceremonial registration = a stub (`docs/04` #11/#12).
  Defer to the caller site; per-unit mutant pass certifies it now. Same posture the reviewer accepted four
  times. See [[spine-exercised-deferral]].
  **CORRECTION (verified):** I predicted A03 RED for `SigningInput`/`Verify`. It is **not** — A03 is red for
  `Screen`/`Active`/`Derive`/`CanCiteAs` but green for core/auth, for a heuristic reason worth handing to the
  reviewer: A03 matches bare symbol names. `SigningInput` IS called (by `Verify`, in production `auth.go`),
  and `Verify` is **name-masked** by `ed25519.Verify` (a SelectorExpr whose `.Sel.Name == "Verify"`), so A03
  records `called["Verify"]=true` from the stdlib call. The package still has no *real* production caller —
  the `exercised` deferral is unchanged — A03 just doesn't surface it here. Reported, not fixed (reviewer's gate).
- **H2 — signature scheme choice.** CONTRACT names no concrete signature algorithm for `Verify`; `docs/05`
  §5 says the production key is SE-held (identity `AJSNGY33QQ`) but gives no API surface. I chose **ed25519**
  for the software `Verify` (32-byte pub, deterministic, stdlib). If the SE mandates ECDSA P-256 (as L2.3's
  DEK-wrap key is P-256), `Verify`'s algorithm swaps but `SigningInput` — the gated, key-independent part —
  is unaffected. Recorded for Dave/L2.3; not frozen by the gate.
- **H3 — no `Signer`.** CONTRACT mentions "a production Signer signs SigningInput(g) with an SE-held key"
  but declares no `Signer` type/function. I do NOT invent one — that is the LIVE SE surface, unspecified in
  `docs/`. Absence is honest here; a software `Sign` would be a fake control for a key that must live in the
  SE. `Verify` is enough for the gate and for any real verifier.
