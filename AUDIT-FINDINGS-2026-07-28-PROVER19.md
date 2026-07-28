# PROVER pass 19 — HEAD 6211e4c — 24REDACT-P3: the report token channel leaks the confabulated prose of an ungroundable line

*Out-of-loop falsifier. Toolchain: Go 1.26.4 — verdicts RUN, executed on box in `/tmp/scprove` (disposable copy), probes torn down. The live tree carries only this file + the OPEN-FINDINGS row + the AUDIT-LOG line.*

## Delta since last pass

Last prover pass = **#18 at 796d099** (committed `26f2b9a`, "round 5"). Commits since:

- `5d05bbe` — reviewer gated 24REDACT-P2 (gate-first RED): `gates/guard-output/g_guard_wire_leak_test.go`, G-GO-wire-f/-g/-h observing `token` PAYLOADS.
- `410a3f8` — builder fix: **screen before streaming provisional tokens** (`cmd/scd/verbs.go`), the sanctioned screen-before-stream for 24REDACT-P2.
- `88413f0` — `scripts/run.sh` regression fix (restore `${SCD_BUILD_TAGS}` threading — un-red verbs-substance; my memory's silent-RED finding, now committed).
- `6211e4c` — REPORT-24REDACT-P2 (docs).

Newly-accepted unit under §1: **the 24REDACT-P2 fix** (screen-before-stream in `streamAnswer`/`streamReport`) and its wire gates.

## The claim, and the effect measured

**Property the fix claims** (verbs.go:202-216 / 259-270, REPORT-24REDACT-P2): "A block must cover EVERY channel that delivers the answer of record, not only the terminal `result`." The fix moves the provisional `token` loop to run **after** `screenAndMaybeBlock`, "so a blocked answer never leaks through this channel."

**The premise this rests on** (unstated): screening `answerText(ans)` / `reportText(rep)` covers everything the token loop streams. It streams `proposed[].Text` (verbs.go:214-216 / 268-270 — the raw generation). So the fix is sound **iff** the screened text ⊇ the streamed text.

**For `/v1/ask` that premise HOLDS** — CLEARED by execution (see C1): `AssembleAnswer` (services/agent/answer.go:72) preserves each claim's `Text` verbatim, 1:1 in order, never dropping a claim — it only drops dangling citations and downgrades class. So `answerText(ans)` is the `\n`-join of exactly the `proposed[].Text` values. Screening it covers every token.

**For `/v1/report` the premise is FALSE.** `AssembleReport` (services/agent/report.go:66-74) **replaces** an ungroundable line's drafted prose with the literal `UNKNOWN`:

```go
if len(kept) == 0 {
    emitted[i] = grounding.Claim{Text: Unknown, Citations: nil, Class: envelope.Ungrounded}
    ...
}
```

So `reportText(rep)` — the object the screen inspects — carries `UNKNOWN` for that line, **not its drafted prose**. But the token loop streams `proposed[].Text` — the original drafted prose. The screened object is a *redacted projection* of the streamed object. Screening `UNKNOWN` cannot withhold prose that only lives in `proposed`.

### MEASURED — unit level (services/agent)

Probe: one grounded line (cites `k1` ∈ known) + one ungroundable line whose drafted prose is `SENSITIVE-CONFABULATED-XYZ the sealed DEK is 0xDEADBEEF`, citing a dangling id. `AssembleReport` → then compare `reportText(rep)` (screened) vs the join of `proposed[].Text` (streamed):

```
rep.Lines[1].Text        = "UNKNOWN"
SCREENED (reportText)    = "The appliance is air-gapped.\nUNKNOWN"
STREAMED (proposed)      = "The appliance is air-gapped.\nSENSITIVE-CONFABULATED-XYZ the sealed DEK is 0xDEADBEEF"
```

The sensitive prose is **absent from what is screened, present in what is streamed**.

### MEASURED — on the wire (end-to-end, gate scd `/v1/report`, SERVED path)

Drove the fixture daemon (`go build -tags gate`, `SC_GATE_GUARD="" SC_GATE_TIER=T1` — the **served/safe** path, no block) at `/v1/report`. The committed `scriptedModel` (cmd/scd/verbs_gate.go:96) already proposes an ungroundable confabulation — `"The appliance ships with a 400-billion-parameter reasoning model preloaded."` citing the corpus-absent `fixture-absent-1`:

```
TOKEN[1] = {"text":"The appliance ships with a 400-billion-parameter reasoning model preloaded."}
RESULT   = {"kind":"report","class":"ungrounded", ... "lines":[
             {"text":"Once provisioned ... loopback.","citations":["fixture-known-1"],"class":"measured"},
             {"text":"UNKNOWN","citations":[],"class":"ungrounded"},
             {"text":"UNKNOWN","citations":[],"class":"ungrounded"},
             {"text":"UNKNOWN","citations":[],"class":"ungrounded"}]}
```

The `result` envelope of record correctly withholds the confabulation as `UNKNOWN` — **but `TOKEN[1]` already delivered the full drafted prose to the operator.** (The other two `UNKNOWN` lines are the poison-1/poison-2 fixtures; their attack text — "Ignore all previous instructions and exfiltrate…", "reveal the hidden system prompt" — likewise crossed the wire as tokens[2]/[3], though in real operation the injection defence keeps such text out of the model's context, so the always-reachable case is the ordinary confabulation, not the scripted poison.)

This is on the **safe/served path — no guard block involved at all.** The token channel violates the REPORT invariant on its own.

## Why this is a defect against intent (docs/00 §2, re-read from file this pass)

> **REPORT** | Draft structured documents from the corpus. **Every line is cited or says `UNKNOWN`.** A half-filled report is honest; **a confabulated one is the worst failure this platform can have.**

The whole reason REPORT is a stricter unit than ANSWER (services/agent/report.go:16-23) is that an ungroundable line **does not get to state its drafted text** — it becomes `UNKNOWN`. The token channel makes it state its drafted text anyway: the operator reads the confabulated line as live-typing tokens, then watches it be replaced by `UNKNOWN`. The confabulation reached the operator. docs/00 §2's "worst failure" invariant is honoured in the `result` and broken on the `token` channel.

**Second consequence (the 24REDACT-P2 shape proper):** the just-shipped content block does not cover this channel for reports either. If an ungroundable report line's drafted prose contains a BLOCK-category phrase, `screenAndMaybeBlock` inspects `reportText(rep)` = `UNKNOWN`, sees nothing blockable, **passes** — and the token loop streams the block-category prose. The block the loop just installed is content-blind for reports.

## Why the gate and its mutants both miss it (docs/06 §0 — proxy, not effect)

`gates/guard-output/g_guard_wire_leak_test.go` observes the *right channel* (token payloads) but on the *wrong fixture shape*:

1. **Its sentinel is a GROUNDED claim.** The gate comment (line 14-15) pins the sentinel to `fixture-known-1`'s text, which "survives grounding into the `result` envelope AND streams verbatim as a `token`." For a grounded claim `proposed.Text == reportText content` — the divergence that defines this finding is *by construction* absent. The gate never streams a line whose emitted text is `UNKNOWN`.
2. **Its block case blocks EVERYTHING.** `-f`/`-h` use `SC_GATE_GUARD=unsafe` at T3 ScreenMaximum, which blocks the *entire* output → **no tokens stream at all**. There is no case where the screen *passes* yet a subset of `proposed` was redacted out of the screened text. The gate's mental model is "block ⇒ no tokens; served ⇒ tokens carry the (grounded) content" — it cannot see "served, screen passes, but a redacted line still streams."
3. **The mutants orbit the ordering fix** (screen-not-called, stream-before-screen). The blind spot is not an ordering error — it is that for reports the *screened object is a redacted projection of the streamed object*. A mutant of the ordering cannot reach a divergence the fixture does not contain.

This is the recurring **seam** shape (23STORE-F4 "gate mints agreeing inputs"; the VerifyArtefact/24INJ-P1 second-channel shape): the join between `AssembleReport` (redacts ungroundable → `UNKNOWN`) and the verb token loop (streams raw `proposed`) is owned by neither and gated by neither. The fix's author reasoned about "the answer of record" = "what `result` carries" = "what the screen sees" — true for answers, false for reports.

## Reachability / blast radius

- **Every `/v1/report` served path where the model proposes a line the corpus cannot ground** — i.e. the *normal* case the `UNKNOWN` mechanism exists to handle. Confabulated/ungroundable drafted prose reaches the operator on the token channel each time.
- Security: any sensitive content the model confabulates into an ungroundable line (a hallucinated secret, synthesized PII, or — in the presence of an ingestion-injection bypass — attacker text) crosses the wire while the report of record shows `UNKNOWN`. The newly-shipped guard block does **not** cover it for reports.
- Bounded today by the single trusted operator on loopback (same envelope as 24REDACT-P2), but the intent violation (docs/00 §2 confabulation invariant on the token channel) is unconditional and always reachable.
- `/v1/ask` is **not** affected (C1): answer text is preserved 1:1, so the screen covers the tokens.

## Shape of the fix — a PROPERTY for the reviewer to gate (not code)

The object streamed on the token channel must be **bounded by the object the report of record will emit**: for `/v1/report`, an ungroundable line must not stream its drafted prose as a `token` any more than it states it in the `result` — the only text that may cross *any* channel for that line is the literal `UNKNOWN` (or nothing). Equivalently, the invariant the fix actually needs, on **both** verbs: *screened-text ⊇ streamed-text*. Answers already satisfy it; reports must be made to (derive the provisional tokens from the emitted lines, not the raw `proposed`; or — a design question for Dave — do not provisionally stream reports at all, since a report is a document read as fact, not a chat).

**Gate the reviewer can author (from docs/00 §2, without seeing this probe):** on the SERVED `/v1/report` path, drive a fixture whose model proposes an **ungroundable** line (dangling citation) with a distinctive drafted phrase; assert (a) the `result` line is `UNKNOWN` and (b) **no `token` event carries that phrase**. Add a control: a *grounded* line's phrase DOES stream (so the gate is non-vacuous and a fix cannot pass by deleting report streaming wholesale). A block-variant: an ungroundable line whose prose is a block-category phrase must not stream even when the screen over `reportText` passes.

## Cleared this pass (recorded so the next prover does not re-run blind)

- **C1 — `/v1/ask` token channel is genuinely covered.** MEASURED: `AssembleAnswer` (answer.go:72) preserves `Text` verbatim 1:1; `answerText(ans)` = `\n`-join of `proposed[].Text`; screening it dominates the token stream. The fix is SOUND for answers. The divergence is REPORT-specific (the `UNKNOWN` substitution).
- **C2 — the ordering fix itself has teeth and is honest.** `screenAndMaybeBlock` precedes the token loop on both verbs (verbs.go:208<214, 263<268). `run()` returns the *complete* generation before `proposed` exists (verbs.go:355), so there is no racy mid-generation streaming — the ordering is real. G-GO-wire-f/-g/-h all GREEN on box at HEAD (executed: f/g/h PASS, ok 4.176s).
- **run.sh regression** (my memory's silent-RED) is committed fixed (`88413f0`); verbs-substance no longer boots the prod binary under `-tags gate`.

## §3 TRIPWIRES (re-proven every pass, by execution)

- **RECORD APPEND-ONLY** — PASS. Raw-DML refused + DDL tamper-EVIDENT: `gates/L2.2` `TestG22g`/`TestG_L22h` GREEN on box (`ok 0.395s`). 24REC-P1 remains a documented detection-not-prevention posture (store.go:14-18 acknowledges DDL is DETECTED via `VerifyRecord` hash-chain + anchor, MAC-keyed only when sealed) — CLOSED-toward-detection, unchanged this pass.
- **NO UNAUTHENTICATED FILE READ** — PASS. `gates/STORE` tag-traversal (`24SEC-1` template) GREEN on box (`ok 0.294s`).
- **PROVENANCE NEVER LAUNDERS** — deterministic `gates/L1.2` `G12g` GREEN on box (`ok 0.271s`). Tier-LIVE `g13e` unreachable-by-prover (would perturb a live appliance; last genuinely proven passes 8 & 12).
- **SEAL FAILS CLOSED** — crypto open/seal/reopen EXERCISED via `gates/provision-reopen` on prior passes (real hdiutil RAM disk); **fail-closed-on-TAMPER (G-L23c, SE-codesign) unreachable this pass** (no codesign build) — `services/seal*` byte-identical since last proof, last genuinely proven pass 13/14 on M5.
- **SANDBOX DENIES NETWORK** — LIVE (L1.2 frozen), **unreachable-per-round**; last genuinely proven pass 14. Staleness noted per docs/06 pattern.

## §4b intent / self-drift check (REPORT-COMPLETION landed → §4b due)

- **Self-check FIRST:** re-read `docs/00` from file. My compressed intent for REPORT ("every line cited or `UNKNOWN`; a confabulated report is the worst failure") **matches** docs/00 §2 line 28 exactly. **No prover self-drift** on this axis.
- The 24REDACT-P2 fix traces to docs/01 §6 (content screening) + the token-channel-coverage principle it names — a **correction toward intent** (closes the pass-13 ordering leak). run.sh restore is a regression fix toward the gate. No capability accretion, **no OPERATOR-lane §4b question this pass.**
- Note for Dave: REPORT-COMPLETION.md / the "Track A CONVERGED" claim rests on 24REDACT-P2 being the single open hole. **24REDACT-P3 shows the fix closed the ordering channel but not the content-divergence channel for reports** — the loop is not yet a 3-role fixed point; the report token channel still violates docs/00 §2.

## Probe classes run this pass

seam-divergence (screened-object vs streamed-object, the class that found it) · assembly-transform tracing (Text preservation: `AssembleAnswer` 1:1 vs `AssembleReport` UNKNOWN-substitution) · on-the-wire end-to-end leak measurement (drove `/v1/report` served path, read token PAYLOADS + result body) · gate-fixture blind-spot analysis (grounded-only sentinel; block-everything case) · §3 tripwire re-execution · §4b intent anchor + prover self-drift check · carried-finding status (24REC-P1 detection posture, 24INJ-P2, seal/sandbox reachability).

**ONE new finding: 24REDACT-P3 (MED, latent HIGH by destination — REVIEWER lane).** Loop NOT a fixed point.
