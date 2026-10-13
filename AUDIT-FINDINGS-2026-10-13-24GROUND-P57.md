# AUDIT FINDING — `24GROUND-P57` — PROVER PASS 216

**Where:** `services/agent/backing.go` (`backing.backs`, lines 164-169) × `api/grounding/support.go`
(`WholeChunkBacksClaimWithFallbackDocScopedReason` → `WholeChunkEntailmentScore`, lines 626-649) — the
CHALLENGER WHOLE-CHUNK runtime mode (`grounding.ChallengerWholeChunkModeActive`, armed by
`SC_ENTAIL_CHALLENGER_BIN`, `cmd/scd/main.go:1497` `activateEntail`) × `gates/grounding-projection/CONTRACT.md`
§2a and `gates/grounding-frame-class/CONTRACT.md` (the `downgrade_reason` wiring accepted this window,
D-30 bind 3, `REVIEW-r285` at `0cb37e648`).

**The property claimed.** `gates/grounding-projection/CONTRACT.md` §2a (added 2026-10-13, D-30 bind 3):
when a `measured` claim is downgraded to `ungrounded` because the veto refused its citation, the served
claim carries `downgrade_reason` in the closed set `{frame, projection, adjunct}` **whenever** the refusal
was caused by `frameGuard` or `adjunctGuard` — asserted unconditionally, with no scoping to a particular
entailer backend or runtime mode. `api/grounding/support.go`'s own doc comment on `DowngradeReasonFor`
calls the two-case mapping "a complete, honest implementation" of the wire's closed set. Four units now
carry this assertion against the SAME mapping function: `gates/grounding-projection` (`G-PRJ-w/a/d`),
`gates/grounding-frame-class` (`G-FRC-w`), and (once the D-37 prepared diff lands) `gates/grounding-veto-
coverage` (`G-VCV-w`, the fourth member, `"support"`).

**The effect measured.** `services/agent/backing.go:164-169`'s `backs()` selects which pair of scorer
functions to call based on `grounding.ChallengerWholeChunkModeActive()` — the native per-sentence path
(`ChunkBacksClaimWithFallbackDocScoped[Reason]`, which runs `numericGuard`/`denialGuard`/`redactionGuard`/
`frameGuard`/`adjunctGuard` before the Entailer) or the challenger whole-chunk path
(`WholeChunkBacksClaimWithFallbackDocScoped[Reason]`, which — by its OWN doc comment, "has no sentence-
scoped guards at all" — never calls `frameGuard` or `adjunctGuard` at all). `SetChallengerWholeChunkMode`
is armed by `SC_ENTAIL_CHALLENGER_BIN` directly inside the real `scd` binary's own boot path
(`cmd/scd/main.go` `activateEntail`), not inside a separate offline-only harness; its own doc comment
confirms it is exercised through "the REAL retrieval/generation/attribution pipeline" and `eval/verifier-
bakeoff/alignscore-entail/run.sh` is a real, present consumer of that env var.

Measured directly (disposable white-box probes, `api/grounding/zzprover_challenger_test.go` and
`services/agent/zzprover_challenger_test.go`, deleted after; `git status --short` clean before/after;
`go build ./...`, `citations.sh --check`, `lineage.sh --check`, `TestG09`, `just tripwire` all re-confirmed
clean post-cleanup):

```
chunk = "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."
claim = "The appliance operates fully air-gapped."   (the frame-stripped witness — drops "Once provisioned,")

native (default):     backed=false reason="frame-guard"   -> DowngradeReasonFor = "frame"
challenger whole-chunk: backed=false reason="non-entailment" -> DowngradeReasonFor = ""
```

Both backends agree on the VERDICT (`backed=false` either way — no cross-backend disagreement on
whether the claim survives, so this is not a repeat of the 207/350 stage-1/stage-2 disagreement
`backing.go`'s own comments warn about). They disagree on the REASON: under challenger whole-chunk mode,
`WholeChunkEntailmentScore` has no frame/adjunct concept to report at all, so the refusal folds into the
generic `non-entailment` bucket exactly the way the Entailer saying a genuine "no" would, and
`DowngradeReasonFor` — correctly, given its own input — maps that to `""`. The served claim would read as
an ordinary ungrounded downgrade with NO reason, when the actual cause (under this mode's own semantics,
which never evaluates frame/adjunct material) is indistinguishable from "the Entailer looked and said no."

**Why the gate and its mutant both missed it.** No gate, fixture, or mutant anywhere in the repository
varies the challenger-whole-chunk axis while asserting `downgrade_reason` membership — confirmed by direct
search (`grep -rl` over `gates/` for `SC_ENTAIL_CHALLENGER_BIN`/`SetChallengerWholeChunkMode`/
`ChallengerWholeChunkModeActive`: zero hits). `G-PRJ-w/a/d` and `G-FRC-w`'s own fixtures run exclusively
under the default (unset env, native path) backend, the same backend every other grounding gate in this
family tests against. D-30's three change-log entries and D-37's ruling (which adds a FOURTH
`downgrade_reason` member, `"support"`, for a different unrelated cause of the same symptom) both reason
in detail about the lexical-vs-entailer axis and about which `zeroReason` constants map to which wire
string, but neither mentions the challenger-whole-chunk axis at all — the same "a carve-out never
generalised to an adjacent, unexercised shape" structural pattern this file's `24GROUND-P50`/`P52`/`P55`
rows already found three times inside `dropsFrontedAdjunct`'s own siblings, here one level up, at the
runtime-mode axis instead of the function axis.

**Blast radius.** Bounded and specific, not a product-default defect: `SC_ENTAIL_CHALLENGER_BIN` is
"Unset in every deployed configuration" by the main binary's own doc comment (`cmd/scd/main.go:1487-1496`)
and exists as "a MEASUREMENT-ONLY escape hatch" for a bake-off comparison — it is not reachable by an
ordinary operator action, only by a deliberate evaluation run. Checked, not assumed: nothing in
`eval/verifier-bakeoff/` or `REPORT-24RETR-P20-builder.md` currently reads `downgrade_reason` at all (grep,
zero hits), so no live consumer is misled TODAY. The exposure is real and reachable (the env var is a
first-class boot-path branch in the production binary, run "through the REAL... pipeline" per its own
doc), not hypothetical, but its current cost is "a diagnostic field the challenger harness doesn't look at
yet reports emptier than it should," not a safety breach — this is the SAME side of `docs/00` §3's
asymmetry `24CONF-P41` sits on (a label-honesty *mechanism* gap, not a breach of a served safety property):
no fabrication, no over-admission, no citation attached to anything it should not be.

**Cleared, not disputed, this pass:** the VERDICT-level agreement between native and challenger-mode
scoring on this exact pair (both correctly refuse) — this finding is about the REASON field only, never
about whether the claim survives. `D-37`'s own ruling and its staged prepared diff
(`ops/conductor/prepared-diffs/D-37-docs07-support-downgrade-reason.md`) re-read in full: unaffected by
this finding, which is a different axis from the lexical/contradiction cause D-37 addresses.

**Fix (a property, not code):** either (a) `DowngradeReasonFor`'s own doc comment and `docs/07`'s §4
field definition gain an explicit scope note — `downgrade_reason`'s `frame`/`adjunct` members are a
property of the NATIVE per-sentence scoring path only, and under challenger whole-chunk mode the field is
correctly always absent for those two causes, recorded as a named HOLE (the same discipline
`gates/L3.7/CONTRACT.md` §5 item 6 already uses for an architecturally-unreachable mutant) rather than
left as an unstated gap; or (b) if the challenger harness is ever expected to read `downgrade_reason` for
real diagnostic work (its own motivating use case, `24RETR-P20`), `WholeChunkEntailmentScore` gains its own
chunk-scoped frame/adjunct-shaped check (or an honest third bucket distinct from `non-entailment`) so a
bake-off reviewer comparing backends is not silently told "ordinary disagreement" when the real cause is
"this backend doesn't have this concept." Either way, whichever unit's CONTRACT owns `downgrade_reason`'s
closed-set semantics should get one new fixture varying the challenger-mode axis, so a future reviewer
round does not have to re-derive this by reading two scorer implementations side by side.

## Probe classes run this pass

1. Orientation diff against pass 215's recorded HEAD (`7e51ba602..HEAD`, 14 commits) — identified the one
   accepted unit since the last pass (D-30 bind 3's `downgrade_reason` wiring, `REVIEW-r285`) plus two
   in-flight, not-yet-accepted items (24L37-P1's fixture isolation, builder-owed mutant still pending;
   D-37's ruling, prepared diff staged, not applied) correctly left unfalsified as not-yet-shipped work.
2. Read `CONTRACT.md` §2a/§5 for both newly-accepted units against the actual `DowngradeReasonFor`/
   `keptCitations`/`backs` implementation, asking "is the observation the effect or a proxy" per this
   role's standing method.
3. Traced the "in practice there is one citation per claim" claim in `backing.go`'s own doc comment
   (keptCitations) by reading both production call sites (`cmd/scd/verbs.go:874/884` and `:1025/1031`) —
   confirmed TRUE for both, since `attribute()` runs unconditionally on every claim and always collapses
   `Citations` to 0 or 1 before `AssembleAnswer`/`AssembleReport` ever see it; the `backing.go` memo
   comment's "a claim citing several... rows" describes a shared-parent-chunk sharing case for `backs`'
   memoisation cache, not a live multi-citation-per-claim path — cleared, not a hole.
4. Direct execution, both inline (`api/grounding`) and at the `services/agent.backing.backs()` call site
   D-30 bind 3 actually wires, comparing native vs. challenger-whole-chunk-mode reasons on the same
   minimal pair already used by `gates/grounding-projection`'s own fixture.
5. Full standing-tripwire re-execution (`just tripwire`): deterministic subset GREEN; LIVE/unbuilt
   tripwires (sandbox-network, tier-swap-provenance, seal, zeroize-runtime, the four `provision`/
   `operator-runtime` LIVE gates) unreachable-by-prover this pass, same posture as every prior pass —
   nothing here changes their staleness; `L2.3`'s seal-fails-closed property specifically remains
   unproven by any prover pass to date (tracked since pass 1).
6. Full-tree integrity: `go build ./...` clean, `citations.sh --check` violations=0 (cited=447,
   resolving=442), `lineage.sh --check` violations=0 (files=423), `TestG09` (`gates/D0`) ok — all
   re-confirmed AFTER disposable probe files were deleted, not before.
7. Regression re-run of the two newly-accepted units plus their immediate neighbours, unmodified:
   `gates/grounding-projection`, `gates/grounding-frame-class` both green; `gates/grounding-veto-coverage`
   FAILS on `G-VCV-w` — confirmed this is the ALREADY-KNOWN, ALREADY-RULED D-37 red (the lexical-veto
   `non-entailment` cause D-37 addresses, named and staged, not a regression this pass introduced or
   found fresh); `gates/L3.7` green (nine properties, including T2/T3 — the 24L37-P1 fixture-isolation
   change from this window did not regress anything it touches).

**No §4b this pass** (deep re-read of `docs/00`) — ran at pass 214, two passes ago; this pass's
falsification effort went to the newly-accepted D-30 bind 3 wiring instead, itself a §1 property-level
question, not a §4b drift question. The next pass should take §4b up again if several more units land
first without one running.

**Housekeeping:** both disposable test files (`api/grounding/zzprover_challenger_test.go`,
`services/agent/zzprover_challenger_test.go`) deleted after measurement; `git status --short` confirmed
clean of them before writing up this finding.
