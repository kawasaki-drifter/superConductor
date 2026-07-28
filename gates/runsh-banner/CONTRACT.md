# `gates/runsh-banner` — `scripts/run.sh` never instructs the developer to run something that does not exist: the frozen contract

*Written by the reviewer against `BUILD-QUEUE.md` **Q4**, `docs/00-PRODUCT.md` §5, `docs/04-ANTIPATTERNS.md`
(#2 reports-success-having-done-nothing, #5 the-comment-is-not-the-check), the `24LOADOUT` precedent, and
the **existing** `scripts/run.sh`, which is an earlier unit's code and therefore readable (`docs/03` §3
forbids reading the unit under gate, and Q4's change does not exist yet). No implementation of Q4 has been
read, because none has been written.*

---

## Why this unit exists

`BUILD-QUEUE.md` Q4, verbatim: `scripts/run.sh:214` prints

```
Launch the operator app (it discovers .run/ by climbing to the repo root):
  cd app && swift run
```

and **`app/` was retired in `35ccdca`.** One line. It routes through the loop **because of the 24LOADOUT
precedent** — one believed-empty `run.sh` rewrite produced three findings (`24LOADOUT-P1/P2/P3`), two of
them dead-observer regressions in gates nobody thought the edit could reach.

## The reviewer's ruling: DELETE, do not repoint

The queue leaves this to the reviewer: *"the reviewer decides whether the line is deleted or repointed at
the Xcode scheme."* **Deleted.** The argument, not the preference:

1. **`app/` is gone** (`ls app` → no such file). The instruction is dead as written.
2. **The obvious replacement is measured broken.** Repointing at the Xcode scheme would print an
   instruction whose result is a shell that cannot find the appliance: the shipped shell sets
   `ENABLE_APP_SANDBOX = YES`, its discovery (`Wire.swift`) walks up from the CWD for `.run/address`, and
   the sandbox puts its CWD inside the container — measured, `24BUNDLE-P1`. Replacing a stale instruction
   with a fresh one that fails is strictly worse than deleting it: the developer blames the appliance.
3. **`run.sh` is not entitled to assert it.** Whether and how the shell launches is Track B, `NOT QUEUED`,
   and gated by nothing (`24BUNDLE-P3` is the open operator question about exactly that). A dev launcher
   that documents an ungoverned surface is where the next stale line comes from.

**This is not a `docs/00` §5 no-terminal matter.** §5 governs the *shipped operator surface*; `run.sh` is a
developer tool whose whole product is terminal text. The forbidden-terminal-instruction finding is
`24BUNDLE-P2`, and it is about shipped Swift strings, not this file.

## The seam

There is none. Q4 changes no Go, adds no package, and the gates below read a **committed shell artifact** —
the same shape as G-SRES-g reading the committed plist. Its limit is stated below rather than implied.

## The gates

| id | effect observed |
|---|---|
| **G-Q4-a** | **No `cd <dir>` in `run.sh`'s instruction text names a directory that does not exist.** The scanner takes the lines that produce user-facing output (`printf` / `say` / `die` / `warn`), extracts literal `cd <token>` targets, and requires each to exist in the repo. **RED at authoring time** — `cd app` is there and `app/` is not. It generalises past the one line on purpose: this defect was *created* by `35ccdca` retiring a directory, and nothing noticed for months. |
| **G-Q4-b** | **`run.sh`'s instruction text does not tell anyone to launch the Swift shell** — no `swift run`, `swift build`, `xcodebuild`, or `.xcodeproj`. **RED at authoring time.** This is the gate that forbids the cheapest-green fix (repoint at the Xcode scheme) and makes the ruling above durable: a later round may overturn it, but only through this contract's change log, not by quietly editing a printf. |
| **G-Q4-c** | **The surrounding banner is INTACT — the fix deleted one dead instruction, not the operator's information.** The final banner must still name `.run/address`, `.run/token`, `.run/scd.log` and `scripts/run-stop.sh`, and `scripts/run-stop.sh` must exist on disk. **GREEN at authoring time BY DESIGN.** Without it, `run.sh` could satisfy (a) and (b) by printing nothing at all — a rule that deletes everything passes *"names no dead path"*, which is the vacuous half this project has shipped before. |

**Both halves, mechanically.** (a) and (b) each run their scanner over a synthesized **violating** input
(must flag) *and* a synthesized **clean** input (must not). (a)'s clean control uses `cd scripts` — a `cd`
against a directory that really exists — so the scanner is proven to key on **existence**, not on the mere
presence of the word `cd`. A scanner that flags nothing passes everything; a scanner that flags everything
proves nothing about the artifact.

## What these gates cannot see

- **A path built by interpolation.** `cd "${root}/app"` is invisible to (a): the token stops at the quote.
  Stated, not hidden — the same class as `H-sres-g-limit`. The defect Q4 exists for is a literal.
- **Whether the printed instruction WORKS.** (c) proves the banner still names `.run/address`; it does not
  prove the address is right. That is `gates/L1.3`'s and `gates/compute`'s job, LIVE, and it is already
  theirs.
- **Any other file.** These gates read `scripts/run.sh` alone. `docs/`, `README`s and Swift strings can go
  stale identically and are not covered here (`24BUNDLE-P2` is the open row for the shipped-Swift half).

## Acceptance obligations — checked mechanically, not asserted

1. **`git diff` on `scripts/run.sh` touches the final banner block ONLY.** Q4's whole risk is the 24LOADOUT
   precedent: the last "trivial" `run.sh` edit silently changed the boot contract two gate packages
   depended on. "It cannot have touched the serve probe" is a reading; the diff is a measurement.
2. **`gates/L1.3` unmodified, and its deterministic set green.** The queue names G1.3k explicitly. G1.3k
   and the step-7b serve probe it observes live at `run.sh:177-203`; the banner is at `:207-216`.
3. **The LIVE half is box-deferred, and said so out loud.** G1.3k and the L1.3 swap observers are
   `//go:build livegate` — they need Ollama and a provisioned loadout. `--apply-all` will DEFER them. That
   is not coverage, and the acceptance must record it as deferred rather than count it as passed
   (`24MUT-P1`: a coverage invariant with no per-round observer is how this goes wrong).

## Holes (recorded)

- **H-q4-textual — every gate here is a scan of a shell script's source text.** The reviewer's named,
  repeated failure is exactly this (`docs/03`: *a regex over source text that checked constructors
  existed, not that they were registered*). The defence, and its limit: `run.sh`'s user-facing
  instructions **are** string literals — the text is the artifact, not a proxy for a behaviour elsewhere,
  the same justification G-SRES-g uses for the committed plist. Where it stops being true is the moment an
  instruction is composed at runtime, which (a)'s limit above names. Recorded so this is not read as an
  effect gate.
- **H-q4-banner-shape — G-Q4-c freezes four tokens of the current banner.** If a later unit legitimately
  restructures the banner it will red, and the correct response is a change-log row, not a widened regex.
  That is the intended cost: the alternative is no anti-vacuity half at all.

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty (`gates/README.md`): a mutant patches an implementation, so it cannot precede one. At
acceptance the reviewer writes and proves at minimum: **re-add a `cd <missing-dir>` instruction** (G-Q4-a
red); **repoint the line at the Xcode scheme** (G-Q4-b red — the cheapest-green fix must be the first
thing certified against); **delete the whole banner block** (G-Q4-c red — the vacuous fix); and **defeat
each scanner's negative control** by making it flag nothing (both halves, red).

## Change log

*Created 2026-07-28. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| — | — | — |
