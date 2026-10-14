# AUDIT FINDINGS — PROVER PASS 14 (surface/code) — 2026-10-14

## Scope and orientation

Last prover pass on this tree: PASS 13 (`1f031f85a`), filed `24CODE-P36`. `git log 1f031f85a..HEAD`
shows five commits since — an operator-hand sweep (`7f3b0f4cd`, files `24CODE-P37`/`P38`), an
adjudicator ruling (`6c49ac6b7`, `D-C5`), two reviewer rounds repairing `gates/code/mutants/`
(`7d4f87647`, `f8498126f`, `a17d09762`), and a builder round (`9a2f8b29d`) explicitly recording "no new
work". `git diff --stat 1f031f85a..HEAD -- cmd/ services/ api/ core/ gates/code` touches ONLY
`gates/code/CONTRACT.md` and `gates/code/mutants/*` (reviewer-owned gate/mutant repair) — no product
code changed. **No new unit has been accepted since pass 13; there is nothing freshly built to
falsify.**

## What this pass measured instead

`24CODE-P36`'s own text named an un-traced coverage gap: "Whether any real client (the Swift
`CodeView.swift` / TODO-L5.8 Close-Discard-workspace-switch work) ever fires `/v1/code/workspace` near
a zeroize call was NOT traced this pass." Builder round b49 (`ffb200e7d`, landed BEFORE pass 13, so
already in scope) gave `CodeView.swift`'s `confirmDiscard` a real, unconditional
`CodeAPI.openWorkspace(path: root, on: run)` call fired immediately after a successful close — exactly
the shape of call `24CODE-P36`'s race needs on one side. This pass traced the OTHER side: can the
shipped app, or anything shipped in this repo, ever produce the other half — a call to
`/v1/operator/zeroize`?

**Read, then verified against the real source, not assumed:**

- `superConductor/ZeroizeClient.swift` (comment, lines 3-14): states `/v1/operator/zeroize` accepts
  only a SIGNED operator grant (`{gate, payload, nonce, sig}`, ed25519, the operator's SE-held device
  key) and that "There is no client-side mechanism anywhere in this app (or committed to the repo) that
  can construct that signature." The type `ZeroizeAvailability` has exactly one case,
  `.unavailable(reason:)`, with the single value `noOperatorGrant`.
- `superConductor/LibraryView.swift:98-101`: confirms the hold-to-confirm zeroize control that used to
  sit in the Library view was REMOVED (operator word, 2026-10-11) "because it could never zeroize" —
  the UI had no way to produce a valid grant, so the control's hold gesture would complete and do
  nothing. `grep -rn zeroize superConductor/*.swift` turns up no other call site; nothing in
  `CodeView.swift` or `CodeClient.swift` references `/v1/operator/zeroize` at all.
- `cmd/scd/operator_zeroize.go:31-90` (`handleOperatorZeroize`), read directly, not inferred from the
  comment: decodes `{gate, payload, nonce, sig}`, rejects a wrong-sized signature outright
  (`len(req.Sig) != ed25519.SignatureSize` → 401), then calls `s.opShell.Zeroize(grant, req.Sig)`, which
  enforces gate-match AND `ed25519` verify before anything is shredded (`auth.ErrBadSignature` → 401,
  nothing touched). `s.opShell == nil` (no operator pubkey armed, or a cold box) → 501, never a silent
  success.

**Conclusion, measured not argued:** the shipped Swift client has ZERO code path capable of invoking
`/v1/operator/zeroize` — the capability was deliberately built-and-then-removed when the Library view's
own hold-to-confirm control was found to be a no-op (2026-10-11), and no other shipped surface replaces
it. The server independently enforces a verified ed25519 signature from the operator's own device key,
with no bypass. So `24CODE-P36`/`D-C5`'s race (`openWorkspace` registering mid-`shredEffect`) is real
and still OPEN, but its ONE access path for the zeroize side requires the entity possessing the
operator's own signing device to construct and fire a hand-built HTTP request directly — not something
reachable through the shipped app, a second tab, a retry, or any client code committed to this repo.
This is the SAME narrow reach `24CODE-P36` already stated ("no attacker model") — this pass turns that
from a stated assumption into a measured one, and closes the specific coverage gap `24CODE-P36` named
rather than leaving it untraced.

**This does not change `24CODE-P36`/`24CODE-P37`'s OPEN status or `D-C5`'s ruling.** The race itself is
still measured and real (1640/1800, 1675/1800 trials, pass 13); the fix (widen `actMu`'s span across the
full shred, `D-C5` option 1) is still owed by the reviewer/builder lanes. What changes is only the
reach statement: the zeroize side of the race needs the operator's own signing capability, confirmed
absent from every shipped client surface, not merely assumed absent.

## Probe classes run this pass

1. **Orientation** — compared the last prover pass's commit (`1f031f85a`) against `HEAD` to confirm no
   product unit was accepted in range before looking for anything to falsify by execution.
2. **Static trace, read against real source (not the comment alone)** — followed the zeroize call
   chain from the Swift client's own `ZeroizeClient.swift`/`LibraryView.swift` comments into the actual
   `cmd/scd/operator_zeroize.go` handler to verify the signature-enforcement claim is real code, not
   aspirational prose.
3. **Negative-space grep** — `grep -rn "zeroize\|operator/zeroize"` across `superConductor/*.swift` and
   `superConductorRecovery/*.swift` to confirm no OTHER call site exists beyond the two already read.
4. **Tripwires** — re-ran all five standing integrity checks this pass (below), independent of whether
   a new unit existed to falsify.

**Cleared this pass:** the coverage gap `24CODE-P36` named ("whether any real client ever fires
`/v1/code/workspace` near a zeroize call") — traced and resolved: no shipped client can produce the
zeroize side of that race at all.

**NOT run this pass, named as a gap:** did not attempt a fresh falsification angle on any OTHER
standing OPEN finding (`24CODE-P30`'s tautological codeeval check, `24CODE-P38`'s gate repairs) since
neither has had product code touched since its own last measurement — re-running the same probe against
byte-identical code would not produce new information. Section 4b (the intent pass) not run this pass —
no whole tier has landed since the last review of `docs/design/L3.9-L5.8-code-surface.md` against this
tree's actual commits; flagging the omission per the project's standing rule rather than skipping it
silently.

## Tripwires (checked regardless of what was accepted)

- `sh scripts/citations.sh --check` → `cited=435 resolving=430 declared=0 violations=0`
- `sh scripts/lineage.sh --check` → `files=452 json-bindings=9 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `just tripwire` (foreground, to completion) → `TRIPWIRE: deterministic subset GREEN — every line
  above printed its own OBSERVED count.` Full log: `tmp-tripwire-pass14.log` (not committed — this
  tree's existing convention leaves these scratch logs untracked; see `tmp-tripwire-b50.log` /
  `tmp-tripwire-b51.log` from prior rounds for precedent).
- Standing LIVE/unbuilt set (sandbox-denies-network, provenance-never-launders(tier),
  zeroize-RUNTIME-trigger, the three provision-* tripwires, both opaccess tripwires) — unreachable from
  this sandboxed session, named not assumed clear, same as every prior pass on this tree.

`git status --porcelain -- cmd/scd services/codeagent services/knowledge core/cryptoshred superConductor
gates` confirmed clean before and after — this pass used only `Read`/`grep` against committed source,
no disposable test files were created or needed.
