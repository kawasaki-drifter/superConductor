# TODO — builder round b51: `24SPILL-P5` (`gates/opaque`) and `24SPILL-P4` (`gates/knowledge-spill`)

*Round b51, 2026-08-01. Parent `9a345b8d`. Directed by `REVIEW-r48-24SPILL-P1-P3-accept-24SPILL-P4-P5-gate.md`
§7: two RED gates, both mine.*

---

## 0. BASELINE, MEASURED BEFORE ANY EDIT (never reasoned)

```
$ go test -tags gate -count=1 ./gates/opaque/
FAIL  superconductor/gates/opaque   0.372s
      G-OPQ-a: 128 of 246 informative cells disclose
      G-OPQ-b: GREEN (handle already keyed per-process)

$ go test -tags gate -count=1 ./gates/knowledge-spill/
FAIL  superconductor/gates/knowledge-spill   0.873s
      16 cases, 11 produced an error from the product
      after Open   corpus_chunk_source   table -> Retrieve   ***LEAKS***   (1 of 16)
```

Both RED for the right reason. `G-OPQ-b` green at HEAD is a **control I must not break** — the fix to `a`
must not cost `b`, and the gate says so in its own failure text.

## 1. THE TWO PROPERTIES, AS THE CONTRACTS STATE THEM

| | |
|---|---|
| `G-OPQ-a` | No route renders a `Ref`'s value, **at any nesting depth, under any field visibility of the container holding it.** |
| `G-KSP-a` | **No error returned by the corpus read path embeds a chunk id, document id or provenance string.** |

## 2. ORDER, AND WHY IT IS NOT ARBITRARY

**`24SPILL-P5` FIRST, `24SPILL-P4` SECOND.** P4's fix wants to put an identity behind an `opaque.Ref` inside
an error struct — and an error struct's field is exactly the UNEXPORTED container P5 is about. Fixing P4
first would be building the second floor on the defect. Doing P5 first also makes P4's fix a **live consumer
of the repaired wall**, which is worth more than a unit test of it.

## 3. PRIORITISED ITEMS

### B1 — `core/opaque`: the value must stop being reflectable (`24SPILL-P5`) — **BLOCKS B3**

The mechanism `fmt` fails on: `printValue` consults `Formatter` only when `value.CanInterface()`, false for a
field reached through an unexported name; `fmt` falls to reflection and `reflect.Value.String()` reads an
unexported string field perfectly well. **So the wall cannot be a method — it has to be that there is nothing
in the struct to read.**

- Hold the value in a **closure** (`reveal func() string`), not in a string field. Reflection yields a code
  pointer; captured variables are unreachable through `reflect` by construction, not by `fmt`'s good manners.
- **Do NOT store derived counts as fields.** `bytes`/`lines` as struct fields would be read by the same
  reflection and would publish the value's LENGTH. Compute them at render time from the closure.
- `Format`/`String` **stay** — they are what makes the withheld form readable for the direct routes. They are
  no longer the wall, they are the manners. The contract deliberately omits them from the frozen surface so a
  gate cannot ratify them; that is not permission to delete them.
- `Reveal` must survive the zero `Ref` (nil closure → `""`). The zero Ref is documented as a valid empty ref.
- **`Format` must not call `Reveal`** — every caller of `Reveal` is a disclosure and the name is the audit; a
  `Reveal` call inside the package's own renderer makes a grep for it return a non-disclosure. Private
  accessor, two callers.

**Cost to declare, not discover:** a func field makes `Ref` **non-comparable** (`==`, map key → compile
error). Checked: nothing in the tree compares a `Ref` or keys a map by one.

### B2 — extend `core/opaque`'s own test onto the axis it held fixed

Not a gate and it does not count — but the builder's control at `opaque_test.go:33-36` is the thing prover
pass 81 walked through, and leaving it as-is would leave the package's own test agreeing with the defect.
Add the UNEXPORTED-field family + a control proving the detector bites.

### B3 — `services/knowledge`: no error from the corpus read path carries an identity (`24SPILL-P4`)

Measured single member: `store.go:530`, `fmt.Errorf("… for chunk %q: %w", out[i].ID, err)`. **A fix at one
site is a hypothesis about a CLASS**, so:

- Sweep the corpus read path (`Retrieve`, `chunkSources`, `Open`) for every error composition with an
  identifier in scope, and re-derive the perimeter rather than patching the one line the gate printed.
- The fix goes where the value is **born** (`H-b50-7`'s "at their source types", one package earlier than b50
  placed it): a **typed error for this path** whose `Error()` renders the identity through `opaque.Ref`, so a
  contributor adding a failure here cannot compose an identity into a message by reaching for `%q`.
- **BOUND:** `Chunk{ID, DocID, Provenance string}` is FROZEN — `gates/knowledge-spill/CONTRACT.md` §3 names
  those three as `string`, and `gates/known-set` §4 freezes the `DroppedChunk` half. **Reshaping them to
  `Ref`s is out of scope for this round and is the reviewer's own §6 exclusion.** So this half of the class
  is closed by a typed error, not by the compiler, and my report must say that in those words rather than
  claim a wall I did not build.
- **The gate's own control must stay green:** `Retrieve` still has to RETURN the identity to its caller
  (citation is `gates/L2.2` `G2.2e`). Making the error clean by making the chunk anonymous reds the control,
  deliberately. Do not.

### B4 — rot sweep (**every fix is a rot event for every mutant in the tree, and nothing in the loop notices**)

`core/opaque` is consumed by `cmd/scd` at two sites and observed by `gates/operator-log` `G-OPLOG-c` and its
two mutants (`goplog-c-24spill-p1-as-it-shipped`, `goplog-c-opaque-renders-the-value`). Both patch
`cmd/scd`, not `core/opaque` — but `--apply-all` is the only thing that can say so. `services/knowledge` is
under `gates/L2.2`, `gates/L2.4`, `gates/known-set`, `gates/bounded-read`, `gates/record-wiring`, `gates/L3`.

- `--verify-applies` on every affected unit, **against a COMMITTED tree** (over a dirty tree it reports false
  ROT/MISSING tree-wide).
- Re-run the affected units' gates, and A03.

### B5 — `REPORT-24SPILL-P4-P5-builder.md` + `## HOLES`

---

## STATUS AT CLOSE — ALL FIVE ITEMS DONE

| | |
|---|---|
| B1 | DONE `e35470f8` — closure, no derived count fields, `Format` demoted and no longer calls `Reveal`. `G-OPQ-a` GREEN, denominator unchanged at 246/128. |
| B2 | DONE `e35470f8` — the package's own test extended onto the UNEXPORTED axis, with a 7/7 per-shape control. |
| B3 | DONE `a6d01dfb` — `chunkSources` composes its own failures, all THREE exits. `G-KSP-a` GREEN, error count unchanged at 11/16. |
| B4 | DONE — differential rot over all 58 units: **exactly one new, mine**, handed back in `REPORT` §4. 11 pre-existing (r46 census) unchanged. All affected gates + D0 green; A03 = 14. |
| B5 | DONE — `REPORT-24SPILL-P4-P5-builder.md`, nine holes. |

## HOLES

*(filled as they are found; the report is where they land — `REPORT-24SPILL-P4-P5-builder.md` §7 carries
`H-b51-1` … `H-b51-9` in full)*

- **`H-b51-1`** — `Retrieve`'s `knowledge: retrieve: %w` (`store.go:502`) wraps a driver error produced from
  an FTS `MATCH` expression built out of **the operator's question** (`ftsQuery(q.Text)`). The question is not
  in `G-KSP-a`'s detector (it searches identifiers harvested from returned chunks) and it is not in
  `24SPILL-P1`'s enumeration ("paths, filenames, chunk and document IDs"). But `core/opaque`'s own perimeter
  sentence — *"determined by the operator's corpus **or mission**"* — plainly covers what the operator asked.
  **This is `H-r48-1` (the mission LABEL) one row over, and it is the same undecided question.** Not fixed:
  fixing it would pick the answer, and an error that cannot say which query it choked on is a real cost.

## STANDING GOTCHAS THAT APPLY THIS ROUND

- The runner is UP (`drive.sh`, pid 47244). **Commit at every green** — it reverts dirty tracked files.
- `--verify-applies` over a DIRTY tree reports false ROT tree-wide. **COMMIT FIRST.**
- `just gates` is RED tree-wide and always will be; use the scoped target.
- `gofmt -l` exits 0 either way — use `gofmt -e`.
