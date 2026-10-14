# AUDIT-FINDINGS-2026-10-14-CODE-zeroize-openworkspace-race.md

**PROVER PASS 13 (surface/code), 2026-10-14.** Falsifies/measures the one named-but-unmeasured
residual `24CODE-P19`'s own acceptance text left open: *"the landed fix releases `actMu` between
`closeSession()` returning and the shred running... a brand-new, unrelated `openWorkspace` call
could still register into `codeRoot()` mid-shred... no deterministic lever — fixture mirrors shred
in sub-millisecond time."* That text is READ, not RUN — a reviewer's honest, dated acknowledgment,
not a measurement. This pass measures it.

## Where

`cmd/scd/main.go:1020-1025` (`shredEffect`):

```go
shredEffect := func() error {
    if s.codeAgent != nil {
        s.codeAgent.endSessionForZeroize()
    }
    return cryptoshred.Shred(shredHalves...)
}
```

`endSessionForZeroize` (`cmd/scd/code.go:764-805`) takes `e.actMu`, ends whatever Code session is
open, and releases `actMu` via its own `defer` BEFORE this function returns. `cryptoshred.Shred(...)`
then runs with **no lock at all** — `knowledge.CodeMirrorHalf`'s `Destroy` (`ShredOwnedRoot`, a single
`scanStagingDir` walk-then-remove) and `Gone` (`stagingPlaintextGone`, a second, independent walk) are
each a point-in-time filesystem observation over `codeRoot()`, exactly as `24CODE-P18` named for the
*live-writer* shape. `openWorkspace` (`cmd/scd/code.go:608-698`) takes the SAME `actMu`, but only for
its own body — nothing stops it from being granted `actMu` the instant `endSessionForZeroize` releases
it, running its full `os.MkdirTemp(e.codeRoot(), "mirror-")` + `NewMirror`'s `copyTree` entirely
**outside** `cryptoshred.Shred`'s span, concurrently with it.

## The property claimed

`docs/00` §3: *"one zeroize renders the whole workspace unrecoverable."* `24CODE-P19`'s own ruling
text, narrower and the one actually gated (`G-CODEae`): the Code session open AT THE TIME zeroize is
triggered must not survive it. The residual this pass targets is the THIRD-PARTY case neither gate
claims: a session that was NOT open at the time, registered by an unrelated, concurrent
`/v1/code/workspace` call landing in the gap `actMu`'s release creates.

## What was measured

Disposable `cmd/scd/zzz_prover13_zeroize_openws_race_test.go` (`go test`, deleted before filing —
`git status --porcelain -- cmd/scd services/codeagent services/knowledge core/cryptoshred gates`
confirmed clean before and after). A real `codeEngine` (unexported fields, same package), a real
session A opened on workspace `srcA` (`a.txt` = `"ORIGINAL"`), then for each of 1800 trials
(6 head-start delays — 0, 25µs, 75µs, 150µs, 400µs, 1ms — × 300 each): one goroutine runs the REAL
`main.go` sequence verbatim (`e.endSessionForZeroize()` then
`cryptoshred.Shred(knowledge.CodeMirrorHalf(e.codeRoot()))`), another calls the REAL
`e.openWorkspace(srcB, "")` (`srcB`'s `b.txt` = `"NEWSESSION"`) after the delay. Verdict read from
OUTSIDE `codeEngine`'s own state — a `filepath.Glob` over `codeRoot()` for `mirror-*/{a,b}.txt`, never
from the engine's internal pointers (the thing a real operator's own `GET /v1/code` poll or the
appliance disk, not the handler's own memory, would see).

**Two independent runs, same shape, both logged:**

```
trials=1800 openSucceeded=1798 shredReturnedNil=1642 bothTrue=1640 survivorReadable=1640 shredNamedSurvivor=158
trials=1800 openSucceeded=1797 shredReturnedNil=1678 bothTrue=1675 survivorReadable=1675 shredNamedSurvivor=122 oldContentSurvived=0
```

**The actual `docs/00` §3 property — does A's PRE-EXISTING content survive a `{"zeroized":true}`
response? `oldContentSurvived=0/1800`, zero.** Not once, across every delay swept, did `a.txt`
survive readable under `codeRoot()` after `Shred()` returned `nil`. `24CODE-P19`'s own gated property
holds under this pass's own concurrent stress; this pass could not falsify it, and says so rather than
treating "I was probing something else" as silent clearance.

**The named residual itself, MEASURED: in 1640-1675 / 1800 trials (≈91-93%), `openWorkspace(srcB)`
succeeded, `cryptoshred.Shred` returned `nil` (the exact condition `handleOperatorZeroize` maps to
`200 {"zeroized":true}`), and `b.txt` — a session that did not exist when zeroize was triggered — was
live and byte-correct on disk under `codeRoot()` at that instant.** In the remaining ≈7-9%
(`shredNamedSurvivor`, 122-158/1800), `Shred` instead returned an error (`handleOperatorZeroize`'s
`500`, naming the survived half) — `Gone`'s independent walk caught `srcB`'s registration mid-flight
and refused to claim success, the fail-safe arm of the same race.

## Why the gate and its mutants missed it

`G-CODEae`/`G-CODEaf`/`G-CODEag`/`G-CODEah` each drive exactly the actor `24CODE-P18`/`19`/`27`/`28`
named — the session open AT ZEROIZE TIME, or a task/check belonging to it. None drives a **third**,
unrelated `/v1/code/workspace` call landing after `actMu`'s release. `24CODE-P19`'s own acceptance text
names this precisely and correctly as un-gated — this pass does not disagree with that diagnosis, it
replaces "no deterministic lever" with a measured frequency using real concurrent goroutines rather
than a scripted fixture (the same escape `24CODE-P12`/`14`/`18`'s own probes used against this exact
"needs a deterministic lever" objection).

## Reach / blast radius — stated narrowly, not inflated

**This is NOT a repeat of `24CODE-P18`'s confidentiality shape.** `oldContentSurvived=0` means no
PRE-EXISTING, operator-owned content was ever found surviving a success response. What this pass
measures instead is a **property mismatch between the operator's mental model and the wire**: a
`{"zeroized":true}` response gives no information about whether a session was concurrently opened
during the shred, so an operator (or an automated client — e.g. a reconnect/restore-last-workspace
path) that races their own zeroize with a workspace-open can end up with a live Code session the
zeroize response did not mention, OR an alarming `500` naming a "survived" half that is, in fact, just
that same ordinary new session, not lost mission data. **No attacker model** — this needs a second,
concurrent, legitimate-looking call to `/v1/code/workspace`, not a hostile input. Reach is bounded by
whether any real client fires that call near a zeroize; this pass did not trace whether the shipped
Swift client (`CodeView.swift`, TODO-L5.8 round 4's new Close/Discard-names-its-session work) has any
path that could do so — named as a coverage gap, not measured.

## Cleared this pass

- `oldContentSurvived = 0/1800` — the actual docs/00 §3 safety property (pre-existing content
  destroyed) was NOT falsified under 1800 real concurrent trials across six head-start delays.
- The race's "bad" outcome is never silent corruption of the new session's own data: every one of the
  1640-1675 `bothTrue` trials had `survivorReadable` true — `srcB`'s mirrored file was always fully
  and correctly copied, never half-written/truncated by a concurrently-running `Destroy` walk.

## Probe classes run this pass

(1) orientation — diffed `5bb5769be` (prover pass 12, last on this tree) against HEAD, read every
intervening commit, identified `G-CODEai`'s close/openWorkspace identity work as the freshly-touched
surface. (2) re-read `24CODE-P18`/`19`'s own text in full before probing, specifically to find a
residual the reviewer had ALREADY NAMED but not yet measured, per the charter's instruction to probe
what the unit-owner would not — here the unit-owner already saw the shape, so the gap is squarely
"asserted, not measured." (3) direct execution of the real, unmodified `endSessionForZeroize` +
`cryptoshred.Shred(knowledge.CodeMirrorHalf(...))` sequence, verbatim from `main.go`, racing the real
`openWorkspace`, across 1800 trials and six head-start delays, reading the verdict from outside the
engine's own memory (filesystem glob) rather than its internal pointers. (4) the same-pass negative
control this finding's own framing required: explicitly checking the PRE-EXISTING content (`a.txt`)
rather than assuming it was fine because the NEW content (`b.txt`) attracted attention first.

## Tripwires (§3)

`sh scripts/citations.sh --check` / `sh scripts/lineage.sh --check` / `TestG09` / `just tripwire` —
run and recorded in this pass's filing commit message.

## Shape of the fix (property, not code)

Either (a) `handleOperatorZeroize`'s shred step takes `codeEngine.actMu` for its own full span — not
just through `endSessionForZeroize`'s return — so no `openWorkspace`/`closeSession` call can run until
the shred (`Destroy` AND `Gone`) has completed, closing the window outright; or (b) if concurrent
workspace registration during a zeroize is an accepted, intended behaviour (the box stays usable
immediately), `docs/07` should say so explicitly and `handleOperatorZeroize`'s `500`-survivor path
should be able to tell "a new, unrelated session landed here" apart from "mission data survived" so an
operator reading a survivor name is not alarmed by the wrong kind of row.
