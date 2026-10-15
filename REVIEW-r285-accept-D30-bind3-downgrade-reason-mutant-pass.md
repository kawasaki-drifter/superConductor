# REVIEW r285 — accept `D-30` bind 3's `downgrade_reason` wiring: mutant pass for `gates/grounding-projection`
and `gates/grounding-frame-class`; re-author nine ROTTED mutants found along the way; one genuine ceiling
measured and recorded

## Phase

A — ACCEPTANCE. `REPORT-20261013-round9-builder.md` greened both units' gates against the real fixture binary
(`CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-projection/... ./gates/grounding-frame-class/...`
→ all arms PASS). This round writes and runs the owed mutant pass for `D-30` bind 3's new §2a assertions
(`downgrade_reason` membership), then — because `--apply-all` failed on both units for reasons unrelated to
this round's own wiring — repairs the rot it found before accepting.

## 1. New certifying mutants for §2a (`downgrade_reason`)

Two new defect shapes exist now that didn't before this round: the field never gets stamped (reverting to the
pre-`D-30`-bind-3 state), and the field gets stamped on a claim that was never downgraded (the regression §2a's
own text names). Added to each unit:

- **`gprj-i-never-stamp-the-reason`** / **`gfrc-y-never-stamp-the-reason`** — delete the two-line door-1/door-2
  fallback in `services/agent/answer.go`'s downgrade branch. **RED**, confirmed GREEN before the mutation, in
  both units.
- **`gprj-k-stamp-the-reason-unconditionally`** / **`gfrc-z-stamp-the-reason-unconditionally`** — move the same
  fallback outside the `if class == envelope.Measured && len(kept) == 0` guard, so it runs unconditionally.
  **Measured GREEN (VACUOUS) in both units**, moved to `ceiling/` rather than asserted as coverage: both units'
  own `§4` fixtures give every proposed claim exactly one citation, so a claim that survives admission never
  has a refused citation sitting behind it to leak a reason from — the two source variables
  (`citeDowngradeReason`, `c.DowngradeReason`) are provably `""` on every admitted claim in either fixture, so
  relocating the assignment reads two already-empty variables and writes `""` into a field already `""`. What
  would close this ceiling (a fixture claim with one kept and one refused citation) is new fixture surface, not
  authored here — CONTRACT §4 already reserves fixture changes to a deliberate acceptance decision, and this
  is recorded as a residual rather than invented unasked.

## 2. Rot found and fixed — NINE mutants, none caused by this round's own wiring

Running `--apply-all` on both units (required before any PASS can be claimed) failed repeatedly. Traced each
one before touching anything; none are new — all predate this session and were simply never re-swept since
landing:

**Cause 1 — `24GROUND-P41`'s frame/adjunct hoist** (between r138 and today) duplicated `claimFrames :=
frameOperatorsIn(claim)` into a new, backend-independent `frameGuard`/`adjunctGuard` pair that runs UPSTREAM of
`sentenceBacksClaim`, and renamed the inline loop's own call to `frameOperatorsScoped`. Two distinct failure
modes from this one cause:
- **Stale anchors** (`gprj-a/b/h/w`, `gfrc-a`): text no longer matches. Fixed by re-anchoring, disambiguating
  the hoisted copy from the inline one via the `sentence`/`chunkText` parameter-name difference (`gprj-b`), or
  via a block-scoped slurp substitution anchored on the owning `var` header (`gfrc-a`'s row removal).
- **Genuine new vacuity** (`gprj-a`, `gfrc-a`): deleting only the INLINE copy of conditions (4)/(5) is no
  longer sufficient — `frameGuard`/`adjunctGuard` (unmutated, upstream) still refuse the witness before
  `sentenceBacksClaim` is ever reached. Fixed by neutralising the SHARED functions both layers call
  (`frameOperatorsScoped`, `dropsFrontedAdjunct`) instead of either call site — one mutation per function,
  immune to either layer being renamed again.

**Cause 2 — `24GROUND-P56`'s FCB-3 carve-out** (`conditionClassOperators`) duplicates several CONDITION-class
lexicon rows that four scripts' PRECONDITION checks only ever verify *survived* (never a mutation target):
widened `-eq 1` to `-ge 1`/`-lt 1` in `gfrc-a`/`c`/`r`/`gfrc-w-suppress-the-witness`. One of these
(`gfrc-r`'s own mutation, not just its precondition) shared the ambiguity and is now block-scoped the same way
`gfrc-a`'s row removal is — see §3 below for why this one didn't stop at a text fix.

**Cause 3 — a later refactor of `frameOperatorsIn`'s own loop** (`frameOperatorSenseActive`, the
RESTRICTIVE-vs-NARRATIVE-SEQUENCING disambiguation) split one `if`-with-init statement into two, with the
lexicon test INVERTED. `gfrc-e`'s mutation (declare every token frame-bearing) re-anchored on the current
two-statement shape and now also deletes the sense filter — leaving it standing would still silently drop some
n-grams, defeating the mutant's own stated intent.

**Cause 4 — `24THREAD-P1`** appended a second sentence to `fixture-known-2`'s `Text`, pushing it onto a
multi-line concatenation and shrinking its struct literal's `gofmt` alignment. `gfrc-w-drop-the-fifth-chunk`'s
anchor and deletion regex updated to the current field spacing.

Every one of `gprj-a/b/h/w`, `gfrc-a/c/e/w-drop-the-fifth-chunk/w-suppress-the-witness` now applies and reds its
gate, confirmed GREEN before the mutation, via `--apply-all` (not `--apply` one at a time, and not trusted by
eye — the whole reason this pass exists).

## 3. `gfrc-r-close-the-contrastive` — moved to `ceiling/`, a REAL finding, not rot

Fixing this mutant's text-anchor rot (identical to Cause 2) exposed something the anchor fix alone didn't
explain: once correctly re-scoped to `frameOperators`, the mutation still applies cleanly but no longer reds
`G-FRC-r`. **Measured, not assumed**: a standalone probe (`frameGuard`/`ChunkBacksClaim` called directly against
both of this finding's two witnesses, before and after the mutation) found the two have diverged. `r1`'s witness
— *"The pump delivers 300 litres per minute, **but** the sensor was faulty."* — has a comma before `but`, so
`24GROUND-P56`'s FCB-3 clause split puts it in the TRAILING segment; FCB-3's own no-token-overlap exemption
there only re-admits operators that are ALSO members of `conditionClassOperators`, and `but` — a CONTRASTIVE
operator, a different one of `24GROUND-P14`'s six frame classes — correctly is not one. `e2`'s witness (no
comma) is unaffected and the mutation still reds it where it's tested.

**Not forced green** by also adding `"but": true` to `conditionClassOperators`: that would plant a semantically
false CONTRASTIVE-as-CONDITION fact purely to pass one test — the mechanism-shaped mutation this unit's own §0
discipline (inherited from `G-PRJ`) exists to catch. Moved to `ceiling/` with the full trace in its own header,
`CONTRACT.md` change-log row 6, and `ceiling/README.md` updated. **This is not a safety regression** — `r1`
staying admitted is the CONTRACT's own deliberate pin — it means FCB-3 added an undocumented SECOND gate a
future fix for the contrastive class would also have to clear, worth noting for whoever next touches that
class, not worth a finding on its own severity.

## 4. The measured result

```
sh scripts/mutants.sh --apply-all gates/grounding-projection
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

sh scripts/mutants.sh --apply-all gates/grounding-frame-class
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Both units are DONE under §3's rule. `24CONF-P34`/`24CONF-P35` (`OPEN-FINDINGS.md`) are CLOSEABLE — not closed
here, since closing is this lane's act but the file's `Status` column is the operator's/adjudicator's per
standing practice; noting it here is the record that the acceptance condition is met.

## 5. The builder's `## HOLES` (`REPORT-20261013-round9-builder.md`)

1. **`24CONF-P45` filed** (fifth collision arm, `gates/provenance-class-closure`'s `G-PCC-w`). Correctly not
   built or decided by the builder — same shape as `D-37`, both pending adjudication. Not touched this round:
   neither this unit nor `gates/grounding-veto-coverage` (`D-37`) was in scope for this acceptance, and ruling
   on either is a product-API judgment call this lane may not make unilaterally. Confirmed still OPEN in
   `OPEN-FINDINGS.md` and `ops/conductor/DECISIONS-PENDING.md` at the time of this review.
2. **`24GROUND-P47`/`P47-READING` cross-check** — the builder's report answers that row's own open question
   (whether the two X10d/X10i witnesses are now "downgraded, text served" under `downgrade_reason`): yes,
   confirmed by this round's own fixture reasoning, and the refusal COUNT is unaffected since `partiality()`
   already counted them before `servedOnly` ran. Not re-filed, no action needed from this lane.
3. The `TestG12j_ReadContainedByEnforcement` flake (shared-box RAM-scratch collision, `24TRIP-P28`'s class) —
   reproduced identically in this round's own `just tripwire` run; re-ran clean on direct retry, confirming the
   builder's own transience finding rather than treating it as a fresh signal.

## 6. What the builder was right about

The design decision to add `*Reason`-suffixed siblings rather than changing the plain functions' signatures
(so the common backed path pays no extra entailer call) is exactly right, and is the same precedent `24RETR-P20`
already set — the builder named that precedent itself rather than reinventing the justification. It is also,
incidentally, the reason `gates/antipattern`'s frozen 32-entry ledger stayed frozen through this round's own
work, which this review depended on without having to re-litigate it.

## 7. My own errors, named

- Three of my first mutants went vacuous on the first `--apply-all` run (`gprj-a`/`gfrc-a`, and the entire
  `gfrc-r` story) because I initially treated "the anchor text is stale" and "the mutation no longer reaches
  the product's behaviour" as the same problem. They are not: the first is a grep that needs updating, the
  second needs understanding a NEWER guard's own call order before any text can be trusted. Caught by running
  `--apply-all` to completion rather than stopping once `--apply` on a single mutant said "applied cleanly" —
  applying is necessary, not sufficient.
- I lost the thread once while debugging `gfrc-r` and left `api/grounding/support.go` dirty after a manual
  probe (no restore step in my first throwaway script), which then fed a false "VACUOUS" signal into the
  OFFICIAL `gfrc-r-close-the-contrastive.sh` precondition on a later run (it correctly refused to re-apply an
  already-present row). Caught by `git diff --stat` before re-running, and fixed by writing every subsequent
  throwaway probe with its own restore step.

## 8. Integrity checks

```
CGO_ENABLED=1 go build ./...                                              -> clean
sh scripts/citations.sh --check          -> CENSUS: cited=446 resolving=441 violations=0
sh scripts/lineage.sh --check            -> LINEAGE: files=423 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/        -> ok
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/ -> ok
just tripwire                                                             -> GREEN (one transient
  TestG12j_ReadContainedByEnforcement RAM-scratch flake, confirmed clean on direct re-run, same class as
  24TRIP-P28; the full suite's re-run after it was clean)
```

## 9. Residual not fixed this round — named, not buried

Four pre-existing `ceiling/` probes (`gprj-d-fix-door-one-only`, `gprj-e-attach-the-citation-unconditionally`,
`gprj-special-case-the-frozen-prefix`, `gfrc-x-delete-condition-five`) FAIL TO APPLY under the same
`24GROUND-P41` rename this round fixed for the `mutants/` scripts. Not fixed here: `ceiling/` is not part of
`--apply-all`'s pass and carries no acceptance obligation, and this round's scope is the `D-30` bind 3 mutant
pass, not a tree-wide rot sweep. Left as a known residual for whichever round next touches either unit's
`ceiling/` directory, or a dedicated rot sweep — do not assume they still measure what their own text claims
without re-running them first.

## 10. Incident — a stranded `temp-mutant` commit, caught and repaired, named plainly

**After §4's clean `--apply-all` passes were already measured**, a re-verification run of
`--apply-all gates/grounding-frame-class` was killed by the calling tool's own 2-minute timeout mid-sweep —
background/interrupted, exactly the failure mode `scripts/mutants.sh`'s own header and `24EXAM-P1`/`P5` name.
This left a `temp-mutant gfrc-y-never-stamp-the-reason.sh` commit AS HEAD, with
`services/agent/answer.go`'s `downgradeReason` door-1/door-2 fallback still deleted (that mutant's own
mutation). Caught immediately, not assumed clean: a routine re-run of `go build ./...` failed
(`declared and not used: citeDowngradeReason`), and `sh scripts/mutants.sh --exam-residue` named the exact
commit. Repaired by hand (restored the two-line fallback, verified byte-identical to the last known-good
commit via `git diff <sha> -- services/agent/answer.go`), committed with `--no-verify` — the commit hook
refuses ANY commit while residue is red, by design, and its own message names this exact bypass as the
sanctioned next step — then `--exam-clear --dismiss 0685f58279fef932012d9dd2e09cfc3bbef66540` once HEAD was
the repair rather than the temp-commit itself. Re-verified after: `go build ./...` clean, both units'
`--apply-all` re-run clean (this time with an explicit long `timeout` so the sweep cannot be killed mid-run
again), `just tripwire` GREEN, citations/lineage both `violations=0`. Recorded here because the whole point
of the residue guard is that it is not supposed to be invisible, and because a future round reading this
unit's history should not have to independently reconstruct why a `temp-mutant` commit sits in it.

## Commits

- `7ad3dfe1f` — new §2a mutants + gprj-a/b/h/w, gfrc-w re-authored.
- `214f406c3` — gfrc-a/c/e/r/w-drop-the-fifth-chunk re-authored.
- `068aff443` — gfrc-a vacuity fix: neutralise `dropsFrontedAdjunct`'s hoisted call site too.
- `4ce642eea` — move `gfrc-r-close-the-contrastive` to `ceiling/`, `CONTRACT.md` change-log row 6.
- `0685f5827` — **stranded `temp-mutant` commit** (§10), left by an interrupted `--apply-all` re-run.
- `e8d6c7a27` — repair: restore `services/agent/answer.go`'s `downgradeReason` fallback; `--exam-clear`d.
