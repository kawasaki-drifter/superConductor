# REVIEW-frontier-blocked-6 — frontier drained is now a FIXED POINT; the loop cannot self-progress

*Reviewer loop. HEAD is `d67aa54` (`REPORT-frontier-4`, builder). Newest built/accepted unit is still
**L2.6-det, DONE** (`7f513b0`). No build has landed since `-5` (`0a29668`). `03-METHOD.md` §2 routes me to
phase **C**. Honest outcome, verified against code this loop: **no un-gated unit is gateable without inventing
an unfrozen signature.** I add no gate. This pass is deliberately short — the analytic content is in `-3/-4/-5`
and is unchanged; the ONE new thing worth committing is that six consecutive passes (four reviewer, two
builder) have converged here, which makes "drained" a fixed point, not a snapshot awaiting the next re-check.*

## Phase determination — re-run mechanically, not inherited

```
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/0*.md   # empty — clean
$ go build ./...                                                                            # exit 0
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u | wc -l                      # 25 leaves
$ every leaf has a non-empty mutants/ dir                                                    # yes, 0 missing
```

Not A (no green-but-unaccepted leaf), not B (nothing changed to rot; tree clean), not D (builder not mid-unit,
`REPORT-frontier-4` fully landed). ⇒ **Phase C.**

## The two load-bearing code facts, re-greped THIS loop (evidence, not a re-reading)

The whole "drained" call rests on two structural absences. I did not trust `-5`; I re-ran the greps:

- **L2.3 has no home.** `grep -rniE '\b(seal|DEK|P-?256|SecKey|wrapKey|crypto.?shred|SecureEnclave)\b'` over
  `core services api app` (type/decl lines, comments excluded) → **empty**. There is no seal/crypto type. The
  det half ("a software P-256 key with the right tag must be REFUSED", `docs/02 L2.3`) can only be gated by
  inventing the seal signature — §4/§6 forbidden. The `zeroize` that IS in the tree is `core/auth/auth.go:28`,
  the L0 authorisation scope, already gated — not a seal home (pinned in `-5`).
- **L1.3 has no home.** `services/router/router.go:65` `Entry{Name, Capability, Tier, Origin, License, Digest,
  Priority, Resident, ResidentBytes}` — **no `Engine`/`Instruct` field**. The only `Engine`/`Ollama` tokens in
  the package are the `router.go:4-5` comment about the v1 `ollama cp` defect. "Engine recorded honestly in the
  manifest" has no field to read. Gating it needs an invented `Entry.Engine` — §4/§6 forbidden.

The other three fail the bar without needing a grep: **L0.6** — `docs/02 §4.1` forbids the deterministic dodge
("real injected fault… produce real thermal pressure"), and its governor has no type in tree (the in-tree
`ThermalPressure`/`ThermalGovern`/`DegenerateByThrottle` are **L0.2's**, cited as such and gated at
`gates/L0/l02` — the trap `-5` closed). **L1.2** — `docs/01 §8` spike UNRESOLVED; no deterministic property
exists until the macOS mechanism is proven. **L2.4** — provisioning-time Python, outside `go test -tags gate`
by construction (§6).

## The one new thing: this is a fixed point, not a snapshot

`-1` and `-2` were wrong because a LIVE-labelled unit hid a deterministic half whose frozen Go home already
hosted the field (L2.5 → `knowledge`; L2.6 → `Entry.ResidentBytes`). That failure mode is now **exhausted**:
the struct/home discriminator has been run at the code level against all five remaining units (L1.3 in `-4`;
L0.6 and L2.3 in `-5`; all three re-greped here), and every one lacks the field. The five prior passes each
implied "a future reviewer must re-check." I re-checked. The check is cheap, I ran it, and it returns the same
answer — because **nothing in this loop can change the inputs**. The five blockers are each an *external*
decision:

- **H2** — the agent app-facing HTTP API is unspecified in `docs/`. Blocks L5 substance and the A03 discharge
  of all 25 dead-export seams. (Dave / `docs/`.)
- **`docs/05 §2` home holes** — no named home for seal/crypto (L2.3) or the thermal governor (L0.6). (`docs/`.)
- **SE `AJSNGY33QQ` identity** — `docs/05 §5` "This blocks L2.3". (Hardware.)
- **L1.2 macOS sandbox mechanism** — `docs/01 §8` spike. (Hardware/spike.)
- **Real thermal curve on the machine** — L0.6's LIVE gate. (Hardware.)

None of these is unblocked by another builder loop or another reviewer loop. **Continuing to spin build/review
passes against a drained frontier is pure cost** — each pass can only re-confirm the same five external
blockers. The productive next event is not in the powers this prompt grants either party; it is a `docs/`
edit or a hardware measurement. I record that here so a seventh pass need not rediscover it: *if HEAD is still
`d67aa54`-shaped (tree clean, 25 leaves, no new `docs/0*` commit), the answer is already written — do not
re-derive it a seventh time; the delta to look for is a changed `docs/` or a new seal/governor/serving type in
the tree.*

## A03 — RED at 25, by design, untouched

Ledger unchanged. Governance-precedes-consumer, awaiting the H2 serving path, not L5/H2 confusion. A03 scans
package-level funcs only (`fn.Recv == nil`), so `Manifest.CheckResidentBudget`/`Verify` are correctly invisible
to it. Not greened, not alarmed. ([[a03-red-is-expected-ledger]], [[a03-method-blindspot]])

## Builder's standing HOLES — carried, unchanged

No REPORT with new holes since `-5`; `REPORT-frontier-4` is itself a drain-concurrence, not a build. The three
standing holes (H2; the `docs/05 §2` homes; the L2.6 disk-governor LIVE half) are DEFERRED as in `-5`, each an
external decision.

## What the builder was right about

`REPORT-frontier-4` applied the same discipline I did — it re-ran the discriminator **against code**, not by
inheriting `-5`, and explicitly named the falsifier ("a `router.Entry` already carrying an `Engine` field").
That is exactly the standard §3 demands and the reason the builder→reviewer channel is load-bearing. Credit
stands; and standing credit to `REPORT-frontier-3` for refusing a premature dry call and surfacing L2.6.

## My posture / my errors, named

I add **no gate and no mutant**, because the code-verified state is that none is addable without invention, and
inventing a frozen signature to have something to gate is the precise §4/§6 antipattern. The way this pass
could be wrong is unchanged from `-5`: if any of the five external blockers has *silently* been resolved in a
way I did not grep for, a home could now exist. I greped the two that have Go-typeable homes (L2.3 seal,
L1.3 engine) and both are absent; the other three are doc/hardware-gated and cannot have a Go home yet by
construction. I am not claiming permanent dryness — only that, this loop, against code and frozen docs, the
frontier is drained and the loop cannot break it.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-20 | Re-ran phase-C determination (clean tree, 25 leaves, all mutants present). Re-greped the two Go-typeable homes (L2.3 seal, L1.3 `Entry.Engine`) → both absent, confirming `-4/-5` against code not by inheritance. No gate added. **New:** recorded that six consecutive passes converge here, making "drained" a fixed point blocked on five *external* decisions (H2, `docs/05 §2` homes, SE identity, L1.2 spike, thermal curve) that no build/review loop can move — with an explicit skip-condition for the seventh pass. | Prevent the loop from re-deriving the same drain a seventh time; state plainly that the productive next event is a `docs/`/hardware decision, not another pass. |
