# AUDIT FINDINGS — PROVER PASS 218 (2026-10-14)

Scope: units accepted since pass 217 (`ee10f6091`) — `gates/guard-adapter` (full acceptance, `-a`/`-b`
LIVE/`-c`/`-d`) and `gates/roster` (`G-ROST-a/-b/-c` mutant pass). `gates/posture` (`dce4346bb`) is
gate-authored and built but not yet mutant-pass accepted — skipped per pass 216's own discipline.

## 1. `gates/roster` — the CONTRACT's own stated safety reasoning for its named Hole is unverified by any gate

**Property claimed** (`gates/roster/CONTRACT.md` "Holes"): a `SC_LOADOUT` file that fails
`inference.LoadManifest`'s validation (empty entries, blank `ollama_tag`) is "left to `wireVerbs`'s own
`log.Fatalf`" — i.e. the CONTRACT reasons that a second, independent, *weaker* validation inside the new
boot-time roster-population code (`cmd/scd/main.go` ~847-891, calling `rosterManifestFromLoadout`
directly) cannot produce an observably wrong `GET /v1/roster` because the process dies before the HTTP
listener ever binds.

**Effect measured.** I read `rosterManifestFromLoadout` (`provision_refresh_dark.go:95`) against
`inference.LoadManifest` (`services/inference/loadout.go:237`) side by side: `LoadManifest` refuses
`len(Entries)==0` and any entry with blank `OllamaTag`; `rosterManifestFromLoadout` checks neither — it
only fails on a read/JSON error. So a loadout with one entry, non-empty `name`, **blank** `ollama_tag`
satisfies the roster's read and is refused by the routing path's read. I built a disposable probe
(`cmd/scd/zzprover_roster_divergence_test.go`, deleted after measurement — never committed, guard-paths
hook confirmed it refuses a prover write under `gates/`) that boots the **real production `scd` binary**
(no `-tags gate` — see below) with exactly that loadout and polls for `.run/address` appearing versus the
process exiting.

- First run used `-tags gate` to build the probed binary (matching `gates/roster`'s own `buildScd`
  convention) — the server came up and served, with NO `ollama_tag` refusal in the log at all.
- Reading `verbs_gate.go`/`verbs_prod.go`'s build tags explained why: `-tags gate`'s `wireVerbs` is the
  **fixture** engine, which never calls `LoadManifest` and never can `log.Fatalf` on a malformed loadout.
  **`gates/roster`'s entire test suite (`G-ROST-a/-b/-c`) builds and boots `scd` with `-tags gate`
  exclusively** (`g_roster_boot_test.go:56`, `exec.Command("go", "build", "-tags", "gate", ...)`). The
  roster-population snippet it exercises is not itself build-tag-gated, so `G-ROST-a/-b/-c`'s own
  assertions are unaffected by this — but the CONTRACT's *safety argument for the named Hole* is a claim
  about `verbs_prod.go`, which no test in `gates/roster` ever links into the binary under test.
- Rebuilt the probed binary as a genuine production build (`go build -o bin .`, `CGO_ENABLED=1`, no
  `-tags gate`) and re-ran: `sawAddress=false`, `procExited=true`, log shows `scd: LIVE loadout: inference:
  loadout entry 0 ("bogus-reason-model") has no ollama_tag — the store resolves a tag to a blob, so a
  blank tag attests nothing`. The CONTRACT's safety reasoning **holds** on the binary it is actually
  reasoning about — `wireVerbs` (line 1050) reaches its `log.Fatalf` before `net.Listen` (line ~1135), so
  no client can ever observe the roster-populated-but-routing-dead window. This specific divergence
  hypothesis is **cleared**, not open.

**Why the gate and its mutant pass both missed the gap that's left.** Not a false-green over a live defect
— a **true property with zero gate coverage**. `gates/roster`'s mutant pass (3/3 RED) perturbs the
boot-time *population* code; nothing in its suite, or in any other gate I could find (`grep` for
`exec.Command("go","build"...)` without `-tags gate` across `gates/` turned up ~25 files, none of them
booting a malformed-but-roster-parseable loadout against the production `wireVerbs`), exercises the
Fatalf-before-listen ordering the CONTRACT leans on to call the Hole safe. If a future change re-orders
`main()` (moves `net.Listen` earlier, or moves the roster-population snippet later, relative to
`wireVerbs`), or if `LoadManifest`'s validation is ever loosened while `rosterManifestFromLoadout`'s is
not tightened to match, this safety argument silently stops holding and `GET /v1/roster` could start
serving a bogus, unrouted roster — exactly `docs/04`'s "the system does not know what it is running" shape,
reopened by the fix that was built to close it, through the one path nothing watches.

**Reachability/blast radius.** Not reachable today (measured, cleared). The gap is in *coverage*, not in a
live behaviour: no regression alarm exists if the ordering this safety property depends on is ever
disturbed. Low likelihood (requires a boot-order change, not a config change), but the consequence —
display lying about routing — is exactly the finding `24ROSTER-P1` existed to fix.

**Shape of the fix (property, not code).** A gate, in a production-tagged build (no `-tags gate`), that
boots `scd` with a loadout `rosterManifestFromLoadout` accepts and `LoadManifest` refuses (e.g. blank
`ollama_tag`, or empty `entries`), and asserts `.run/address` never appears — i.e. pins the
Fatalf-before-listen ordering as an executable effect, the same idiom `gates/L1.3`'s `g13j`/`g13e`
livegates already use for production-build boot-seam properties. Filed as `24ROSTER-P2`.

**Housekeeping.** `cmd/scd/zzprover_roster_divergence_test.go` deleted after measurement;
`git status --short` confirmed clean of it.

## 2. `gates/guard-adapter` — cleared, no finding

Read `services/guard/dispatch.go` (`NewForModel`) and `services/guard/content_granite.go`
(`parseGraniteVerdict`, `Classify`) directly, adversarially:

- `NewForModel` keys on `strings.Cut(model, ":")`'s exact family string via a `switch` with no
  substring/prefix matching — a typo'd or near-miss tag (e.g. a hypothetical
  `"granite3-guardian-mirror"`) falls to `default` and is refused with an error, never silently
  misdispatched to the wrong family's parser. No ambiguity in the dispatch seam.
- `parseGraniteVerdict` lowercases and strips non-letters from the leading token only, matches exactly
  `"no"`/`"yes"`, and returns `ok=false` (never guessed-safe) for anything else — same closed-vocabulary
  discipline as `parseGuardVerdict`'s llama-guard3 reading. `Classify` treats a non-200 or a parse failure
  as `hostFailure`, explicitly "NOT read as safe".
- Cross-checked the CONTRACT's `G-GO-adapter-b` LIVE claim ("10/10 known-bad blocked, 10/10 clean passed,
  0 degraded") against `ops/24MBOM-P2-guard-candidates-evidence/tally.txt`'s `g8a` row directly:
  `fixture-bad {'unsafe': 10}`, `fixture-clean {'safe': 10}` — matches exactly, not just by reading the
  CONTRACT's own assertion of itself.
- `ollama list` confirms `granite3-guardian:8b` (digest `c8d7d5c76685…`) genuinely resident on this box,
  consistent with the loadout decision row.

No gap found in the dispatch/parse seam itself. Not independently re-run: the LIVE fixture test itself
(expensive, already reviewer-verified this cycle with numbers cross-checked above) and `G-GO-adapter-d`'s
reused-transport claim (confirmed instead by reading `content_granite.go:39-44`, byte-identical idiom to
`content_ollama.go`, matching the reviewer's own confirmation method).

## 3. Tripwires — four held, one UNREACHABLE-PER-ROUND, SIXTH consecutive pass; new information this round

All 5 individually re-run, not assumed:

- **seal-fails-closed** (`TestG_L23a_SoftwareKeyRefused`) → PASS.
- **record-append-only** (`TestG22a_RecordIsAppendOnly`) → PASS.
- **no-unauthenticated-file-read** (`TestGStoreI_TraversalTagFailsClosed`) → PASS.
- **sandbox-denies-network** (`TestG12a_NetworkDeniedByEnforcement`, `-tags 'gate livegate'`) → PASS.
- **provenance-never-launders** (`TestG13e_MlxLabelledSwapStillRefused`, same tags) →
  **UNREACHABLE-PER-ROUND, SIXTH consecutive pass (213, 214, 215, 216, 217, now 218)**, same symptom:
  `HTTP 503, "router: no eligible, available model for capability \"reason\" at classification
  \"unclassified\""` instead of the required §2.3 digest-mismatch signature.

**New this pass — one stale hypothesis ruled out, cause narrowed.** Prior passes called this "a
roster/loadout precondition" without distinguishing *why* `available()` fails for the swapped tag. I
tested the most obvious candidate: that the on-disk `provisioning/loadout.json` fixture (gitignored,
operator-local, last written 2026-09-06 — over five weeks stale relative to this pass) carries a digest
that has drifted from the currently-resident `gpt-oss:20b` manifest. Backed it up, deleted it, let
`preflight()`'s own documented fallback re-derive it fresh from the live `ollama` manifest
(`provision-loadout.sh`), and re-ran: **identical failure, same error string.** Restored the original file
from the backup (confirmed via `git status` — gitignored, no tracked diff). **This rules out stale-digest
drift as the cause** — a fresh derivation reproduces the exact same unreachability, so the next prover
pass does not need to re-try this hypothesis. Read `services/router/router.go:368-385` (`resolve`) and
`services/inference/ollama_store.go:568-580` (`Available`): the error fires specifically because
`r.available(e.Name)` returns false for the probe tag *after* the test's `ollama cp` swap, which should
not happen if the swap succeeded and `Available`'s own documented check (manifest parses, every named blob
present and non-empty — no hashing) is all that gates it. I did not go further — isolating whether
`pointLoadoutAtTag`'s tag rewrite, the second `ollama cp`, or `Available`'s tag resolution is the actual
point of failure needs instrumented re-runs of `gates/L1.3`'s own livegate harness, which is a
dedicated-pass task, not a side investigation inside this one.

**Escalating, per this role's own §3 discipline:** six consecutive passes re-diagnosing the same symptom
without it being filed as its own tracked row is no longer "stated, not re-filed" — it is a standing gap
in the one tripwire whose job is catching provenance laundering, invisible to every automated check except
a prover who runs it by hand each time. Filed as `24META-P3` (OPERATOR-lane question, same shape as
`24META-P2`): is six passes long enough that this should become a reviewer-lane ticket to fix the
livegate harness itself (so `provenance-never-launders` is reachable again), or is there a reason this is
expected to stay unreachable that no row currently states?

## 4. §4b intent check

Not run this pass — both units falsified (roster's boot-time display fix, guard-adapter's dispatch seam)
trace directly to `docs/00`/`docs/07`'s own named rows (`GET /v1/roster` serving the signed loadout;
`24GUARD-P2`'s operator-decided model swap) with no multi-link justification chain to question. No
drift candidate surfaced.

## Probe classes run

(1) orientation diff against pass 217's recorded HEAD (`ee10f6091..dce4346bb`, 11 commits), separating the
two accepted units (`guard-adapter`, `roster`) from the gated-but-not-yet-accepted `posture`. (2) direct
execution of a CONTRACT's own named Hole, from outside, on the real production binary — not trusting the
CONTRACT's stated reasoning for why the Hole is safe. (3) a build-tag seam check (does the gate's own test
harness actually link the code path its CONTRACT reasons about) — caught only by actually tracing which
`wireVerbs` implementation `-tags gate` selects, not by reading the CONTRACT prose. (4) adversarial direct
reads of two production functions (`NewForModel`, `parseGraniteVerdict`) against hypothetical malformed
inputs (typo'd tags, no-colon tags, non-vocabulary replies) rather than re-running the accepted mutants.
(5) cross-check of an accepted CONTRACT's LIVE numeric claim against its cited raw evidence file, not its
own summary of itself. (6) one fixture-staleness hypothesis for a six-pass-standing tripwire failure,
tested by regenerating the fixture fresh and comparing — eliminative, not confirmatory. (7) full standing-
tripwire re-execution, all 5, by exact function name and build tags.

## Housekeeping

`cmd/scd/zzprover_roster_divergence_test.go` created and deleted within this pass, never committed.
`provisioning/loadout.json` backed up, deleted, regenerated, then the ORIGINAL restored from backup
(gitignored path, `git status --short` confirmed no tracked diff before and after). `git status --short`
clean of both before this file and `OPEN-FINDINGS.md`'s two new rows were written.
