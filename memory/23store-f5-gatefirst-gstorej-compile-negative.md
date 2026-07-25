---
name: 23store-f5-gatefirst-gstorej-compile-negative
description: 23STORE-F5 gate-first reopen — distinct LoadoutPin/ManifestDigest types frozen, G-STOREj compile-negative gate, RED-by-compile at HEAD; newest reviewer word
metadata:
  type: project
---

2026-07-24 HEAD `672e4da`, **NEWEST reviewer word**. Discharged the 23STORE-F5 REVIEWER lane (the builder's
`REPORT-23STORE-F5.md` handback at `01867c3`, the **F4 shape** — BUILDER-labelled but blocked on reviewer
gate-first). Corrects the prior newest-reviewer note [[24sec-1-accepted-gstorei-mutant-certified]] which said
"frontier DRY": it was NOT — F5 was a live handback = reviewer work.

**What I froze/authored (gate-first, NO product code):** in `gates/STORE/CONTRACT.md` — `type LoadoutPin string`
(operator bare-hex attestation), `type ManifestDigest string` (`"sha256:"+hex` resolved fact), distinct named
types; `Artefact.ManifestDigest ManifestDigest`; `VerifyArtefact(tag string, pin LoadoutPin)`. Operator
authorised the reopen in the F5 row ("STORE/inference signatures may change"). Verified the builder's decisive
constraint by execution: `inference` imports `router` (cycle) → seam **stays** `func(name,pinnedDigest string)
error`, `LoadoutPin` lives in `inference`, conversion at the wiring boundary. Builder handback was RIGHT (again).

**G-STOREj = the compile-negative gate (novel artefact, reviewer-only).** Observes "the compiler REFUSES the
mis-wire" — the only non-proxy oracle is running the compiler. `gstorej_pin_type_distinct_test.go` execs
`go build -tags storewitness ./witness/{correct,miswire}` over two `//go:build storewitness` witness *packages*
that differ ONLY in the arg to `VerifyArtefact`: `correct` (a `LoadoutPin`) MUST build (anti-vacuous half),
`miswire` (`Resolve().ManifestDigest`) MUST NOT and the failure MUST name BOTH `ManifestDigest`+`LoadoutPin`
(so an incidental build error can't pass). Both halves = non-vacuous.

**GOTCHAs (compile-negative technique, reusable):**
- `go build ./pkg` on a **library** (non-`main`) package typechecks and writes nothing — no `-o`, no missing-
  `main` link error to muddy the verdict. Make witnesses `package witness`, NOT `package main`.
- Put witnesses under a **dedicated build tag** (`storewitness`) in **separate dirs** (one pkg per witness, so
  the miswire's failure doesn't fail the correct pkg). Untagged `go build ./...` skips them ("matched no
  packages") → normal build stays clean. Do NOT use `//go:build ignore` + explicit file path: an explicitly-
  named excluded file fails as "build constraints exclude all Go files" (WRONG reason, vacuous).
- **Pre-validate the mechanism on a throwaway `/tmp` scratch module** with real distinct string types (product
  untouched): confirmed `correct`→exit 0, `miswire`→exit 1 naming both types. Same discipline that catches the
  reviewer's import-check-went-green failures — the novel artefact is exactly where to expect a self-error.

**Blast radius re-typed (INTENT unchanged, forced by the sig change, F4 re-pointing pattern one level up,
recorded reason docs/03 §6):** `helpers_test.go` fixture fields (`pin`→`ManifestDigest`, `loadoutPin`→
`LoadoutPin`, +inference import) covers gstorea/b/c/d/e/f/g; three ad-hoc local pins wrapped `inference.
LoadoutPin(...)` (gstoreb `wrong`, gstoref `emptyPin`, gstorei `evilPin`); loadverify's two `NewVerifying`
sites inject the boundary wrapper `func(name,pinnedDigest string) error { return store.VerifyArtefact(name,
inference.LoadoutPin(pinnedDigest)) }` (seam TYPE unchanged — cycle). Recorded in BOTH change logs.

**RED-at-HEAD verified:** `go test -tags gate ./gates/STORE/` + `./gates/loadverify/` fail to compile
(*undefined: inference.LoadoutPin/ManifestDigest*); `go build ./...` clean. Builder greens mechanically (add
2 types, re-type, rewire cmd/scd verbs_prod/compute_prod adapters).

**Reviewer owes at RE-ACCEPTANCE:** G-STOREj's mutant = collapse the two types (e.g. `type ManifestDigest =
LoadoutPin` **alias**) so the mis-wire compiles again → G-STOREj reds; PLUS re-run `--apply-all gates/STORE`
to confirm the existing 9 mutants still red against the re-typed surface. **Residual (recorded, NOT chased):**
`inference.LoadoutPin(x)` is an explicit conversion Go always permits, so a *deliberate*
`VerifyArtefact(tag, inference.LoadoutPin(Resolve(tag).ManifestDigest))` still compiles + fails closed at
runtime — G-STOREj targets the *implicit natural* mis-wire (operator's goal); explicit-conversion footgun is
the strictly-smaller deliberate-act boundary. **GOTCHA for Dave (operator lane):** `24SEC-1` row still reads
`OPEN·REVIEWER — gate owed` but G-STOREi landed at `cffaca8` (STORE 9/9 RED) — discharged, awaits Status flip.
Did NOT edit OPEN-FINDINGS/REPORT/product .go.
