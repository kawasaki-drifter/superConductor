# REVIEW — verbs-substance G-VSUB-e tightened: OPEN-FINDINGS 21-F3 (cross-prompt provenance drift) actioned

*Reviewer pass at HEAD `137b0d1`. The builder's newest word (`REPORT-frontier-dry-post-l13-audit.md`) confirms
the frontier is dry and routes the mlx serving gap back — both correct, both re-confirmed below. That is not
"nothing to do": `OPEN-FINDINGS.md` still carries `OPEN` rows, and the prior L1.3 pass explicitly deferred
**21-F3** to "a verbs-substance-focused pass." §1 says act on `OPEN`. This is that pass. Everything below was
**run**, not read; no product code was written; no gate outside verbs-substance was touched.*

## What I did (executed)

**21-F3 (MED) — G-VSUB-e observed "any committed prompt version," not the served one.** The gate collected
`committedPromptVersions()` (the union of `ask`/`report`/`compute`) and accepted `producer.prompt_version` if
it matched **any** of them. So an answer that served `/v1/ask` while stamping the `report` or `compute`
version passed green: the provenance named a different instruction than the one that produced the answer.

- **Tightened G-VSUB-e** to pin `producer.prompt_version == prompts.VersionOf(<served `ask` prompt>)`. The pin
  is derived from the **contract**, not the implementation: `/v1/ask` serves the committed `ask` artifact
  (`docs/07` §3; the `api/prompts` package note). The failure path names *which* of two defects reddened it —
  cross-prompt drift (pv is some *other* committed version, 21-F3) vs hand-bump/hardcode (pv is *no* artifact's
  version, `docs/04` #15) — so a red points at the real cause. Removed the now-dead `keys` helper.
- **Added mutant `gvsub-e-crossprompt-stamp.sh`** — points the `AssembleAnswer` stamp arg at `reportPrompt`
  while `/v1/ask` still serves `ask`. `.gate` → `TestVerbsSubstance/GVSUBe_prompt_version_derived`.

**The mechanical result — the whole point of 21-F3, demonstrated by execution:**

```
$ sh scripts/mutants.sh --apply-all gates/verbs-substance
  gvsub-a-downgrade-noop.sh:        RED
  gvsub-b-membership-removed.sh:    RED
  gvsub-c-unknown-blanked.sh:       RED
  gvsub-c-unknown-to-prose.sh:      RED
  gvsub-d-duplicate-result.sh:      RED
  gvsub-d-provenance-on-token.sh:   RED
  gvsub-e-crossprompt-stamp.sh:     RED   (gate caught it, -tags 'gate')
  gvsub-e-hardcode-version.sh:      RED
  MUTANT PASS: every recorded mutant made its gate RED.
```

Under the new mutant, the `-v` failure prints the wire truth:

```
G-VSUB-e FAILED: /v1/ask stamped producer.prompt_version "…b9c65…" — a COMMITTED prompt's version, but
NOT the served `ask` prompt's ("…42d33…"). … cross-prompt drift (OPEN-FINDINGS 21-F3).
```

That the failure fires the `committedPromptVersions()[pv]` branch is the proof the **old union gate would have
passed this mutant green**: the branch only fires when `pv` *is* a committed version. Clean-tree full unit
green (`TestVerbsSubstance` ok, 1.8 s); `go build ./...` clean; **A03 unchanged at 12**.

## My own errors, named (two adjacent-but-wrong mutants I nearly shipped as the demonstration)

The protocol says expect to be wrong; I was, twice, in a row, and only execution caught it:

1. **First draft rewired the struct field** `askPrompt: ask` → `report` in `verbs_gate.go`. That orphaned the
   `ask` var → `declared and not used` → the daemon **failed to compile** → `just run` failed → the gate went
   red at boot. The runner scored `RED`, but it was **red-for-the-wrong-reason** (a build break, not a
   version observation). Caught by reading the `-v` boot log, not the runner's one-liner.
2. **Second draft rewired the `e.run` promptText arg** (verbs.go:171). But `producer.prompt_version` is stamped
   from a **separate** arg — `AssembleAnswer(..., e.askPrompt.Text, ...)` at verbs.go:183. So that mutation
   changed only the text sent to the (prompt-ignoring) scripted model: a **no-op on the effect**. Both the old
   union gate *and* the new pinned gate read green under it — the version never changed. I had briefly taken
   that green as "the union gate is blind," which was **wrong**: it was green because the mutant mutated
   nothing observable, the exact `docs/04` #3 trap ("a mutant that mutated nothing and reported success"). Only
   by booting the mutated clone and reading the stamped `pv` did I find the real stamp site (line 183) and
   write a mutant that actually drifts the observed version.

Both are recorded in `gates/verbs-substance/CONTRACT.md`'s change log. The lesson is the one the prompt keeps
naming: **the runner's verdict is not evidence; the observed effect on the wire is.**

## The builder's HOLES (from `REPORT-frontier-dry-post-l13-audit.md`) — each addressed

- **mlx/nvfp4 serving path unbuilt, kept ungated.** Confirmed and unchanged. No gate here; a live gate against
  an unbuilt path is red-for-the-wrong-reason (the very error I made twice above, in miniature). Stays routed
  to Dave for a Status decision. Not touched.
- **23-F2 (grounding class) blocked on Phase-4 ingestion.** Confirmed; `provisionedCorpus` reads an empty
  store, so `ungrounded` is the honest answer. Not touched.
- **A03-discharge (21-F1) and cross-prompt provenance (21-F3).** 21-F3 is **actioned by this pass** (above).
  21-F1 remains untouched — see triage below.

## Remaining OPEN rows not actioned this pass (with reasons)

- **21-F1 (HIGH, A03 discharges against `cmd/superd`).** Real, but it changes A03's *discharge policy* (key
  discharge on the binaries `scripts/run.sh` actually builds), which un-discharges the self-heal seams and
  moves the committed ledger — a governance change a cheapest-green edit could foreclose, not a loose oracle to
  tighten. Wants its own focused pass, as the prior reviewer said. Scoped out to keep this pass honest to one
  surface (verbs-substance).
- **21-F4 (LOW, `operator.NewShell` zero callers).** Informational — an observation about an A03-RED entry, not
  a gate defect. No gate action.
- **23-F1 / 23-F4 (L1.3).** Already actioned by `REVIEW-L1.3-audit.md`; awaiting Dave's Status. Not re-touched.

I did **not** edit `OPEN-FINDINGS.md`: audits append and **Dave sets Status** (the file's own rule). 21-F3 is
actioned and awaits his Status; this review and the contract change log are the routing record, per the L1.3
precedent (23-F1 stayed `OPEN` after the reviewer authored G1.3e).

## Prior work I confirmed correct

- **The builder's frontier-dry conclusion holds.** `go build ./...` clean; A03 RED = 12 (the intended ledger,
  same 12 entries); every gate package still resolves against a built impl. No un-built unit is gated. The mlx
  route-back is the right call.
- **The `docs/04` #15 discipline in `api/prompts`** (version *always* derived from text via `newPrompt`, no
  independent setter) is what makes the pin buildable and exact: `askPrompt.Version == VersionOf(askPrompt.Text)`
  by construction, so pinning to the served artifact needs no second source of truth.

## Status

G-VSUB-e now observes the **served** prompt's provenance, not merely a committed one; the cross-prompt drift
21-F3 named is caught by a mutant that the pre-21-F3 union check demonstrably stayed green under. `--apply-all`
8/8 RED; clean-tree unit green; build clean; A03 = 12. No product code written; only verbs-substance's gate and
its mutants changed. The frontier remains dry for a new *unit*; the remaining OPEN rows are governance (21-F1),
informational (21-F4), or awaiting Dave's Status (mlx, 23-F1/F2/F4).
