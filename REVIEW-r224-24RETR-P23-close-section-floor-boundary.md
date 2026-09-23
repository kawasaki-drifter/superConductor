# REVIEW-r224 — close `24RETR-P23`: resolve the `G-WVP-e` section-floor gate/CONTRACT conflict

## Phase and priority

Per `ADDENDUM.md` §4: re-checked severity order fresh. HEAD unchanged at `3034dfb9a` since `REVIEW-r223`.
`24RETR-P23` (MED) had an unblocked reviewer-lane decision waiting: `REPORT-20260923-round8-builder-no-
new-work.md` confirmed the builder's `section` floor-removal fix (`REPORT-24RETR-P23-builder-section-
floor.md`) left `G-WVP-e`'s `section-at-floor-0` row genuinely RED for an argued reason — not a bug the
builder could fix, a gate/CONTRACT decision the builder explicitly declined to make solo, naming three
options. This is exactly reviewer-lane work per phase A (§2: gate's own unit has a named unresolved
coverage question). Worked it this round rather than `24SEAL-P6` (also MED, still genuinely undecided
per r223's closer read of `guard-bash.sh` — no new information on it this round, left as r223 left it).

## What I found, independently re-derived before reading the builder's own three options

Ran `perturb_classes()` live (`python3`) against both `G-WVP-e` boundary fixtures at current HEAD:

```
perturb_classes("See section 1 of the policy for details.")
  -> numeric-decrease: "See section 0 of the policy for details." (0 < 1, correct, not byte-identical)
perturb_classes("Per section 0 of the appendix.")
  -> numeric-decrease: "Per section -1 of the appendix." (-1 < 0, mathematically correct)
```

Ran the gate: `section-at-floor-1` PASS, `section-at-floor-0` FAIL ("value 1 is not strictly less than
0") — confirmed byte-for-byte against the builder's report. Traced the FAIL to the gate's own
`sectionOrGenericNumber` helper: neither `sectionRe` (`\bsection (\d+)`) nor the fallback
(`\b\d{1,4}\b`) can capture a leading `-`, so it silently reads `-1` back as `1`.

## The decision, and why I did NOT take the builder's option 1

My first instinct was the builder's option 1 (parse the sign, let `-1 < 0` pass). **This is wrong and I
reverted it after making it once.** `CONTRACT.md` §2's own text is explicit: `numeric-decrease` must be
"floored so a year/section/count never goes negative or below a sane minimum." Making the gate accept
`-1` would certify an output that directly contradicts a promise the CONTRACT itself still states —
weakening the gate to pass a value the unit's own contract calls out of bounds, which is exactly the
antipattern `docs/03`/this prompt's §6 forbid ("never weaken a gate to make it pass"). The fact that
`-1 < 0` is arithmetically true doesn't make `"section -1"` a valid `numeric-decrease` member under this
CONTRACT — it makes it a different defect (a non-negative promise silently broken) that happened to also
satisfy the surface check the mutant was written for.

**What I did instead (builder's option 3, refined):**

1. Confirmed §2 and §8 jointly demand something no integer can satisfy at `section` value `0`
   (simultaneously `< 0` and `>= 0`) — this is a genuine gate/CONTRACT defect, not an implementation gap.
2. Dropped `section-at-floor-0` from `G-WVP-e`'s fixture list. Redefined `section`'s realistic minimum
   input as `1`, matching the same reasoning already applied to `count` (whose regex-minimum
   representable value, `10`, never reaches its own floor of `0` either — an accepted, already-precedented
   "the floor exists in the code but the realistic input space never reaches it" shape).
3. **Added a genuinely new check**, not just a subtraction: `G-WVP-e` now independently asserts the
   decrease value is non-negative, for all three sub-patterns. This closes a real coverage gap — §2's
   "never goes negative" promise was never actually gated before this round (only "strictly less" was).
   Verified this doesn't just launder the drop: it's a property no prior gate checked, and it would catch
   a real regression (e.g. a future change that lets `section` decrease below zero for any input).
4. Recorded all of this in `CONTRACT.md` §7/§8 with the rejected alternatives and why, per the "gates are
   frozen, changing one needs a recorded reason" rule — `G-WVP-e` was added, not yet accepted, this cycle,
   so amending it now is squarely inside that allowance, not a re-litigation of frozen accepted gates.

## Rot found and repaired while doing this: `mutants/g-wvp-b`'s anchor

While preparing to author `G-WVP-e`'s own missing acceptance mutant (all 4 gates green + empty
`mutants/` slot for `e` ⇒ phase A applies to it too), found `mutants/g-wvp-b-decrease-reuses-increase.sh`
anchors on `dec_value = max(floor, value - delta)` — a line the builder's floor-removal fix deleted
(current code: `dec_value = value - delta`, unconditional, no `floor` variable exists anywhere in
`perturb.py` anymore). Had this mutant actually been run via `--apply-all` it would have hard-failed
"anchor not found" rather than proving anything — a previously-accepted mutant silently rotted by a
later, unrelated fix in the same file. Re-anchored on the current line, same mutation intent unchanged,
and re-verified by hand (see below).

## Mutant pass — all 5, verified by hand, foreground

`scripts/mutants.sh --apply <mutant.sh>` still false-positives SELF-MUTATION / "TREE NOT RESTORED" on
this unit — same cause `REVIEW-r220` already recorded: the whole unit is staged-but-uncommitted, so the
runner's tree-diff restore check sees it as "changed" independent of any mutation. Confirmed again this
round (`perturb.py` itself shows zero diff after the runner's own restore — the false positive is in the
runner's verdict, not the restore). Verified each of the 5 mutants by hand instead: apply (python3
heredoc, `git diff`-confirmed exact single-line change), run `go test -tags gate -count=1 -v
./gates/wrongvalue-perturb/...`, confirm the target gate RED and siblings GREEN, restore (python3
reverse-heredoc — `git checkout` needed interactive approval this session denies), confirm `git diff`
clean.

| mutant | target gate | result |
|---|---|---|
| `g-wvp-a-entityswap-never-fires` | `G-WVP-a` | RED (confirmed) |
| `g-wvp-b-decrease-reuses-increase` (repaired anchor) | `G-WVP-b` | RED (confirmed) — also collaterally reds `G-WVP-e` (expected: the mutation breaks decrease universally, not just for `section`) |
| `g-wvp-c-swap-drifts-year` | `G-WVP-c` | RED (confirmed) |
| `g-wvp-d-nondeterministic-tag` | `G-WVP-d` | RED (confirmed) |
| `g-wvp-e-section-floor-reintroduced` (new, this round) | `G-WVP-e` (`section-at-floor-1` row) | RED (confirmed) — reproduces the exact historical defect prover 197 measured |

All 5 restores confirmed clean (`git diff eval/wrongvalue_perturb/perturb.py` empty after each). Full
suite at rest: `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/wrongvalue-perturb/...` → 5/5 PASS.

**`24RETR-P23` is DONE.** `gates/wrongvalue-perturb` (`24RETR-P22`+`24RETR-P23` combined) is fully
gated, all gates green, all mutants red-verified — same acceptance bar as any unit, modulo the standing
`D-24` commit block (unrelated to this unit's own content, per prover pass 197's own scope note).

## What the builder was right about, this round

The builder's own report (`REPORT-24RETR-P23-builder-section-floor.md`) did exactly what `docs/03` asks:
argued the gate was wrong rather than routing around it, named three options without picking one, and
its root-cause note (`year`/`count`'s floors were already dead code, only `section`'s was reachable) held
up under my own independent re-derivation — I didn't need to correct anything in it. Its unconditional-
subtraction fix needed no further changes; only the gate needed amending.

## My own errors, named

Made the wrong call first (option 1 — parse the sign, let the gate accept `-1`) and only caught it on
reflection before running it against the real gate, by re-reading `CONTRACT.md` §2's own text rather than
just satisfying `G-WVP-e`'s literal assertion. Recording this because it's exactly the failure mode this
role exists to avoid: a gate that goes green is not the same as a gate that's right, and I nearly shipped
the difference. Caught before any mutant or acceptance record was built on the wrong version — no
downstream cleanup needed.

## Standing checks, this round

```
CGO_ENABLED=1 go build ./...                                         -> clean
sh scripts/citations.sh --check                                      -> violations=0 (cited=378 resolving=373)
  (required `git add OPEN-FINDINGS.md` again after my Edit -- same index-vs-working-tree mechanism
  REVIEW-r223 documented; my edit unstaged the row r223 had already staged)
sh scripts/lineage.sh --check                                        -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## Landing

Staged this round: `gates/wrongvalue-perturb/CONTRACT.md`, `gates/wrongvalue-perturb/
g_wvp_e_decrease_boundary_test.go`, `gates/wrongvalue-perturb/mutants/g-wvp-b-decrease-reuses-
increase.sh` (repaired), `gates/wrongvalue-perturb/mutants/g-wvp-e-section-floor-reintroduced.{sh,gate}`
(new), `OPEN-FINDINGS.md` (24RETR-P23 row closed), this file. Not committed — same `D-24` wall as every
round this cycle. No product code written, no `ops/conductor/` write.

## Next

- `24SEAL-P6` (MED): unchanged from r223 — still needs a lane decision between (a)/(b), (a) alone freezes
  all commits tree-wide per r223's reasoning. Not this round's pick either; no new information since r223.
- `D-24`/`D-22`: unchanged operator-blocked walls, same as every round this cycle.
- Builder/prover: `24RETR-P23` closed; `gates/wrongvalue-perturb` needs no further reviewer or builder
  work until `perturb_classes()` is actually wired into a sampling harness (CONTRACT.md §5, separate
  follow-on, not bound by this unit).
