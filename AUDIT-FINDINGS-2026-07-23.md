# AUDIT FINDINGS — 2026-07-23

Out-of-loop audit per `docs/06-AUDIT.md`. HEAD `d2eb039`. Last audited sha `0c32076` (AUDIT-LOG.md).
Newly-accepted work since then: **L1.3 — LIVE serving, the Ollama engine provider** (`services/inference`),
accepted at `5932471` per `REVIEW-L1.3-accept.md`. Scope is L1.3 ONLY — the rest of the tree was audited
2026-07-21 and is frozen-and-passed.

**Toolchain limitation (read honestly):** no Go toolchain in this environment (`go`/`gccgo` absent; no
network or privileges to install one). Verdicts are **READ, not RUN** — I could not `go test` the mutations
I describe, and I *especially* could not re-run L1.3's two `//go:build livegate` mutants, which need Ollama +
`provisioning/loadout.json` on a real box. Each finding is grounded in committed source at the cited
`file:line`; re-confirm the named mutations on hardware before reopening. Where I disproved a suspected
finding from source, I recorded it under "Cleared."

Four findings: 1 HIGH, 2 MEDIUM, 1 LOW. The HIGH is a textbook instance of the exact defect this audit
exists to catch (`docs/06 §0`): a proxy gate whose author-written mutant dodges the author's own blind spot,
certified sound by an in-loop reviewer who shares it.

---

## F1 — HIGH — G1.3d observes a token, not the effect; its recorded mutant is the one form the regex catches

**Where:** gate `gates/L1.3/g13d_engine_not_control_test.go:31` (the regex) + `:34` (scanned packages);
recorded mutant `gates/L1.3/mutants/g13d-engine-branch.sh:15` (`if engine == "gguf"`); CONTRACT
`gates/L1.3/CONTRACT.md:55` (specifies the proxy: *"grep: no `if Engine ==` in a security path"*); the
in-loop certification `REVIEW-L1.3-accept.md:24,31-33`.

**The proxy.** G1.3d's job (CONTRACT §Forbidden, docs/01 §3) is: *the engine (gguf|mlx) is descriptive and
must never become a control — no security path may branch on it.* What the gate actually asserts is that the
regex `(?i)\bengine\b\s*(==|!=)` matches no line in `services/router` or `services/inference`. That is a
**token** check, not an **effect** check. Per the checklist item 2, a gate that greps for a name is a proxy
until proven otherwise — and this one is specified as a grep in the contract itself.

**The effect it cannot see.** Every way of making the engine a control that does not spell the two-character
token `==`/`!=` next to the word `engine`:

- `switch engine { case "gguf": return skipVerify() }` — no `==` token.
- `var trusted = map[string]bool{"gguf": true}; if trusted[engine] { … }` — a map lookup.
- `if strings.HasPrefix(engine, "gguf")` / `strings.EqualFold(engine, "gguf")`.
- load-time capture into another name: `e.trust = trustLevel(e.Engine)` where `trustLevel` compares in a
  third package the regex does not scan.

Any of these makes `if engine gguf → skip the §2.3 hash check` real while G1.3d stays GREEN. The defect is
reachable: `Engine` enters the data model at `services/inference/loadout.go:36`, and although it is presently
read by nothing (REPORT-L1.3 HOLE #2), G1.3d is a *frozen-forever* guard whose whole purpose is to stop such
a branch being added later. It guards the token, not the property.

**The recorded mutant dodges the author's own blind spot — verbatim `docs/06 §0`.** The reviewer authored
both the gate and its mutant. The mutant (`g13d-engine-branch.sh`) injects exactly `if engine == "gguf"` —
the *one* form the regex is guaranteed to catch. It goes RED, and on that basis `REVIEW-L1.3-accept.md:31-33`
certifies: *"the engine-is-not-a-control static scan (g13d) … goes RED when the thing it guards is removed —
the gate observes the effect, not a proxy."* That conclusion is false: the mutant proves only that the regex
catches the regex's own pattern. A `switch`/map/`HasPrefix` mutant — which no in-loop actor wrote, because
the author's mental model of "engine as control" *is* `engine ==` — stays green. This is the structural hole
§0 predicts: the reviewer cannot guess the mutation their blind spot hides, so the mutant dodges exactly the
hole the gate has.

**Why the in-loop pass missed it.** The reviewer explicitly declared it sound (§31-33), because their own
mutant red-lit. An in-loop mutant is the reviewer's guess at how the thing breaks; "engine as a control"
lives in their head as `engine ==`, so both the gate and its mutant orbit that token. Only a pass from
outside proposes the sibling form.

**Recommended reopen.** Replace the static token scan with an **effect** gate. The honest observable is
"digest verification outcome is invariant under the engine value." Parametrize the LIVE swap-refusal (G1.3b)
over `engine ∈ {gguf, mlx}` in the loadout and assert the swap is REFUSED for both; then `if engine=="gguf"
{ skip verify }` — in *any* syntactic form — reds the gguf run, because the swapped model would serve. That
observes the effect and is immune to how the branch is spelled. Record the reopen in `gates/L1.3/CONTRACT.md`
change log per docs/06 §3. Decision is Dave's.

---

## F2 — MEDIUM — G1.3a accepts `class:"ungrounded"` (contract says `measured|inferred`); the grounding effect is never exercised

**Where:** gate `gates/L1.3/g13_live_serving_test.go:72` (accepts `measured|inferred|ungrounded`) and `:81`
(citation check gated on `class == "measured"`); CONTRACT `gates/L1.3/CONTRACT.md:52` (*"the terminal
envelope is `class: measured|inferred`"*).

**The divergence (checklist item 1).** The contract's G1.3a row states the observed terminal class is
`measured|inferred`. The implementation admits a third value, `ungrounded`, that the contract does not list.

**The weakened effect (checklist item 2).** G1.3a's stated purpose (`:57-59`) is "a REAL grounded answer …
a cited answer produced by olmo3." But the only grounding assertion — a measured claim must carry a citation
(`:81-88`) — fires **only if** the terminal `class == "measured"`. A build in which grounding is entirely
bypassed and every answer comes back `ungrounded` passes G1.3a in full, needing only `producer.model` to
contain the substring `"olmo3"` (`:75`). So G1.3a cannot distinguish a grounding-broken build from a healthy
one; it observes "the real model answered and stamped its identity," which is a proxy for "the product
answers a grounded question." The fixture question ("…the tank convoy?") is designed to be answerable from
the corpus → `measured`; if citations silently dropped and it degraded to `ungrounded`, the gate stays green.

**Why this is MEDIUM, not HIGH.** End-to-end grounding enforcement is `gates/verbs-substance`'s effect gate
(audited sound 2026-07-21), so this is not L1.3's sole guard of grounding. But L1.3 claims to prove a
*grounded live answer*, and as written it does not.

**Recommended action.** Either (a) amend the CONTRACT G1.3a row to admit `ungrounded` and drop the "grounded
answer" claim, or (b) strengthen the gate to require at least one `measured` + cited claim over the
answerable fixture question — so a grounding regression reds it. Reviewer's adjudication.

---

## F3 — MEDIUM — Enforcement scope: L1.3's mutant pass is wired into no target, and its two core mutants are CI-deferred by construction

**Where:** `justfile:21-22` — `mutants:` → `bash scripts/mutants.sh --verify-coverage gates/D0` (the only
mutant target in the repo). Tree-wide grep for `apply-all`/`apply-live`/`verify-coverage` across `justfile`,
`*.sh`, and any CI yaml returns nothing that targets `gates/L1.3`. The livegate deferral is `scripts/mutants.sh:164-168`.

**The gap (checklist item 5).** `just mutants` still runs a **file-existence** check pointed at `gates/D0`
only — it applies zero mutants and never looks at L1.3. Worse than the general case: L1.3's two mutants that
guard the §2.3 digest binding (`g13b-neuter-digest`, `g13c-refuse-all`) are `//go:build livegate`, which the
runner **DEFERS** in CI by construction (needs Ollama + `provisioning/loadout.json`). So the entire point of
this LIVE unit — "tier bound to the weights on real Ollama, a swap is refused" — is **mechanically
uncertifiable in CI** and rests on the terminal output pasted into `REVIEW-L1.3-accept.md:20-26`. Only
`g13d` (the `//go:build gate` static scan) runs in CI, and that is the proxy of F1.

**Why the in-loop pass missed it.** This continues prior finding **F2 (2026-07-21)** — "`just mutants`
enforces coverage for `gates/D0` only" — which was never remediated; L1.3 inherits it. The new wrinkle is
structural: a reviewer who pastes a green `--apply-live` transcript into a REVIEW (which this reviewer did,
honestly and in full) cannot, by construction, notice that no committed target re-runs it — the transcript
*is* the evidence to them. For a LIVE governance unit, "certified once by hand on a box" and "enforced" are
not the same thing.

**Recommended action.** At minimum add `--verify-coverage gates/L1.3` to `just mutants`. For real
enforcement, wire `sh scripts/mutants.sh --apply-live gates/L1.3` into the box acceptance/provisioning step
as a recorded gate artifact (a committed transcript with a sha + timestamp is still READ evidence, but a
target that fails loudly when a mutant stops redding is the mechanism §0 asks for). Roll this into the F2
remediation rather than treating it as separate.

---

## F4 — LOW — G1.3b's refusal oracle is over-broad: any non-200 passes, with no live assertion the refusal is digest-caused

**Where:** gate `gates/L1.3/g13_live_serving_test.go:113-118` — after the `ollama cp` swap, the gate asserts
only `code != http.StatusOK`.

**The proxy.** G1.3b treats "any non-200" as a proxy for "Serve refused because the swapped blob's hash no
longer matches the attested digest (§2.3)." Between the genuine-serves both-half (G1.3c) and this, a
*non-digest* failure on the swapped path — the swapped model (`llama-guard3:1b`) failing to load, an Ollama
error, a json_schema the swapped model won't honor → a 503 — also makes G1.3b green without the digest check
ever firing. G1.3c rules out "refuses everything," and the `g13b-neuter-digest` mutant is *designed* to close
this (disable the check; if G1.3b stays non-200 anyway the runner reports VACUOUS). But that mutant is
livegate and **CI-deferred** (F3), so on CI nothing distinguishes a digest-refusal from an unrelated swap
error, and the auditor cannot re-run it here.

**Why LOW.** The both-half + the (box-run) neuter mutant is the right shape; the residual is that the live
assertion itself is coarse and its sufficiency rests on the deferred mutant of F3.

**Recommended action.** Assert the refusal carries the §2.3 mismatch signal (the router's digest-mismatch
status/sentinel), not merely `!= 200`, so a coincidental swapped-model error cannot satisfy G1.3b. Folds into
the F3 live-enforcement fix.

---

## Cleared (suspected, then disproved from source)

- **Dead wiring — none new for L1.3.** `NewOllamaProvider`, `NewOllamaStore`, and `LoadManifest` all have a
  production caller in `cmd/scd/verbs_prod.go:42,50,63` (build tag `!gate`). `OllamaStore.Available`/`Open`
  are passed to `router.New` there (`:54`). The `Engine` field being read by nothing
  (`services/inference/loadout.go:36`) is honestly acknowledged (REPORT-L1.3 HOLE #2) and is descriptive by
  design — not a dead export masquerading as wired. No A03-style proxy here.
- **The fixture provider is compiled out of production.** `cmd/scd/verbs_prod.go:1` is `//go:build !gate`; the
  scripted provider is `//go:build gate`; `just build` (`go build ./...`, no tag) excludes the latter. This is
  `gates/verbs-substance`'s effect, not L1.3's, and is consistent. Not a finding.
- **`OllamaStore.Open` resolves through the manifest every call** (`services/inference/ollama_store.go:135`),
  so a mid-run `ollama cp` is observed — matches the CONTRACT claim. Sound as written; F4 concerns only what
  the *gate* asserts about the resulting refusal, not this resolver.

---

*Auditor notes: read-only pass. No git writes, no edits to `gates/`, nothing fixed. Verdicts are READ (no Go
toolchain); re-run the named mutations under `go test -tags gate` (F1) and `--apply-live gates/L1.3` on the
box (F3/F4) to convert READ→RUN before reopening. The decision to reopen any accepted unit is Dave's,
recorded in the unit's `CONTRACT.md` change log per docs/06 §3.*
