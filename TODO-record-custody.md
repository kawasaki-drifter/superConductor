# TODO — gates/record-custody (24SPILL-P35)

Gated r75, `gates/record-custody/CONTRACT.md`. `G-REC-a` RED at HEAD, `-b`/`-c` GREEN.
Confirmed RED myself at HEAD: `FAIL superconductor/gates/record-custody 18.176s`.

## The defect in one line
`24SPILL-P33` put a table-agnostic custody remedy in front of `Store.Retrieve` and called it from
**one corpus-scoped site**. `Store.Query` (`store.go:461`) — the record read behind `/v1/transparency`
and `/v1/worthalook` — has no custody check at all.

## The class (§3.1, §6.1) — reads on the live handle whose result reaches an operator or an attestation

| member | site | state |
|---|---|---|
| `Store.Retrieve` (corpus) | `store.go:594` | seamed at `24SPILL-P33` |
| `Store.Query` (record) | `store.go:461` | **THE FINDING — this fix** |
| `Store.VerifyRecord` (record chain walk) | `record_chain.go:672` | third member — decide by measurement, see items |
| `Store.Append`'s chain read | write path | not a read surface; different axis (`24SPILL-P25` data_version) |
| `Store.CorpusIndexCustody()` | `corpus_index.go:416` | in-memory memo, no SQL — out of the class |

## Items, in order

1. **[ ] Name the class in code, not just in prose.** One helper both seams call, so the
   next member is an addition to a named list rather than a rediscovery. §3.2: REUSE
   `takeCorpusInventoryCustody` — do NOT write a second comparison.
2. **[ ] Put the seam on `Store.Query`, BEFORE the rows are scanned** (§6.6 mutant 1 must red).
   After the `Limit` validation, not before it (§6.6 mutant 4 / `G-REC-c` drives the bound on an
   already-attacked store).
3. **[ ] The seam string must name what was examined** (§3.4, (P-e)). At HEAD an index over `record`
   is reported as found at *"a corpus read on the LIVE mission"*. `corpusIndexSeamRead` is a corpus
   noun on a record read. Needs a record seam constant — and check nothing asserts the old string.
4. **[ ] Decide `VerifyRecord`.** Its one caller is the boot (`cmd/scd/main.go:187`), and `OpenSealed`
   takes custody before it. MEASURE that ordering before claiming it; do not reason it.
5. **[ ] Run the gate.** `go test -tags gate -count=1 -p 1 ./gates/record-custody/`
6. **[ ] Re-run the units the shared remedy anchors:** `gates/corpus-live`, `gates/corpus-inventory`,
   `gates/corpus-index`, `gates/corpus-schema`, `gates/corpus-address`, `gates/L2.2` (§3.6, §6.5).
7. **[ ] Measure the cost against MY fix, not b75's** (§3.3, §6.2): reviewer supplies ~21 µs,
   ≈103–159 % of `Query`. Confirm or contradict on the record sizes the fix runs at.

## HOLES
*(none yet — filled as they are found)*

---

## STATE at 5d2b5d17 — BUILT, gate GREEN 3/3

- [x] items 1–3 — `record_custody.go` names THE CLASS; the seam reuses the shipped comparison; the seam
      string names the record read.
- [x] item 4 — `VerifyRecord` MEASURED, not reasoned: it FAILS CLOSED under the forged plan.
- [x] items 5–7 — gate `ok 19.572s`; 7 neighbours green; cost re-measured against this fix (~22–40 µs, flat).

## HOLES
1. ⚠️ `VerifyRecord` says *"its contents were edited"* when nothing was edited and the READ was re-aimed.
   `G-IMG-d`'s law one table over. Not this unit's subject; filed in the REPORT.
2. (P-e) is only half discharged: an object over `record` found at a CORPUS read still reads
   "a corpus read on the LIVE mission".
