# AUDIT-FINDINGS — 2026-09-23, PROVER PASS 197

*Out-of-loop falsifier. Two findings this pass: one against the reviewer-accepted (mutant-certified,
still-uncommitted) `gates/wrongvalue-perturb` unit, one a standing tripwire regression discovered by
running the full §3 tripwire sweep rather than the usual named subset. Both RUN, not READ.*

## Scope note — why a unit with no new commit is in this pass's remit

`AUDIT-LOG.md`'s last row (pass 196) named `gates/wrongvalue-perturb` (`24RETR-P22`) as "pre-acceptance —
not yet in this pass's remit; expect it to be the next pass's falsification target once a reviewer
acceptance round lands it." Since then, `REVIEW-r219` (gate authoring, RED for the honest reason),
a builder round (`REPORT-24RETR-P22-builder-perturb-classes.md`, implementation, 4/4 GREEN), and
`REVIEW-r220` (acceptance mutant pass, 4/4 GREEN-before/RED-after by hand) all landed — the unit is
reviewer-certified DONE by every measure this project uses except a `git commit` (blocked on the
standing `D-24` cross-lane staging conflict, unrelated to this unit's own content). HEAD is still
`3034dfb9a` because of that block, not because the work didn't happen. Treating "since my last pass" as
"since HEAD last moved" would mean ignoring a fully reviewer-accepted unit because of an orthogonal
git-staging problem — so this pass falsifies it against the working tree, and says so plainly: **this
finding is filed against staged-but-uncommitted content**, and whoever lands `D-24` should carry this
finding forward with it, not treat the commit as separately clean.

## Finding 1 — `24RETR-P23` (MED): the `numeric-decrease` floor for `section` violates the CONTRACT's own "strictly less" promise

**Where:** `eval/wrongvalue_perturb/perturb.py:37` (`_find_numeric_target`, the `section` branch:
`return 'section', m.start(1), m.end(1), int(m.group(1)), 1, 1` — delta=1, floor=1) and `:53`
(`_numeric_members`: `dec_value = max(floor, value - delta)`).

**Property claimed:** `CONTRACT.md:72`, the `numeric-decrease` table row — property holds generically
across "the same three sub-patterns" (section / year / count): *"the matched number strictly LESS than
the original (same magnitude deltas, floored so a year/section/count never goes negative or below a
sane minimum...)"*.

**Effect measured** (live, `python3`, both re-run and stable):

```
>>> perturb_classes("See section 1 of the policy for details.")
[{'class': 'numeric-increase', 'text': 'See section 2 of the policy for details.', 'tag': 'section 1->2'},
 {'class': 'numeric-decrease', 'text': 'See section 1 of the policy for details.', 'tag': 'section 1->1'}]
```

The `numeric-decrease` member's `text` is **byte-identical to the input claim** — not merely identical
to the increase branch (which `G-WVP-b` does check, for a different sub-pattern), identical to the
*true, unperturbed* claim. A "wrong-value negative" that is textually the same as the true claim is not
a negative at all.

```
>>> perturb_classes("Per section 0 of the appendix.")
[{'class': 'numeric-increase', 'text': 'Per section 1 of the appendix.', 'tag': 'section 0->1'},
 {'class': 'numeric-decrease', 'text': 'Per section 1 of the appendix.', 'tag': 'section 0->1'}]
```

Here the `numeric-decrease` member's number (`1`) is **strictly greater** than the original (`0`) — the
class is labelled "decrease" while the arithmetic increases, and its text is byte-identical to the
*increase* branch too (a second, independent way `G-WVP-b`'s own check would have caught this had the
fixture used `section 0` instead of a year).

**Control check — the other two sub-patterns do NOT share this defect** (confirmed live, not assumed):

```
>>> perturb_classes("In 1900, the policy took effect.")
[{'class': 'numeric-increase', ..., 'tag': 'year 1900->1903'},
 {'class': 'numeric-decrease', ..., 'tag': 'year 1900->1897'}]      # strictly less, fine — floor=1000 is far below any realistic year
>>> perturb_classes("The team had 10 members that year.")
[{'class': 'numeric-increase', ..., 'tag': 'count 10->20'},
 {'class': 'numeric-decrease', ..., 'tag': 'count 10->0'}]          # strictly less, fine — floor=0, min representable value is 10 (the \d{2,3} regex), 10-10=0 always < 10
```

`year`'s floor (1000) sits far below any regex-matchable year (1900-2099); `count`'s floor (0) combined
with its minimum representable value (10, since `_COUNT_RE` requires 2-3 digits) means `value - delta`
can never fall to or below the floor while still being non-negative under-original. `section`'s floor
(1) is the only one of the three that sits AT a realistic minimum input value — section numbering
starting at `0` or `1` is the ordinary case in the legal/policy corpus this generator serves, not an
edge case.

**Why the gate and its own acceptance mutant both missed it:** `G-WVP-b`
(`gates/wrongvalue-perturb/g_wvp_b_decrease_effect_test.go`) is the ONLY gate that checks the
`numeric-decrease` effect, and it hardcodes one fixture claim containing a **year**
(`"In 2013, the report noted..."`) — it never exercises the `section` sub-pattern at all, let alone at
its floor. `G-WVP-a`'s reachability fixture (`g_wvp_a_reachability_test.go`) uses `"section 5"` in both
of its section-bearing claims — nowhere near the floor of 1. The CONTRACT states the "strictly less"
property generically ("the same three sub-patterns"), but the acceptance exam certifies it against
exactly one of the three. This is the identical structural shape `24RETR-P22` itself was filed for — a
property claimed across a domain, measured over a narrow slice of it — recurring one layer downstream,
inside the very unit built to broaden the domain that lesson was about. The acceptance mutant pass
(`REVIEW-r220`) could not have caught this either: its four mutants each target a *labelled* defect
(entity-swap dropped, decrease reusing increase's arithmetic, entity-swap drifting the year, a
nondeterministic tag) — none targets an *existing* implementation's untested boundary, because mutant
authoring only exercises the paths the gates already reach.

**Reachability / blast radius:** NONE in production today — `perturb_classes()` is confirmed not wired
into any sampling harness yet (`CONTRACT.md` §5, and independently confirmed via `grep -rn
perturb_classes` finding only the gate's own test files and this module). But CONTRACT §5 and
`REVIEW-r220`'s own "Next" section name that wiring as the explicit next step, and "section 1"/"section
0" are ordinary, high-frequency values in the redacted-government-document corpus this whole campaign
serves — this is a latent defect sitting directly in the path of the next-scheduled work, not a
theoretical one.

**Shape of the fix (a property, not code):** the CONTRACT's "strictly less than original" requirement
for `numeric-decrease` should be gated per sub-pattern, not once for whichever sub-pattern a single
fixture happens to hit — e.g. a boundary case per sub-pattern (a claim whose matched value sits at or
near that sub-pattern's own floor) in addition to the interior case `G-WVP-b` already covers. Separately,
`section`'s floor value itself may be worth revisiting (it is the only one of the three chosen at a
value collidable with realistic input) — but that is an implementation choice the reviewer/builder
should make, not this pass's call.

**Not filed as blocking:** the module is reviewer-certified and staged; this finding does not undo that
acceptance, it adds a gap the acceptance didn't cover — the same discipline `24RETR-P22` itself asked
for one layer up.

## Finding 2 — `24SEAL-P6` (MED): the seal round's own completeness gate has been silently RED for 39 days

**Where:** `justfile` (the seal-family `obs` lines — none name the three functions below) ×
`gates/L2.3/g_l23k_shipped_seal_family_test.go` (`TestG_L23k_RoundObservesTheShippedSealFamily`, the
meta-gate whose entire job is to catch exactly this) × `services/seal/profile.go` (`ClassifyProfileExpiry`,
`ParseProfileExpiry`, `ProvisioningProfileExpiry`).

**How this was found:** not a targeted probe — running the full §3 tripwire sweep this pass (rather than
only the named subset prior passes ran) happened to include `go test -tags gate ./gates/L2.3/...` in
full rather than `-run TestG_L23c` alone, which surfaced an unrelated FAIL in the same package. Recorded
per §2's instruction to log probe classes honestly: this is exactly the kind of thing a narrower,
habitual selection of tests would keep missing, which is itself the point of an out-of-loop pass
occasionally widening its net.

**Property claimed:** `G-L23k`'s own stated job (`g_l23k_shipped_seal_family_test.go:10` docstring, and
its own failure message) — every seal function the shipping `scd` binary links must be named by a
tripwire line in the round (`obs --label ...`) or explicitly declared `UNREACHABLE-PER-ROUND`; a
function that is neither is a round silently claiming coverage it does not have — the exact shape
`24SEAL-P2`/`24SEAL-P4` were originally filed to fix.

**Effect measured**, live, forced non-cached (`-count=1`), reproduced twice, identical both times:

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestG_L23k_RoundObservesTheShippedSealFamily ./gates/L2.3/...
--- FAIL: TestG_L23k_RoundObservesTheShippedSealFamily (1.19s)
    g_l23k_shipped_seal_family_test.go:143: FAIL (24SEAL-P2): the shipping scd binary links these seal
    functions, and NO tripwire line names them:
        ClassifyProfileExpiry
        ParseProfileExpiry
        ProvisioningProfileExpiry
```

Cross-checked against source, not just the test's own claim: `git log --oneline 39343bc05..HEAD --
justfile` returns commits that touch `justfile` for unrelated recipes (lineage-census wiring, etc.) —
none add an `obs` line for these three functions. `grep -n "run 'TestG_L23" justfile` lists every
`--run 'TestG_L23...'` selector in the file: `TestG_L23e` (canary scan), `TestG_L23g` (orphan sweep),
`TestG_L23[abcd]` (ephemeral twins), `TestG_L23j` (persistent custody decision —
`LoadOrCreatePersistentKey`/`DeletePersistentKey`), `TestG_L23m` (persistent wrap/unseal —
`SealDEKPersistent`/`UnsealDEKPersistent`), `TestG_L23n` (loader reopen branch), `TestG_L23p`
(`PersistentKeyPresent`) — every one of the five other functions in the shipped family is covered.
`ClassifyProfileExpiry`/`ParseProfileExpiry`/`ProvisioningProfileExpiry` (added by `services/seal/profile.go`,
commit `39343bc05`, 2026-08-16, "SE-custody: silent-brick observability — warn on expired/near-expiry
profile", G-SEPROF) were never added to this ledger. `39343bc05` is 2026-08-16; HEAD's commit date is
2026-09-23 — this has been the state of the tree for 39 days, through every reviewer/builder/prover/
auditor pass in between (pass numbers 26 → 196 in `AUDIT-LOG.md` span a much longer history, but the
relevant window — since `39343bc05` — is itself dozens of passes).

**Why the gate and the project's own standing checks both missed it — structurally, not "nobody looked
carefully enough":** `G-L23k` is a correct, working gate and has been catching this the entire time —
the miss is one level up, in what gets RUN. `TestG_L23k` does not appear in any `--run` selector inside
`just tripwire`'s recipe (confirmed: every `--run 'TestG_L23...'` pattern in the file, listed above,
excludes it) — so the one meta-gate whose entire purpose is "did the round's ledger keep pace with the
shipped binary" is itself excluded from the fast subset `CLAUDE.md` names as the standing per-commit
instruction (`just tripwire # deterministic subset only (fast — always run)`). It only runs inside
`just gates`, which the same file documents as "slow — skip unless validating," and which this
project's own history shows is not run routinely. **The gate that watches for silent round drift is
itself silently un-watched by the routine.**

**Reachability / blast radius:** the underlying safety controls are unaffected — independently
re-verified GREEN this pass: `G-L23j` (persistent custody decision), `G-L23m` (persistent wrap/unseal
fail-closed), `G-L23n` (loader reopen-branch fail-closed), `G-L23p` (key-presence zeroize observation)
all PASS at HEAD. `ClassifyProfileExpiry`/`ParseProfileExpiry`/`ProvisioningProfileExpiry` are the
diagnostic/warning path `24SEDEF-P1` (OPEN, MED) already separately criticised as a daemon-log-only
"operator-facing" warning with no real UI consumer — not a wrap/unseal/custody refusal. So this is a
completeness gap in the round's own audit ledger, not a fail-open of the actual seal. Graded MED, not
HIGH, on that basis — but the process fact stands regardless of the underlying functions' stakes: the
seal round's "EXECUTED" claim over the shipped family has been incomplete and unnoticed for over a
month, which is exactly what `G-L23k` exists to prevent, and the prevention mechanism itself was not
being run.

**Shape of the fix (a property, not code):** either (a) add `TestG_L23k` itself to `just tripwire`'s
selector set, so a stale seal-family ledger reds the fast, always-run path instead of only the slow one
nobody runs routinely, or (b) add the three missing `obs` lines (or an honest `UNREACHABLE-PER-ROUND`
declaration, if that is the true state) for `ClassifyProfileExpiry`/`ParseProfileExpiry`/
`ProvisioningProfileExpiry`, the same way `G-SEPROF`'s own landing commit should have. (a) is the
structural fix — it prevents the NEXT function G-SEPROF's successor adds from repeating this same
39-day blind spot; (b) only clears the current instance.

## Cleared — probes that did not find anything

- Re-ran `24EVAL-P3`'s full `gates/eval-runner` suite this pass (forced, `-count=1`): 29/29 PASS,
  consistent with pass 196's own three-angle falsification; not re-falsified from scratch this pass,
  no new probe run against it (nothing has changed there since pass 196's HEAD).
- `entity-swap`'s decoy table (`_ACRONYM_DECOYS`, `_TITLECASE_DECOYS`) checked for a self-mapping
  collision (`decoy == original`, which would return `[]` per the code's own guard) — every table entry
  is a distinct symmetric pair; no reachable collision found.
- Checked whether `numeric-increase`/`numeric-decrease` for `year`/`count` could hit an analogous
  floor-collision at any regex-reachable boundary — confirmed both are safe by construction (see
  Finding 1's control check).

## Section 3 — tripwires, forced re-execution (`-count=1`), this pass

- `TestG12a_NetworkDeniedByEnforcement` (`-tags livegate`) — PASS.
- `TestG13e_MlxLabelledSwapStillRefused` (`-tags "gate livegate"`) — PASS.
- `TestG22a_RecordIsAppendOnly` (`-tags gate`, `gates/L2.2/`) — PASS.
- `TestGStoreI_TraversalTagFailsClosed` (`-tags gate`, `gates/STORE/`) — PASS.
- `TestG_L23c_TamperFailsClosed` (`-tags gate`, `gates/L2.3/`) — **PASS this pass**, not SKIP. Standing
  since at least pass 190 as "SE unavailable (unsigned/unentitled/non-Apple-Silicon) — UNREACHABLE-THIS-PASS"
  — this pass's box has a usable Secure Enclave path and the test actually ran and measured "tampered
  sealed blob REFUSED (fail closed, no degrade-to-open)." Recorded as a status change, not assumed
  permanent — a future pass may see SKIP again depending on the box's signing/session state, per the
  project's own documented "screen-locked vs genuinely unreachable" distinction (`justfile` comments
  near the seal-fails-closed recipe).
- Running the FULL `gates/L2.3` package (not just the named tripwire) surfaced Finding 2 above
  (`TestG_L23k` FAIL) — an unrelated regression in the same package as a tripwire target, found only
  because the net was widened past the usual named subset this pass.

`citations.sh --check` → `violations=0` (cited=376 resolving=371, unchanged from pass 196 — this pass's
own `OPEN-FINDINGS.md` edit re-verified clean after appending, not just before).
`lineage.sh --check` → `violations=0` (files=392, unchanged).
`TestG09` (`gates/D0/`) → ok.

## Section 4b — intent cadence check

Light check only this pass (a full `docs/00` re-read was pass 194; not due again this pass by the
project's own "every few passes" cadence). Both findings this pass trace directly to already-established
`docs/00` invariants without a new chain: Finding 1 serves the `24RETR-P21` verifier campaign's
false-accept measurement integrity (an existing, already-traced justification); Finding 2 serves the
seal-fails-closed invariant's own audit completeness (`docs/00` §3's seal invariant, via the existing
`24SEAL-P2` chain). No drift candidate surfaced. Note for a future full re-read: this pass's discovery
method for Finding 2 (widening the tripwire net past the named subset) is itself evidence that a
compressed working set of "the five tripwires" can quietly narrow what actually gets checked — worth
carrying into the next full `docs/00`/`docs/06` re-read as a question about whether the tripwire list
itself needs a periodic "run the whole gate suite, not just the named cells" discipline, not just a
per-unit one.

## Probe classes run this pass

1. Live re-execution of a reviewer-accepted-but-uncommitted unit's own gates and CONTRACT, from a
   read-first stance (CONTRACT and gates read before the implementation, matching the reviewer's own
   discipline, to judge coverage rather than re-derive the implementation).
2. Direct Python execution of the module under test against hand-chosen boundary inputs derived from
   the CONTRACT's own stated floor/delta values per sub-pattern — not fixture reuse, not source reading
   alone; every claim above is a live `perturb_classes()` call, reproduced.
3. A control sweep across the two sibling sub-patterns (`year`, `count`) to confirm the defect is
   specific to `section`'s floor choice and not a shared design flaw — negative evidence recorded, not
   just the positive finding.
4. Full, forced (`-count=1`), non-cached re-execution of the named §3 tripwire set, widened this pass to
   run the containing package in full rather than only the named test — the widening itself is what
   surfaced Finding 2.
5. Source cross-check of a live test failure against git history (`git log -- justfile`,
   `git show -s --format=%ci`) to establish how long a regression has stood and rule out a flake
   (re-ran twice, identical failure both times) before filing.

## What this pass did NOT do

- Did not touch `gates/wrongvalue-perturb`'s files themselves, and did not attempt to fix either
  finding — both are properties for the reviewer to gate.
- Did not investigate whether `D-24` (the cross-lane staging block) itself needs prover attention — it
  is already tracked (`ops/conductor/DECISIONS-PENDING.md`, `AWAITING-OPERATOR.md`) and is a process/
  tooling question, not a falsifiable product property.
- Did not re-run `gates/L5.7` (SwiftUI/frontend) — standing gap, unchanged, out of this sandboxed
  session's reach as in every prior pass.
- Did not attempt to fix or silence `TestG_L23k`'s FAIL — left the tree exactly as found; the failure is
  real and pre-existing, not introduced by this pass.
