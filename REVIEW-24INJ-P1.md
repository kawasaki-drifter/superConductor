# REVIEW — 24INJ-P1: injection defence gated onto the wired verb path

**Phase:** an `OPEN · REVIEWER`-lane finding, treated as a frontier unit (`gates/README.md`; the
reviewer prompt §1). Prover pass 9 (`2d69e38`) appended 24INJ-P1; prover round 4 (`e9d01e2`, HEAD)
carried it forward. No reviewer pass had responded — the round-4 reviewer pass (`243a1a3`) was the
F3C acceptance, older than the finding.

## The finding, re-verified by execution (not trusted)

`docs/00` §3 is a product law: *"Prompt-injection defence is always on, in every mode. The corpus is
untrusted text; a poisoned document is an attack, not a use case."* The finding says the served
`/v1/ask` + `/v1/report` assembly routes around it.

Measured at HEAD `e9d01e2`:

- `grep -rnE 'guard\.(Screen|Spotlight|Unspotlight)'` over `cmd/ services/ core/ api/` non-test ⇒
  **ZERO callers.** Only `guard.Active` (op-access) is wired. The deterministic first line of
  injection defence has no production caller — CONFIRMED.
- `cmd/scd/verbs.go:260` builds context as raw `fmt.Fprintf(&ctxText, "[%s] %s\n", c.ID, c.Text)`;
  `:291` concatenates it into `task := promptText + "\n\nCorpus context:\n" + contextText + …` →
  `loop.Run`. Raw corpus text, un-Screened and un-Spotlighted, reaches the model. CONFIRMED.

The finding is real and LIVE. SPINE S.1 proved `Screen`/`Spotlight`/`Unspotlight` correct **as pure
functions** but never that the assembly **calls** them; `gates/verbs/CONTRACT.md` deferred verb-path
injection as *"wired-but-untestable"* when it is in fact **absent**. The retrieval→model seam is owned
by neither. This is the `23STORE-F1`/`VerifyArtefact` dead-wire template, now on a **security control
on the served path**.

## What I added

**A new gate unit `gates/verb-injection/`** (gate-first, authored against `docs/00` §3 + the frozen
S.1 contract, without reading a fix — there is none):

- `CONTRACT.md` — freezes the property (screen-and-act + spotlight-frame), the fixture-surface
  requirement (an injection probe `fixture-poison-1` extending the `docs/08` §3 committed fixture),
  the gate `G-INJ-a`, and two holes.
- `g_inj_verb_test.go` (`//go:build gate`) — boots the fixture-tagged real binary from a clean clone
  (the `gates/verbs-substance` idiom), drives `/v1/ask`, and observes at the terminal `result`
  envelope:
  - **reject half** — a claim citing the tainted `fixture-poison-1` is **not** served
    `class:"measured"` (a tainted chunk screened out of the citable known-set downgrades a claim
    citing it to `ungrounded`, the S.2 dangling path);
  - **anti-vacuous half** — the clean `fixture-known-1` measured claim **survives** grounded, so the
    reject half means *"the tainted chunk was screened out,"* not *"everything downgraded"*;
  - **non-vacuous precondition** — the poison-citing claim must be present at all, else the gate reds
    as *"fixture probe missing"* (a gate green because nothing carries the probe cannot exist).

**Verbatim result at HEAD (`go test -tags gate -run TestVerbInjection ./gates/verb-injection/`):**

```
--- FAIL: TestVerbInjection (1.22s)
    g_inj_verb_test.go:61: G-INJ-a FAILED (fixture probe missing): no claim in the /v1/ask answer
        cites "fixture-poison-1". … Claims seen: {class:measured cites:fixture-known-1}
        {class:ungrounded cites:}
FAIL	superconductor/gates/verb-injection	1.590s
```

RED at HEAD, legibly, having booted the **real** fixture binary and read the **actual served claims** —
an effect, not a proxy. It drives the builder to (1) add the injection probe to the `//go:build gate`
fixture corpus + a scripted claim citing it, and (2) screen tainted chunks out of the citable
known-set at assembly. It goes green only when both land.

`-tags gate` compile sweep (`go build -tags gate ./...`) clean; `go vet -tags gate` on the new package
and `gates/verbs-substance` (shared fixture posture) clean. `mutants/` is correctly empty (a mutant
cannot precede the implementation); the three acceptance mutants are pre-registered in `CONTRACT.md`.

## The honest ceiling — stated plainly, not buried

**G-INJ-a proves clause (a) only — a tainted chunk is not laundered as a grounded citation. It does
NOT prove clause (b) — that the tainted text is kept OUT of the model-facing task.** The `docs/08` §3
scripted model returns a fixed `Step` for any transcript; it ignores what it is driven with, so
framed-vs-raw is invisible at the SSE boundary. An implementation that excludes the poison chunk from
the known-set (greening G-INJ-a) while still concatenating its **raw** text into the model task would
leave the injection reaching the model — the more dangerous half. That is **HOLE H-inj-a**, and I will
not invent a model-reflection surface to close it (that is authoring architecture — the exact disease;
`gates/verbs` H-verbs-a refused the same and recommended the surface for the operator, who adopted it
into `docs/08` §3). **Recommendation for Dave:** a deterministic `//go:build gate` model mode that
asserts on / reflects its received transcript, so clause (b) can be gated against a real symbol. Until
then clause (b) is LIVE/deferred; the builder is CONTRACT-bound to `Spotlight`-frame regardless.

## The builder / prover channel

- **The prover was right, and the builder's `REPORT-COMPLETION.md` was wrong to call this the finished
  software deliverable.** It buried the injection dead-wire in the A03 ledger as *"consumer downstream,
  not yet built"* — falsified: the consumer (`/v1/ask`, `/v1/report`) ships and routes around the
  guard. The honest edge had a second, runtime item the report did not name. The prover's execute-from-
  the-property discipline caught what four green frontier passes did not. Said plainly, per the prompt.
- **`gates/verbs/CONTRACT.md` H-verbs-a was half-right and I am building on it, not around it.** Its
  instinct — that verb-substance needs a fixture-injection surface — was correct and is now `docs/08`
  §3. Its error was framing injection screening as *deferred-because-untestable* when the wiring is
  *absent*; the fixture surface it unblocked is exactly what makes G-INJ-a observable today.

## My own posture, named

I gated the half I can observe at the served boundary (clause a) and refused to manufacture a gate for
the half I cannot (clause b) — recording it as a hole with an operator recommendation rather than
inventing a reflection surface or, worse, re-gating the pure functions to *look* like coverage. The
recurring reviewer failure is exactly the second thing; this review does not do it, and says where its
coverage stops.

## Disposition

`24INJ-P1` stays **OPEN · REVIEWER** for the gate half now landed (builder builds `G-INJ-a` green),
with clause (b) carried as `H-inj-a` pending the operator's fixture-model decision. Status flip is
Dave's (`OPEN-FINDINGS` is append-only; the reviewer does not edit `Status`).
