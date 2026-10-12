# `gates/L2.7` — Classification at ingest: the frozen contract

*Written by the reviewer against `docs/design/L2.7-L3.6-classification-export.md` and `docs/02-DELIVERABLES.md`
L2.7, **without reading any implementation** — `services/classification` does not exist. Tree scope:
`ops/conductor/ADDENDUM.md` §0 (`surface/export`, queue `Q-L2.7` → `Q-L3.6`). This is the first unit gated in
this tree; there is no prior `REVIEW-EXP-*.md` to read (`ops/conductor/ADDENDUM.md` §0, "reports from before
this tree existed are history… this tree is at its beginning").*

**Properties C1–C5, `docs/02` L2.7 row. Mutant: C3's "swap max for min" is the one `docs/02` names by
itself — it is the unit's load-bearing property, recorded here (§5) rather than at acceptance, because it is
the one correctness condition a reviewer could silently get backwards while writing the gate itself, and the
contract is where that risk is cheapest to catch.**

---

## §0 What this unit is, and what it is not

L2.7 makes a document **markable**: every document entering the sealed store carries a classification, from
its own machine-readable mark or an operator-supplied one, from a CLOSED vocabulary, fail-closed if neither
exists. It does **not** build the export verb (L3.6, next in this tree's queue) — it only makes L3.6's `E4`
(banner = `C3`'s derivation) possible. It does **not** change grounding, retrieval, or the assembler: a
classification mark travels beside a chunk: it is never read by `api/grounding`, never entailed against,
never part of a citation's truth value. Touching `api/grounding/` or `api/envelope/` for this unit is
forbidden by the tree's own addendum §0 regardless of how convenient it looks.

## §1 Home — the reviewer's proposal, flagged (`H-L27-home`)

`docs/design/L2.7-L3.6-classification-export.md` names the property, not the package. Per the addendum's own
precedent for an invented seam (`gates/operator/CONTRACT.md` §"The one invented signature — declared up
front"; `gates/heal`'s H1 home-hole before it), this contract proposes **`services/classification`** —
the home the tree's own addendum §0 designates ("New files and packages wherever possible
(`services/classification/`…)") — as a **pure, dependency-free** package: no DB, no HTTP, no I/O. It owns
the vocabulary type and the four decisions (C1/C2/C3/C4) as pure functions over `Mark` values the caller
already has in hand. **Wiring it to a real document's real machine-readable mark, to a real provisioning
manifest, and to the `corpus_chunk` schema is the builder's job and is NOT specified here** — same as
`core/auth.Verify` not specifying where the SE-held key lives. The *effects* below are doc-frozen; the
*shape* (type/function names) is the reviewer's and may be adjusted together with this contract and its
gates if the builder finds it unworkable — but the five effects do not move without a recorded reason (§7).

## §2 The frozen signatures

```go
package classification

import "errors"

// Mark is one value from a CLOSED, facility-configured vocabulary (docs/design L2.7) — never free
// text. "" is never a valid Mark on the wire or in storage. Unmarked is the explicit "carries no
// mark" literal: an operator CHOOSES it at provision: ingestion never defaults an unmarked document
// to it silently (that is exactly C2's fail-closed refusal instead).
type Mark string

const Unmarked Mark = "UNMARKED"

// Scheme is the facility's configured vocabulary, ascending by sensitivity (docs/design L2.7: "the
// facility's scheme, configured at provision… e.g. UK OFFICIAL / SECRET / TOP SECRET"). Unmarked is
// implicitly a member of every Scheme at the bottom rank; Levels must not repeat it.
type Scheme struct {
	Levels []Mark
}

// NewScheme refuses a scheme that cannot classify anything: zero levels, a duplicate, or one that
// lists Unmarked explicitly (ambiguous with the implicit rank-0 member). The vocabulary is CLOSED
// from the moment it is configured, not just at the point something is checked against it.
func NewScheme(levels []Mark) (Scheme, error)

// Valid reports whether m is Unmarked or one of s.Levels — the closed-vocabulary test (C4) both
// Resolve and a provisioning-time operator-mark check reuse; there is deliberately one validation
// surface, not two, so "closed at ingest AND at provision" (docs/02 L2.7) cannot drift into two
// different vocabularies that happen to usually agree.
func (s Scheme) Valid(m Mark) bool

// Resolve is the ingest-time decision (C1, C2, C4). machineMark is the document's own mark, "" if
// none was found; operatorMark is what provisioning supplied, "" if nothing was given.
//
//   - machineMark != "" and Valid      -> machineMark, nil   (the document's own mark always wins)
//   - machineMark != "" and !Valid     -> "", ErrOutOfScheme (C4 — refused even though a mark exists;
//     never silently falls through to operatorMark, which would let an out-of-scheme machine mark
//     hide behind a valid operator one)
//   - machineMark == "", operatorMark != "" and Valid  -> operatorMark, nil (this is how Unmarked is
//     legitimately reached: an operator explicitly attests "no mark applies", at provision)
//   - machineMark == "", operatorMark != "" and !Valid -> "", ErrOutOfScheme
//   - machineMark == "" and operatorMark == ""         -> "", ErrNoMark (C2 — fail-closed: refused,
//     never stored with "" or any other silent stand-in for "unclassified")
//
// Resolve never returns ("", nil): every success is Unmarked or a Scheme member (C1 — "never a
// silent absence; the explicit literal UNMARKED is the only alternative to a mark").
func (s Scheme) Resolve(machineMark, operatorMark Mark) (Mark, error)

var ErrOutOfScheme = errors.New("classification: mark is outside the configured scheme")
var ErrNoMark = errors.New("classification: document carries no machine-readable mark and no operator-supplied mark")

// Max returns the highest-ranked member of ms under s (C3: "an envelope's classification = max over
// its cited sources; a line's portion mark = the classification of that line's cited source(s)").
// Unmarked ranks BELOW every configured Level. ms must be non-empty and every element Valid(s); an
// invalid or absent mark errors rather than being silently treated as Unmarked or dropped.
//
// *** THE MUTANT docs/02 L2.7 NAMES BY ITSELF: "mutant swap max→min RED" (§5). ***
func (s Scheme) Max(ms []Mark) (Mark, error)

// UnknownMark is the portion mark an UNKNOWN (uncited) line carries: always the envelope's OWN
// banner (C3 — "an UNKNOWN line… inherits the envelope's banner; it can never LOWER a mark"). It is
// the identity function on that banner, named rather than inlined so a caller cannot quietly
// substitute Unmarked (or anything else) for an uncited line — substituting Unmarked there is
// exactly the under-marking bait this property exists to catch.
func UnknownMark(envelopeBanner Mark) Mark { return envelopeBanner }
```

## §3 What this unit does NOT own

- **Where a document's machine-readable mark comes from, or the provisioning manifest's shape.**
  `ingestion/` is Python and out of scope for a Go gate that needs no model and no network (addendum §0:
  "a gate in this tree that calls Ollama, the entailer or the reranker is almost certainly wrong"). The
  BRIDGE from ingestion's raw text/metadata to `Scheme.Resolve`'s two `Mark` arguments is the builder's to
  design; this gate only freezes what `Resolve` DOES once handed those two values.
- **The `corpus_chunk` schema change.** A new `classification` column is the natural store (§6), but this
  contract does not mandate column name, type or NOT NULL/DEFAULT — only that `/v1/library` serves the
  value C1/C5 describe. `DEFAULT ''` keeps every existing fixture-seeding gate's `INSERT` list unaffected
  (`gates/corpus-address`, `-inventory`, `-live`'s `honestColumns` name explicit columns and ignore
  unlisted ones with a default — checked; no amendment to those accepted gates is needed for this reason).
- **`/v1/library`'s exact JSON shape beyond the one field this gate requires** (`"classification"`,
  non-empty string). Field naming elsewhere (`H-L57-1`'s attestation fields) is not this unit's concern.
- **L3.6's use of the derivation.** `Max`/`UnknownMark` are frozen here because L3.6's `E4` depends on them
  (`docs/02`: "Prereq L2.7… E4 depends on C3"); composing them into a rendered PDF/A is `gates/L3.6`'s own
  contract, not repeated here.

## §4 The gates

| id | property | file |
|---|---|---|
| `G-L27-c1-resolve` | C1 — `Resolve` never returns a silent absence; every success is `Unmarked` or a scheme member | `g27c1_resolve_nonempty_test.go` |
| `G-L27-c1-wire` | C1/C5 — `/v1/library` (bare, `?doc_id=`, `?view=documents`) carries a non-empty `classification` field on every row, for a fixture corpus seeded with mixed marks | `g27c1c5_wire_test.go` |
| `G-L27-c2` | C2 — no mark at all (`machineMark=="" && operatorMark==""`) refuses with `ErrNoMark`, never a silent `Unmarked`/`""` | `g27c2_failclosed_test.go` |
| `G-L27-c3` | C3 — `Max` is deterministic, order-independent, monotone (`Unmarked` never outranks a configured level); `UnknownMark` is always exactly the banner | `g27c3_derivation_test.go` |
| `G-L27-c4` | C4 — an out-of-scheme mark is refused even when the OTHER mark (machine or operator) is valid; `NewScheme` refuses degenerate vocabularies | `g27c4_closedvocab_test.go` |
| `G-L27-c5-mutate` | C5 — no HTTP verb on `/v1/library*` mutates a stored classification; every non-`GET` attempt is refused and a subsequent `GET` is unchanged | `g27c1c5_wire_test.go` |

`G-L27-c1-wire` and `G-L27-c5-mutate` share one file and one booted-daemon fixture (`D-28`'s seeding idiom,
`gates/library-scoped-reads/CONTRACT.md` §3: raw SQL into a real `corpus_chunk` the real `scd` binary serves,
never a hand-built JSON response) because standing the daemon up twice for two wire properties over the same
seeded rows would be pure cost with no independence gained.

## §5 Mutants — correctly empty now, with C3's recorded up front

`mutants/` is empty: `services/classification` does not exist, so there is nothing to patch
(`gates/README.md`: "a mutant patches an implementation, so it cannot precede one"). **Recorded now, per
this tree's own addendum ("with C3's mutant (max → min) recorded"), is exactly what the reviewer proves at
acceptance and does not relitigate:**

- **`g-l27-c3-max-to-min`** — patch `Scheme.Max` to return the LOWEST-ranked member of `ms` instead of the
  highest. `TestG27c3_MaxIsMonotone` (and every other `G-L27-c3` case that calls `Max` with more than one
  distinct rank present) must go RED. This is `docs/02` L2.7's own named mutant ("mutant swap max→min RED")
  — if this one case does not redden, the unit is not accepted regardless of what else is green.
- **`g-l27-c2-failclosed-swallowed`** — patch `Resolve`'s `machineMark=="" && operatorMark==""` branch to
  return `(Unmarked, nil)` instead of `("", ErrNoMark)`. `TestG27c2_NoMarkRefuses` must go RED — this is the
  silent-unclassified-storage failure C2 exists to forbid, reproduced as a one-line "helpful" default.
- **`g-l27-c4-fallthrough`** — patch `Resolve` so an out-of-scheme `machineMark` falls through to check
  `operatorMark` instead of refusing immediately. `TestG27c4_MachineMarkWinsOrRefuses` must go RED — an
  attacker-or-corrupt machine mark must not be laundered by a valid operator mark sitting behind it.

Any FOURTH mutant the reviewer finds necessary at acceptance (e.g. against the eventual `corpus_chunk`
wiring, not visible from here) is written then, per the normal rule; these three are frozen because they are
visible from the signatures alone and this contract is where visibility is cheapest.

## §6 Fixture note for `G-L27-c1-wire` / `G-L27-c5-mutate`

Seed `corpus_chunk` (own `CREATE TABLE IF NOT EXISTS`, `l38SeedCorpus`/`gcSeedCorpusChunk`'s idiom,
`D-28`) **with a `classification TEXT NOT NULL DEFAULT ''` column already present** — this harness does not
wait for the builder's migration to exist, exactly as `gates/L3.8/harness_l38_test.go` does not wait for
`services/knowledge`'s own schema to change. Three documents: `doc-secret` (every chunk `classification =
"SECRET"`), `doc-official` (every chunk `"OFFICIAL"`), `doc-unmarked` (every chunk `"UNMARKED"`, an
operator-attested absence, not a missing value). Assert every row of `GET /v1/library`, `GET
/v1/library?doc_id=doc-secret`, and `GET /v1/library?view=documents` carries `"classification"` non-empty
and equal to the seeded value for that document (C1 §4's census; C5 reuses the same seed for the mutate
attempt). **No row content is semantically meaningful beyond the mark** — this unit tests marking, not
grounding (mirrors `gates/library-scoped-reads` §4's own disclaimer).

## §7 Change log

*Empty where nothing has changed (`gates/operator/CONTRACT.md`'s convention, itself citing `docs/06-AUDIT.md`
§3): an empty table is the honest state at authoring.*

| Date | Change | Reason |
|---|---|---|
| 2026-10-12 | No gate or signature changed. Recording only: `24EXP-P1` (HIGH, OPEN-FINDINGS.md), filed by this tree's prover pass 1, measured that `ingestion/corpus.py`'s real `_CORPUS_SCHEMA` was never given the `classification` column `services/knowledge/store.go`'s DDL gained in `b0e20df20` — every document ingested by the real, shipped writer silently gets `classCol=false` and reads back `classification=""`, the exact silent absence C1/C2 (§2 above) exist to forbid. Every gate in this file is still correctly green: `G-L27-c1-wire`/`-c5-mutate`'s fixture raw-SQL-seeds a `corpus_chunk` that already carries the column (§6), which proves the pure derivation and the read path but never exercises `ingestion/corpus.py`'s own writer — so this gap was invisible from inside this unit by construction, not from a weak gate. `ingestion/` is Python and out of this tree's addendum scope (§0, §3): this unit's reviewer does not edit it. Root cause is the pre-existing, pre-dating `24CORPUS-P1` (MED, main tree) — "the two `CREATE TABLE corpus_chunk` declarations... NOTHING ENFORCES THIS" — of which this is the first live instance since that finding was filed. Triaged as its OWN tracked row (`24EXP-P1` stays open, not folded into/closed by `24CORPUS-P1`) because its severity and its specific breach of this unit's own delivered promise are worth surfacing on their own terms, while its *fix* is correctly one of `24CORPUS-P1`'s two named directions (give `ingestion/corpus.py` the column + a fail-closed derivation, or a gate that byte-compares the two `CREATE TABLE` strings) — whichever lands first closes both. **For the eventual merge (`ops/conductor/EXPORT-TREE.md`): `surface/export`'s L2.7 acceptance must not be read as "ingestion wired" until one of those two directions ships; re-ingesting the existing corpus after merge will not backfill `classification` on documents written before the fix.** |
