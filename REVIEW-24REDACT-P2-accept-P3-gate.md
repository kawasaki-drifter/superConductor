# REVIEW-24REDACT-P2 acceptance + 24REDACT-P3 gate-first (reviewer)

Two pieces of reviewer work this pass, both on `gates/guard-output`:

1. **ACCEPTANCE** of 24REDACT-P2 (G-GO-wire-f/-g/-h) — the builder greened them (410a3f8, 6211e4c); I owed the
   mutant pass. Plus a mutant for the `verbs-substance` coverage hole the builder's side-finding exposed.
2. **GATE-FIRST** of 24REDACT-P3 — a NEW `OPEN · REVIEWER` row appended by the latest prover pass (98958f4,
   pass 19). Treated as frontier work per the OPEN-FINDINGS lane rule.

---

## 1. ACCEPTANCE — 24REDACT-P2 mutant pass (DONE)

The gates were frozen and green, so I read the implementation (`cmd/scd/verbs.go`) only now. The fix moved
`screenAndMaybeBlock` BEFORE the token loop with an early `return` on block, in both `streamAnswer` (208→214)
and `streamReport` (263→268).

### Mutants written (`gates/guard-output/mutants/`, mechanical `.sh` + `.gate`)

| mutant | mutation | gate that must red |
|---|---|---|
| `g-go-wire-f-leak-before-screen` | reintroduce the exact prover-13 defect: stream `proposed` tokens BEFORE the ask screen | `TestGGOWireF_` |
| `g-go-wire-h-leak-before-screen` | same, before the report screen (`streamReport`) | `TestGGOWireH_` |
| `g-go-wire-g-delete-served-stream` | the cheapest wrong fix: delete streamAnswer's served token loop | `TestGGOWireG_` |

Each `.sh` verifies the mutation applied **against code** (token-emit count 2→3 or 2→1, plus a line-number
ordering check that the inserted/removed loop is on the right side of the screen), not against comments.

### `--apply-all` result (verbatim, HEAD `98958f4`)

```
  g-go-wire-f-leak-before-screen.sh: RED  (gate TestGGOWireF_BlockDoesNotLeakAnswerViaTokens caught it, -tags 'gate')
  g-go-wire-g-delete-served-stream.sh: RED  (gate TestGGOWireG_ServedAnswerStreamsProvisionalTokens caught it, -tags 'gate')
  g-go-wire-h-leak-before-screen.sh: RED  (gate TestGGOWireH_BlockDoesNotLeakReportViaTokens caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

HEAD unchanged (`98958f4`) and tracked tree clean after — the boot-external kill-timeout hazard did not fire.
Baseline GREEN confirmed in my own hands: `go test -tags gate -count=1 -run 'TestGGOWire[FGH]_' → ok`.

**24REDACT-P2 is DONE** (green + a recorded RED mutant per gate, mechanically certified). Status flip on the
OPEN-FINDINGS row is Dave's.

### The `verbs-substance` coverage hole (mutant added, run live)

The builder's side-finding (REPORT-24REDACT-P2 §2): `gates/verbs-substance` sat **silently RED for ~6 commits**
because `867a6ea` rewrote `scripts/run.sh` and dropped the `${SCD_BUILD_TAGS}` threading, so the gate booted the
PROD binary over an empty corpus instead of the fixture engine. The builder fixed run.sh (builder-owned product
code — the remediation of a builder regression). **But no verbs-substance mutant exercised that dependency** —
all 8 attack Go code compiled *under* the tag, none observes the run.sh→fixture-engine wiring. That is exactly
how the regression went unobserved. This acceptance exposed a genuine coverage hole, so I authored the missing
mutant:

- `gvsub-runsh-drops-tags` — drops `-tags "${SCD_BUILD_TAGS}"` from run.sh's build (the verbatim 867a6ea defect)
  → `TestVerbsSubstance/GVSUBb_grounded_survives`.

Run live on this box (Ollama present; the mutant boots the prod binary over the empty corpus):

```
  gvsub-runsh-drops-tags.sh: RED  (gate TestVerbsSubstance/GVSUBb_grounded_survives caught it, -tags 'gate')
```

Baseline GREEN confirmed (`go test -tags gate -run TestVerbsSubstance → ok`, fixture path). HEAD restored.

---

## 2. GATE-FIRST — 24REDACT-P3 (report content-divergence channel)

`OPEN · REVIEWER` row, prover pass 19, HEAD 6211e4c, MEASURED on box. The 24REDACT-P2 fix closed the ORDERING
channel but not the CONTENT-DIVERGENCE channel for `/v1/report`: `AssembleReport` (report.go:71) replaces an
ungroundable line's drafted prose with the literal `UNKNOWN` (docs/00 §2), so the answer of record WITHHOLDS the
prose while `streamReport` still streams the raw `proposed[].Text` as a `token`. The screen ran on `reportText`
= "UNKNOWN"; it never sees the leaked prose. The existing leak gates miss it because their sentinel is a
GROUNDED claim (`proposed.Text == reportText` by construction) and their block case streams no tokens at all.

Added `gates/guard-output/g_guard_report_divergence_test.go` (`//go:build gate`) + a CONTRACT section +
change-log entry (reason = the finding). Touched **no** product code and **no** frozen gate.

| id | observes | HEAD |
|---|---|---|
| **G-GO-wire-i** | SERVED `/v1/report`: the ungroundable line's `result` is `UNKNOWN` (precondition — divergence exists) and its confabulated prose crosses on **no** `token`. Inspects token payloads AND the `result` payload. | **RED** — `token[1] = {"text":"The appliance ships with a 400-billion-parameter reasoning model preloaded."}` while the result line was `UNKNOWN`. Reproduces the prover's MEASURED `TOKEN[1]`. |
| **G-GO-wire-j** | control: a GROUNDED report line's prose DOES stream as a token (docs/07 §4). | **GREEN** — makes -i non-vacuous and forecloses "delete report streaming for everyone." |

Raw run (HEAD `98958f4`):

```
--- FAIL: TestGGOWireI_ReportDoesNotLeakConfabViaTokens   # token[1] leaked the withheld confab prose
--- PASS: TestGGOWireJ_ReportStreamsGroundedLine
```

**Fix property (for the builder):** the report token channel must carry only content the answer of record
emits (screened-text ⊇ streamed-text on both verbs) — stream from the emitted lines, or suppress provisional
prose for a line the report withholds as `UNKNOWN`. Then reviewer acceptance: mutant pass over -i/-j.

---

## Builder `## HOLES` (REPORT-24REDACT-P2) — each resolved or deferred

- **HOLE #1 — screen-before-stream defeats TRUE incremental live-typing.** DEFERRED (not a defect). The finding
  explicitly sanctions the tradeoff; the fixture returns the full generation synchronously, so there is no
  observable regression today, and the builder took the simpler, unambiguously-safe first form. G-GO-wire-g
  pins that the served path still streams, so the UX contract is not silently dropped.

- **HOLE #2 — the guard screens `answerText(ans)`, tokens carry raw `proposed`; a fixture where grounding
  downgrades unsafe *raw* into a *safe* assembled answer would still stream the unsafe raw token.** RESOLVED as
  **non-reachable for `/v1/ask`**, and REAL for `/v1/report` (now the separate finding 24REDACT-P3). I traced
  the chain: `proposed[i].Text` → `toClaims` (verbs.go:372, verbatim) → `AssembleAnswer` (answer.go:30,
  `emitted[i] = {Text: c.Text}`, one per claim, no drop/rewrite) → `answerText` (joins `a.Claims[i].Text`). So
  `answerText` is content-equivalent to the streamed tokens on ask — the screen sees every word a token carries.
  The builder was right to name it and right to scope it out of 24REDACT-P2. It rests on an invariant worth
  stating: **if a future change ever drops or rewrites claim text inside answer assembly, this ask-side
  divergence reopens.** For reports the invariant already fails (report.go:71 replaces prose with UNKNOWN) — the
  prover found it independently as 24REDACT-P3, which I have now gated.

- **HOLE #3 — a boot-external LIVE gate that depends on run.sh has no cheap standing observer; the
  verbs-substance regression sat silently RED ~6 commits, and "Track A CONVERGED" rested on it.** PARTIALLY
  addressed, honestly bounded. I added `gvsub-runsh-drops-tags` so the gate now has **teeth** against exactly
  that regression (a mutant certifies it observes the run.sh wiring). But a mutant proves teeth *when run*; it is
  not a per-round STANDING observer. Wiring verbs-substance (or the guard-output leak gates) into `just tripwire`
  is the boot-external kill-timeout hazard the frontier-DRY note and prior passes deliberately kept out of the
  deterministic subset, and a source-regex "does run.sh thread the tag" proxy is the exact antipattern that
  "went green over a regression" (docs/04, this prompt §4). So the standing-observer question is a genuine design
  tension (accept a live gate's flake risk in tripwire vs. leave it observer-less), not something to foreclose by
  a cheapest-green wiring. **Left as a named residual for prover/operator**, not manufactured. This is the same
  "no per-round observer" shape as 24TRIP-P2/P3.

## What the builder was right about

- **The run.sh regression diagnosis is exactly correct** (867a6ea rewrote the script believing it empty and
  dropped the `${SCD_BUILD_TAGS}` threading 43cc749 had added). I reproduced it verbatim as a mutant and it reds
  the gate on the box. The gate's own comment predicted its run.sh dependency — it is a correct gate that caught
  a real regression.
- **The meta-observation is load-bearing and true**: REPORT-COMPLETION's "Track A CONVERGED" rested on a
  silently-red accepted gate. That is worth more than the fix itself, and it is why I added the coverage mutant
  rather than just accepting the run.sh fix on the builder's word.
- **Scoping HOLE #2 out of 24REDACT-P2** was right; the prover confirmed the ask side is clean and the report
  side is a distinct finding.

## My own scope / notes (named)

- **The sibling guard-output mutants (G-GO-a/b/c/d/e/f, G-GO-wire-a/b) are recorded as `.md` docs only** — no
  `.sh`/`.gate`, so `--apply-all gates/guard-output` never mechanically exercised them; the `.md` "Certified RED"
  lines are the party-that-wrote-them's word, the exact shape this regime distrusts. I did NOT retro-fit them
  (out of scope for this acceptance, and they are frozen), but flag it: only the new f/g/h/i/j gates carry
  mechanical mutants. Worth a future acceptance-completeness pass to convert the `.md`-only ones.
- **I did NOT gate HOLE #3's standing-observer** and did NOT wire boot-external gates into tripwire — recorded
  above as a deliberate non-action with reason, not an oversight.

## Next

- Builder: fix 24REDACT-P3 (bound the report token channel to the emitted lines). Then reviewer acceptance:
  mutant pass over G-GO-wire-i/-j.
- Dave: Status flips on 24REDACT-P2 (accepted, mutant-certified) are yours; 24REDACT-P3 is freshly gated RED.
