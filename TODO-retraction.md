# TODO — `gates/retraction` (the builder's half: the `core/bundlepath` sweep)

*Builder memory. Unit gated reviewer-first at `a508f00` (`REVIEW-Q4-runsh-banner-accept.md` §6), against
`OPEN-FINDINGS.md` **24SRES-P2**. Gate dir: `gates/retraction/` (CONTRACT.md + `g_ret_sweep_test.go`).*

---

## 1. What the gate demands

| id | effect | state at start |
|---|---|---|
| **G-RET-a** | no string a `CONTRACT.md` change log declared `RETRACTED "…" FROM <paths>` survives in any declared path | **RED** — 3 violations, all in `core/bundlepath/bundlepath.go` |
| **G-RET-b** | every directive names at least one path that exists, and at least one directive exists repo-wide | **green** (3 directives in `gates/superd-resolve/CONTRACT.md:229,231,233`, both paths live) |

Measured at start (`go test -tags gate ./gates/retraction/ -count=1`):

```
core/bundlepath/bundlepath.go:61  still asserts "Byte-identical to Anchors.swift's runDir"
core/bundlepath/bundlepath.go:88  still asserts "byte-identical to the command Anchors.swift composed"
core/bundlepath/bundlepath.go:55  still asserts "an override (scripts/run.sh"
```

That is `24SRES-P2` verbatim. **The whole build is three comment blocks in one file I own.**

## 2. What each line must become — and why it is a rewrite, not a deletion

The contract is explicit that a **paraphrase passes** (`gates/retraction/CONTRACT.md`, "What this gate
cannot see"). So passing the gate is not the job; the job is that the next reader of the seam learns what
the project **measured**, not what it once believed. Each site therefore states the true derivation AND
names the measurement that killed the old claim, so it cannot quietly come back.

The corrected prose already exists in the reviewer's own artefacts and I mirror it rather than invent a
second story — `gates/superd-resolve/CONTRACT.md` change-log rows 2/3/4 and the four already-swept strings
in `g_sres_test.go:105,117-119,230,430,434`.

| site | retracted claim | what is true (source) |
|---|---|---|
| `:61` `Resolve`'s RunDir | "Byte-identical to `Anchors.swift`'s runDir … if these two **ever** disagree" | The derivation is unchanged and correct **for superd↔scd**: this is the real, non-sandboxed dir the supervisor and the child it spawns share. Cross-language agreement with the shell is **MEASURED FALSE today** — the shell ships `ENABLE_APP_SANDBOX = YES` and the sandbox redirects `HOME`, so the same expression in Swift lands in the container (`24BUNDLE-P1`; contract row 3). The old line also **dated the divergence to the future**, which is the precise error row 3 was written to fix — so "ever" has to go with it. |
| `:88` `Compose` | "byte-identical to the command `Anchors.swift` composed for `SUPERD_TARGET_CMD` and to how `scripts/run.sh` launches scd" | Second half **stands and is load-bearing**: `scripts/run.sh:151` launches `.run/scd --run-dir <dir>` — same argv shape, verified. First half is **not evidence**: the value the shell composes feeds the `launchctl setenv` path measured dead, so agreeing with it proves nothing (contract row 3, `24BUNDLE-P1` Cleared C1). |
| `:55` `Resolve`'s doc | "a caller whose target comes from an override (`scripts/run.sh`, the `gates/superd` family, all of which run superd from a plain build directory)" | **F-Q3-2, measured and re-measured**: nothing in `scripts/` or the `justfile` launches superd. The real override drivers are `gates/superd` + `gates/superd-deploy` (contract row 2). Conclusion (keep the overrides, populate RunDir on the error return) is unaffected — the premise was wrong. |

**Not in scope, do not drift into it:** no behaviour changes. Every statement, every literal, every return
in this file stays byte-identical. `gates/superd-resolve` is 9/9 green and ACCEPTED with 10 certified
mutants; a mutant that reds because I "improved" the derivation while sweeping comments is the scope drift
`BUILD-QUEUE.md` forbids. This diff must be comments only — provable with `git diff` and by re-running
`gates/superd-resolve`.

## 3. Order of work

1. ~~Read the gate, the contract, the three directives, and the reviewer's corrected prose.~~ **DONE**
2. ~~Measure the RED, so the green means something.~~ **DONE** (3 violations, quoted above)
3. ~~Rewrite `:55`, `:61`, `:88` — comments only.~~ **DONE**
4. ~~`go test -tags gate ./gates/retraction/ -count=1`~~ **DONE — 2/2 PASS**
5. ~~`go test -tags gate ./gates/superd-resolve/ -count=1`~~ **DONE — 9/9 PASS**; build + vet clean
6. ~~`git diff` → comment lines only~~ **DONE, and proved: all 32 non-comment lines byte-identical to HEAD~1**
7. ~~Commit, explicit paths~~ **DONE — `df51618`**
8. ~~`go test -tags gate ./gates/... -p 1`~~ **DONE — sole FAIL is `gates/antipattern`, A03 floor 13 unchanged**
9. ~~`just tripwire` / `just mutants`~~ **DONE** — tripwire deterministic subset GREEN (`seal-fails-closed`
   `UNREACHABLE-THIS-ROUND`: screen LOCKED, the `24TRIP-P4` state, not mine); mutants `MISSING … g`, gate-first
10. ~~`REPORT-retraction.md` with `## HOLES`~~ **DONE** — plus **F-RET-1/F-RET-2** handed back
11. **Extra, not planned:** three bite tests (one per directive, each RED on the exact string) and a full
    `--apply-all gates/superd-resolve` re-run → **10/10 RED**, so the comment sweep rotted no mutant.

**UNIT COMPLETE — awaiting the reviewer's mutant pass. Read `REPORT-retraction.md` §5 before writing it:
G-RET-b has no runnable mutant available (its whole input surface is under `gates/`), and the single-gate-
file fallback will report the dir COVERED off G-RET-a's mutant alone.**

## 4. Traps I already know about (project memory, do not re-learn)

- **Commit before any mutant/gate runner pass.** `scripts/mutants.sh` reverts dirty tracked non-`gates/`
  files — `bundlepath.go` is exactly that. This has eaten uncommitted work twice, once the reviewer's.
- **`just mutants` will still report `MISSING mutants for: g`** for `gates/retraction` after I am green.
  That is gate-first state; the reviewer writes the mutants at acceptance. Not a regression, not mine.
- **`just gates` is red and stays red** (`gates/antipattern`, A03 at its floor of 13). Scoped targets only.
- **I must not touch `gates/`** — not the contract, not the change log, not a "documentation row". A
  correction I believe is owed goes in `REPORT-retraction.md` with the argument.

## HOLES

- **H-ret-paraphrase-is-mine-to-honour.** The gate cannot tell a real sweep from a reword (its contract
  says so). Everything that makes this diff a *correction* rather than a *gate-dodge* is builder judgement
  and reviewer reading. Recorded so the green is not read as more than it is.
- **H-ret-no-GATES.md.** `PROMPT-BUILD.md` §1 names `gates/<unit>/GATES.md`; this unit has none (the
  contract's "The gates" table is the definition of done). Same local convention as `gates/superd-resolve`
  and `gates/runsh-banner`, so no defect — flagged only so it is not read as a missing file.
- **H-ret-one-producer.** Carried from the contract (`H-ret-convention-has-one-producer`), and I hit it
  from the other side: three of the four instances in the class that motivated this unit (`F-Q3-1`,
  `F-Q4-1`, `24BUNDLE-P2`) have **no directive**, so this gate is green over them. They live in
  `packaging/`, `scripts/run.sh` and `superConductor/` — files this sweep does not name and, for the
  latter two, units that are parked or NOT-QUEUED. The mechanism exists; the class is not closed by it.
