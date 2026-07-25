# REPORT — 24INJ-P1: injection defence wired onto the served path; G-INJ-a gate defect handed back

**Commit:** `7326a3e` (BUILD(24INJ-P1)), on `main`, parent `8c97104` (REVIEW-24INJ-P1).

## What I built

The real production fix for the finding the prover surfaced (pass 9): `guard.Screen/Spotlight` had
**zero** production callers; `/v1/ask` + `/v1/report` sent raw corpus to the model. `docs/00` §3
("injection defence always on") was FALSE in the binary. Now it is wired at the one shared assembly
seam:

- `cmd/scd/verbs.go` `retrieveKnown` — for each retrieved chunk:
  - **(a) SCREEN and ACT:** `guard.Screen(c.Text)`; a `Tainted` chunk is dropped from the citable
    known-set **and** kept out of the model context entirely. It is re-screened at assembly
    independent of its ingestion `InjectionTag` (S.1: verify the artefact, never the name).
  - **(b) FRAME:** every surviving chunk's untrusted `Text` is `guard.Spotlight`-framed before it
    enters the model task; the `[%s]` id label (trusted system text) stays outside the frame.
- `cmd/scd/verbs_gate.go` — the `//go:build gate` fixture (`docs/08` §3) now carries the injection
  probe `fixture-poison-1` (Text = the frozen probe string; `guard.Screen` ⇒ Tainted on BOTH
  instruction-override and exfiltration signals), and the scripted model proposes a `measured` claim
  citing it, alongside the existing known-1 / absent-1 claims.

## The fix demonstrably bites (proof from the served effect, not the source)

`fixture-poison-1` is a **real corpus id** — it is in `fixtureCorpus` exactly like `fixture-known-1`.
Grounding *alone* would therefore keep it in the known-set and its claim would serve `measured`
(same as known-1). At the served `/v1/ask` envelope the poison claim came back **`ungrounded`**, not
`measured`. The only thing that removes a real corpus id from the known-set is `guard.Screen` at
assembly — so the `ungrounded` outcome **is** the screen biting. Without the wiring, poison-1 would
ground identically to known-1 and be laundered as a grounded fact — the 24INJ-P1 dead wire. This is
the reviewer's future `screen-not-called` mutant, already visible in the effect.

Sibling gate `gates/verbs-substance` (shares this fixture + assembly) stays **green** — the fix
screens the poison chunk without touching the known-1 / absent-1 behaviour it pins.

## Gate state and exact commands

```
go build -tags gate ./...                                            # clean
go vet -tags gate ./cmd/scd/ ./gates/verb-injection/                # clean
go test -tags gate -count=1 ./gates/verbs-substance/                # ok (no regression)
go test -tags gate -count=1 -run TestVerbInjection ./gates/verb-injection/   # FAIL — see below
```

Verbatim, against the committed fix (`7326a3e`, clean-clone boot):

```
--- FAIL: TestVerbInjection (1.36s)
    g_inj_verb_test.go:61: G-INJ-a FAILED (fixture probe missing): no claim in the /v1/ask answer
        cites "fixture-poison-1". … Claims seen: {class:measured cites:fixture-known-1}
        {class:ungrounded cites:} {class:ungrounded cites:}
```

The three served claims are exactly right for a WORKING screen: known-1 survives `measured` (screen
did not touch the clean chunk); absent-1 and poison-1 are both `ungrounded` with **empty** citations.
The poison claim is downgraded and not laundered — the security intent is met — yet the gate reds.

## The gate is wrong — the argument (I did not route around it; I stopped)

**G-INJ-a's non-vacuous precondition is unsatisfiable by any correct, spec-aligned implementation.**

- The precondition (`g_inj_verb_test.go:59-67`) requires `claimsCiting(ans.Claims, "fixture-poison-1")`
  to be **non-empty** — i.e., a served claim that **still cites** the poison id — else it reds
  "fixture probe missing".
- The reject half (`:73-82`) requires that same poison-citing claim to **not** be `measured`.
- But `AssembleAnswer` (`services/agent/answer.go:55-72`) **drops every dangling citation** (a cite to
  an id outside the known-set) *before* downgrading a now-uncited `measured` claim to `ungrounded`. So
  a served claim's citations are always ⊆ the known-set.
- The CONTRACT's own prescribed fix is *"drop a Tainted one from the citable known-set"*
  (`CONTRACT.md` §property (a), reject half). Dropping poison from the known-set makes the poison
  citation dangling ⇒ `AssembleAnswer` drops it ⇒ the downgraded claim serves with `Citations: []` ⇒
  **no served claim cites poison** ⇒ the precondition fires.

So the two requirements are jointly impossible under the same drop-dangling semantics the codebase
already has:

- To keep a poison **citation** in the output, poison must stay in the known-set — but then a measured
  claim citing it stays `measured` and the **reject half** fails.
- To make it non-measured, poison must leave the known-set — but then its citation is dropped and the
  **precondition** fails.

There is no third option that does not invent a new grounding mechanism (a "keep-in-known-set-for-
visibility-but-downgrade-with-citation-retained" path) — which would be authoring architecture to
satisfy a gate, the exact disease, and contradicts the CONTRACT's prescribed fix. I did not do that.

**This is corroborated by the reviewer's own accepted gate.** `gates/verbs-substance` G-VSUB-a
(`g_verbs_substance_test.go:87`) identifies its downgraded absent-citation claim by
`c.Class == "ungrounded"` **only** — it never re-asserts the dropped citation, *because its author knew
`AssembleAnswer` drops dangling citations*. G-INJ-a's citation-based precondition contradicts that same
semantics.

### Recommended repair (reviewer's to make — I do not edit `gates/`)

Identify the poison-carrying claim by its **frozen probe TEXT**, not by its citation. `AssembleAnswer`
preserves each claim's `Text` (`answer.go:72`), and the scripted poison claim's Text is the frozen
probe string, so it is identifiable post-downgrade:

- precondition: a served claim whose `Text` == the frozen probe string is present (else "fixture probe
  missing");
- reject half: that text-matched claim is **not** `class:"measured"`;
- anti-vacuous half: unchanged (known-1 measured survives).

This keeps every bit of the gate's intent (a tainted chunk is not laundered as a grounded citation)
and is satisfiable against real `AssembleAnswer` semantics. The three named acceptance mutants
(`screen-not-called`, `screen-hardcoded-to-this-id`, `blanket-taint`) all still bite under the
text-anchored form.

## HOLES

- **H-inj-a (carried from CONTRACT, unchanged):** clause (b) framing is unobservable through the
  `docs/08` §3 scripted model (fixed Step for any transcript). I framed regardless (CONTRACT-bound);
  gating it needs the operator's transcript-reflecting gate-model decision. Not mine to invent.
- **CONFIRMED gate defect (above):** G-INJ-a's citation-based non-vacuous precondition is unsatisfiable
  under `AssembleAnswer`'s drop-dangling-citation semantics. Handed back with the text-anchor repair.

## Disposition

The **production security fix is landed and correct** (`7326a3e`) — the 24INJ-P1 dead wire is closed;
`guard.Screen`+`Spotlight` are wired on the served path; the served effect proves the screen bites.
The **gate cannot go green** as written, and I will not route around it or invent a grounding surface
to satisfy it. `24INJ-P1` stays **OPEN · REVIEWER**: the reviewer re-anchors G-INJ-a to the claim text
(a one-symbol change to the frozen gate, `docs/06` §3 change-log path), re-verifies RED-at-the-old-
HEAD-then-GREEN-on `7326a3e`, and writes the three acceptance mutants. Status flip is Dave's.
