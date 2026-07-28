# REPORT-24REDACT-P3 — report token channel bounded to the emitted lines (builder)

## What I built

The 24REDACT-P2 fix closed the ORDERING channel (screen-before-stream: a block emits no token). 24REDACT-P3
(prover pass 19, reviewer-gated in REVIEW-24REDACT-P2-accept-P3-gate.md §2) is the CONTENT-DIVERGENCE channel
that survived it on the SERVED report path:

- `AssembleReport` (report.go:71) replaces an ungroundable line's drafted prose with the literal `UNKNOWN`
  (docs/00 §2 — a confabulated report line is the worst failure; surface UNKNOWN, never the prose).
- `streamReport` screened `reportText(rep)` (which carries `UNKNOWN` for that line) but then streamed the raw
  `proposed[].Text` as provisional `token`s — so the confabulated prose the answer of record deliberately
  withheld still crossed the wire on a second channel the screen never saw.

**Fix (`cmd/scd/verbs.go`, streamReport token loop):** bound the token channel to the emitted lines. `rep.Lines`
is 1:1 with `proposed` (AssembleReport preserves input order and count), so a line withheld as `agent.Unknown`
is suppressed by index; a grounded line still streams its provisional prose. The invariant, now on the report
verb too: **screened-text ⊇ streamed-text.**

```go
for i, c := range proposed {
    if rep.Lines[i].Text == agent.Unknown {
        continue
    }
    sw.event("token", tokenDelta{Text: c.Text})
}
```

Product code only, one function. No frozen gate touched, no fixture change.

## Scope decisions

- **Ask path (streamAnswer) left untouched.** The reviewer (and prover) confirmed ask is content-equivalent:
  `AssembleAnswer` keeps each claim's Text 1:1 (answer.go:30), an ungrounded ask claim surfaces with its text
  intact (only its class downgrades), so there is no divergence to leak. The divergence is report-only
  (report.go withholds prose as UNKNOWN); the fix is report-only.
- **Suppress the withheld line's token** rather than stream the literal `"UNKNOWN"`. The reviewer sanctioned
  either ("stream from the emitted lines, or suppress provisional prose for a line the report withholds as
  UNKNOWN"). Suppressing keeps the live-typing preview from typing the sentinel. The `result` still carries the
  UNKNOWN line — the record is complete, the line is not dropped; only the provisional preview omits it.
- **Kept the `range proposed` iteration** (guarding by `rep.Lines[i].Text`) rather than iterating `rep.Lines`
  directly. This preserves the mechanical applicability of the frozen 24REDACT-P2 mutants: `g-go-wire-g`
  deletes streamAnswer's `for _, c := range proposed {…}` loop and then self-checks that a surviving
  `range proposed` loop is streamReport's — iterating `rep.Lines` would rot that check. Verified: 2 `token`
  emits, ask served loop at verbs.go:214 still matches g's exact deletion form, report loop at 274 survives as
  g's expected surviving `range proposed`.

## Gates' state

Target gate `gates/guard-output/g_guard_report_divergence_test.go`:

- **G-GO-wire-i** (teeth: served report, UNKNOWN line's confab prose must not stream) — **GREEN** with the fix.
- **G-GO-wire-j** (control: grounded line's prose DOES stream) — **GREEN**, unchanged.

Non-vacuity proven in my own hands: with the product fix stashed, `TestGGOWireI_` goes **RED** reproducing the
prover's MEASURED leak verbatim —
`token[1] = {"text":"The appliance ships with a 400-billion-parameter reasoning model preloaded."}` while the
result line was UNKNOWN — and GREEN once restored.

24REDACT-P2 regression (frozen f/g/h) — all **GREEN**.

## Commands run (verbatim)

```
go build ./cmd/scd/                                                        # clean
go test -tags gate -count=1 -run 'TestGGOWire[IJ]_' ./gates/guard-output/  # ok (target)
go test -tags gate -count=1 -run 'TestGGOWire[FGH]_' ./gates/guard-output/ # ok (P2 regression)
git stash push -- cmd/scd/verbs.go; go test … -run 'TestGGOWireI_' …       # FAIL (bites), then restored
```

Gates boot the scd fixture engine (SCD_BUILD_TAGS=gate); Ollama present on box; `-count=1` for the
boot-external cache (per compute-accept runner note).

## HOLES

- **The ask-side invariant is incidental, not structural (carried forward from the reviewer's HOLE #2).** Ask
  is safe today only because `AssembleAnswer` preserves claim text 1:1. If a future change ever drops or
  rewrites claim text inside answer assembly, the ask token channel reopens the same divergence this fix closed
  for report. I did not add the report-style `agent.Unknown` guard to streamAnswer because there is no
  divergence to suppress today (an ungrounded ask claim keeps its text), and no gate covers it — adding a guard
  with no live divergence would be a control that never bites. Named, not manufactured. A gate that forces the
  ask-side invariant (a fixture where answer assembly rewrites a claim's text) would make it structural.
- **No per-round standing observer for this boot-external gate** — same residual the reviewer named for
  verbs-substance/guard-output (HOLE #3): the divergence gate proves teeth when run, but is not in
  `just tripwire` (the boot-external kill-timeout hazard deliberately kept out of the deterministic subset).
  Left as the prover/operator design tension, not foreclosed by a cheapest-green wiring.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The gate is correct and its control (-j) is the right foreclosure of the "delete report streaming for
everyone" wrong fix — my suppression keeps -j green because a grounded line still streams. The CONTRACT section
the reviewer added matches the implemented behavior.

## Next

Reviewer: mutant pass over G-GO-wire-i/-j to certify. Dave: Status flip on the 24REDACT-P3 OPEN·REVIEWER row is
yours.
