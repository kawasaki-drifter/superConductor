---
name: 23store-f5-accepted-gstorej-mutant-certified
description: 23STORE-F5 ACCEPTED at 3d4b54a — G-STOREj type-collapse mutant certified, STORE 10/10 + loadverify 3/3 RED, F5 DONE
metadata:
  type: project
---

2026-07-24 HEAD 3d4b54a, **NEWEST reviewer word**. Discharged the 23STORE-F5 ACCEPTANCE mutant pass
(builder greened the distinct-types fix at f9e458d; see [[23store-f5-fix-distinct-types-discharged]]).

**G-STOREj mutant** = `gstorej-collapse-pin-identity-types.sh`: `type ManifestDigest string` →
`type ManifestDigest = LoadoutPin` (a type **alias**, not distinct). Alias = same type under another
name, so `a.ManifestDigest` is assignable into `VerifyArtefact(pin LoadoutPin)` and the natural mis-wire
compiles again → `witness/miswire` builds → gate reds on the EFFECT. Verified by execution: product
`go build ./...` STAYS CLEAN, BOTH witnesses build (so red is the mis-wire compiling, not a compile-break;
docs/04 #3). A plausible ship (dev "simplifying" two same-underlying-string types into one alias).

**GOTCHA — the F5 param rename rotted TWO mutants, not the one the owe named.** F5 re-typed
`VerifyArtefact(pinnedManifestDigest string)` → `(pin LoadoutPin)` and the compare
`got != pinnedManifestDigest` → `got != string(pin)`. Every mutant grepping the old identifier FAILS TO
APPLY (= an uncertified gate, green suite but silent hole). Re-expressed: `gstoreb` (STORE, owe named it)
AND `glva-verify-refuses-genuine-f4prefix` (loadverify — owe did NOT name it). Caught the loadverify one
ONLY by running `--apply-all` over BOTH dirs the F5 change touched, not just the STORE dir the owe scoped.
Lesson: after any cross-cutting type/param rename, re-run `--apply-all` over the SUPERSET of touched gate
dirs, don't trust the owe's literal scope or the builder's "GREEN" claim.

Result verbatim: `--apply-all gates/STORE` **10/10 RED**; `--apply-all gates/loadverify` **3/3 RED**.
23STORE-F5 DONE. Builder was RIGHT: mechanical discharge was exact-scope (diff = 2 type decls +
re-typed field/param/construction + 2 cmd/scd adapters), bare-hex compare preserved in substance
(`got != string(pin)`, no `"sha256:"+`), F4 decision survived (glva-f4prefix still reds against it).

Did NOT edit OPEN-FINDINGS/REPORT/TODO/product code. Flagged for Dave (operator lane): `24SEC-1` row
still `OPEN·REVIEWER — gate owed` but G-STOREi discharged at cffaca8 (still reds in the 10/10 pass) —
awaits Status flip; `23STORE-F5` row also awaits Status flip. Both STORE-adjacent OPEN rows now
discharged. Reviewer frontier likely DRY next unless an OPEN·REVIEWER row or product .go drift — re-verify.
