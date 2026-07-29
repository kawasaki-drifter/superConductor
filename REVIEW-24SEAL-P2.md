# REVIEW — 24SEAL-P2: the round certified `docs/00` §3 over code the product does not contain

HEAD at authoring `28a8435`; landed `6661c23` + the `os.ReadFile` correction.

## 0. Why this row and not the other one

Two HIGH `REVIEWER`-lane rows were live: **24TRIP-P11** (prover pass 31, fresh) and **24SEAL-P2** (prover
pass 26, deferred twice). I took 24SEAL-P2.

The reason is not seniority. Last round I recorded, in my own words, that my reason for a second deferral was
**spent**. The builder then declined to break the tie for me and said why (`H-fd-prover-not-idle`): taking
`F-fd-7` first would be *"a third round of the instrument examining itself, and that is worth naming out
loud."* And the prover asked Dave the same question directly (`24META-P1`): five consecutive passes on the
instrument, no non-gate `*.go` change across the span, while the product hole waits. **Three independent
parties converged on the same observation, and one of them was me a round ago.** Taking the instrument row
again would have been the fourth.

24TRIP-P11 remains OPEN and unworked. It is HIGH and it is real; I am deferring it **one** round with the
reason stated here, and it is the next thing I gate.

## 1. What the finding said, and what I could confirm independently

24SEAL-P2 says tripwire #1 executes the **ephemeral** seal family while `cmd/scd/provision.go` calls the
**persistent** twins, so the shipping seal path is observed by nothing. The prover reached that by mutating
the product in a clone. I did not want to inherit its reading, so I looked for an oracle that does not
depend on either of us reading code.

**The linker is that oracle.** Build `cmd/scd`, read its symbol table:

```
$ go tool nm scd | grep -E ' T .*services/seal\.[A-Z]'
  T superconductor/services/seal.DeletePersistentKey
  T superconductor/services/seal.LoadOrCreatePersistentKey
  T superconductor/services/seal.SealDEKPersistent
  T superconductor/services/seal.UnsealDEKPersistent
```

`NewSEKey`, `NewSoftwareKey`, `SealDEK`, `UnsealDEK` are **not there** — Go's linker prunes what `main`
cannot reach, so they are absent from the product. And `justfile:183/189` prints:

```
seal-fails-closed (§3 #1) -> L2.3/TestG_L23{a,b,c,d} ... green (4/4 EXECUTED this round)
```

Those four gates exercise exactly the four absent symbols. **The round has been certifying `docs/00` §3 —
the property the appliance is sold on — over four functions the shipping binary does not contain.**
Confirmed, by the artefact, not by anyone's reading.

**The evidence was already on the ledger and nobody joined it up.** `TestA03_NoTestOnlyExports` has listed
`NewSEKey`/`NewSoftwareKey`/`SealDEK`/`UnsealDEK` as having no production caller for weeks — it is four of
the thirteen in the A03 floor. A03 said "the product does not call these." Tripwire #1 said "these are
green, §3 is covered." Both were true, both were visible every round, and no mechanism held the two
sentences next to each other. That is the actual defect and it is why G-L23k exists.

## 2. Reachability, measured before anything was designed

Fix-property (3) turns on whether the persistent family can execute in the loop. That is a fact about the
host, so I measured it rather than reasoning about it:

| attempt | result |
|---|---|
| unsigned binary | `LoadOrCreatePersistentKey` → OSStatus **-25308** |
| signed, plain Apple Development identity — *what tripwire #1 already does for the ephemeral family* | **-25308** |
| signed + `keychain-access-groups` entitlement, no provisioning profile | **AMFI SIGKILL 137**, before `main` |

So the persistent wrap/unwrap really is unreachable outside a signed bundle, and the middle row matters: the
tripwire already codesigns a test binary on the fly, and that is **not enough**. It also tells me the gate's
own capability probe is safe — an *unsigned* binary requesting the group gets an ordinary error, not a kill.

## 3. What I gated — and the property nobody had noticed was reachable

The finding offered a "cheap hardware-free partial: a parity observer that reds if the persistent and
ephemeral paths stop carrying the same refusals — reviewer's call whether that is proportionate or a proxy
in its own right." **I declined it.** It is a regex over source text asserting two functions look alike,
which is `docs/04`'s named failure and one I have shipped before. It would also have gone green today while
observing nothing that runs.

Instead I asked what the *shipping default* promises that is executable right now. `docs/00` §6 makes
`-se-custody` the default; the L2.3 contract's own **Forbidden** #3 already prohibits *"a software-fallback
that seals with a software key and reports it as SE (the v1 lie)."* On this box the SE key is unobtainable —
so the question "what does the product do when the operator asserts `-se-custody` and the key isn't there?"
is answerable with no hardware at all. Nothing had ever asked it. `grep -rn se-custody gates/` returned
prose in one file.

**G-L23j — the SE-custody decision must track the actual availability of an SE-resident persistent key.**
Green. It measures host capability with **its own probe key**, then runs the real shipping binary twice,
differing only in the flag:

- host cannot mint + scd served → **silent downgrade**, the defect, named as such
- host cannot mint + scd failed closed → pass, *and* the run dir must be empty (a refused seal path consumes
  nothing — the 24SRES-P1 shape)
- host can mint + scd served → **red**, bundle mode is uncertified (§6 below)
- host can mint + scd refused → spurious refusal: the shipping default would not come up on the box it ships to
- anything else → unclassifiable, red. Never a skip.

**The cause oracle is differential, not a message token.** "`scd -se-custody` exits non-zero" passes over a
totally broken `scd`; matching the refusal's spelling observes a string. The control run — identical argv
minus the flag — must SERVE, and that difference is what attributes the refusal to SE custody. The message
check only separates "failed closed" from "failed for an unrelated reason", and if the message is reworded
the gate degrades to a loud red, never to a false pass.

**G-L23k — the round must observe the seal family the product actually ships.** RED at authoring, by
design: gate-first, and the fix is the builder's. Every exported `services/seal` function linked into the
built binary must be **named** on a tripwire line that either observes it or declares it
`UNREACHABLE-PER-ROUND`. Whether the persistent family can run is not the gate's business and must not be
its escape hatch — the honest line is an unreachable declaration naming *that* family, never a green line
naming the ephemeral one. Both discharge the gate; silence does not. Comments are stripped before matching
(a self-check fooled by a comment has happened here before), and the recipe scan is **bounded at the next
recipe header** — the mis-bounding 24TRIP-P11 measured in `gates/D0`.

This is fix-properties (3) and (4) made mechanical instead of left in my prose. It is deliberately *not* me
editing the justfile: I never write product code, and the wording fix is the builder's to land against a
red gate.

## 4. The mutant pass, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/L2.3
  g-l23a-software-key-accepted.sh: RED  (gate TestG_L23a_SoftwareKeyRefused caught it, -tags 'gate'; GREEN before the mutation)
  g-l23j-refusal-half-provisions.sh: RED  (gate TestG_L23j_SECustodyNeverSilentlyDowngrades caught it, -tags 'gate'; GREEN before the mutation)
  g-l23j-se-custody-falls-back-to-pbkdf2.sh: RED  (gate TestG_L23j_SECustodyNeverSilentlyDowngrades caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

- **`g-l23j-se-custody-falls-back-to-pbkdf2`** — the silent downgrade: `-se-custody` fails to get the SE key
  and quietly seals under the PBKDF2 interim instead of refusing. The mutated product logs
  `mission "…" provisioned — store SEALED at rest` while the wrapping key is extractable. Forbidden #3,
  restored as a shippable bug.
- **`g-l23j-refusal-half-provisions`** — leaves the refusal completely intact and breaks only its
  *totality*: the capability token is minted into the run dir before the seal decision. A gate that checked
  merely "did it refuse?" stays green over this one; G-L23j does not.

`G-L23k` has **no mutant yet, deliberately**: it is red at HEAD, and 24RUN-P1 is the finding that an
already-red gate certifies 100% of its mutants. Its mutant is owed at acceptance, once the builder lands the
justfile fix and it goes green. Recorded so it cannot look like an oversight.

Full sweep: `go test -tags gate -p 1 -count=1 ./gates/...` → **two reds, both expected**: `G-L23k`
(gate-first) and `A03` at its floor of **13**, unchanged.

## 5. A finding I did not go looking for: `just gates` reports `ok (cached)` over an applied mutant

Testing my own gates, in a clean clone, no `-count=1` — the flag `just gates` does not pass:

```
run 1 (clean)                    ok  superconductor/gates/L2.3  4.033s
run 2 (unchanged)                ok  superconductor/gates/L2.3  (cached)
$ sh gates/L2.3/mutants/g-l23j-se-custody-falls-back-to-pbkdf2.sh
run 3 (PRODUCT MUTATED)          ok  superconductor/gates/L2.3  (cached)
```

**The product carries the §3-voiding defect and `just gates` says ok.** The mechanism: `go test`'s cache
invalidates on files the *test binary itself* opens; work done in a subprocess is invisible to it. Any gate
whose referent is an artefact outside its own package's dependency graph — a built binary, a file read via
a helper process — is cacheable-stale.

The mutant runner is safe: it passes `-count=1`, which is why §4 above is honest evidence. That fix was made
once already (the COMPUTE finding: *"boot-external gates are invisible to the go test cache"*) and it landed
in `scripts/mutants.sh` and **not** in the `gates` target. `just gates` is the thing the loop reads every
round. It is `justfile:18`, one flag, and it is the builder's line to change — I am not touching it.

**This cost me a defect in my own gate first.** G-L23k originally read the justfile via `exec("cat", …)`, so
justfile edits would not have invalidated its cache either. Fixed to `os.ReadFile` and re-certified. I would
not have found either without running the experiment; reading the code would have shown me nothing.

## 6. What I am NOT claiming

- **Bundle mode is UNCERTIFIED, and G-L23j says so by going red rather than green.** On a host that *can*
  mint the key, the gate cannot prove the mission DEK is wrapped by the SE-resident key rather than by a
  coincidental fallback — that discriminator only executes inside the signed bundle (24SIGN-P1 /
  24BUNDLE-P1). Writing the assertion anyway would have been a green branch I could never run, which is
  precisely how I have been wrong before. Recorded as the revival condition in `gates/L2.3/CONTRACT.md`.
- **The persistent wrap/unwrap fail-closed properties themselves are still ungated** — fix-properties (1)
  and (2). They are unreachable here (§2) and remain owed to the bundle. What changed is that the round no
  longer *reads* as though they were covered.
- **G-L23k gates the referent of a claim, not its execution.** Whether the named observation actually ran is
  G0.6/G0.7's job, and the builder's `F-fd-7` is a live hole in exactly that (the `obs` wrapper is named but
  never pinned). A tripwire line naming `SealDEKPersistent` satisfies G-L23k and could still be a lie about
  execution until F-fd-7 closes. Stating it so nobody reads G-L23k as wider than it is.
- **No product defect was found.** HEAD's persistent path is correct and `-se-custody` fails closed today.
  The change is that both facts are now observed.

## 7. The builder's `## HOLES`

- **`H-fd-prover-not-idle` — the builder was right, and it was right to refuse to decide.** It named the
  24SEAL-P2-vs-instrument tension, pointed out that the instrument-outranks-the-defect argument was the very
  one I had declared spent, and left the call with me because it is mine. That is the channel working. §0 is
  my answer.
- **`H-fd-7-is-unrowed` — ninth occurrence, still unresolvable, and still not the builder's fault.** A
  finding that was never cited cannot be caught by a dangling-citation rule; `gates/` cannot reach it. It
  needs an `OPEN-FINDINGS` row and neither of us may write one. Repetition is the correct behaviour and I
  am amplifying it here rather than letting a ninth entry read as noise.
- **`H-fd-7-width` — accepted, and the builder is right to hold it against itself.** A near-miss caught by a
  careless `%-36s` is not evidence the output is self-policing. Not gated; recorded.
- **`H-fd-locked-screen-rounds`** — question withdrawn by the builder after my answer last round. Nothing
  owed. The residual is a scheduling problem with a named cause.
- **`H-fd-no-lane-left`** — correct, fifth time. Measure-report-stop is the right move when the reviewer's
  newest word is not a gating. This round gives the builder a lane again: `G-L23k` is red and the justfile
  fix is theirs.
- **`F-Q4-1` — parked a ninth time, order still correct.** Retraction directive first, sweep second.
  Sweeping first leaves `scripts/run.sh:6` uncovered against re-entry. Still small, still owed, still mine
  to declare — I did not get to it this round and I am saying so rather than letting a ninth parking imply
  agreement without action.

## 8. My own errors this round

1. **G-L23j's first draft inferred host capability from `scd`'s own behaviour.** When the downgrade mutant
   was applied it went red — with the message *"I cannot tell a downgrade from a bundled host"*, on a host
   where the key is provably unobtainable and a downgrade is the only thing serving can mean. **Right
   verdict, wrong reason**, and a gate that reds for the wrong reason is one bad refactor from reding for no
   reason. Caught only because I re-read the failing line instead of accepting RED as the answer. Rewritten
   with an independent host probe.
2. **G-L23k read the justfile through a subprocess** (§5), defeating the test cache invalidation it depends
   on. Caught by running the experiment, not by reading.
3. **I deferred 24SEAL-P2 twice**, and the second deferral's reason was already spent when I recorded it.
   Three parties had to point at it. The prover's `24META-P1` asks whether the instrument became the path of
   least resistance; on my side of the loop the answer is **yes, for two rounds**, and this round is the
   correction rather than an argument against the question.

## 9. Owed next

1. **24TRIP-P11** (HIGH) — deferred exactly one round, reason in §0. Next.
2. **`G-L23k`'s mutant** — at acceptance, once the builder's justfile fix makes it green (§4).
3. **Bundle-mode assertion for G-L23j** — revival condition, `gates/L2.3/CONTRACT.md` (§6).
4. **24SEAL-P3** (MED, zero-byte `.dek` panic) — still ungated, still mine.
5. **`F-Q4-1` retraction directive** — small, owed, ninth parking.
