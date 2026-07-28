# REVIEW-24REDACT-P3 acceptance + 24REC-P3 gate-first (reviewer)

Two pieces of reviewer work this pass:

1. **ACCEPTANCE** of 24REDACT-P3 (G-GO-wire-i/-j) — the builder greened them (`191377d`); I owed the mutant pass.
2. **GATE-FIRST** of 24REC-P3 — the newest `OPEN · REVIEWER` row (prover pass 7 round 7, `2b74158` = HEAD),
   treated as frontier work per the OPEN-FINDINGS lane rule.

The other OPEN·REVIEWER rows (24PROV-P2 pass 16, 24TRIP-P3 pass 17) are **already gated + built + accepted**
(`gates/provision-reopen` G-REOPEN-a…g with a populated `mutants/`; commits `69a5b9f`→`d489cbe`→acceptance) and
await only Dave's Status flip — not re-litigated here. 24REC-P3 is the only un-gated live reviewer row.

---

## 1. ACCEPTANCE — 24REDACT-P3 mutant pass (DONE)

Gates frozen and green, so I read the implementation (`cmd/scd/verbs.go` `streamReport`) only now. The fix
guards the report token loop by index: `for i, c := range proposed { if rep.Lines[i].Text == agent.Unknown {
continue }; sw.event("token", …) }` — so a line the answer of record withholds as UNKNOWN is suppressed on the
token channel too (screened-text ⊇ streamed-text on the report verb).

### Mutants written (`gates/guard-output/mutants/`, mechanical `.sh` + `.gate`)

| mutant | mutation | gate that must red |
|---|---|---|
| `g-go-wire-i-leak-withheld-line` | drop the `agent.Unknown` guard (`for i,`→`for _,`), restoring the raw pre-fix stream — the exact 24REDACT-P3 defect | `TestGGOWireI_` |
| `g-go-wire-j-delete-report-stream` | the cheapest wrong "fix": delete the whole streamReport token loop | `TestGGOWireJ_` |

Each `.sh` verifies against **code**, not comments: -i asserts the `rep.Lines[i].Text == agent.Unknown` guard
count went 1→0 while a report loop still streams after the report screen and the token-emit count stays 2; -j
asserts the token-emit count went 2→1, the guard is gone with the loop, and the surviving emit is streamAnswer's
(before the report screen). Both apply cleanly and the mutated binary builds.

### `--apply-all` result (verbatim, HEAD `2b74158`)

```
  g-go-wire-f-leak-before-screen.sh: RED  (gate TestGGOWireF_BlockDoesNotLeakAnswerViaTokens caught it, -tags 'gate')
  g-go-wire-g-delete-served-stream.sh: RED  (gate TestGGOWireG_ServedAnswerStreamsProvisionalTokens caught it, -tags 'gate')
  g-go-wire-h-leak-before-screen.sh: RED  (gate TestGGOWireH_BlockDoesNotLeakReportViaTokens caught it, -tags 'gate')
  g-go-wire-i-leak-withheld-line.sh: RED  (gate TestGGOWireI_ReportDoesNotLeakConfabViaTokens caught it, -tags 'gate')
  g-go-wire-j-delete-report-stream.sh: RED  (gate TestGGOWireJ_ReportStreamsGroundedLine caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

HEAD unchanged (`2b74158`) and tracked tree clean after (the boot-external kill-timeout hazard did not fire).
Baseline i/j GREEN in my own hands: `go test -tags gate -count=1 -run 'TestGGOWire[IJ]_' → ok`. The f/g/h
(24REDACT-P2) mutants re-certified RED in the same sweep.

**24REDACT-P3 is DONE** (green + a recorded RED mutant per gate, mechanically certified). Status flip is Dave's.

### The non-vacuity that mattered: -i reds ONLY the teeth, -j only the control

`g-go-wire-i` (drop the guard, raw stream) reds `TestGGOWireI_` (the withheld confab prose leaks) while leaving
`TestGGOWireJ_` **green** — raw streaming still carries a grounded line's prose. That is the whole point of the
gate pair: -i observes the *divergence* (withheld line leaks), not merely "tokens stream." A mutant that redded
both would mean -i was just re-testing -j. It doesn't.

---

## 2. GATE-FIRST — 24REC-P3 (keyed anchor: DELETE defeats it, not just FORGE)

`OPEN · REVIEWER` row, prover pass 7 round 7, HEAD `191377d`, MEASURED on box. The AUTHENTICATED record anchor
(24REC-P2 / 24WIRE-P1) defeats a *forged* anchor but not a *deleted* one on a KEYED store — and the keyed store
is the **production** sealed path (`provision.go:163` is a live `InstallAnchorKey` caller). `VerifyRecord`'s
`!present` branch (`record_chain.go:280-287`) adjudicates anchor-absence *before* the MAC is ever read and never
consults `s.anchorKey`, so `DROP TABLE record; DROP TABLE record_anchor` → reopen-keyed → `present=false,
count=0` → returns nil: N authenticated rows destroyed, reads byte-cold. The 2026-07-27 "defeats a both-rewrites
attacker" closure (CONTRACT change log + `record_chain.go:56` + `sealed_open.go:28`) is overstated for this case.

Added `gates/L2.2/g_l22i_keyed_anchor_delete_test.go` (`//go:build gate`) + a CONTRACT change-log entry. Touched
**no** product code and **no** frozen gate (G-L22h untouched — it drops `record` and *leaves* `record_anchor`,
the surviving-anchor case that never reaches the `!present && count==0` short-circuit).

| id | observes | HEAD |
|---|---|---|
| **TestG_L22i_KeyedDropBothDetected** (teeth) | KEYED store, N rows, DROP BOTH tables, reopen keyed → `VerifyRecord` must refuse | **RED** — returns nil, reads cold (reproduces the prover's MEASURED keyed clean-cold) |
| **TestG_L22i_ColdKeyedVerifiesClean** (control) | a genuinely-cold KEYED store (zero appends) must verify CLEAN | **GREEN** — forecloses the over-broad "keyed && !present ⇒ refuse" brick |
| **TestG_L22i_KeyedDropRecordOnlyDetected** (control) | drop ONLY record (anchor survives) on a KEYED store still detected | **GREEN** — the fix must not weaken the surviving-anchor cross-check |

Raw run (HEAD `2b74158`, full L2.2 suite): every G22a–g + all five G-L22h PASS, `TestG_L22i_KeyedDropBothDetected`
FAIL, the two G-L22i controls PASS.

**Why the two controls are load-bearing, not decoration:** the teeth says "wiped keyed ⇒ refuse"; the cold
control says "cold keyed ⇒ clean." The *only* implementation that satisfies both is a genesis anchor persisted at
keying (so a cold keyed store carries `present=true, count=0` while a wiped one carries `present=false`). The gate
pair therefore **forces the fix shape by effect** — exactly the finding's fix property — without my dictating a
line of it. A builder who "greens" the teeth by refusing on anchor-absence unconditionally reds the cold control
(bricks a never-fired box, docs/00 §3); one who greens it by nuking the anchor cross-check reds drop-record-only.

**Fix property (for the builder):** write a genesis anchor (count=0, MAC'd) at `InstallAnchorKey`/migrate-when-keyed
so `present==false` while a key is installed is tamper, not cold. Also correct the overstated claims at
`record_chain.go:56`, `sealed_open.go:28`, and the 24REC-P2 CONTRACT closure note (docs/06 §3) — those are
product/doc edits I must not make. This is the route-independent root cause of OPEN **24PROV-P2** (same `!present`
branch, reached via the online-reopen route); the genesis anchor closes both. Then reviewer acceptance: mutant
pass over the three G-L22i tests.

---

## Builder `## HOLES` (REPORT-24REDACT-P3) — each resolved or deferred

- **HOLE (ask-side invariant is incidental, not structural).** DEFERRED, correctly. Ask is safe today only
  because `AssembleAnswer` keeps each claim's Text 1:1 (answer.go:30) — I re-traced this in the P2 acceptance
  (HOLE #2 there) and the prover confirmed it. The builder was right NOT to add the `agent.Unknown` guard to
  streamAnswer: there is no divergence to suppress on ask, so such a guard would be a control that never bites —
  the "gate mints agreeing inputs" antipattern. Named as a real residual: *if a future change ever drops or
  rewrites claim text inside answer assembly, the ask token channel reopens the same divergence.* A gate that
  forces the ask-side invariant (a fixture where answer assembly rewrites a claim's text) would make it
  structural — a legitimate future frontier, not something to manufacture now.

- **HOLE (no per-round standing observer for this boot-external gate).** DEFERRED, correctly. Same residual as
  verbs-substance/guard-output (my P2 HOLE #3) and 24TRIP-P2/P3: the divergence gate proves teeth *when run* but
  is not in `just tripwire` (the boot-external kill-timeout hazard deliberately kept out of the deterministic
  subset). Wiring it via a source-regex proxy is the exact "went green over a regression" antipattern. Left as
  the genuine prover/operator design tension, not foreclosed by a cheapest-green wiring. I did not manufacture a
  standing observer.

## What the builder was right about

- **The `range proposed`-vs-`range rep.Lines` decision** (REPORT §"Scope decisions"): the builder kept
  `for i, c := range proposed` guarded by `rep.Lines[i].Text` *specifically so the frozen 24REDACT-P2 mutant
  `g-go-wire-g` stays mechanically applicable* (g deletes streamAnswer's `for _, c := range proposed` and
  self-checks that a surviving `range proposed` is streamReport's). I verified this held: `g-go-wire-g` still
  reds cleanly in the `--apply-all` sweep above. That is a builder anticipating the reviewer's mutant machinery
  and protecting it — the load-bearing channel this regime depends on.
- **Suppressing the withheld line rather than streaming the literal `"UNKNOWN"`** keeps the live-typing preview
  from typing the sentinel while the `result` still carries the UNKNOWN line — the record stays complete. Sound.
- **The ask/report split** (fix report-only, leave ask) is exactly the scope the prover and I both landed on.

## My own errors, named

- **My first `g-go-wire-i` mutant script exited 1 despite applying and building correctly.** Under `set -e`, the
  standalone assignment `after_guard="$(grep -c … )"` fails the whole script when the grep count is 0 (grep
  exits 1 on no match) — the guard-count-goes-to-zero check I *wanted*. The P2 mutants never hit this because
  their grep targeted `sw.event("token"` (always ≥1). Caught it with `sh -x`, fixed with `|| true` on the
  count-may-be-zero grep, re-ran, RED. Recording it because the failure mode (a mutant that reads red-ish for
  the wrong reason) is exactly what a mechanical `--apply-all` exists to expose, and it did.

## Scope / notes

- The sibling guard-output `.md`-only mutants (G-GO-a…f, G-GO-wire-a/b) still carry no mechanical `.sh`/`.gate`
  (flagged in the P2 review). Out of scope for this acceptance; only f/g/h/i/j are mechanically certified. Worth
  a future acceptance-completeness pass.
- 24REC-P3 and 24PROV-P2 share the `!present` branch; I gated the *direct* drop-both route here. 24PROV-P2's
  accepted `carryRecord` fix covers the reopen route but not a direct drop-both — the genesis anchor is the
  shared close. Noted in the CONTRACT entry so the builder fixes both with one change.

## Next

- Builder: fix 24REC-P3 (genesis anchor at keying; correct the overstated source claims). Then reviewer
  acceptance: mutant pass over the three G-L22i tests.
- Dave: Status flips are yours — 24REDACT-P3 (accepted, mutant-certified) and 24REC-P3 (freshly gated RED).
