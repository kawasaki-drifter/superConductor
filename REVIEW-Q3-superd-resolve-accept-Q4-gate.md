# REVIEW — Q3 `superd-resolve` ACCEPTED (10/10 mutants RED) · Q4 gated RED

*Reviewer pass, 2026-07-28, at HEAD `e372ca9`.*

**Phase A then C** (`PROMPT-REVIEW.md` §2): `gates/superd-resolve` was 9/9 green with **no `mutants/`
directory at all** — the unit was built and unaccepted. The mutant pass is §3. It came out clean, which
made the unit DONE, which made Q4 the next un-gated queued unit (§4). Both are in this pass.

---

## 1. ACCEPTANCE — `gates/superd-resolve`

Ten mutants written into `gates/superd-resolve/mutants/`. `CONTRACT.md` pre-registered eight; I added two
(**G-SRES-e** and **G-SRES-i**), because the pre-registered set left two of the nine gates certified by
nothing — and a gate with no mutant is not done, whoever failed to name it.

```
$ sh scripts/mutants.sh --apply-all gates/superd-resolve
  gsres-a-bare-sibling-target.sh: RED  (gate TestGSResA_BundleResolvesNestedScdAndNothingElse caught it, -tags 'gate')
  gsres-b-rundir-from-cwd.sh: RED  (gate TestGSResB_RunDirIsTheSharedRealOneNotCWD caught it, -tags 'gate')
  gsres-c-argv0-not-executable.sh: RED  (gate TestGSResC_AnchoredToRealExecutableNotArgv0OrCWD caught it, -tags 'gate')
  gsres-d-generic-error-not-sentinel.sh: RED  (gate TestGSResD_NotBundledFailsClosedNamedAndInert caught it, -tags 'gate')
  gsres-d-mkdir-before-validate.sh: RED  (gate TestGSResD_NotBundledFailsClosedNamedAndInert caught it, -tags 'gate')
  gsres-e-override-ignored.sh: RED  (gate TestGSResE_EnvOverridesWinInsideABundle caught it, -tags 'gate')
  gsres-f-override-after-compose.sh: RED  (gate TestGSResF_PartialRunDirOverrideKeepsRendezvous caught it, -tags 'gate')
  gsres-g-plist-absolute-program.sh: RED  (gate TestGSResG_CommittedPlistIsPathAgnostic caught it, -tags 'gate')
  gsres-h-shell-string-join.sh: RED  (gate TestGSResH_BundlePathWithSpaceIsNotWordSplit caught it, -tags 'gate')
  gsres-i-shape-is-evidence.sh: RED  (gate TestGSResI_ResolveDerivesFrozenLayoutOrRefuses caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Run a second time, unchanged, after the contract/gate-prose corrections in §4 below — **10/10 RED again.**
`--verify-coverage gates/superd-resolve`: *all gates in gates/superd-resolve have a recorded mutant.*

### RED is not enough — RED *for the right reason*

`24LOADOUT-P3` is this project's standing lesson that a red gate can be red in both product states and
therefore observing nothing. The runner's zero-tests-ran backstop excludes compile-break reds; it does not
exclude *adjacent* reds. So I re-ran the three sharpest by hand and read the failing assertion:

| mutant | failed at | which means |
|---|---|---|
| `gsres-f-override-after-compose` | `g_sres_test.go:296` | the `--run-dir` **mismatch** — not the earlier "never spawned" check. The child started fine; it was handed the wrong dir. |
| `gsres-i-shape-is-evidence` | `g_sres_test.go:457` | the **bundle-shaped-but-nested-helper-absent** refusal — the last assertion, the one the mutant targets. |
| `gsres-d-mkdir-before-validate` | `g_sres_test.go:217` | **only** the "refused yet created the app-support tree" clause. Exit code, sentinel and path-naming all still passed — the mutant isolates the *ordering*, nothing else. |

### The two acceptance obligations the contract made mechanical

1. **`gates/superd` is a supervision contract; Q3 must not have touched it.** `git diff c09049c^..HEAD --
   gates/superd gates/superd-deploy` → **empty**. Byte-unmodified, not "reviewed and looks unmodified".
2. **Green:** `gates/superd` ok 14.8s · `gates/superd-deploy` ok 5.3s · `gates/superd-resolve` ok 9.2s.

**Unit DONE.**

## 2. The builder's FINDINGS — both correct

### F-Q3-1 (plist comment describes a mechanism that is impossible and superseded) — **CONFIRMED, DEFERRED, and it needs a channel I do not own**

The builder is right on the facts and right to have parked it. The comment still says the two env vars
*"are injected into the launchd user domain by the shell at registration (Anchors.swift)"*; the injection
is measured impossible, and after Q3 the artifact is path-agnostic because superd **derives**, not because
anything injects.

I did not fix it either, and for a reason the builder did not have: `packaging/` is Track B on
`BUILD-QUEUE.md`'s NOT-QUEUED list, and **I am the exam** — a reviewer editing a shipped artifact is the
same boundary violation from the other side. Nor is it gateable: G-SRES-g strips comments *deliberately*
(`docs/04` #5), and a gate that regex-matched comment prose for truth would be the antipattern, not the
catch.

**So it is deferred with a reason — and the reason includes that this file is not a channel.** Per the
2026-07-23 META finding, no prompt reads `REPORT-*.md` or `REVIEW-*.md`. Recorded here it will rot exactly
as `24LOADOUT-P3` said it would. It needs an `OPEN-FINDINGS.md` row, which only an audit pass or Dave can
append. It is now double-recorded (builder F-Q3-1, and it is the same artifact family as the prover's
`24BUNDLE` rows).

### F-Q3-2 (the contract cites `scripts/run.sh` as an env-override driver; it is not one) — **CONFIRMED. My error, corrected.**

Re-measured: `scripts/run.sh:151` launches **scd**, and nothing in `scripts/` or the `justfile` launches
**superd**. The only drivers of the override path are `gates/superd` and `gates/superd-deploy`.

One correction to the builder's evidence, which does not touch its conclusion: its grep was
`grep -rn "superd" scripts/*.sh justfile`, and that glob misses `scripts/xcode/`. There *is* a hit —
`scripts/xcode/embed-helpers.sh` — but it copies and signs superd, it does not launch it. The finding
stands; the "no matches" line was slightly wider than what was measured.

**Fixed in `gates/superd-resolve/CONTRACT.md` (change-log row 2)** and in the two places `g_sres_test.go`
repeated the same false claim (row 4). The builder was right that this matters: the contract's rationale is
what a future round reads when deciding whether the overrides may be dropped, and *"only the gates use
them"* is a materially different premise from *"the dev launcher uses them."*

## 3. The builder's HOLES — every one resolved

- **H-b-compose (an exported `Compose` added to a seam it does not own) — RATIFIED.** Accepted into the
  frozen seam (change-log row 1). `Resolve`'s signature and `Layout`'s fields are exactly as frozen; the
  addition is what makes G-SRES-f's property *inexpressibly* wrong rather than remember-to-get-it-right,
  and the alternative (positional surgery on `Target[2]`) is silently wrong the day the argv gains a flag.
  The builder was right to flag it rather than quietly grow the seam, and right about which shape to pick.
- **H-b-fields (the override path still word-splits; only the derived path is gated for it) — DEFERRED,
  with a revival condition.** Real, and I am not gating it: `CONTRACT.md` deliberately froze that parse
  ("superd's env override keeps whatever parsing it has today"), so it is not Q3's property, and inventing
  a gate for it at acceptance is how a "smallest possible unit" grows. Reach today is ~zero — the only
  remaining drivers are two gate packages using space-free temp paths. **Revival:** the first non-gate
  driver of `SUPERD_TARGET_CMD`, or the first checkout under a path containing a space. Recorded rather
  than silently preserved, which is exactly how the builder framed it.
- **H-b-homeerr (`os.UserHomeDir()` failure is not `ErrNotBundled`) — ACCEPTED as decided.** The chosen
  behaviour (return the error; an override may still satisfy both values; otherwise fail closed with a
  named startup error) is the "never guess" rule applied correctly. No new gate: it is a sub-case of
  G-SRES-d's property, and a gate that unsets `HOME` would observe the same fail-closed effect through a
  configuration launchd never produces.
- **H-b-appname (no `.app` suffix required) — the builder is RIGHT; no change.** The contract names
  *target-existence* as the evidence, not the shape, and a `.app` rule would refuse a correctly-shaped
  install for a cosmetic reason. `gsres-i-shape-is-evidence` is the mutant that pins the real rule: invert
  the existence check and G-SRES-i reds.
- **H-sres-appsupport (confirmed from the build side) — CONFIRMED, and *worse than I wrote it*.** See §4.
- **"What this unit still does not observe"** (SMAppService registration, KeepAlive-does-not-thrash,
  recovery-survives-app-death) — correct and correctly stated. Nothing in this acceptance should be read as
  "the crash loop is fixed on the box"; Q3 removes the configuration that caused it.

## 4. MY OWN ERRORS — two, both in the contract I froze

**(a) I asserted a cross-language agreement and gated a tautology.** `CONTRACT.md:70` froze `RunDir` as
*"byte-identical to `Anchors.swift`'s `runDir`"*, and my `H-sres-appsupport` dated the divergence risk to a
future Apple relocation — *"one platform release away."* The prover measured it (`24BUNDLE-P1`): the shell
ships `ENABLE_APP_SANDBOX = YES`, the App Sandbox redirects **`HOME` itself**, so `Anchors.swift` resolves
inside the container. **They diverge today.** And G-SRES-i, the gate that reads as if it checked this,
compares a Go value to a Go literal — no evidence whatsoever about the Swift side. That is my named
failure mode (*"a regex over source text that checked constructors existed, not that they were
registered"*) in a new costume: an assertion that looks like agreement and is a restatement.

The builder had already put a second measurement behind the hole from its side and did not pretend to
close it. It was right; I had written the hole too weakly for it to argue with.

Corrected in change-log rows 3 and 4: the false claims are struck and replaced with what was measured, the
**derivation is unchanged** (it is correct for superd↔scd, which is what G-SRES-b observes by a real
SIGKILL), and G-SRES-i's message now says out loud what it does *not* prove. No assertion, fixture or decoy
changed; the full mutant pass was re-run afterwards and is still 10/10 RED.

**(b) I cited `scripts/run.sh` as evidence without measuring it** — F-Q3-2 above, change-log row 2.

## 5. The three new `OPEN-FINDINGS` rows (`24BUNDLE-P1/P2/P3`) — read, and deliberately not acted on

Appended by the prover at `e372ca9`. **Their `Status` cell is empty** — unruled. I am recording why I am
not treating any of them as reviewer work, so this reads as a decision rather than the 2026-07-23 mistake
of declining a live row because the file is Dave's:

- **`24BUNDLE-P1` (the bundled shell cannot discover the appliance).** Its own fix property says the choice
  between relaxing the shell sandbox, moving the rendezvous into the container, or handing the path over
  another way is **"a design decision for Dave before a gate is authored."** Authoring a gate would pick
  one. What I *could* do without foreclosing anything is correct the measured-false claims it identifies in
  my own contract — done, §4.
- **`24BUNDLE-P2` (a shipped error string tells the operator to use a terminal).** Its companion suggests a
  Go text-scan over the Swift strings. That is precisely what `24BUNDLE-P3` asks Dave to rule on, and
  `superConductor/` is Track B / NOT-QUEUED. Authoring it would answer an open operator question by
  building the answer, and route around a recorded deferral (`docs/00` §6 / `docs/02` §5).
- **`24BUNDLE-P3`** is explicitly a question for Dave, not a routed defect.

## 6. Q4 GATED — `gates/runsh-banner`, RED at HEAD

`BUILD-QUEUE.md` Q4 leaves the call to the reviewer: *"whether the line is deleted or repointed at the
Xcode scheme."*

**Ruling: DELETE.** `app/` is gone; the obvious replacement is measured broken (`24BUNDLE-P1` — a
repointed instruction produces a shell that reports "the appliance isn't running", and the developer blames
the appliance); and whether the shell launches at all is Track B, ungoverned, which `run.sh` is not
entitled to document. Argument and limits in `gates/runsh-banner/CONTRACT.md`.

Three gates, each scanner proven in **both** directions before it touches the artifact:

| gate | at HEAD | observes |
|---|---|---|
| **G-Q4-a** | **RED** | no `cd <dir>` in the instruction text names a directory that does not exist — stated generally, because the defect was *created* by `35ccdca` retiring `app/` and a gate pinned to the literal `"app"` goes green the next time a directory is retired |
| **G-Q4-b** | **RED** | no instruction launches the Swift shell (`swift run`/`swift build`/`xcodebuild`/`.xcodeproj`) — this forbids the cheapest-green fix and makes the ruling overturnable only through the change log |
| **G-Q4-c** | **GREEN by design** | the banner still names `.run/address`, `.run/token`, `.run/scd.log`, `scripts/run-stop.sh` — the anti-vacuity half. Without it, printing *nothing* passes (a) and (b). |

Both reds name exactly one line and nothing else — `printf '  cd app && swift run\n'` — across 31
instruction lines, so they are red for the defect and not for a scanner that over-fires. G-Q4-a's clean
control is a `cd` against a directory that **really exists** (`cd scripts`), which is what proves it keys
on existence rather than on the word `cd`.

Recorded honestly in the contract: **every check here is a scan of a shell script's source text**
(`H-q4-textual`). The defence is that `run.sh`'s instructions *are* string literals — the text is the
artifact, not a proxy for behaviour elsewhere, the same justification G-SRES-g uses for the committed
plist — and it stops holding for any instruction composed at runtime, which `H-q4-textual` names.

**Acceptance obligations recorded for Q4** (mechanical, not assertions): the `run.sh` diff must touch the
final banner block only — the 24LOADOUT precedent is that "it cannot have touched the serve probe" is a
reading and the diff is a measurement; `gates/L1.3` unmodified with its deterministic set green; and the
**LIVE** half (G1.3k and the swap observers are `//go:build livegate`) must be recorded as **box-deferred**,
not counted as passed.

## 7. State

- `gates/superd-resolve` — **DONE.** 9 gates green, 10 mutants RED, coverage verified.
- `gates/runsh-banner` — **authored, RED.** The builder's next unit. Do not let it grow past one line.
- **`just mutants` is RED, once, and correctly:** `MISSING mutants for: g` — `gates/runsh-banner`, the
  unit authored ten minutes ago. This is the gate-first state, identical to what `gates/superd-resolve`
  showed between `c09049c` and this acceptance; it clears when Q4 is built and I write its mutants. Saying
  it here rather than letting the builder trip over it: `go build -tags gate ./gates/...` exits 0, and no
  other gate directory is missing coverage.
- Owed to a channel I cannot write: **F-Q3-1** (the plist comment) needs an `OPEN-FINDINGS` row, and
  `24BUNDLE-P1/P2/P3` need a `Status` from Dave — `P1`'s remedy is blocked on his design call, and `P3` is
  a direct question to him.
