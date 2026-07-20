# TODO — SPINE S.6 · versioned prompts → `api/prompts`

*My memory. State lives here + git, not in context.*

Unit: **S.6** (`gates/SPINE/s6`, CONTRACT §S.6). Home `api/prompts` — the one home `docs/05 §2` names, so
no argument here. Reviewer's next-pass pick in `REVIEW-SPINE-accept-s4.md`.

## Frozen surface (CONTRACT §S.6 — implement to these, exactly)

- `type Prompt struct { Name, Version, Text string }`
- `func VersionOf(text string) string` — deterministic, collision-resistant, content-derived.
  Same text ⇒ same version; any edit ⇒ different; never empty.
- `func Get(name string) (Prompt, error)` — error on unknown name, never a zero Prompt + nil err.
- `func Names() []string` — from the store; no second list.

**Forbidden:** a Prompt whose Version is set independently of Text; Get returning zero Prompt + nil err
for an unknown name.

## Gates (frozen, `gates/SPINE/s6/g_s6_eval_test.go`)

- **G-S6a** VersionOf deterministic + content-sensitive + non-empty.
- **G-S6b** every REGISTERED prompt's `Version == VersionOf(Text)`. **Skips if store empty** (author
  blessed this: "nothing to check").
- **G-S6c** Get refuses unknown name.

## Plan (priority order)

1. [ ] `api/prompts/prompts.go`: `Prompt`, `VersionOf` (sha256-hex, scheme-tagged for rotation),
   `Get`, `Names`, registry. **Version is computed from Text at registration — never a settable field
   path** (structurally makes the forbidden case unconstructable, not just unused).
2. [ ] `go build ./...`, `go vet ./...` clean.
3. [ ] Gate green: `go test -tags gate ./gates/SPINE/s6/`.
4. [ ] Confirm s1–s5 still green; A03 now expected to flag `Get`/`Names`/`VersionOf` as dead exports
   (no L3 consumer yet — reviewer said so in `REVIEW-SPINE-accept-s4.md`). Red A03 = honest ledger.
5. [ ] REPORT-SPINE-prompts.md + HOLES. Commit TODO at every green.

## HOLES

- **H1 — empty prompt store. The unit's central claim ("versioned artifacts, NOT string literals") is
  unobserved when zero prompts are registered.** G-S6b *skips* on an empty store (its author blessed
  this). But no `docs/` names any prompt content, and no consumer exists yet (L3 answer-production is
  unbuilt; the in-loop reviewer says `Get`/`Names` are "dead until L3 wires them"). Registering
  invented prompt text now would be *fabricating field-real input to make a gate bite* — the mirror
  sin the protocol names ("a test that injects the missing piece is not a gate"). And `docs/00 §42` is
  IMMUTABLE and says grounding/citation is **structural, not a prompt instruction**, so inventing an
  answer prompt is a product decision I must not unilaterally make. **So: mechanism built, store
  honestly empty (absence is the honest representation of absence). Decision — hand back, don't route
  around.**
  - *Is the GATE wrong?* Weak, not wrong. G-S6b permitting an empty store means S.6 can go green while
    every prompt is still a literal elsewhere. A stronger gate would `require len(names) > 0` — but that
    is only satisfiable once real prompts with a real L3 consumer exist. Recommend the reviewer either
    (a) strengthen G-S6b at the L3 acceptance where prompts land, or (b) record this as a deferred
    hole. Either way it is the reviewer's gate to change, not mine. Flagged in REPORT.
  - *Mutant-pass consequence:* an empty store means the reviewer cannot land a mutant that hand-sets a
    Version independently of Text against a real entry (G-S6b would skip, not red). The structural
    prevention (Version computed at registration) still deletes the *code path* a mutant would attack,
    but there is nothing registered for it to bite on. Flag to reviewer.
