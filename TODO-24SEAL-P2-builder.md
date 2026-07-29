# TODO — the builder's half of 24SEAL-P2 (`REVIEW-24SEAL-P2.md`)

HEAD at planning: `d58e2c2`. Lane handed over by the reviewer §9 / §5. Two items, both in `justfile`,
both product-side (the reviewer explicitly declined to write either: "I never write product code").

## PHASE 1 — gap analysis

### B-1 (BLOCKING, gate-first RED) — `G-L23k` — the round must name the seal family the product ships

`go test -tags gate -count=1 -run TestG_L23k ./gates/L2.3/` at `d58e2c2`:

```
FAIL (24SEAL-P2): the shipping scd binary links these seal functions, and NO tripwire line names them:
    DeletePersistentKey
    LoadOrCreatePersistentKey
    SealDEKPersistent
    UnsealDEKPersistent
```

**What the gate will accept** (`g_l23k_shipped_seal_family_test.go:167`): each linked symbol must appear on a
line of the `tripwire:` recipe that also contains `obs ` **or** `UNREACHABLE` (case-insensitive). Full-line
comments are stripped first, so a comment naming the family does not discharge it.

**What I may NOT do, and it constrains the fix hard:**

- **I may not add an `obs` line.** `gates/D0/g10_tripwire_membership_test.go`'s `declaredIndex` is the frozen
  membership declaration; an `obs` line not in it is reported as `smuggled-in` and G0.10 goes RED. Adding a
  per-round observation is a reviewer edit to a frozen gate, not a builder edit to the justfile.
- **I may not relabel `seal-fails-closed (§3 #1)`.** Same declaration, `{label: "seal-fails-closed (§3 #1)",
  want: 4, sec3: 1, run: "TestG_L23[abcd]_", ...}`. The label and its §3 claim are frozen. → `## HOLES`.
- **The line may not print a `-tags gate` `go test` command under the parked heading.** `G0.6` extracts every
  command below `== TRIPWIRES — unreachable-per-round` and RUNS the non-`livegate` ones, reding if one
  executes green here. There is no gate that observes persistent wrap/unwrap anyway — inventing a command
  would be naming a recovery procedure that does not exist.
- **Constraints from `G0.7`'s executed-block rules** (the line goes above the parked heading, so it is
  judged there): a hand-printed line carrying `->` must contain `UNREACHABLE` or `go test`; a hand-printed
  line may not carry a green-word (`green`, `EXECUTED`, `--- PASS`, `PASSED`); a bare `go test` without `-c`
  in the executed block is "an observation nobody counted".

**Chosen shape:** an unconditional hand-printed `UNREACHABLE-PER-ROUND` declaration placed **immediately
after** the tripwire-#1 seal block and **above** the parked heading — not down in the parked list. The damage
24SEAL-P2 names is that an operator reads `seal-fails-closed (§3 #1) … green (4/4 EXECUTED)` and believes §3
is covered; a correction 100 lines further down does not reach that reader. It qualifies the line it is
about, adjacent to it.

### B-2 — `just gates` reports `ok (cached)` over a changed product (`REVIEW-24SEAL-P2.md` §5)

`justfile:18` is `go test -tags gate ./gates/...` with no `-count=1`. Any gate whose referent is an artefact
outside its own package's dependency graph (a built binary, a subprocess) is cacheable-stale.

**Re-measured by me at `d58e2c2` before touching it** — not inherited:

```
go test -tags gate -run TestG_L23j ./gates/L2.3/        ok  4.308s
go test -tags gate -run TestG_L23j ./gates/L2.3/        ok  (cached)
<append a line to cmd/scd/provision.go — the PRODUCT>
go test -tags gate -run TestG_L23j ./gates/L2.3/        ok  (cached)     <-- the defect
go test -tags gate -count=1 -run TestG_L23j ./gates/L2.3/   ok  4.080s   <-- the fix bites
```

`scripts/mutants.sh` already passes `-count=1` (the COMPUTE finding), which is why §4's mutant evidence is
honest and this hole was invisible. `G0.2c` reads the `gates` recipe but only forbids widening it
(`./...`, `./core/`, `./services/`), so `-count=1` is safe.

## PHASE 2 — order

1. **B-2** first. It is one flag, and it is the thing that decides whether B-1's verification is real: without
   it, every check below could be reading a cached verdict.
2. **B-1**, then re-run `G-L23k`, then the D0 suite that judges the recipe (`G0.6`/`G0.7`/`G0.10`/`G0.11`),
   then `just tripwire` for real output, then the full scoped sweep.
3. Commit. `REPORT-24SEAL-P2-builder.md`.

## DONE at `ff5cec4`

Both items landed and verified. `G-L23k` PASS (bite-tested RED→PASS→RED), `gates/D0` ok 111.9s,
`go test -tags gate -p 1 -count=1 ./gates/...` = A03 at floor 13 only, `just tripwire` exit 0,
`just mutants` exit 0. Full account in `REPORT-24SEAL-P2-builder.md`.

**NEW FINDING found while verifying, handed back not fixed: `F-vc-1` / `F-vc-2`** —
`scripts/mutants.sh:91-93` decides multi-gate-file coverage by an id prefix that collapses to the bare
letter `g` for every `g_<unit><letter>_*.go` file, and matches *any* file including `.md` prose. Measured
in a clone: `gates/L2.3` with every `.sh` and `.gate` deleted reports `all gates … have a recorded mutant`
exit 0 while `--apply-all` says `no mutants` exit 2 — 24MUT-P2's signature divergence, still live in the
branch its fix did not reach. 35 gate functions across 7 dirs are affected; `gates/operator-runtime` (5
gates) and `gates/provision` (3 gates) hold `.md` notes and nothing runnable. `REPORT-24SEAL-P2-builder.md`
§4.

## HOLES

- **`H-seal-label-overclaims`** — `seal-fails-closed (§3 #1)` is the frozen label for a line that observes
  four symbols the shipping binary does not contain, and it is declared `sec3: 1` in `gates/D0`. My fix can
  only *qualify* it; the label still says the §3 #1 property is carried. Only the reviewer can re-declare it.
- **`H-fd-7-is-unrowed`** — tenth occurrence. `F-fd-7` (the `obs` wrapper is named but never PINNED) has no
  `OPEN-FINDINGS` row and neither the builder nor the reviewer may write one. Repeating it is the only
  channel available.
- **`H-l23k-mutant-owed`** — `G-L23k` has no mutant, correctly (24RUN-P1: an already-red gate certifies 100%
  of its mutants). Once my fix makes it green the mutant is owed at acceptance; the reviewer recorded this.
