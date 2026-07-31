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

## Mutants — pre-registered here, written at acceptance

`mutants/` was empty at authoring (`gates/README.md`): a mutant patches an implementation, so it cannot
precede one. Pre-registered: **re-add a `cd <missing-dir>` instruction** (G-Q4-a red); **repoint the line
at the Xcode scheme** (G-Q4-b red — the cheapest-green fix must be the first thing certified against);
**delete the whole banner block** (G-Q4-c red — the vacuous fix); and **defeat each scanner's negative
control** by making it flag nothing (both halves, red).

**Written and certified 2026-07-28: 8/8 RED** (`REVIEW-Q4-runsh-banner-accept.md`). Three of the four
pre-registrations landed as written. **The fourth could not be built as specified, and that is recorded
rather than quietly dropped:** "defeat each scanner's negative control" requires mutating the scanner,
which lives in this unit's own gate file, and `mutant_applies` refuses that as **SELF-MUTATION** — *"it
modified the gate dir it certifies"* — so it certifies nothing and fails the pass. **[CITATION CORRECTED
2026-07-31, reviewer, r22 acceptance.]** This sentence used to read *"`scripts/mutants.sh:211` filters
`gates/` out of the changed set — a mutant that touches only a gate file reports 'the mutation changed
nothing'"*. That rule is gone (see `mutant_applies`: the old `grep -v '^gates/'` was replaced by the
own-gate-dir test), so the mechanism named here was stale while the conclusion it supports was not — a
mutant against this unit's own scanner is still refused, now for the narrower and better reason. The
negative
controls are therefore certified by construction instead: each runs on every invocation of its gate, and
four of the eight recorded mutants (`gq4a-echo-spelling`, `gq4a-help-header-cd`, `gq4b-help-swift-run`,
`gq4c-drop-log-line`) exist precisely because a control was too narrow — they were GREEN against the
authored gate and are RED against the amended one, which is the same evidence a control-defeating mutant
would have produced, obtained from the artifact side.

## Change log

*Created 2026-07-28. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-28 | **1. The three gates' notion of "instruction text" was corrected at acceptance, after the mutant pass measured this unit VACUOUS four ways.** (a)/(b) now scan the emitter idioms the script actually uses — `echo` added to `printf\|say\|die\|warn` — **plus the real stdout of `scripts/run.sh --help`, observed by EXECUTING it**; (c) now requires its four tokens inside the SUCCESS BANNER block rather than anywhere in the file. No assertion was weakened and no violation was redefined: what changed is which text counts as text the script shows a human. | Four mutants, all recorded and now RED: `gq4a-echo-spelling` (run.sh emits user-facing text with `echo` at `:49`, `:164` and inside `:212` — an echoed dead instruction was invisible), `gq4a-help-header-cd` + `gq4b-help-swift-run` (`:46` is `sed -n '2,30p' "$0"`, so **lines 2-30 ARE the help text** — a `#` in column 1 does not make a line unprinted, and that is precisely where the builder reported the same stale claim still living, `F-Q4-1`), and `gq4c-drop-log-line` (deleting the banner's `.run/scd.log` line left (c) green off `:165`'s boot-failure `die`, which mentions the same string — "the token appears somewhere" is a proxy, "the banner says it" is the effect). `docs/03` §3 makes a gate that stays green under a real defect a defect in the gate. **My error, and the named one:** *a regex over source text that checked the shape the author happened to have in mind.* `H-q4-textual` is now half-discharged — the help surface is an executed observation. Re-certified: 8/8 mutants RED. |
