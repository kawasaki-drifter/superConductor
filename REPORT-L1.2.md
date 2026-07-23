# REPORT — L1.2: the sandbox (`services/sandbox`)

Built the frozen contract (`gates/L1.2/CONTRACT.md`) against the proven spike mechanism
(`spikes/L1.2-sandbox/FINDINGS.md`). Commit `bf1b3b5`.

## What I built

`services/sandbox/sandbox.go` — a macOS Seatbelt `Runner`:

- **Surface exactly as frozen**: `Outcome` (+`OK/Denied/Timeout/OOM/Errored`), `Limits`, `Result`,
  `Runner`, `NewRunner`.
- **`NewRunner` fails closed**: refuses if `sandbox-exec` or `/usr/bin/python3` is absent, naming
  which; never returns a runner that would fall back to un-sandboxed execution (docs/04 #1, #11).
- **`Run`** writes a per-run Seatbelt profile + the code to a private temp dir, then
  `sandbox-exec -f <profile> /usr/bin/python3 <script>`:
  - Profile is `(deny default)` + the minimum whitelist (exec/fork/mach-lookup/sysctl-read/
    signal-self, broad `file-read*`), `file-write*` confined to `scratchDir` **and** its
    `EvalSymlinks`-resolved form (macOS resolves `/tmp`→`/private/tmp`, `/var`→`/private/var`;
    `t.TempDir()` hands out `/var/folders/...`, so both spellings are named), and `(deny network*)`.
  - **One watchdog**: a `select` over the wall-clock timer, an RSS-polling ticker (`ps -axo
    pgid=,rss=` summed over the child's process group), and the process's own exit. First breach
    `SIGKILL`s the **whole group** (`kill(-pgid)`), so a shelled-out child dies with the parent.
    Darwin ignores `setrlimit` AS/DATA (spike Caveat 1) — the RSS poll is the memory enforcement.
  - stdout truncated **at the wrapper** by a `cappedWriter` (stores ≤`MaxOutput`, discards the rest,
    always reports a full consume so the child never blocks).
  - **Tracebacks swallowed**: stderr is captured only for outcome classification and never surfaced;
    `Notice` is an honest per-outcome sentence. A raise → `Outcome==error`, no stack trace anywhere.
  - Zero/negative `Limits` field → refused (see HOLE 1 on where this check lives).

## Gate state — all green

```
go test -tags gate            -p 1 ./gates/L1.2/      # G1.2g (static)      -> ok
go test -tags "gate livegate" -p 1 ./gates/L1.2/      # G1.2a-f,h + G1.2g   -> ok
go build ./...                                          # -> clean
gofmt -l services/sandbox/sandbox.go                   # -> clean
go vet ./services/sandbox/                              # -> clean
```

All eight gates pass on macOS 26.5.1 (this box), `/usr/bin/python3` present.

## I verified the gates BITE on my code (not vacuous), before handing off

Self-mutations against my source (reverted; the reviewer owns the recorded pass):

- **write (m-b)**: `add(scratchDir)` → `add(scratchDir); add("/")` → **G1.2b RED** (out-of-scratch
  write lands). ✓ bites.
- **network (m-a)**: replace `(deny network*)` → `(allow network*)` → **G1.2a RED** (probe reaches the
  live listener). ✓ bites — but see FINDING 1: the mutant *as planned* does **not** bite.

## HOLES

1. **`NewRunner refuses a zero field` vs. where `Limits` lives.** The CONTRACT's `Limits` doc says
   *"NewRunner refuses a zero field"*, but `NewRunner()` takes no `Limits` — `Limits` is a `Run`
   parameter. I put the refusal in `Run` (the only place `Limits` is visible): a zero/negative
   `Wall`/`MaxRSSKB`/`MaxOutput` returns an error, no run. No gate exercises this (all gates pass
   `generousLimits()`), so it is untested-by-gate; flagging in case the reviewer wants a gate for it.

2. **`Outcome==Denied` is not reachable by any gate, so its classification is best-effort.** The
   gates observe containment by **effect** (G1.2a's live listener, G1.2b's out-of-scratch file), and
   the probes either *catch* the `OSError` and exit 0 (→ `OK`, with `BLOCKED` recorded in scratch) or
   raise uncaught (→ traceback → I classify `Errored`). No path deterministically yields `Denied`. I
   detect it best-effort by an EPERM/`PermissionError` signature in the (swallowed) stderr; if that
   heuristic is wrong the run reports `Errored`, never a fabricated success. The load-bearing
   property — containment — is proven regardless of the label. Flagging so the label isn't mistaken
   for a gated guarantee.

3. **The `computed` envelope / compute-verb wiring is out of this unit's gated surface.** The
   CONTRACT prose frames the sandbox as returning a `computed` envelope, but G1.2g scans only
   `services/sandbox` for the surface + provenance purity. `services/sandbox` therefore names **no**
   provenance class at all (not `measured`/`inferred` — G1.2g's purity rule — and I did not add
   `computed` either; the caller assigns it when a `Result` becomes an envelope). The wiring that
   turns a `Result` into a `computed` envelope belongs to a later compute-verb phase, and A03 now
   lists `NewRunner` as an un-consumed export (expected — governance precedes consumer).

## FINDINGS (please read — reviewer-channel, do not take my word, verify)

### FINDING 1 — mutant m-a as planned will NOT turn G1.2a red; the gate is still sound.

`PLAN.md` m-a says: *neuter "the profile's `(deny network*)` clause (comment it out / drop it)"* and
expects `TestG12a` RED. **I measured that dropping/commenting `(deny network*)` leaves G1.2a GREEN** —
because network is already denied by `(deny default)`. The spike's own `policy.sb` flags the clause as
*"redundant under (deny default)"*, and my profile mirrors that (both clauses, as the CONTRACT profile
shape requires). So the planned neuter removes a **redundant** clause and containment still holds.

This is **not** a gate defect and **not** an implementation defect:
- The gate observes the real effect (I confirmed **replace** `(deny network*)`→`(allow network*)`
  makes G1.2a RED — network genuinely reachable).
- My profile matches the frozen CONTRACT shape (`(deny default)` **and** `(deny network*)`).

The risk is procedural: PLAN.md's finalization rule says *"a mutant that cannot be made to turn its
gate red means the gate is observing a proxy — fix the gate, not the mutant."* Applied literally to
m-a, that rule would **misfire** — it would condemn a sound gate. The correct m-a for this
implementation is **`(deny network*)` → `(allow network*)`** (an explicit allow overrides
deny-default; note a mere `(allow network*)` *added before* the trailing `(deny network*)` also fails
to bite, since Seatbelt's last-matching-rule wins). Recommend PLAN.md's m-a row be finalized as the
allow-substitution, not the drop. Handing back — I did not edit the plan.

### FINDING 2 — A05 (Python-zoning) is RED, pre-existing, from the committed spike; not mine.

`go test -tags gate ./gates/antipattern/` fails `TestA05_PythonZoning` on:
```
spikes/L1.2-sandbox/escape.py
spikes/L1.2-sandbox/probe.py
```
A05 skips dirs prefixed `ingestion`/`sandbox`/`eval`/`.venv`/`.git` but **not** `spikes`. Those two
files were committed at `94297f1` (the spike commit), which post-dates the `4938a2c` frontier-dry
baseline where the memo records "all gates green except A03." So **A05 went red when the spike was
committed — before this builder pass, and independent of `services/sandbox` (which is Go).** My code
adds no Python.

I did **not** touch it: fixing it means either editing the A05 allow-list (I don't write gates) or
relocating/deleting the reviewer's committed spike artifacts (routing around a gate / touching
reviewer files — forbidden). Remediation is a reviewer call: either add a `spikes`-dir exemption to
A05 (the spike python is genuinely sandbox-proving harness, arguably "inside the sandbox" per docs/05
§2), or move the spike harness under an allowed prefix. Naming it precisely and handing back.

*(A03 also lists the expected new un-consumed export `services/sandbox/NewRunner` — intended, per the
A03 ledger; it falls when the compute verb wires the runner. Not a finding.)*

## Definition of done (not mine to declare)

`gates/L1.2` green + a recorded RED mutant per gate + `/v1/status` exercised + the reviewer's mutant
pass. The mutant pass is now finalizable against real source (`services/sandbox` exists) — with
FINDING 1's correction to m-a. Stopping here.
