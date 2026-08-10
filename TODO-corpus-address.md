# TODO — `gates/corpus-address` (`24SPILL-P34`, HIGH)

Builder row opened by `REVIEW-r73` §5. Gate authored gate-first at `8e2c5c2d`; **no remedy exists at HEAD**.

**The property, one sentence:** *every object sqlite can name, this appliance can address.*

## 0. Measured starting state (mine, not inherited)

```
go test -tags gate -count=1 -timeout 900s ./gates/corpus-address/     [HEAD 8e2c5c2d]
  --- FAIL: TestGAdrA_TheSameActUnderANameTheRemedyCannotSpell
  --- FAIL: TestGAdrB_ANameIsAddressedNeverExecuted
  --- PASS: TestGAdrC_AHostileArtefactIsStillRejectedAndTheMissionSurvivesIt
  --- PASS: TestGAdrD_AnObjectOutOfTheRemovableClassIsLeftStandingWhateverItIsCalled
  FAIL  superconductor/gates/corpus-address  37.100s
```

Matches `CONTRACT.md` §4 exactly. `G-ADR-c`/`-d` are GREEN and **must stay green**.

## 1. The defect, located

| site | what it does | reachable? |
|---|---|---|
| `corpus_inventory.go:282` | `if !safeIdentifier(o.name) { return … }` — `removeForeignObject`'s first line | **YES**, by one `CREATE INDEX "ix-…"` from a process with no key. Fail-closed → the BOOT seam refuses → permanent. |
| `corpus_inventory.go:295` `default:` | *"it is a %q, which this appliance has no remedy for"* | `H-r73-1`. Reachable only via `removable()`'s **name-keyed** first clause: an object of kind `view` named `sqlite_stat1…4`. **TO MEASURE.** |
| `corpus_index.go:263` | `fts5Tables` refuses any fts5 table whose name is not a plain identifier | **TO MEASURE** — a foreign fts5 virtual table is OUT of the removable class (a table), so the inventory custody leaves it standing and then this refuses over it. Same shape, third door. |
| `corpus_schema.go:191` | `redeclareCorpusIndex`'s guard over `definedCorpusIndexes` | **NO** — the names are product constants; the code says so. **Do not touch** (it is `g-sch-b`'s anchor). |

## 2. The fix's shape (against `CONTRACT.md` §3)

1. **A total renderer, not a wider whitelist** (§3.1). New `services/knowledge/sql_identifier.go`:
   `quoteIdentifier(name string) string` — `"` + `ReplaceAll(name, `"`, `""`)` + `"`. Defined for **every**
   Go string; there is no input for which it has no answer, so there is no branch to refuse from.
2. **The delimiter is doubled, the attacker's text is never a statement** (§3.2, §2 P3). Prove it by
   measurement against this repository's driver, with the unit's name **and one of my own** (§6.2).
3. **`case "view"` closes `H-r73-1`** — sqlite's `type` vocabulary is closed at
   {`table`,`index`,`view`,`trigger`}; with all four handled the `default:` is unreachable by construction,
   the same way the name branch is.
4. **Leave `takeCorpusInventoryCustody`'s body byte-identical** where possible — it is `g-inv-a`'s
   `perl index()` anchor (§3.6). The fail-closed `return fmt.Errorf(…)` block STAYS: `removeForeignObject`
   can still fail on a DROP that will not take, and that refusal is still correct.
5. **`safeIdentifier` survives** for `corpus_schema.go`'s product-constant guard. It stops being the
   appliance's answer to an attacker-chosen name.

## 3. Priority / blocking

| # | item | blocks |
|---|---|---|
| 1 | probe: measure the three doors at HEAD (hyphen index, `view` named `sqlite_stat1`, hyphenated fts5 table) | everything — *measure the mutation, never reason it* |
| 2 | `quoteIdentifier` + its round-trip test | 3, 4 |
| 3 | `removeForeignObject`: delete the name refusal, quote, add `case "view"` | `G-ADR-a`, `G-ADR-b` |
| 4 | `fts5Tables` + `fts5AgainstContent`/`fts5Internal`/`fts5Rebuild`: quote instead of refuse | door 3 (only if #1 measures it a brick) |
| 5 | re-run `gates/corpus-address`, then the four sibling units + `gates/L2.2` | acceptance |
| 6 | §6.4 — measure a mission **already sealed** with such an object, opened by the FIXED binary | report |
| 7 | §6.5 — `--verify-applies` on every touched unit; name every rotted mutant | report |
| 8 | §6.2 — re-measure the multi-statement probe against MY fix | report |
| 9 | cost (§3.9 / `H-b75-4`): the comparison runs on three seams, one per-answer | report |

## 4. Cost declared in advance (§3.6, §6.5)

`gates/corpus-inventory/mutants/g-inv-e-…` has a **precondition self-check**
`grep -qF 'safeIdentifier(o.name)' services/knowledge/corpus_inventory.go`, and its mutation body
re-introduces `safeIdentifier(name)` + `DROP INDEX IF EXISTS "`+name+`"`. Deleting that call site — which is
the whole fix — **rots it by ANCHOR** (loudly: it exits 1, so `--verify-applies` sees it). That is the
reviewer's repair to make (`H-b75-6`'s standing choice, `H-r46-1`'s law). Declared here before the edit, not
discovered after it.

`g-inv-a` anchors the custody loop body and `g-liv-a/-b/-c/-d` anchor `store.go`/`corpus_live.go`/
`seal_corpus.go`/`sealed_open.go` — none of them touches `removeForeignObject`. Aim: those five survive.

## 5. DONE — all nine items closed

Everything in §3 ran. The unit is **4/4 GREEN** at `f986eedd`; 28 gate units re-run; `--verify-applies` and
`--apply-all` on all four sibling units; §6.1–§6.6 answered by measurement.

## HOLES

**Filed in full, with their measurements, in `REPORT-24SPILL-P34-builder.md`.** Headlines only here:

- **`H-b76-1`** `removable()` decides statistics membership by NAME ALONE, so it admits any KIND — which is
  what made `H-r73-1` reachable. Symptom closed (`case "view"`); the two-enumerations shape remains.
- **`H-b76-2`** 🚨 a row forged straight into `sqlite_schema` does not move the schema cookie, so
  `DROP … IF EXISTS` is a silent no-op on a connection that parsed earlier, `verifyInventoryRemedy` refuses,
  and the LIVE mission answers nothing until the next boot. **Measured: the BOOT seam clears it.**
  Pre-existing, not introduced here. `H-b75-6`/`H-b75-7`'s snapshot route is where it closes.
- **`H-b76-3`** ⚠️ `G-ADR-c`'s outcome CHANGED (the hostile artefact is now promoted-and-cleaned, not
  refused). Still green, still in contract (§2 P4) — but `OPEN-FINDINGS` `24SPILL-P34` and `CONTRACT.md` §4
  both describe the old behaviour as fact.
- **`H-b76-4`** the custody compares FOUND→AUTHORITY and never AUTHORITY→FOUND: a deleted appliance object is
  invisible to it.
- **`H-b76-5`** an ADDRESSABLE foreign fts5 table still composes its name onto `.run/scd.log`, outside the
  seal. Pre-existing; my skip makes the asymmetry visible.
- **`H-b76-6`** `safeIdentifier` has two jobs and one name; a rename is a rot decision, so the reviewer's.
- **`H-b76-7`** the `default:` branch is unreachable but still a fail-closed BOOT refusal with no route back
  if sqlite ever grows a fifth kind. Deliberate; stated because §3.4 asks.
- **`H-b76-8`** a removal is not attested anywhere the operator can check at a later boot (`H-r72-1` across
  time). Sharper now that the remedy acts on strictly more objects.
- **`H-b76-9`** every arm's hostile name turns on a hyphen or a double quote; a fix reading *"admit
  everything except `\"`"* would green this whole unit. A gap in the arms, not the fix.
