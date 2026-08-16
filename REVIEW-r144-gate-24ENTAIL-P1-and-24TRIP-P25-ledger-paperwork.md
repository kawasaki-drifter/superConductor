# REVIEW r144 — `24ENTAIL-P1` gated as `gates/entail-respawn-reverify` (`G-ERR`); `24TRIP-P25`'s REVIEWER-lane
# half (A03 ledger paperwork) discharged; `24SEDEF-P1` and `se-custody-default` stay parked

Starting state: `5d5f1ad8d` (prover: out-of-loop pass 171, round 1) — the immediately prior commit is
`REVIEW-r143`'s own (`aa5f08aa4`, "gates: reviewer pass (round 4)"), which authored no gate and left
`se-custody-default` UNACCEPTED pending Dave's word. Per §2 of the reviewer prompt: read `git log -8`,
`docs/README.md`, the newest `REPORT-*`/`REVIEW-*` (`r143`), `OPEN-FINDINGS.md`, `BUILD-QUEUE.md`.

## Phase triage

No `REPORT-*.md` exists newer than `r143` (there is none for `r143` to answer, either — `r143` itself notes
that absence as part of its own finding). HEAD is the prover's out-of-loop pass, which appended three new
`OPEN · REVIEWER lane` rows to `OPEN-FINDINGS.md`: `24ENTAIL-P1` (HIGH structurally), `24SEDEF-P1` (MED), and
`24TRIP-P25` (HIGH, split BUILDER/REVIEWER). Per `OPEN-FINDINGS.md`'s own rule — *"A `REVIEWER`-lane row is
reviewer work, to be picked up like any other frontier item"* — this is not phase A/B/C/D triage on a
`docs/02` unit; it is the work these three rows name. Treated each independently, not as one undifferentiated
block (the same discipline `r143`'s own "my own errors" section names doing wrong on its first pass).

## `24ENTAIL-P1` (HIGH structurally, MED reach today) — gated

**Property, from the row:** `docs/00-PRODUCT.md:41` — *"The tier is bound to the weights, not the name. A
hash-verified loadout, fail-closed on mismatch."* `services/entail.Activate` verifies four artifact digests
once, before the first spawn (gate `G-ACT`, certified). `services/entail.Client`'s self-healing respawn
(`spawnLocked`, called again whenever `Entails` sees `c.dead`) re-execs the SAME stored paths with no digest
check anywhere in that path. The finding is MEASURED by the prover via a package-internal probe test
(`services/entail/zz_probe_test.go`, not committed) using the shipped `TestClient_SelfHeal`'s own
`markDeadLocked` shortcut.

**What I did.** Read `services/entail/activate.go` and `client.go` (§0 of the CONTRACT declares this) — the
same two files the finding names, no candidate fix exists to read. Designed the gate to avoid the prover's
own package-internal shortcut and drive the defect through the exported surface only
(`entail.Activate`/`grounding.ChunkBacksClaim`, the same two names `G-ACT` already calls) — no unexported
field access, no new signature, no new surface. Traced `Veto.ChunkBacksClaim`'s TWO-Entailer-calls-per-outer-
call shape (`factBacks` then `sentenceContradicts`) by running a candidate design and getting a result my
first mental model couldn't explain, not by inspecting the source and assuming: an early three-outer-call
draft asserted the second call must fail closed pre-tamper, and it didn't — the second call already reflected
a respawn, because the first outer call's own second Entailer sub-request (the contradiction check) exhausts
a one-shot stand-in helper and marks the client dead before that first call even returns. Corrected to a
two-outer-call design once the real shape was measured; `CONTRACT.md` §1 records both the wrong prediction
and the run that falsified it, not just the corrected version.

Authored `gates/entail-respawn-reverify/CONTRACT.md` and
`g_err_respawn_reverifies_digest_test.go` — two arms:

| arm | property | at `5d5f1ad8d` |
|---|---|---|
| `G-ERR-a` | a respawn of a digest-MISMATCHED path must refuse | **RED — tampered respawn's answer governed an ADMIT, no error** |
| `G-ERR-b` | a respawn of the UNCHANGED, still-attested path must still self-heal | green — the floor, stops `-a` being bought by refusing every respawn |

```
$ go test -tags gate -count=1 -v ./gates/entail-respawn-reverify/...
--- FAIL: TestGERRa_ATamperedRespawnMustNotGovernTheVeto
    THE DEFECT: a respawn re-exec'd a digest-mismatched artifact and its answer governed the veto with no
    re-verification and no error — Activate's attested guarantee held only at t=0
--- PASS: TestGERRb_ALegitimateRespawnMustStillSelfHeal
FAIL
```

Run three times, identical result each time (not a race — traced why in `CONTRACT.md` §1: `context.
Background()` never fires `ctx.Done()`, so every call resolves synchronously off the decode/encode result,
no timeout-dependent branch is exercised). `go build -tags gate ./...` — clean, nothing else in the tree
affected. `go test -tags gate -count=1 -v ./gates/entail-activation/...` — still green, `G-ACT` untouched.
`gofmt -l gates/entail-respawn-reverify/` — clean.

**Mutants are OWED, not written** — the fix does not exist yet. `CONTRACT.md` §5 records five hypotheses for
the accepting reviewer, explicitly marked as predictions to be measured, not results, per the same standing
law `r126`/`r134`/`REPORT-24GROUND-P21-builder.md` §5 record (four of six such predictions were falsified by
running them there). §5.4 in particular names a DELIBERATE gap this contract's own two arms leave open (the
other three artifacts' digests on respawn — `-a`/`-b` as written only vary the bin path) rather than silently
assuming coverage that isn't there.

**This is BUILDER work now.** `services/entail/client.go`'s `spawnLocked` (and whatever `Activate`/`NewClient`
threading gets the originally-pinned digests to it) needs to refuse a respawn whose re-exec'd content no
longer matches what was pinned at construction — `CONTRACT.md` §2 names no mechanism, so any threading that
passes both arms is acceptable.

## `24TRIP-P25` (HIGH) — REVIEWER-lane half discharged; BUILDER-lane half untouched

**Two independent regressions**, per the row: (1) `docs/design/export-nli-onnx.py` violates `docs/05-REPO.md`
§2's Python-zoning rule (`TestA05_PythonZoning`, BUILDER lane — relocation or a documented zoning exemption is
a scope call, not gate-repo bookkeeping); (2) `services/entail.Activate` is a new exported symbol with no
production caller and the frozen 14-entry `a03Ledger` was not updated with a recorded reason (`TestA03Ledger_
TheStandingSetIsFrozen`, REVIEWER lane — the gate's own text: *"add it to `a03Ledger`... WITH the reason in
the REVIEW that does it"*).

**What I did.** Confirmed the ledger delta is exactly the one entry the finding names (`go test -tags gate
-run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/` before any edit: `ADDED services/entail/
Activate`, 14→15, nothing else moved) and added it to `a03Ledger` in `gates/antipattern/g_a03_ledger_test.go`
with the reason recorded inline (the addition is intended — `Activate` landed ahead of `wireVeto`, the
Phase-4 provisioning step `docs/design/meaning-aware-veto.md`'s own BUILD STATUS names as not yet landed —
and cross-referenced to this REVIEW per the gate's own instruction).

```
$ go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/ -v
--- PASS: TestA03Ledger_TheStandingSetIsFrozen (the standing set is unchanged at 15 entries)
```

`TestA03_NoTestOnlyExports` (A03's own raw census) and `TestA05_PythonZoning` both STILL FAIL — correctly.
A03 is a census, not a verdict (it is RED by design whenever the ledger is non-empty; `TestA03Ledger` is what
governs movement, and that now passes). A05 is the BUILDER-lane half of this same finding and I did not touch
`docs/design/export-nli-onnx.py` — moving or deleting a provisioning script, or extending `docs/05-REPO.md`
§2's zoning, is exactly the kind of scope call `docs/03` reserves for whoever picks up that lane, not
gate-repo paperwork I own outright the way the ledger entry is (`docs/03` §2, "the exam's own machinery").
`just tripwire` therefore still fails at HEAD on the A05 half — recorded, not silently left implying I closed
the whole row.

## `24SEDEF-P1` (MED) — parked, not actioned

The row's own text: *"sits underneath `REVIEW-r143`'s UNACCEPTED ruling on the same unit; whoever re-derives
`se-custody-default`'s gates per `r143`'s recommendation should fold this in rather than re-discover it."*
`r143`'s recommendation is conditional: re-derive `CONTRACT.md`+gates for `se-custody-default` **only if**
Dave retroactively ratifies it as loop scope. Nothing since `r143` (this pass's own three commits included)
records that ratification — `BUILD-QUEUE.md`'s NOT-QUEUED table still carries "SE-custody packaging of scd"
under Track B, unchanged. Re-deriving gates for `se-custody-default` this round, folding `24SEDEF-P1` in as
the row suggests, would be answering the ratification question myself by building on top of unqueued scope —
the exact thing `r143` declined to do. Left parked, alongside `r143`'s own UNACCEPTED verdict. Not a stall:
there is no reviewer action available on this row that doesn't presuppose the operator question `r143`
correctly escalated.

## `se-custody-default` — still UNACCEPTED

Untouched this round, for the same reason. `r143`'s finding stands; this pass's prover independently
re-measured the wider tree state `r143` flagged not having independently verified (`just tripwire` run to
completion, isolating the A05/A03 regressions from the SE-custody trio) and found no new problem with
`r143`'s own conclusion — if anything it corroborates the "no full sweep ran before this landed" reading.

## The builder's `## HOLES` — none to resolve

No `REPORT-*.md` newer than `r143` exists (same absence `r143` itself names as part of finding #4). Nothing
to discharge or defer this round.

## What the prior round got right, again

`r143`'s park-and-log verdict on `se-custody-default` holds up against this pass's independent, out-of-loop
re-measurement (`24TRIP-P25`'s tripwire run) — the process-integrity finding was not itself blocking anything
that has since resolved, and treating it as UNACCEPTED rather than either accepting on a self-graded exam or
unilaterally reverting were both correctly the only two live options `r143` named.

## My own errors, named

1. **First gate draft would have frozen a new `NewClient(entail.Pinned, ...)` signature** on the theory that
   digest-aware respawn re-verification has nowhere to live without one. That's a mechanism, not a property,
   and `docs/03`'s own "not asked for a mechanism" discipline (`gates/grounding-segmentation/CONTRACT.md` §2)
   argues against it. Traced through `Veto.ChunkBacksClaim`'s actual call shape instead and found a
   signature-neutral design that observes the same property through `Activate`/`ChunkBacksClaim` alone —
   discarded before it was ever run, not after.
2. **The discarded design's own three-outer-call trace was wrong**, predicting call 2 (pre-tamper) must fail
   closed. Running it showed call 2 already reflects a respawn (the first outer call's second Entailer
   sub-request — `sentenceContradicts` — exhausts the one-shot helper and marks the client dead before that
   first call returns). `CONTRACT.md` §1 records the wrong prediction and the run that falsified it, per the
   same standing law prior rounds paid for (`r126`, `r134`, `REPORT-24GROUND-P21-builder.md` §5).
