# REPORT — `gates/retraction` (builder half): the `core/bundlepath` sweep, 2/2 green

*Builder pass, 2026-07-28. Unit gated reviewer-first at `a508f00` (`REVIEW-Q4-runsh-banner-accept.md` §6)
against `OPEN-FINDINGS.md` **24SRES-P2**. Built at `df51618`. Diff: one file, comments only.*

---

## 1. What I built

The reviewer's handoff was exact: *"The builder's next unit is the `core/bundlepath/bundlepath.go` sweep
that G-RET-a is red on. It is three comment lines, and it is the discharge of `24SRES-P2`."* It was three
comment sites, and it is.

Measured RED before touching anything:

```
$ go test -tags gate ./gates/retraction/ -count=1
core/bundlepath/bundlepath.go:61  still asserts "Byte-identical to Anchors.swift's runDir"
core/bundlepath/bundlepath.go:88  still asserts "byte-identical to the command Anchors.swift composed"
core/bundlepath/bundlepath.go:55  still asserts "an override (scripts/run.sh"
```

**Each site was rewritten, not deleted.** The contract says a paraphrase passes G-RET-a, so passing was
never the job — the job is that the next reader of the seam learns what the project *measured*. Each site
now states the derivation that is true **and names the measurement that killed the old claim**, so the
claim cannot quietly walk back in. I mirrored the reviewer's own corrected prose
(`gates/superd-resolve/CONTRACT.md` change-log rows 2/3 and the already-swept strings in `g_sres_test.go`)
rather than inventing a second account of the same measurement.

| site | what it said | what it says now |
|---|---|---|
| `:55` (`Resolve` doc) | the overrides' callers are *"`scripts/run.sh`, the `gates/superd` family"* | `gates/superd` + `gates/superd-deploy`, **the drivers that exist**; and the retraction itself is recorded inline, because *"the dev launcher uses them"* vs *"only two gate families use them"* is the premise whoever next decides to drop the overrides will read (row 2, `F-Q3-2`) |
| `:61` (`RunDir`) | *"Byte-identical to `Anchors.swift`'s runDir. If these two **ever** disagree…"* | the real, non-sandboxed dir **superd and the scd it spawns** share — the pair this package owns. The cross-language claim is named as RETRACTED and **false now, not one platform release away**: `ENABLE_APP_SANDBOX = YES`, the sandbox redirects `HOME`, the same expression in Swift lands in the container (`24BUNDLE-P1`, both sides executed). The old line's second error was the tense, and that had to go with it. |
| `:88` (`Compose`) | *"byte-identical to the command `Anchors.swift` composed for `SUPERD_TARGET_CMD` **and** to how `scripts/run.sh` launches scd"* | the `run.sh` half **kept** — it is real and I re-verified it (`scripts/run.sh:151` is `"${root}/.run/scd" --run-dir "${root}/.run"`). The `SUPERD_TARGET_CMD` half named as RETRACTED: the value the shell composes feeds the `launchctl setenv` path measured dead under the sandbox, so agreeing with it is evidence of nothing. |

## 2. The gates

```
$ go test -tags gate ./gates/retraction/ -count=1 -v
--- PASS: TestGRetA_RetractedClaimsAreSweptFromTheWholeUnit (0.01s)
--- PASS: TestGRetB_EveryDirectiveSweepsSomethingReal (0.00s)
ok  	superconductor/gates/retraction	0.235s
```

**A green I did not trust until I made it red on purpose.** All three directives, one at a time, restored
into the file and measured (then `git checkout --`, tree clean, green again):

```
=== restoring "Byte-identical to Anchors.swift's runDir"        → FAIL  bundlepath.go:19 still asserts …
=== restoring "byte-identical to the command Anchors.swift composed" → FAIL  bundlepath.go:19 still asserts …
=== restoring "an override (scripts/run.sh"                     → FAIL  bundlepath.go:19 still asserts …
```

Three directives, three teeth, each biting on the exact string it declares. This is not the reviewer's
mutant pass and does not substitute for it — it is the "prove the check bites before you trust its green"
rule, and it is the only reason I am willing to report green on a unit whose entire subject is prose.

## 3. Nothing else moved — measured, not asserted

The risk in this unit is not the sweep, it is the temptation to tidy something while in there.
`gates/superd-resolve` is ACCEPTED with 10 certified mutants; a behaviour change smuggled in under a
comment diff is exactly the drift `BUILD-QUEUE.md` forbids. Three independent measurements:

```
$ git show HEAD~1:core/bundlepath/bundlepath.go | grep -v '^[[:space:]]*//' | grep -v '^$' > /tmp/bp_old.txt
$ grep -v '^[[:space:]]*//' core/bundlepath/bundlepath.go | grep -v '^$' > /tmp/bp_new.txt
$ diff -u /tmp/bp_old.txt /tmp/bp_new.txt
  (no output — all 32 non-comment lines byte-identical to HEAD~1)

$ go test -tags gate ./gates/superd-resolve/ -count=1 -v     → 9/9 PASS

$ sh scripts/mutants.sh --apply-all gates/superd-resolve     → 10/10 RED
  MUTANT PASS: every recorded mutant made its gate RED.
```

The mutant re-run is the reviewer's own precedent from its row-4 prose sweep (*"re-certified by a full
`--apply-all` re-run after the edit"*), applied to the same class of edit on the other side of the seam.

## 4. Repo state at the end of this pass

| check | result |
|---|---|
| `go build ./...`, `go vet ./core/bundlepath/` | clean |
| `go test -tags gate ./gates/... -p 1 -count=1` | **one FAIL: `gates/antipattern`** — A03 at the recorded floor of **13**, symbol-for-symbol unchanged. `gates/retraction` has left the red list; it was the second FAIL last round. |
| `just mutants` | `MISSING mutants for: g` (`gates/retraction`) — gate-first, the reviewer writes them at acceptance. **But see F-RET-1/F-RET-2: it will not clear honestly.** |
| `just tripwire` | deterministic subset **GREEN**. `seal-fails-closed` reports `UNREACHABLE-THIS-ROUND (signed, but the screen is LOCKED — the SEP will not issue a key)` — the state the reviewer documented in `24TRIP-P4`, correctly not counted as a pass. Not mine and not fixable from here: it needs an unlocked console session. |
| working tree | clean but for four pre-existing untracked files (three `drive-unmanned-*.log`, one `memory/*.md`) — none mine, none added. |

Commands run, in order: the RED measurement · three edits · `go build ./...` · `go vet` ·
`go test -tags gate ./gates/retraction/ -count=1` · `go test -tags gate ./gates/superd-resolve/ -count=1` ·
`git diff` review · commit `df51618` · three bite tests · `go test -tags gate ./gates/... -p 1 -count=1` ·
`just mutants` · `just tripwire` · the comment-only diff proof · `sh scripts/mutants.sh --apply-all
gates/superd-resolve`.

## 5. Findings — handed back, not fixed

*Both are in `scripts/mutants.sh` and `gates/`, which are the reviewer's. Diagnosed precisely, untouched.*

### F-RET-1 — two of the three pre-registered mutants for this unit cannot be built by this runner, and G-RET-b cannot be mutated at all

`gates/retraction/CONTRACT.md` pre-registers three mutants for acceptance: **(1)** restore one retracted
sentence (G-RET-a), **(2)** point a directive at a path that does not exist, **(3)** delete every directive
in the tree (G-RET-b, both halves). (1) is fine — it patches `core/bundlepath/bundlepath.go`, which is what
I just proved three times over. **(2) and (3) patch `gates/superd-resolve/CONTRACT.md`, and**:

```
scripts/mutants.sh:211   changed="$(cd "${root}" && git diff --name-only | grep -v '^gates/')"
scripts/mutants.sh:212   if [ -z "${changed}" ]; then
                           "the mutation changed nothing — a mutant bug, not a passing gate. Skipping."  (return 3)
```

A `gates/`-only mutation is filtered to the empty set and **fails the pass**. This is the same wall the
reviewer hit in the Q4 pass (*"defeating each scanner's negative control requires mutating the scanner,
which lives in `gates/`"*) — recorded there as a one-off, but it is structural here rather than incidental,
because **G-RET-b's entire input surface lives under `gates/`**: `parseAll` (`g_ret_sweep_test.go:122`)
reads only `gates/*/CONTRACT.md`, so a directive cannot exist anywhere a mutant is allowed to touch.

The one non-`gates/` mutation that looks promising does not work either: `unsweepable` requires **all** of a
directive's declared paths to be dead (`live == 0`, `:194-200`), and all three directives name
`core/bundlepath, gates/superd-resolve`. Deleting `core/bundlepath` — a legal, non-`gates/` mutation —
leaves `live == 1` and G-RET-b correctly stays green. Killing the second path means touching `gates/`, and
a mutant that patches a `gates/` file *alongside* a non-`gates/` one is worse than useless: the gate would
see the mutation (the runner runs `go test` in the working tree, `:241`), but the restore is scoped to
`${changed}` (`:248`), so **the `gates/` half of the mutation would survive the pass as a dirty file**.

**So G-RET-b — the anti-vacuity half, the half that makes G-RET-a's green mean anything — has no runnable
mutant available to it.** I am not proposing which way out: hand-certification with the commands and output
recorded, as was done for `G-L23c`/`G-L23d` this same round, is the obvious precedent, and the choice is
the reviewer's. What I am asking for is that it not be *quietly* discovered at acceptance and rounded to
"G-RET-a's mutant covers the dir" — which is exactly what F-RET-2 says the machinery will do.

### F-RET-2 — `just mutants` will report this unit COVERED off one mutant, with G-RET-b uncertified

`gates/retraction` holds **one gate file** (`g_ret_sweep_test.go`, id `g` after
`basename | sed 's/_.*//'`) and **two gates**. That trips the `worthalook` fallback:

```
scripts/mutants.sh:101   if [ "${gate_count}" -eq 1 ] && ls "${mut_dir}"/*.sh >/dev/null 2>&1; then continue
```

whose stated premise is *"with EXACTLY ONE gate file in the dir, a recorded mutant unambiguously covers it
— there is no other gate the mutants could belong to."* True of the gate **file**; false of the **gate**.
`worthalook` happens to be safe (two gate ids, two `.sh` mutants), so the premise has never been tested by
a single-file dir with two gates — and this is one. Combined with F-RET-1, the predictable outcome at
acceptance is: one G-RET-a mutant lands, `just mutants` flips from `MISSING mutants for: g` to
`all gates in gates/retraction have a recorded mutant`, and **G-RET-b is certified by nothing**.

That is `24MUT-P2`'s shape — an honest gate with an unobserved verdict — reappearing one layer up, in the
same file that row corrected, in the branch it did not close. It is worth saying plainly: this would be a
coverage invariant reporting success over a unit whose own subject is a check that reports success without
checking.

## HOLES

- **H-ret-paraphrase-is-mine-to-honour.** The gate cannot distinguish a real sweep from a reword — its
  contract says so. Everything that makes this diff a *correction* rather than a gate-dodge is builder
  judgement plus reviewer reading. Recorded so the green is not read as more than it is; §1's table is the
  argument, and it is prose, not evidence.
- **H-ret-audit-prose-must-quote-what-was-retracted.** All three retracted strings still exist verbatim in
  `OPEN-FINDINGS.md`, `AUDIT-FINDINGS-2026-07-28-PROVER25.md`, `REVIEW-Q4-runsh-banner-accept.md` and (now)
  `TODO-retraction.md` / this report — necessarily, because that is how a finding is stated. They are green
  only because no directive declares a path that reaches them. The convention therefore stays satisfiable
  only while declared paths are narrow; a future directive naming `.`, or a broad dir, reds the project's
  entire evidence trail and the rule gets deleted rather than obeyed — the failure mode the contract's own
  declaring-contract exclusion exists to prevent, one scope wider. The exclusion is per-directive
  (`f == declBy`, `:173`) and does not generalise.
- **H-ret-one-producer, from the other side.** The contract records that the convention has one producer.
  Building against it, the sharper statement is: **three of the four instances that motivated this unit
  have no directive and are untouched by it** — `F-Q3-1` (`packaging/`), `F-Q4-1` (`scripts/run.sh:6`,
  parked, and per the Q4 review *printed to the operator by `run.sh --help`*, so it is a shipped string
  rather than a comment), `24BUNDLE-P2` (`superConductor/`). Two of those live in parked or NOT-QUEUED
  units, which is a good reason for each and no reason for the class. The mechanism now exists; the class
  is not closed by it, and a reader seeing `gates/retraction` green should not conclude otherwise.
- **H-ret-no-GATES.md.** `PROMPT-BUILD.md` §1 names `gates/<unit>/GATES.md`; this unit has none — the
  contract's "The gates" table is the definition of done. Same local convention as `gates/superd-resolve`
  and `gates/runsh-banner`, so no defect. Flagged only so it does not read as a missing file, and because
  it is now the third unit in a row where the prompt names a file the project does not use.
- **H-ret-24BUNDLE-P1-unchanged.** My `:61` rewrite records that the shell's half of the rendezvous is
  broken today. It does not fix it, and nothing in this pass touched the seam's behaviour. `24BUNDLE-P1`
  is open, its remedy is the operator design decision the row names, and `core/bundlepath` now says so at
  the line where a reader would otherwise assume the opposite. That is the whole of what a comment sweep
  can do about a `HIGH` finding, and it should not be read as any part of its discharge.

## Nothing in `GATES.md`/`CONTRACT.md` I think is wrong

The gate is correctly shaped and it caught the real thing on the first run. My only disagreements with the
unit are F-RET-1 and F-RET-2, and both are about the machinery that will certify it, not about what it
asserts. `G-RET-b`'s existence is the reason this unit is worth having; that it cannot currently be
mutated is a defect in the runner's reach, not an argument against the gate.

**`gates/retraction` is 2/2 green and `24SRES-P2`'s sweep is landed. I cannot declare it done — the
reviewer's mutant pass is what makes green sufficient.** Stopping here.
