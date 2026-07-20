# REPORT — SPINE S.6 · versioned prompts (`api/prompts`) · 2026-07-17

Built to `gates/SPINE/s6` + CONTRACT §S.6. Home `api/prompts` — the one home `docs/05 §2` names, so no
argument. Picked per `REVIEW-SPINE-accept-s4.md` ("Next builder pass: S.6").

## What I built

`api/prompts/prompts.go` — the frozen surface, nothing more:

- `Prompt{ Name, Version, Text string }`.
- `VersionOf(text) string` = `"prompt-v1-sha256:" + hex(sha256(text))`. Deterministic (no map iteration,
  no salt, no clock → reproducible across processes/machines), collision-resistant (that is what makes
  "different text ⇒ different version" a guarantee), never empty (even `""` derives a full digest, so a
  version is never a missing-value sentinel). Scheme-tagged so the derivation can rotate without silent
  ambiguity — same reasoning as `core/auth`'s signing-scheme label.
- `Get(name) (Prompt, error)` — `fmt.Errorf` on unknown, never a zero Prompt + nil err.
- `Names() []string` — sorted keys of the store; the list *is* the store (no second list).
- **Anti-drift is structural, not documented.** `newPrompt(name, text)` is the only constructor and
  derives `Version = VersionOf(text)`; the catalog `sources` carries only `(name, text)` pairs — there is
  no code path that sets a registered prompt's Version independently of its Text. The forbidden case
  (CONTRACT §S.6: "a Prompt whose Version is set independently of Text") is unconstructable *through the
  registry*, not merely unused.

## Gate state — the exact commands I ran

```
$ go build ./...        # BUILD OK
$ go vet ./...          # VET OK
$ go test -tags gate ./gates/SPINE/s6/
ok  superconductor/gates/SPINE/s6

$ go test -tags gate -v ./gates/SPINE/s6/     # per-gate:
--- PASS: TestGS6a_VersionTracksContent
--- SKIP: TestGS6b_RegisteredVersionsMatchContent   (empty store — author-blessed "nothing to check")
--- PASS: TestGS6c_UnknownPromptRefused

$ for u in s1 s2 s3 s4 s5; do go test -tags gate ./gates/SPINE/$u/; done   # all GREEN
```

`gates/SPINE/s6/mutants/` is empty — correct; the reviewer writes mutants at acceptance.

**A03 (expected red, and predicted).** A03 now flags `api/prompts.Get` and `api/prompts.Names` as dead
exports — exactly what `REVIEW-SPINE-accept-s4.md` foresaw ("its Get/Names exports will now be correctly
surfaced by A03 as dead until L3 wires them"). `VersionOf` is *not* flagged: `newPrompt` calls it, so it
has a real in-package production caller. This red is the honest current ledger (governance exports precede
their L3 consumers), identical to the accepted posture for s1–s5 — not a regression from this unit. Full
A03 set is now the 9 previously-accepted dead exports + `Get` + `Names` = 11.

**Not done, and I cannot declare it.** Per the protocol, done = gate green + a recorded RED mutant per gate
+ `/v1/status exercised` + the reviewer's mutant pass. The `exercised`/status deferral is the same posture
accepted for S.1–S.5: `api/prompts` is a pure artifact layer whose consumers (L3) are unbuilt, so the
per-unit mutant pass is what will certify it. No stub introduced to fake a consumer.

## HOLES

- **H1 — the empty prompt store leaves the unit's central claim unobserved, and I did NOT paper over it.**
  S.6 exists because "prompts are versioned artifacts, NOT string literals." With **zero** prompts
  registered, that claim is untested: G-S6a passes (pure fn), G-S6b **skips**, G-S6c passes trivially. I
  registered none, deliberately:
  - No `docs/` names any prompt content, and no consumer exists (L3 unbuilt). Registering invented prompt
    text to make G-S6b bite would be *fabricating field-real input for a gate* — the mirror sin the
    protocol names ("a test that injects the missing piece is not a gate").
  - `docs/00 §42` is IMMUTABLE and states grounding/citation is **structural, not a prompt instruction** —
    inventing an answer-system prompt is a product decision this pass must not unilaterally make.
  - So: mechanism complete, store honestly empty (absence is the honest representation of absence).

  **Is the gate wrong? Weak, not wrong — and it is the reviewer's to change, so I hand it back rather than
  route around it.** G-S6b's `t.Skip` on an empty store means S.6 can be green while every prompt in the
  system is still a literal elsewhere. The cheap strengthening is `require len(Names()) > 0` — but that is
  only *satisfiable* once real prompts land with a real L3 consumer. Recommendation: fold `len(names) > 0`
  into G-S6b **at the L3/answer-production acceptance** where the first real prompt is registered, not now
  (enforcing it now would force fabricated content — the very thing to avoid). Until then G-S6a's
  derivation constraint is the live guarantee. I did not modify the gate (it is under `gates/`).

  **Mutant-pass consequence for the reviewer:** with an empty store, a mutant that hand-sets a registered
  prompt's `Version` independently of its `Text` has nothing to bite on — G-S6b would skip, not red, so
  that gate currently has no reddenable mutant. The structural prevention (Version derived only via
  `newPrompt`) removes the *code path* such a mutant would attack, but there is no registered entry to
  attack. If the mutant pass needs G-S6b to be reddenable, it needs at least one registered prompt, which
  reduces to the same L3-consumer dependency above. Flagging so the acceptance isn't surprised.

- **H2 — `VersionOf` collision/length is unpinned by any gate.** The CONTRACT says "collision-resistant"
  but freezes no digest, length, or encoding. I chose sha256/hex/scheme-tagged; any content-derived,
  deterministic, collision-resistant function satisfies the gate. If the SE/provenance layer later needs a
  specific version *format* (e.g. a fixed width for `envelope.Producer.PromptVersion`), that is a
  downstream constraint to record then — nothing here forces it, and G-S6a is format-agnostic.

## Anything in GATES.md / CONTRACT.md I think is wrong

Only H1's "weak, not wrong" on G-S6b's empty-store skip — argued above, handed back, not routed around.
CONTRACT §S.6's surface is right and I implemented it verbatim. Nothing else.

Stopping here. The reviewer's mutant pass is what makes green sufficient.
