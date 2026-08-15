# TODO — 24TRIP-P20 / `gates/citation-routing` (G-CIT), the builder's memory

**Unit chosen by `REVIEW-r133` §8 queue item 1:** *"`24TRIP-P20` → the builder. `scripts/citations.sh` + the
two justfile seams. Gate is RED and frozen."* HEAD at start: `d70e73d3`.

**What I owe (frozen in `gates/citation-routing/CONTRACT.md` §3):**

1. `scripts/citations.sh --check [--root <dir>]` — the census.
2. `justfile`: a `citations` recipe.
3. `justfile`: `tripwire` runs the census **first** and **aborts** on non-zero, before any other section
   prints. Both honour `SC_CITATIONS_ROOT`.

---

## 1. GAP ANALYSIS — measured, not read

| | at HEAD |
|---|---|
| `scripts/citations.sh` | **absent.** All 17 arms/subtests RED on exactly that, as the contract says. |
| `just citations` | absent |
| tripwire census step | absent |
| `G0.9` (the control) | **GREEN** — `go test -tags gate -count=1 -run TestG09… ./gates/D0/` → `ok 0.724s` |
| files in the census window | **3029** |
| `PROSPECTIVE:` occurrences in the tree | 30, and **not one of them carries an id-shaped token** (measured by grep). Every one is either an assembled Go string (`"PROSPECTIVE: " + declGhost`), a placeholder (`<the id>`, `24EXAMPLE-PN`) or prose about the mechanism. So the live tree contains **zero declarations and zero malformed markers**, by the reviewer's assembly discipline. |

## 2. THE ONE THING THE CONTRACT DOES NOT ANSWER, AND IT IS LOAD-BEARING

**The live tree is NOT census-clean, and no edit the builder is allowed to make can clean it.**

`G0.9` is green only because of `knownUnrouted` — five ids cited with no row, declared in the exam with a
reason, capped at 5, shrink-only. Measured sites of those five in the census window:

| id | sites (files) |
|---|---|
| `24MUT-P3` | `justfile`, `gates/D0/*.go`, `gates/D0/CONTRACT.md`, `gates/guard-output/CONTRACT.md`, `gates/D0/mutants/*.sh`, 6 `REVIEW-*`/`REPORT-*` files |
| `24RUN-P3` | `scripts/mutants.sh`, `drive.sh`, `gates/D0/*.go`, `gates/D0/GATES.md`, `gates/D0/mutants/*.sh`, 12 `REVIEW-*`/`REPORT-*`/`TODO-*` files |
| `23L24-P1` | `gates/D0/*`, 3 `REVIEW-*`/`REPORT-*` |
| `24GROUND-P11` | `gates/grounding-support-per-clause/CONTRACT.md`, `gates/citation-routing/CONTRACT.md`, `gates/D0/*`, 4 `REVIEW-*`/`REPORT-*` |
| `24REC-P20` | `gates/citation-routing/CONTRACT.md`, `gates/D0/*`, 4 `REVIEW-*`/`REPORT-*` |

~100 sites. **The builder may not write in `gates/` at all**, and the `REVIEW-*` files are the reviewer's
record. So the declaration — the builder-reachable mechanism this unit exists to provide — **cannot reach a
single one of the sites that would red the census**, and a declaration would be false at them anyway:
`24MUT-P3`/`24RUN-P3` are not prospective findings, they are findings **owed a row by the operator**.

A census wired into `tripwire` with no equivalent of `knownUnrouted` therefore makes `just tripwire` **red at
HEAD** — which is `24TRIP-P20`'s own disease reproduced by its own fix, on the target whose text says
*"unrecoverable-in-field. STOP"*. Recorded in `## HOLES` #1 with the resolution I took and the argument.

## 3. WORK, in order (each item ends at a run, not at a reading)

- [x] **W1** — read the contract, the gate, `G0.9`, the tripwire recipe, `A04`, `G0.6`, `G0.10`, `G0.11`.
- [x] **W2** — measure the baseline (table in §1) **before** writing anything.
- [x] **W3** — `scripts/citations.sh`: arg parse, ledger rows, the walk, the id scanner with Go's `\b`
      semantics, the declaration reader, the five classes, the three anti-vacuity floors, the summary.
- [x] **W4** — the backlog hatch (HOLE #1): sourced from the exam's own `knownUnrouted`, never a second list.
- [x] **W5** — run each arm scoped; do not read the file and believe it.
- [x] **W6** — `just citations` recipe.
- [x] **W7** — the `tripwire` seam, FIRST and ABORTING; `SC_CITATIONS_ROOT` on both.
- [x] **W8** — prove the seam bites in BOTH directions (a violating root reds it; the live root does not).
- [x] **W9** — re-run `G0.9`, `G0.10`, `G0.11`, `G0.13`, `A04`, `G0.6` — the gates my justfile edit can break.
- [x] **W10** — `REPORT-24TRIP-P20-builder.md` with `## HOLES` and the contract deviations argued.

## 4. Blocks-what

W3 blocks everything. W7 blocks W8. W6/W7 block W9 (the justfile edit is what can break the D0 meta-gates).
Nothing here blocks on an answer from anyone: the one unanswered question (§2) is resolved in HOLE #1 by the
narrowest mechanism I could find, and handed to the reviewer with the argument rather than parked.

---

## HOLES

### HOLE 1 — the census, as frozen, cannot be green on the live tree, and I resolved it by DEFERRING TO THE EXAM'S OWN LIST

**The problem** is §2 above. **The resolution I took:** `scripts/citations.sh` exempts an id **iff the exam's
own control declares it** — it parses the keys of `knownUnrouted` out of
`<root>/gates/D0/g09_finding_routing_test.go`, and has **no list of its own**.

**Why this shape and not the three alternatives:**

- *A second list inside the census* — two hand-maintained lists that must agree is `24TRIP-P6` in miniature,
  which this unit's own contract §1 invokes to refuse a registry file and `G0.9`'s `walkTextFiles` comment
  invokes to refuse a second exclusion list. Refused for the tree's own stated reason.
- *No hatch at all* — `just tripwire` red at HEAD, forever, for a backlog no builder edit can clear. That is
  the disease, and a permanently-red target has a MEASURED cost here (`A04`/`A05` regressed silently for nine
  commits behind `gates/antipattern`'s standing red).
- *Declaring the five at their sites* — impossible (the sites are in `gates/` and in `REVIEW-*`) and false
  (they are owed rows, not prospective).

**What it buys:** the builder still cannot exempt anything. Growing the exemption is a `gates/` edit, capped
at `maxKnown`, reviewer-only — the property `G0.9` was built with, preserved rather than duplicated. If the
control file is renamed or the map is emptied, the hatch empties and the tripwire reds **loudly**, naming the
ids: the failure direction is visible, not silent.

**What it costs, stated:** the census is no longer stricter than the control on those five ids — it is exactly
as lenient, which is the contract §3 asymmetry (*"the census is the stricter one"*) held with equality on five
declared ids and strictly elsewhere. And **no G-CIT arm observes the hatch**, because every arm drives a
constructed tree that has no `gates/D0/` in it — so this mechanism ships **ungated**. It is the reviewer's to
gate or to reject. The `KNOWN` line and the `CENSUS: known-unrouted=` line exist so it cannot be silent.

### HOLE 2 — `MALFORMED` for a marker with NO id would red the tree on its own documentation

Contract §3 lists *"missing id"* among the `MALFORMED` cases. Implemented literally, the census reports a
violation at `gates/D0/g09_finding_routing_test.go:276` (the remedy text `PROSPECTIVE: <the id> — …` that
`G0.9` prints to the builder) and at `gates/citation-routing/CONTRACT.md:81` (the contract's own example) —
i.e. **the census reds on the two files that TEACH the form**, which is the trap the contract itself names
one paragraph earlier (*"a literal id here would red the census by existing"*).

So I read `MALFORMED` as requiring an **id-shaped token after the marker**, which is also what the contract's
own choice of a deliberately-not-id-shaped placeholder implies the census keys on. No `G-CIT` arm tests an
id-less marker; all three `G-CIT-d` cases carry the id. **Deviation from a frozen sentence, argued, not
silent.**

### HOLE 3 — `cited` / `resolving` / `declared` are not defined in the contract, and two of them are pinned by arms

`G-CIT-d` requires `declared == 1` where one declaration covers two citation sites, and `G-CIT-g` requires
`declared == 9` over nine one-declaration files. So `declared` **cannot** be a count of covered sites; it is
the number of well-formed declarations. I made `cited`/`resolving` distinct-**id** counts (matching the
contract's own *"fewer than 20 distinct ids are cited"* floor) and `violations` a count of violation **lines**.
Recorded because a later reader could reasonably have picked site counts for all four.

### HOLE 4 — the tripwire now depends on a shell census, and `G-CIT-h` is the only thing that says so

The seam is real and measured in both directions (REPORT §3). But nothing in `gates/D0`'s index observes the
census per round: `G0.10`'s `declaredIndex` covers `obs` lines, and the census step is not an `obs` line
(it cannot be — it is not a `go test`). Deleting the census step from `tripwire` is caught by `G-CIT-h` in
`just gates`, and by nothing in `just tripwire`. Named for the reviewer; not repaired here, because the index
is `gates/`.
