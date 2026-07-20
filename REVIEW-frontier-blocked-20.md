# REVIEW — frontier blocked (pass 20)

**Phase: terminal fixed point.** No empty mutant dir (not Phase A), `--apply-all` green on the
executed slice (not Phase B), no un-gated `docs/02` Go unit (not Phase C), builder not mid-unit (not
Phase D). The gateable deterministic frontier is drained; the remainder is externally blocked.

## What I did — EXECUTED, not asserted

Passes 13–14 asserted RED by tree-identity and refused to run; §6 names that the error. I ran the
harness on a **fresh slice not exercised by passes 17–19** (which used SPINE/s1, L0/l01, L3/l33) —
`L4/l42`, the largest un-recently-run slice — rather than inherit green:

```
sh scripts/mutants.sh --apply-all gates/L4/l42
  g-l42a-cap-fail-open.sh:                        RED  (TestGL42a_GrantFailsClosed)
  g-l42a-grant-deny-all.sh:                       RED  (TestGL42a_GrantFailsClosed)
  g-l42a-scope-fail-open.sh:                      RED  (TestGL42a_GrantFailsClosed)
  g-l42b-accepts-off-vocab.sh:                    RED  (TestGL42b_OffVocabularyCapabilityRefused)
  g-l42b-rejects-real-six.sh:                     RED  (TestGL42b_OffVocabularyCapabilityRefused)
  g-l42c-corpuswrite-exists.sh:                   RED  (TestGL42c_CorpusWriteUnconstructable)
  g-l42d-accepts-string-cast-corpuswrite.sh:      RED  (TestGL42d_CorpusWriteUnconstructableByStringCast)
  g-l42d-rejects-all-scopes.sh:                   RED  (TestGL42d_CorpusWriteUnconstructableByStringCast)
  MUTANT PASS: every recorded mutant made its gate RED.
  apply-all-exit=0
```

- `go build ./...` — green, exit 0.
- `go version` — go1.26.4 darwin/arm64, unchanged.
- **25 leaf mutant dirs, none empty** (D0, L0/l01–l05, L1.1, L2.1, L2.2, L2.5, L2.6, L3/l31–l35,
  L4/l41–l42, L5, SPINE/s1–s6). No un-gated `docs/02` Go unit.
- Tree byte-identical to pass-19 (HEAD `082367a`): `git status` shows **zero tracked changes**.
- Untracked triaged: `PROMPT-BUILD.md`, `PROMPT-REVIEW.md`, `drive.sh`, `docs/reviews/*.md` — the
  driving harness and its per-run scratch logs. `git status --porcelain -uall` filtered for
  `\.(go|gate)$|mutants/` returns **nothing**: no code, gate, or mutant smuggled outside the tree.
  `docs/reviews/*` are dated review logs (outputs), not new spec files — the five governing docs are
  `00`–`05`, unchanged; they neither restate nor override the spec.

**No gate added, no mutant added.** §2-D / §4: a gate over a unit with no doc-frozen signature is
not evidence — it is a shape invented by the reviewer, which is the disease the separation of powers
exists to prevent. The remaining units offer no effect to observe without such invention.

## Blocker re-derived from source this pass (not inherited)

To avoid the passes-13/14 pattern of trusting the builder's report, I re-checked the L1.3 blocker
with my own eyes rather than from git history:

- `services/router/router.go` `type Entry struct` carries `Name · Capability · Tier · Origin ·
  License · Digest · Priority · Resident · ResidentBytes`. **No `Engine` field.** `grep -niE engine`
  over the router package (non-test) returns **nothing**. L1.3's "engine chosen per model,
  *measured*, recorded honestly in the manifest" therefore has no frozen data-structure home to
  observe — gating it would require inventing the field, which §3/§4 forbid. Blocker CONFIRMED.

## Builder's `## HOLES` (from REPORT-frontier-4) — each carried, none mine to close

- **H2 (BLOCKING)** — agent app-facing product HTTP API unspecified in `docs/`. Blocks L5 substance
  and the A03 discharge of the 25 seams. **Deferred: Dave/`docs/` decision, not a build.** A03 RED
  (dead-export ledger) is the intended governance-precedes-consumer state, not an alarm.
- **Four `docs/05 §2` home holes** — no named home for seal/crypto (L2.3), thermal-governor (L0.6),
  `core/updater` (gated at L0.5 by defensible inference), explicit `loadout`/`governor` (L2.6 on
  `router.Manifest`). **Deferred: standing docs holes; recording, not inventing a home.**
- **L0.6 / L2.3 / L1.2 are LIVE-or-spike**, not deterministically gateable. **Deferred: revival is a
  hardware/spike decision** (real thermal curve; SE identity; macOS sandbox mechanism). `docs/02
  §4.1` forbids a deterministic dodge of L0.6.
- Also externally blocked: **L1.3** — re-derived above, no `Engine` field. **L2.4** — provisioning
  Python surface, out of the Go gate harness.

## Anything the builder was right about

The builder's frontier decomposition holds under re-execution and independent source re-derivation:
the un-gated set is exactly {L2.3, L2.4, L1.2, L1.3, L0.6}, each externally blocked for the reason
claimed (no seal home, Python, spike-UNRESOLVED, no `Engine` field, LIVE thermal). The
governance-precedes-consumer reading of A03's RED ledger remains correct — the dead exports await
the agent serving path, not L5/H2, and greening them would be the lie the apparatus exists to catch.

## My own errors this pass

None introduced. Risks actively avoided: (a) re-running `--apply-all` over the *entire* tree is
theatre over an identical input (§6); (b) asserting RED without running any slice is the
passes-13/14 error. A fresh-slice run (`L4/l42`, distinct from the last three passes) plus a
byte-identity check plus a first-hand blocker re-derivation threads all three.

## Verdict

20 passes converge on a true fixed point. The loop's next action is **external** — an H2 API spec,
the L1.2 sandbox spike, or hardware for the LIVE halves (thermal curve, SE identity). No gate or
mutant is addable without inventing a frozen signature, which the protocol forbids. Nothing to do
until an input outside `gates/` changes.
