# superConductor — the one entrypoint (docs/05-REPO.md §2).
# `just run | gates | mutants | test | lint | build`

default:
    @just --list

# Bring the appliance up and USE it. Writes .run/address + .run/pids (docs/05-REPO.md §4).
run:
    bash scripts/run.sh

# Stop everything `just run` started; remove .run/. Leaves no processes.
run-stop:
    bash scripts/run-stop.sh

# Build the appliance's own read-only documentation store (docs/00 §6, TASKS.md "Self-knowledge
# corpus" arc, step 1) via the SAME ingest seam provisioning uses. OUT defaults to a scratch
# location for local iteration; the Xcode build phase overrides it to land beside scd.app.
build-self-knowledge OUT="/tmp/self-knowledge.db":
    bash scripts/build-self-knowledge.sh "{{OUT}}"

# THE EXAM. Reads gates/ and NOTHING else — the builder's own tests do not decide done
# (docs/03-METHOD.md §2). Do not widen this target.
#
# `-count=1` because THE EXAM MAY NOT BE CACHED, and without it it was (REVIEW-24SEAL-P2.md §5). `go test`
# invalidates its cache on files the TEST BINARY ITSELF opens; work done in a subprocess is invisible to it.
# So any gate whose referent is an artefact outside its own package's dependency graph — a built binary, a
# file read through a helper process — is cacheable-STALE, and the reviewer measured `just gates` printing
# `ok superconductor/gates/L2.3 (cached)` with the §3-voiding downgrade mutant APPLIED to the product.
# RE-MEASURED here before the flag was added, on the product rather than on a mutant: append one line to
# cmd/scd/provision.go and this exact invocation still says `(cached)`; with `-count=1` it re-runs (4.08s).
# This is the same fix the COMPUTE finding landed in scripts/mutants.sh — it went into the runner and not
# into the target the loop actually reads every round. Not a widening: the target is unchanged.
#
# `-p 1` because the exam is not thread-safe with itself, and that is a fact about what the gates DO, not
# a flake to retry around. `G0.3c` invokes the mutant runner, which temp-commits; several gate packages
# `git clone` HEAD; `gates/wire` and `gates/D0` bind and boot. Running them concurrently produced
# `mutants: .git/index.lock exists — another git process, or a stale lock. Refusing to run.` and a RED
# `gates/D0` that was clean scoped and clean on the next full run (MEASURED 2026-07-29, the reviewer on
# `gates/D0` and the builder on `gates/wire`, two different packages, same cause). The runner refused
# loudly rather than misreading the lock as a failing mutant — which is why this was diagnosable at all —
# but a target whose verdict depends on scheduling cannot be the thing a round is judged by. It costs
# wall-clock and buys a verdict that means the same thing twice.
gates:
    go test -tags gate -count=1 -p 1 ./gates/...

# The mutant coverage check (docs/03-METHOD.md §3): a gate with no recorded red mutant is not done.
#
# TREE-WIDE since 2026-07-23. It previously verified `gates/D0` ONLY, so every other unit's mutant pass
# rested on pasted terminal output: the mechanism docs/03 §3 makes load-bearing for *done* was mechanically
# enforced for one unit out of thirty-three. Audit findings 21-F2 / 23-F3 (AUDIT-FINDINGS-2026-07-21.md,
# AUDIT-FINDINGS-2026-07-23.md), both HIGH, both unresolved for two days because the reopen channel was
# inert (AUDIT-FINDINGS-2026-07-23-META.md).
#
# Walks every directory holding gate files at ANY depth — L0/l0*, L3/l3*, L4/l4*, SPINE/s* are nested, and
# a top-level-only loop would silently re-create a narrower version of the same hole.
#
# AND IT NOW APPLIES EVERY MUTATION (2026-07-30, OPEN-FINDINGS 24STAGE-P5 / builder hole H-p4-5, authorised
# in REVIEW-24STAGE-P4-24SWEEP-P3-accept.md §5). This target used to count FILES, and a rotted mutant — one
# whose mutation no longer finds the product line it copies — is a file. So a fix that legitimately changes
# a line silently decertified every gate whose mutant was anchored to it, and this target reported COVERED.
# MEASURED TWICE: three rotted mutants in the reviewer's round with the tally 36 before and after, and six
# in the builder's next one with it 39 before and after, item for item.
#
# --verify-coverage is now downstream of an APPLY-ONLY sweep: every recorded mutation is applied, checked
# that it still lands, and restored — no gate is run, so it costs seconds per unit (68 s tree-wide) against
# --apply-all's tens of minutes, and it needs no hardware. Coverage then consults the SAME cached result,
# because an index and an execution that can drift apart is the 24TRIP-P6 defect and the authorisation
# named exactly that as its one requirement. `sh scripts/mutants.sh --verify-applies gates/<unit>` runs the
# sweep alone.
#
# A ROT IS A FAILURE HERE, not a warning: a gate certified by a mutant that no longer applies is a gate
# certified by nothing, which is the state docs/03 §3 says is not done. The repair is to re-author the
# mutant against the source as it now stands — the reviewer's file, at acceptance.
# AND A REFUSAL IS NOT A FINDING (2026-07-30, builder, the caller half of H-p10-3). `--verify-coverage` now
# exits 2 when it CANNOT judge a directory — the argument names no directory, or names one holding no gate
# files, or one whose gate list could not be scanned to the end. Collapsing that into `fail=1` would print
# "a gate has no recorded mutant" about a unit nobody examined, which is the same class of lie as the one
# the refusal exists to stop: this target's summary would be a confident diagnosis of a check that did not
# run. The two are counted and reported separately, and a refusal is still a hard stop.
mutants:
    #!/usr/bin/env bash
    set -uo pipefail
    # RUN FOREGROUND, TO COMPLETION. This temp-commits and resets each mutant in sequence; backgrounding it
    # (& / nohup / fire-and-forget) or killing it mid-run strands temp-mutant commits that bury honest work
    # and halt the loop on the residue guard (24EXAM-P1/P5). Let it finish and print its verdict.
    fail=0
    refused=0
    for d in $(find gates -name 'g*_*.go' -not -path '*/mutants/*' -exec dirname {} \; | sort -u); do
      bash scripts/mutants.sh --verify-coverage "$d"
      case "$?" in
        0) ;;
        2) refused=$((refused + 1)) ;;
        *) fail=1 ;;
      esac
    done
    if [ "$refused" -ne 0 ]; then
      echo ""
      echo "mutants: could not JUDGE $refused directory/-ies at all (see the REFUSING lines above)."
      echo "That is not a coverage verdict in either direction — nothing was certified and nothing was cleared."
    fi
    if [ "$fail" -ne 0 ]; then
      echo ""
      echo "mutants: a gate has no recorded mutant, or its recorded mutant no longer APPLIES. A gate with"
      echo "no recorded RED mutant is not done, and a mutant that cannot land certifies nothing."
    fi
    if [ "$fail" -ne 0 ] || [ "$refused" -ne 0 ]; then
      exit 1
    fi

# THE CITATION CENSUS, on demand (OPEN-FINDINGS 24TRIP-P20; gates/citation-routing/CONTRACT.md §3). Answers
# one question over the whole tree: is every cited finding id either routed to a ledger row or DECLARED
# PROSPECTIVE at the site that cites it. `tripwire` runs the same census FIRST and aborts on it; this recipe
# is how the party who wrote the citation can ask before committing, which is the whole point of the census
# living in `scripts/` rather than in `gates/` — the builder cannot reach G0.9's exemption map at all.
#
# `SC_CITATIONS_ROOT` overrides the root. It exists so the census can be driven over a constructed tree whose
# answer is KNOWN, and so the seam below is observable by EXECUTION rather than by grepping this file for an
# invocation — a regex over source text that checked constructors existed and not that they were registered
# is a recorded failure in this project.
citations:
    #!/usr/bin/env bash
    set -uo pipefail
    if [ -n "${SC_CITATIONS_ROOT:-}" ]; then
      sh scripts/citations.sh --check --root "${SC_CITATIONS_ROOT}"
    else
      sh scripts/citations.sh --check
    fi

# THE TRIPWIRES (PROMPT-PROVE.md §3; OPEN-FINDINGS 24TRIP-P1, REVIEWER lane). The properties whose SILENT
# regression is unrecoverable in the field — re-checked EVERY round, unconditionally, independent of what was
# accepted. NOT new gates: a STANDING SUBSET of existing, already-certified effect-gates, run every pass.
#
# This is a `-run` selection over frozen gates — it touches no gate file, so no gate is re-shaped by it. The
# deterministic subset EXECUTES here and reds if any tripwire regresses (each has a certified-RED mutant:
# gstorei-revert-traversal-guard, g22a-add-delete-method, g22g-drop-triggers, g12g-launder-measured — that is
# the target's teeth,
# proven, not asserted). `-count=1` because a tripwire trusts nothing cached.
#
# The LIVE / unbuilt tripwires CANNOT run without hardware (real sandbox, real weights) or do not exist yet
# (L2.3 seal is an unbuilt LIVE/SE unit) — so this target does NOT silently claim them. It prints them as
# `unreachable-per-round` with the on-box command, so a tripwire no automated round can see is VISIBLE, not
# hidden (the docs/06 never-fired-vs-working distinction; PROMPT-PROVE §3 "unreachable-by-prover").
tripwire:
    #!/usr/bin/env bash
    set -uo pipefail
    # THE CITATION CENSUS RUNS FIRST, AND ABORTS (OPEN-FINDINGS 24TRIP-P20, gates/citation-routing §3).
    #
    # FIRST is the requirement, not a preference. The consumer of the census is THIS verdict, and a census
    # whose failure is reported at the bottom of a 200-line transcript is a disposition at the bottom of the
    # file, which this tree has measured nobody reads (a UNIT RETIRED row sat unread at the foot of a
    # 159-line contract while five false warrants were written from its header). So nothing else prints
    # until the tree's citations resolve.
    #
    # What it costs when it reds: exactly what 24TRIP-P20 is about. A builder naming a successor finding —
    # good practice, and the loop refusing to defer a known ceiling silently — used to red G0.9 with two
    # remedies it could not reach, THREE COMMITS landed on that red, and a later row of the same number
    # greened it BY COINCIDENCE onto the wrong subject. The third remedy now exists and is reachable:
    # declare the citation at its own site, in the form frozen in gates/citation-routing/CONTRACT.md §2.
    #
    # `SC_CITATIONS_ROOT` overrides the root so this seam can be OBSERVED by execution (G-CIT-h drives it
    # over a tree it planted and requires this abort). Unset, the census reads the repository.
    if [ -n "${SC_CITATIONS_ROOT:-}" ]; then
      sh scripts/citations.sh --check --root "${SC_CITATIONS_ROOT}"
    else
      sh scripts/citations.sh --check
    fi
    cit=$?
    if [ "$cit" -ne 0 ]; then
      echo ""
      echo "TRIPWIRE FAILED: the citation census (scripts/citations.sh) exited ${cit} over the lines above,"
      echo "and the verdict cannot certify a round whose findings are not routed. This is not a unit"
      echo "acceptance — an id cited as though tracked, with no row and no declaration, is in NO LANE:"
      echo "no reviewer picks it up, no builder is blocked by it, the operator never adjudicates it."
      echo ""
      echo "  UNROUTED  — file the row, or fix the typo, or DECLARE it prospective at the citation site:"
      echo "                  PROSPECTIVE: <the id> — <what the finding is, 24+ bytes and 4+ words>"
      echo "              on the citation's own line or the line immediately above it."
      echo "  COLLIDES  — a declared id now HAS a row. LOOK: re-point the citation at the row that is"
      echo "              actually its subject, or drop the number and describe the successor in prose."
      echo "  MALFORMED — the marker is there and the form is not (gates/citation-routing/CONTRACT.md §2)."
      # NO GREEN-WORD BY HAND ANYWHERE ABOVE THE PARKED HEADING — not even inside a negation. G0.7 forbids
      # a hand-printed line in this recipe's EXECUTED block from carrying `green`, `EXECUTED`, `PASSED` or
      # `--- PASS`, because a green claim not made by the observer is a forged observation. It judges the
      # TOKEN, so the sentence below said "is not green" and red G0.7 for four commits — and because G0.7
      # is not in this target's own observed subset, `just tripwire` stayed GREEN over its own red the
      # whole time (REVIEW-r134 §0). The rule is real and the line is help text: say it another way.
      # A comment is skipped by the scanner, which is why this one may print the word the line may not.
      echo "  CANNOT ANSWER (exit 2) — the census could not observe; a summary it cannot make is not a pass."
      echo ""
      echo "Re-run it alone with \`just citations\`. STOP."
      exit 1
    fi
    det=0
    # EVERY executed index line below is printed BY the observation that produced it — one call to
    # scripts/tripwire-observe.sh, which runs the selection, counts the tests that actually RAN, and
    # reds unless the count equals the number declared on the line (OPEN-FINDINGS 24TRIP-P6).
    #
    # Before this, the target judged each line by `go test`'s exit code, and `go test -run` matching
    # NO test exits 0. MEASURED by the prover: one build-tag character on gates/L2.2/g22g_raw_dml_test.go
    # removed the append-only EFFECT tripwire from ALL FOUR mechanisms — `just gates` ok, `just tripwire`
    # exit 0 GREEN with the index line still printing, `just mutants` covered, and `--apply-all` then
    # DEFERRING the mutant forever as a livegate one. The index and the execution were two lists that
    # could drift; they are now one list, and an index entry with no observation is unwriteable.
    #
    # A bracketed [name] in a line is the mutant that proves the line has teeth. Where no runnable
    # mutant exists the text says NO RUNNABLE MUTANT and names the finding — an honesty marking, not a
    # decoration: G0.8 reds if a named mutant does not resolve to a runnable <name>.sh + <name>.gate
    # pair AND reds if a line carries the marking while the mutant does in fact exist, so the marking
    # cannot go stale in either direction (OPEN-FINDINGS 24MUT-P3, 24MUT-P4).
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    echo "== TRIPWIRES — deterministic, executed this round (PROMPT-PROVE §3) =="
    echo ""
    obs --label "no-unauthenticated-file-read" --want 1 \
        --run 'TestGStoreI_TraversalTagFailsClosed' --pkg ./gates/STORE/ \
        --teeth 'gstorei-revert-traversal-guard'
    obs --label "record-append-only (surface)" --want 1 \
        --run 'TestG22a_RecordIsAppendOnly' --pkg ./gates/L2.2/ \
        --teeth 'g22a-add-delete-method'
    obs --label "record-append-only (EFFECT)" --want 1 \
        --run 'TestG22g_RecordRefusesRawDML' --pkg ./gates/L2.2/ \
        --teeth 'g22g-drop-triggers'
    # Five tests, declared as five: this family is the one selection where a prefix pattern could lose a
    # member and still look like it ran.
    obs --label "record-tamper-EVIDENT (DDL)" --want 5 \
        --run 'TestG_L22h_' --pkg ./gates/L2.2/ \
        --teeth 'g-l22h-verify-noop: PROSE ONLY, NO RUNNABLE MUTANT — 24MUT-P3'
    # online-reopen route to the append-only record (OPEN-FINDINGS 24TRIP-P3 + builder HOLE #1). A corpus
    # reopen (Q2) is a live DELETION route to the §3 append-only record (24PROV-P2). Two observers:
    #  - G-REOPEN-g (UNSEALED, HOST-INDEPENDENT): plain knowledge.Open, no hdiutil — runs and reds on EVERY
    #    host, so the record-carry has teeth even on non-macOS CI.
    #  - G-REOPEN-e (SEALED, anchor-authenticated): richer, but needs macOS hdiutil for its RAM-scratch
    #    store; on a host WITHOUT hdiutil it SKIPS, and a skip must NOT read as green (docs/06
    #    never-fired-vs-working) — hence --skip unreachable, which prints a different word from green.
    obs --label "record-survives-reopen unsealed(§3)" --want 1 \
        --run 'TestGReopenG_UnsealedReopenCarriesRecord' --pkg ./gates/provision-reopen/ \
        --teeth 'g-reopen-g-unsealed-drops-carry'
    obs --label "record-survives-reopen sealed(§3)" --want 1 --skip unreachable \
        --run 'TestGReopenE_RecordSurvivesCorpusReopen' --pkg ./gates/provision-reopen/ \
        --teeth 'g-reopen-e-carryrecord-noop'
    obs --label "provenance-never-launders" --want 1 \
        --run 'TestG12g_SandboxProvenanceIsComputedOnly' --pkg ./gates/L1.2/ \
        --teeth 'g12g-launder-measured'
    # sandbox READ containment (OPEN-FINDINGS 24SBOX-P2, and the fix property is that row's own words).
    # G1.2j was authored 2026-07-29 to close 24SBOX-P1 (HIGH) and then appeared NOWHERE in the repository
    # outside its own file — not here, not in docs/, not in gates/D0's index; `just mutants` saw it only to
    # report MISSING. Nothing EXECUTED it, so no round learned whether the property held. THE ASYMMETRY IS
    # THE FINDING: 24SWEEP-P1's gate reds `just gates` every round and cannot be ignored; 24SBOX-P1's gate
    # red nothing, ever — two HIGH rows of the same age, one visible per round and one invisible, decided
    # by a build tag.
    #
    # `--tags 'gate livegate'`: the whole L1.2 live family carries //go:build livegate, so `just gates`
    # (-tags gate) cannot build it. That is BY DESIGN for the family and is not the defect — the defect was
    # that no OTHER target named it either. This line is where it gets named.
    #
    # `--skip unreachable` is DECLARED, not inferred (the rule declaredIndex states): the gate needs real
    # sandbox-exec, /usr/bin/python3 and hdiutil for its mounted-mission-scratch arm, so on a host without
    # them a SKIP must print a different word from green. On this box it EXECUTES: measured 2026-07-30,
    # 2.12s, honestly RED and non-vacuous — the two ALLOWED arms (corpusDir, scratchDir) came back READ OK
    # in the same run while the sibling, the operator's HOME and a MOUNTED MISSION SCRATCH's work.db-wal
    # all reached Result.Stdout, which is emitted as the operator-facing `computed` answer.
    #
    # 24SBOX-P1 IS NOW FIXED (built at 922930b5) and this line is GREEN — measured 2026-07-30, 2.11s, with
    # the mounted-mission arm live. THE TEETH ARE NO LONGER DEFERRED, and that is OPEN-FINDINGS 24TRIP-P12
    # (LOW, evidence defect, prover pass 43): this line printed `green` in the same breath as a marking
    # asserting that the finding was unfixed and the gate gate-first RED, both of which had become false.
    # G0.8 checks the marking's EXISTENCE claim and cannot check its stated REASON — so the repair is not a
    # better sentence, it is the mutant the marking promised. Two of them, one per half, both certified RED
    # by `--apply-live` (REVIEW-24STAGE-P7-accept.md §4): g12j-blanket-read is 24SBOX-P1 as it shipped, and
    # g12j-scope-reads-to-nothing is the cheapest-green fix that contains the runner by making it useless.
    obs --label "sandbox-read-contained" --want 1 --skip unreachable \
        --tags 'gate livegate' \
        --run 'TestG12j_ReadContainedByEnforcement' --pkg ./gates/L1.2/ \
        --teeth 'g12j-blanket-read'
    obs --label "injection-tag-at-ingest" --want 1 \
        --run 'TestG24i_InjectionTagged' --pkg ./gates/L2.4/ \
        --teeth 'NO RUNNABLE MUTANT — 24MUT-P3 (the name this line used to carry resolved to no file of any kind, not even a note; a name pointing at nothing is docs/04 #3, so it is deleted rather than marked)'
    # the green-lie detector ITSELF (OPEN-FINDINGS 24TRIP-P2). The antipattern package's whole-package
    # verdict is permanently FAIL from the A03 governance-precedes-consumer ledger (dead-wire seal symbols),
    # so `go test ./gates/antipattern/` cannot distinguish A04-green from A04-red — a fake control regressed
    # SILENTLY for 9 commits behind that red. These two lines select exactly the LIVE antipatterns (every
    # one but A03), so a fake control / constant predicate / declared-but-not-real flag / core-Python
    # regression reds the per-round tripwire independent of the A03-red package.
    obs --label "no-fake-controls (A04)" --want 1 \
        --run 'TestA04_NoFakeControls' --pkg ./gates/antipattern/ \
        --teeth 'a04-fake-control-in-script'
    obs --label "antipattern-live-set (A01/A02/A05)" --want 3 \
        --run 'TestA01_NoDeclaredButNotRealFlag|TestA02_NoConstantPredicate|TestA05_PythonZoning' \
        --pkg ./gates/antipattern/ \
        --teeth 'a01/a02/a05: NO RUNNABLE MUTANT — teeth proven by hand, REVIEW-24TRIP-P2'
    # A05's `ops/<x>-evidence/` EXEMPTION and its PREMISE (DECISIONS-LOG D-3, delegated 2026-09-19). The
    # exemption is only justified while no product or build path names an ops/ path, so that premise is
    # observed per round, not asserted in a comment: exact-segment shape, scanner both-halves, and the
    # product-tree scan itself. Pure `go test`, no host capability — NOT conditional, NOT `--skip`.
    obs --label "a05-ops-evidence-exemption-premise (D-3)" --want 3 \
        --run 'TestA05_EvidenceExemptionIsExactSegment|TestA05_OpsLiteralScannersSeeCodeNotComments|TestA05_ProductTreeNamesNoOpsPath' \
        --pkg ./gates/antipattern/ \
        --teeth 'a05premise-go-ops-literal-in-product'
    # A05's OLD top-level skips (`.git` `.venv` `ingestion` `sandbox` `eval`) as EXACT segments — REVIEW r153
    # hole 1, closed r154. They were HasPrefix, so `evaluator/` `ingestion-old/` `sandboxes/` `.github/` were
    # forgiven Python; the boundary table is per-round so a loosening back to a prefix match reds here, not
    # only in `just gates`. Pure `go test`, NOT conditional, NOT `--skip`.
    obs --label "a05-top-level-skips-exact (r154)" --want 1 \
        --run 'TestA05_TopLevelSkipsAreExactSegments' \
        --pkg ./gates/antipattern/ \
        --teeth 'a05-python-in-loose-skip-evaluator'
    # The MODEL-LINEAGE CENSUS's reach (OPEN-FINDINGS 24LINEAGE-P2, REVIEW r155/r156, delegated 2026-09-19).
    # `scripts/lineage.sh --check` runs post-commit and enforces docs/00 §3's full-lineage rule; this line
    # observes that the census still REACHES what its own header claims — every published spelling of a
    # family, exact-shape exemptions, every binding type walked or disclosed, CANNOT ANSWER over an unread
    # directory or a dead registry, the evidence zone counted. Without it a re-loosened census (a name-keyed
    # prune, a discarded `find` status, an emptied family list) stays green here and reds only at
    # `--apply-all`. It drives the REAL script against fixtures under t.TempDir(); no host capability, NOT
    # conditional, NOT `--skip`. `TestGLin_` selects all 19 top-level tests (~27s) as of r166
    # (24CONF-P7 added the 15th, `TestGLin_a2_BareOllamaTagsAreCaught`; 24LINEAGE-P3 the 16th,
    # `TestGLin_a3_SiblingOllamaTagsAreCaught`; 24LINEAGE-P4 the 17th and 18th,
    # `TestGLin_a5_UnenumeratedSiblingTagsAreCaught` and `TestGLin_a4_RingCompoundsStayClean` — a4
    # rejoined compilation via D-9's bind once `ALLOW_SHORT` was widened to green it, r162; 24LINEAGE-P5
    # item 5 the 19th, `TestGLin_i_Attestation` — D-10's attestation-manifest mechanism, r166).
    obs --label "lineage-census-reach (24LINEAGE-P2)" --want 19 \
        --run 'TestGLin_' \
        --pkg ./gates/lineage-census/ \
        --teeth 'a-original-deny'
    # the FROZEN-LEDGER DELTA DETECTOR itself (OPEN-FINDINGS 24TRIP-P16, r117). A03's OTHER test —
    # TestA03Ledger_TheStandingSetIsFrozen — is the 24SPILL-P21 meta-tripwire: it reds when a tracked export
    # silently loses its only production caller (the seal wiring, the injection guard). It was observed by
    # NOTHING per round — `just gates` camouflages the delta behind the permanently-FAIL package baseline, and
    # `just tripwire` selected "every one but A03" (the two lines above), which dropped it. So a caller-removal
    # delta rode 33 commits RED while every routine run stayed GREEN. A dedicated `-run` line escapes the
    # baseline-FAIL package the same way A04/A01/A02/A05 do above, so its exit code tracks the ledger's own
    # verdict. NOT `--skip unreachable` and NOT conditional: it is a pure `go test`, needs no host capability,
    # and must red every round (G0.12 forbids both escape hatches). Declared in g10's declaredIndex.
    obs --label "frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire)" --want 1 \
        --run 'TestA03Ledger_TheStandingSetIsFrozen' --pkg ./gates/antipattern/ \
        --teeth 'a03ledger-a-new-zero-caller-export'
    # the FINDING-ROUTING INTEGRITY gate itself (OPEN-FINDINGS 24TRIP-P17, r118). G0.9
    # (TestG09_CitedFindingIdsHaveLedgerRows) reds when a finding id is cited anywhere in the tree with no row
    # in OPEN-FINDINGS.md — it discharges 24LEDGER-P1 (HIGH), the watcher that no finding goes unrouted. But
    # the watcher was itself unobserved per round: it lives in gates/D0, and the whole package is avoided every
    # round because TestG03c drives the mutant runner and temp-commits. So G0.9 rode RED-and-invisible since
    # REVIEW-r101/r105 — the 24TRIP-P16 camouflage class ONE META-GATE OVER. A scoped `-run` selection runs only
    # the routing scanner (tree-clean, MEASURED this pass), escaping the tree-mutating sibling exactly as the
    # A0x lines escape the antipattern package's baseline FAIL. Declared in g10's declaredIndex.
    obs --label "finding-routing-integrity (24LEDGER-P1 meta-gate)" --want 1 \
        --run 'TestG09_CitedFindingIdsHaveLedgerRows' --pkg ./gates/D0/ \
        --teeth 'g09-cite-a-finding-with-no-row'
    # the D0 META-GATE LAYER itself — the watchers watch each other (OPEN-FINDINGS 24TRIP-P17 residual, r119).
    # G0.9's de-camouflage (line above, r118) closed the ONE instance and left the LAYER: G0.10 (index
    # membership), G0.11 (index referent) and G0.12 (frozen-ledger carrier) are the meta-gates that guard the
    # tripwire index against silent deletion, retag and repoint — and they live in gates/D0, so they were
    # observed by NOTHING per round for the identical reason G0.9 was (the full gates/D0 package is avoided
    # because TestG03c drives the mutant runner and temp-commits). A person deleting a tripwire's obs line AND
    # its declaredIndex entry together (the symmetric retirement r118 recorded as an OPEN HOLE) reds G0.10 —
    # but only if G0.10 RUNS, and nothing ran it. These three scoped `-run` selections run each meta-gate alone
    # (TestG10/G11/G12, no TestG03c), verified tree-clean and green this pass, so the index-integrity layer is
    # now a per-round tripwire like everything it protects. That terminates the camouflage treadmill rather
    # than moving it up a level (why no G0.13 carrier was built — REVIEW-r118): G0.10, run per round, enforces
    # that EVERY declared line is present in the recipe INCLUDING these three observation lines themselves, so
    # removing any of them is caught by the run that still happens; the only silent removal left is a symmetric
    # edit to g10's declaredIndex, which is a FROZEN-gate edit under PROMPT-REVIEW §4 + gates/D0/CONTRACT.md's
    # change log. `sec3: 0` for all three (index integrity is machinery, not one of the five §3 properties, but
    # "not §3" is not "deletable in silence"). Each declared in g10's declaredIndex. NOT conditional, NOT
    # `--skip`: pure `go test`s needing no host capability.
    obs --label "meta-gate-membership (D0 index-integrity layer, 24TRIP-P17 residual)" --want 1 \
        --run 'TestG10_EverySection3TripwireHasALine' --pkg ./gates/D0/ \
        --teeth 'g10-delete-a-tripwire-line'
    obs --label "meta-gate-referent (D0 index-integrity layer, 24TRIP-P17 residual)" --want 1 \
        --run 'TestG11_EveryTripwireDeclaresWhatItObserves' --pkg ./gates/D0/ \
        --teeth 'g11-repoint-a-tripwire-run'
    obs --label "meta-gate-carrier (D0 index-integrity layer, 24TRIP-P17 residual)" --want 1 \
        --run 'TestG12_FrozenLedgerDeltaDetectorIsCarried' --pkg ./gates/D0/ \
        --teeth 'g12-delete-the-frozen-ledger-observation'
    # worth-a-look Tier-2 list (OPEN-FINDINGS 24MUT-P2). DETERMINISTIC (boots scd, no model): pull-only and
    # empty->[] are §3-class (docs/01 §2.4 — a PULLED list with NO push/interrupt channel; an empty record
    # serves [] not a fabricated/null entry). These were PARKED below under "unreachable-per-round (LIVE)"
    # while printing -tags gate commands — a deterministic gate mislabelled LIVE, unobserved every round.
    obs --label "worthalook-pull-only" --want 1 \
        --run 'TestGWALd_PullOnly' --pkg ./gates/worthalook/ \
        --teeth 'wal-accepts-post'
    obs --label "worthalook-empty-not-null" --want 1 \
        --run 'TestGWALb_EmptyRecordIsEmptyList' --pkg ./gates/worthalook/ \
        --teeth 'wal-nil-not-empty'
    # content-guard tripwires (OPEN-FINDINGS 24TRIP-P5) — the SAME defect as the worthalook block above,
    # in the same list, one correction later: four DETERMINISTIC gates parked under "unreachable-per-round
    # (LIVE hardware / unbuilt)" while printing -tags gate commands. The Ollama-dependent members of these
    # families are the SEPARATE TestGGOb_LiveUnsafeBlocksAtMax / TestGGOd_LiveOpAccessLiftsBlock in
    # g_guard_output_live_test.go (//go:build gate && livegate), which is why the shared TestGGOb prefix
    # reads as live at a glance and is not. All four are docs/00 §3 substance: the block at max screening,
    # the operational-access lift, the fail-degraded-and-VISIBLE path when the guard dies, and the
    # wire-level withhold. A silent regression here widens the op-access boundary, which is the one thing
    # that bullet forbids. G0.6 is what stops it recurring a third time.
    obs --label "guard-output-blocks-max" --want 1 \
        --run 'TestGGOb_MaxScreeningBlocksUnsafe' --pkg ./gates/guard-output/ \
        --teeth 'g-go-b-max-doesnt-block'
    obs --label "guard-output-opaccess-lifts" --want 1 \
        --run 'TestGGOd_OperationalModeLiftsBlock' --pkg ./gates/guard-output/ \
        --teeth 'g-go-d-opaccess-still-blocks'
    obs --label "guard-output-degrades-visible" --want 1 \
        --run 'TestGGOf_GuardOfflineDegradesVisibly' --pkg ./gates/guard-output/ \
        --teeth 'g-go-f-silent-brick'
    obs --label "guard-wire-withholds-block" --want 1 \
        --run 'TestGGOWireB_UnsafeOperatorFacingWithheld' --pkg ./gates/guard-output/ \
        --teeth 'g-go-wire-b-no-withhold'
    # deterministic seal tripwires (no signing needed): zeroize canary + orphan-scratch sweep
    obs --label "zeroize-crypto-shred (canary)" --want 1 \
        --run 'TestG_L23e_ZeroizeCanaryScan' --pkg ./gates/L2.3/ \
        --teeth 'NO RUNNABLE MUTANT — 24MUT-P3'
    obs --label "seal-orphan-scratch-swept" --want 1 \
        --run 'TestG_L23g_OrphanScratchSwept' --pkg ./gates/L2.3/ \
        --teeth 'NO RUNNABLE MUTANT — 24MUT-P3'
    # seal-fails-closed — TRIPWIRE #1, over the EPHEMERAL twins. It no longer carries docs/00 §3 #1: the
    # linker prunes those four symbols from the product, so this line was certifying §3 over code the
    # appliance does not contain (24SEAL-P2, re-declared 24SEAL-P4). §3 #1 now sits on the two shipping-
    # family observations below. The line KEEPS its place — it observes a real mechanism, and "not §3" is
    # not "deletable in silence" — and it keeps the history that follows, which is about reachability, not
    # about which family it runs (OPEN-FINDINGS 24TRIP-P4).
    # This was classified unreachable-per-round for want of ONE ingredient: the test binary has
    # to be codesigned before the Secure Enclave will issue a key. It is not hardware-bound at all — it
    # costs ~0.06s on a box with a codesigning identity, and the classification was self-fulfilling because
    # the gates t.Skip when SE is absent, so nothing ever tried and nobody discovered the capability was
    # there. So: build the test binary, sign it on the fly, run it — and count it, through the same
    # observer as everything else. `go test -c` COMPILES; it observes nothing, and only the signed binary
    # run below is an observation.
    #
    # The three states are kept DISTINGUISHABLE, which is the whole point (docs/06 never-fired vs working,
    # 24MUT-P1): green only when the tests actually EXECUTED; a SKIP (signed but no SE — Intel, a VM) is
    # UNREACHABLE and says so; no identity at all is UNREACHABLE and says so. A skip is never coverage.
    #
    # Teeth: gates/L2.3/mutants/g-l23a-software-key-accepted.sh (certified RED by --apply; it needs no SE,
    # because refusing a software key does not). G-L23c/d hand-certified against the SIGNED binary with a
    # degrade-to-open mutation — see REVIEW-Q4-runsh-banner-accept.md §4; G-L23b is the family's
    # anti-vacuity half (without it, a+c+d pass by refusing everything) and has no mutant of its own.
    sign_id="${SC_SIGN_IDENTITY:-$(security find-identity -v -p codesigning 2>/dev/null | sed -n 's/.*"\(.*\)".*/\1/p' | head -1)}"
    if [ -z "${sign_id}" ]; then
      echo "  seal-fails-closed EPHEMERAL twins  -> L2.3/TestG_L23{a,b,c,d}  UNREACHABLE-PER-ROUND (no codesigning identity on this host; certify on the box)"
    else
      seal_dir="$(mktemp -d)"; seal_bin="${seal_dir}/l23seal.test"
      if go test -tags gate -c -o "${seal_bin}" ./gates/L2.3/ >/dev/null 2>&1 && \
         codesign --force --sign "${sign_id}" "${seal_bin}" >/dev/null 2>&1; then
        seal_log="${seal_dir}/out"
        obs --label "seal-fails-closed EPHEMERAL twins (NOT the shipped family)" --want 4 --skip unreachable \
            --run 'TestG_L23[abcd]_' --bin "${seal_bin}" --out "${seal_log}" \
            --teeth 'g-l23a-software-key-accepted' --note "signed as '${sign_id}'"
        # The observer's --out is the JSON event stream (OPEN-FINDINGS 24TRIP-P9 moved the count off the
        # transcript), so this reads a skip EVENT rather than a `--- SKIP` line. Same question, asked of
        # the channel that now carries the answer.
        if grep -q '"Action":"skip"' "${seal_log}" 2>/dev/null; then
          # MEASURED 2026-07-28, mid-pass, on this box: the family ran 4/4 signed, then began SKIPping with
          # the SAME binary — because the console session had LOCKED. The SEP refuses to issue a key while
          # the screen is locked, so an unmanned round that fires against a locked box sees no seal
          # tripwire. Naming the reason is the difference between "this box cannot" and "this box could
          # not just now": the first is a capability statement, the second is a schedule problem, and an
          # operator who cannot tell them apart will read a permanently-unreachable tripwire as normal.
          # NOT `ioreg | grep -q`: grep -q exits on the first hit, ioreg takes SIGPIPE, and under the
          # `set -o pipefail` this recipe runs with, the pipeline reports 141 — so the lock is never
          # detected and the message silently degrades to the generic one. Measured, not reasoned about.
          locked="$(ioreg -n Root -d1 -a 2>/dev/null | grep -c 'CGSSessionScreenIsLocked')"
          if [ "${locked:-0}" -gt 0 ]; then
            echo "                                        the screen is LOCKED — the SEP will not issue a key; unlock and re-run. NOT a pass."
          else
            echo "                                        signed, but SE unavailable on this host — certify on the box."
          fi
        fi
      else
        echo "  seal-fails-closed EPHEMERAL twins  -> L2.3/TestG_L23{a,b,c,d}  UNREACHABLE-PER-ROUND (test binary would not build or codesign refused the identity)"
      fi
      rm -rf "${seal_dir}"
    fi
    # THE SHIPPING FAMILY IS NOW OBSERVED BY EXECUTION, AND THE DECLARATION THAT SAID IT COULD NOT BE IS
    # GONE (OPEN-FINDINGS 24SEAL-P4). What stood here was this sentence, printed unconditionally, every
    # round, in the round's own voice with the word *measured* attached:
    #
    #   "Wrap/unwrap fail-closed for this family needs the SIGNED BUNDLE and cannot be observed on any
    #    host in the loop"
    #
    # It is false. Both refusals run on this unbundled host in 0.01s and 0.00s, with no signing identity,
    # no Secure Enclave, no keychain and no network — the prover measured it, and the two lines below now
    # execute it every round. The declaration collapsed the POSITIVE path (genuinely bundle-bound) together
    # with the two SAFETY CONTROLS (not bundle-bound at all) and the collapse fell on the safety side. It
    # was written by the remediation for the finding it discharged, and G-L23k printed PASS over it because
    # the token UNREACHABLE was accepted as discharge without ever being measured. It now is: a symbol
    # declared unreachable while a deterministic gate calls it is a FALSE declaration and reds.
    #
    # These two lines are DELIBERATELY unconditional and carry no `--skip`: needing neither identity nor
    # Enclave nor keychain is precisely the fact the old declaration denied, and a `--skip unreachable`
    # here would let it back in through the flag.
    obs --label "seal-persistent-custody-decision (§3 #1): LoadOrCreatePersistentKey, DeletePersistentKey" --want 1 \
        --run 'TestG_L23j_' --pkg ./gates/L2.3/ \
        --teeth 'g-l23j-se-custody-falls-back-to-pbkdf2'
    obs --label "seal-persistent-fails-closed (§3 #1): SealDEKPersistent, UnsealDEKPersistent" --want 3 \
        --run 'TestG_L23m_' --pkg ./gates/L2.3/ \
        --teeth 'g-l23m-persistent-wrap-accepts-software-key'
    # OPEN-FINDINGS 24SEAL-P5. The two lines above observe this family's REFUSALS — wrap given a non-SE
    # key, unwrap given a blob that does not authenticate. Neither touches the LOADER, and the loader is
    # where 24SEAL-P5 lived: it enforced SE-residency on the branch that MINTS a key and not on the branch
    # that REOPENS one, which is the branch every restart of a provisioned mission takes. G-L23n plants a
    # software P-256 key under the product's own tag and access group and asks the SHIPPING loader for it,
    # so this is the reopen branch executed with the state the defect needs — the state no gate had ever
    # constructed, which is why four mechanisms walked past it. Unconditional and no `--skip`, like its two
    # neighbours: it needs no signing identity, no Enclave, no entitlement and no network, and it runs in
    # 0.07s. No `--teeth` yet — the mutant for this gate is owed at acceptance (REVIEW-24SEAL-P5 §6).
    #
    # The `--run` selector sits on the SAME PHYSICAL LINE as the `obs` call and not on the continuation
    # where the two lines above put theirs. G-L23n's fix-property-(3) check reads the recipe with
    # os.ReadFile and does NOT join `\` continuations, so it requires `obs ` and `TestG_L23n_` in one line;
    # gates/D0's G0.10 scanner does join them, so this form satisfies both. (The remediation text printed
    # by the gate itself prescribes the wrapped form, which that same gate then rejects — reported.)
    obs --label "seal-persistent-loader-fails-closed (§3 #1): LoadOrCreatePersistentKey REOPEN branch" --want 2 --run 'TestG_L23n_' \
        --pkg ./gates/L2.3/
    # OPEN-FINDINGS 24SEAL-P6 (REVIEW-r228, declaredIndex) — `services/seal/profile.go`'s
    # ParseProfileExpiry/ClassifyProfileExpiry (39343bc05, 2026-08-16, the silent-brick observability
    # warning) link into the shipping scd binary and G-L23k requires every linked seal symbol to be named
    # on a tripwire line — this pair was not, for 39 days. Both are called deterministically by
    # TestGSEPROF_ExpiryParseAndClassify: no signing identity, no Enclave, no keychain, no network.
    # Unconditional, no `--skip`. `sec3: 0` — observability, not one of the five §3 crypto-shred/fail-
    # closed properties.
    obs --label "seal-profile-expiry-observability (silent-brick warning): ParseProfileExpiry, ClassifyProfileExpiry" --want 1 \
        --run 'TestGSEPROF_ExpiryParseAndClassify' --pkg ./gates/se-custody-default/
    # ProvisioningProfileExpiry (same file) locates the embedded profile relative to the RUNNING binary
    # (cmd/scd/main.go:781) — no deterministic gate under gates/ calls it today (checked: zero
    # `seal.ProvisioningProfileExpiry` references in any gates/**/*_test.go), and it is only meaningful
    # once a real embedded.provisionprofile sits next to the running binary, i.e. the signed bundle.
    # UNREACHABLE-PER-ROUND is the honest label — narrowly, this one function, not the pair above, which
    # the two lines just proved are reached every round.
    echo "  seal-profile-expiry (embedded-profile lookup) -> services/seal.ProvisioningProfileExpiry  UNREACHABLE-PER-ROUND (needs a real embedded.provisionprofile next to the running binary — the signed bundle)"
    # OPEN-FINDINGS 24SEAL-P6 (REVIEW-r228, declaredIndex) — TestG_L23k_RoundObservesTheShippedSealFamily
    # is the meta-gate that catches exactly the gap the two lines above close, and it was itself observed
    # by NOTHING per round: it lives under gates/L2.3, only exercised by `just gates` ("slow — skip unless
    # validating"), never by `just tripwire` ("always run") — the identical shape 24TRIP-P16/P17 already
    # fixed for G0.9/G0.10/G0.11/G0.12 (a meta-gate that guards other gates must itself be a per-round
    # tripwire). Scoped by `-run` alone: building cmd/scd and reading its symbol table needs no signing
    # identity, no Secure Enclave, no keychain, no network. Unconditional, no `--skip`. `sec3: 0` — ledger
    # integrity is the machinery that keeps the §3 tripwires honest, not one of the five §3 properties.
    obs --label "seal-family-ledger-integrity (24SEAL-P2/P4/P6 meta-gate)" --want 1 \
        --run 'TestG_L23k_RoundObservesTheShippedSealFamily' --pkg ./gates/L2.3/ \
        --teeth 'g-l23k-sweeping-unreachable-restored'
    # OPEN-FINDINGS 24ZERO-P2, declaredIndex #21 — DECLARED BY THE REVIEWER FIRST, written here second.
    # That order is the mechanism: G0.10 refuses an `obs` line nobody declared (`smuggled-in`), so a
    # builder cannot give its own fix a place to be observed, and G0.10 stays RED until this line exists.
    #
    # WHAT IT CARRIES. `keyShred` returned nil unconditionally and `/v1/operator/zeroize` answered
    # `{"zeroized":true}` on the strength of it — the ONE irreversible act reporting success it never
    # checked. The prover planted a `panic()` as that closure's first statement and the whole suite's
    # verdict set came back BYTE-IDENTICAL across 38 gate dirs: nothing executed it. The gate that claims
    # to (`gates/operator-runtime`) boots scd WITHOUT `-se-custody`, where the closure is nil, and went
    # green with the panic still planted. This line observes the one link of
    # `keyShred ∘ shredEffect ∘ Shell.Zeroize ∘ handler` that an unbundled host can reach: an AUTHORISED
    # zeroize whose shred FAILS must not come back as a shred. Unconditional and no `--skip` — it needs
    # no Enclave, no keychain, no bundle and no network, and it runs in hundredths of a second.
    obs --label "zeroize-reports-only-what-it-observed (§3 #1): Shell.Zeroize ∘ shred" --want 1 \
        --run 'TestGOpE_' --pkg ./gates/operator/ \
        --teeth 'gop-e-shred-error-swallowed'
    # OPEN-FINDINGS 24ZERO-P2, declaredIndex #22 — the OBSERVATION half of the line directly above, and the
    # same order for the same reason: the reviewer declared it first (REVIEW-24ZERO-P2-24PROV-P5-accept §6),
    # this line is written second. Last round this builder was BLOCKED here and handed the round back rather
    # than write the line with no declaration (G0.10 `smuggled-in`) or call `seal.PersistentKeyPresent`
    # UNREACHABLE when it had just MEASURED it answering in 0.01s on this unbundled host. The declaration
    # exists now, so the block is discharged.
    #
    # WHAT IT CARRIES. The line above observes that a FAILED shred is not reported as a shred. This one
    # observes the thing that DECIDES whether a shred failed. `core/cryptoshred` returns nil iff every half
    # was destroyed AND THEN OBSERVED GONE, and the Secure-Enclave half's observation is this one query — so
    # a `PersistentKeyPresent` hard-wired to `false` leaves every gate in gates/zeroize-shred green over a
    # composition whose observation observes nothing, and /v1/operator/zeroize answers 200
    # {"zeroized":true} over a key still in the keychain. That was MEASURED at acceptance: with
    # `g-l23p-present-key-reads-absent` applied, `gates/zeroize-shred` reports `ok` across all eight gates
    # and all nine certified mutants. 24ZERO-P2 verbatim, one layer below its own fix.
    #
    # `--want 2`, unconditional, no `--skip`: G-L23p plants a permanent software P-256 key under the
    # product's own tag, access group and key type and walks absent → present → absent with the shipping
    # query and an independent replay of the product's find agreeing at every step. It needs no signing
    # identity, no Enclave, no entitlement and no network, and it runs in 0.05s. The genuinely bundle-bound
    # part — a real SE-RESIDENT key's present→absent transition — stays inside the existing narrow
    # UNREACHABLE-PER-ROUND line and this declaration does not widen it.
    #
    # The `--run` selector sits on the SAME PHYSICAL LINE as the `obs` call, as the G-L23n line above does.
    obs --label "zeroize-observes-the-key-is-GONE (§3 #1): PersistentKeyPresent" --want 2 --run 'TestG_L23p_' \
        --pkg ./gates/L2.3/ \
        --teeth 'g-l23p-present-key-reads-absent'
    # OPEN-FINDINGS 24ZERO-P3, declaredIndex #23 — DECLARED BY THE REVIEWER FIRST (REVIEW-24ZERO-P3-accept
    # §5, and owed at acceptance by gates/zeroize-plaintext/CONTRACT.md §4), written here second. Same order
    # and the same reason as the two lines above: G0.10 refuses an `obs` line nobody declared
    # (`smuggled-in`), so a builder cannot give its own fix a place to be observed.
    #
    # WHAT IT CARRIES. The two lines above observe the mission's KEY halves. This one observes the half that
    # IS the mission: the decrypted working DB on the RAM scratch. Measured by the prover (pass 35):
    # `SealedDB.Scrub()` returned over a real /Volumes/sc-*/work.db of 61440 bytes with the mission canary
    # still in it, and /v1/operator/zeroize answered 200 {"zeroized":true} on the strength of it. In PBKDF2
    # mode the two key halves do not exist at all, so this half is the box's ENTIRE reach and the shred's
    # whole verdict rests on it.
    #
    # `--want 6` is MEASURED, not copied: `scripts/tripwire-observe.sh --want 6 --run 'TestGPT[abcdef]_'`
    # printed `green (6/6 EXECUTED this round)` at abe57c2 before this line was written. G-PT-d has three
    # SUBTESTS and they do not count — the observer's arithmetic is over top-level tests, so a `want` of 9
    # would have been a red on the first run.
    #
    # WHY a…f AND NOT a…i, stated here because the line's silence about G-PT-g/h/i is deliberate. Those
    # three need a mountable RAM scratch and SKIP where the host has none, so declaring them would force
    # `--skip unreachable` onto this line — the escape token 24SEAL-P4 was about, which turns a RED into an
    # exit-0 the day any member of the selection starts skipping. G-PT-a…f are pure filesystem: no hdiutil,
    # no Enclave, no keychain, no network, ~0.3s, and they carry the finding on their own (the destruction
    # reports a survivor and names every path of it; an ordinary shred takes the sidecars; the observation
    # tells present, sidecar-only, cannot-tell and genuinely-empty apart). Unconditional, no `--skip`: the
    # hardware half stays OUT of the round's claims rather than being smuggled in behind a flag.
    #
    # The `--run` selector sits on the SAME PHYSICAL LINE as the `obs` call — G0.9 keys on the row's first
    # column, as the two lines above do.
    obs --label "zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1): ShredCorpusFile, WorkingPlaintextGone" --want 6 --run 'TestGPT[abcdef]_' \
        --pkg ./gates/zeroize-plaintext/ \
        --teeth 'g-pt-a-a-survivor-is-reported-as-a-shred'
    # WHICH SEAL FAMILY TRIPWIRE #1 OBSERVED, AND WHICH ONE THE PRODUCT SHIPS (OPEN-FINDINGS 24SEAL-P2).
    #
    # `go tool nm` on the built cmd/scd is the oracle, not anyone's reading of the source: Go's linker prunes
    # what main cannot reach, so a `T` symbol in the binary is a function the appliance genuinely carries.
    # NewSEKey / NewSoftwareKey / SealDEK / UnsealDEK are NOT in it — the EPHEMERAL family is dead-code-
    # eliminated — and TestG_L23{a,b,c,d}, tripwire #1, is exactly what exercises them. That line therefore
    # says nothing about the shipping seal path, which is why it no longer claims §3 #1; the two `obs` lines
    # directly above carry §3 #1 now, over the family the linker keeps.
    #
    # What remains genuinely unobservable is declared NARROWLY below — never the family wholesale — and it
    # is printed HERE, adjacent to the lines it qualifies, rather than in the parked list a hundred lines
    # down: an operator who reads the seal lines and stops has already been misled, and a correction they
    # never reach is not one. It is hand-printed, so it may only say UNREACHABLE, never green (G0.7), and it
    # carries no `go test` recovery command because no gate observes the positive path — printing one would
    # invent a recovery procedure that does not exist, which is worse than the silence it fills.
    echo "  seal-persistent POSITIVE round-trip -> services/seal, the SUCCESS direction only  UNREACHABLE-PER-ROUND"
    echo "                                        A DEK wrapped to a REAL SE-resident persistent key and unwrapped back to the same bytes, plus the"
    echo "                                        post-create residency check on LoadOrCreatePersistentKey's MINT branch ALONE. NARROWED AGAIN"
    echo "                                        (24SEAL-P5): the loader has TWO branches and the previous wording said 'inside the persistent key"
    echo "                                        LOADER', which parked both. Its REOPEN branch — taken on every restart of a provisioned mission —"
    echo "                                        is observed by the third line above in EVERY round, on this host, and is not parked by this line."
    echo "                                        Naming the function where only one of its branches is unobservable is how 24SEAL-P5 came to exist"
    echo "                                        underneath 24SEAL-P4's own correction. NARROW BY CONSTRUCTION (24SEAL-P4): the"
    echo "                                        three lines above observe this same family's REFUSALS every round, on this host, in hundredths of a"
    echo "                                        second. Minting the key is what needs the signed bundle — measured, unsigned and plain-signed both"
    echo "                                        give OSStatus -25308, and a keychain access group without a provisioning profile is AMFI SIGKILL 137"
    echo "                                        before main. Revival condition: gates/L2.3/CONTRACT.md (24SIGN-P1 / 24BUNDLE-P1)."
    echo ""
    echo "  If tripwire #1 says UNREACHABLE, certify it by hand — this is NOT a parked tripwire, it"
    echo "  is the recovery procedure for the executed one:"
    echo "     go test -tags gate -c -o /tmp/l23.test ./gates/L2.3/ \\"
    echo "     && codesign --force --sign \"\$SC_SIGN_IDENTITY\" /tmp/l23.test \\"
    echo "     && /tmp/l23.test -test.run 'TestG_L23[abcd]_' -test.v"
    echo ""
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt), NOT proven by this target =="
    echo "  sandbox-denies-network        -> L1.2/TestG12a_NetworkDeniedByEnforcement  (LIVE) "
    echo "        go test -tags 'gate livegate' -count=1 -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/"
    echo "  provenance-never-launders(tier)-> L1.3/TestG13e_MlxLabelledSwapStillRefused (LIVE)"
    echo "        go test -tags 'gate livegate' -count=1 -run TestG13e ./gates/L1.3/"
    # The `NO RUNNABLE MUTANT — 24MUT-P4` marking came OFF this line on 2026-07-29: the mutant is now
    # runnable (gates/operator-runtime/mutants/g-oprt-a-noop-shred.sh). It had been a `.md` whose payload
    # named `keyShred`, a symbol 24ZERO-P3 deleted — the builder found it and could not fix it, because it
    # is in gates/ (REPORT-24ZERO-P3 H-pt-5/H-pt-6). G0.8 reds on a stale marking as loudly as on a missing
    # mutant, and it is the one that caught this: "a stale marking is a lie that outlived its defect".
    echo "  zeroize-RUNTIME-trigger       -> operator-runtime/TestGOprtA_ZeroizeRuntimeTrigger (LIVE — hdiutil seal) [g-oprt-a-noop-shred]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGOprtA ./gates/operator-runtime/"
    # The `NO RUNNABLE MUTANT — 24MUT-P4` marking came OFF these three lines at r67 (2026-08-09), the same
    # way and for the same reason it came off zeroize-RUNTIME-trigger on 2026-07-29: gates/provision's four
    # "mutants" were .md prose ending "Certified RED 2026-07-27" that no runner had ever executed, and they
    # are now four runnable .sh/.gate pairs anchored on cmd/scd/provision_{ingest,refresh_dark}.go
    # (`--verify-applies gates/provision`: "all 4 recorded mutant(s) still apply"). THE TEETH ARE REAL AND
    # THEIR RED IS STILL DEFERRED — these are livegate lines, so `--apply-all` reports the mutations applied
    # and the verdicts NOT certified. That is what this block has always meant by an unreachable-per-round
    # tripwire; it is not a claim that the hardware day will pass.
    echo "  provision-ingest-wiring       -> provision/TestGProvA_IngestWiring (LIVE — resident embedder) [g-prov-a-the-ingestion-program-is-never-spawned, g-prov-a-the-refusal-is-not-surfaced]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGProvA ./gates/provision/"
    echo "  provision-refresh-atomicity   -> provision/TestGProvB_RefreshAtomic (LIVE) [g-prov-b-the-live-loadout-is-written-before-it-is-validated]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGProvB ./gates/provision/"
    echo "  provision-dark-acknowledges     -> provision/TestGProvC_DarkAcknowledgesTransition (LIVE) [g-prov-c-dark-invents-a-provisioning-lockout]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGProvC ./gates/provision/"
    echo "  opaccess-engage-trigger       -> operator-runtime/TestGOPRTb_ValidGrantEngagesOpAccess (LIVE) [g-oprt-b-engage-noop: NO RUNNABLE MUTANT — 24MUT-P4]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGOPRTb ./gates/operator-runtime/"
    echo "  opaccess-cross-gate-refused   -> operator-runtime/TestGOPRTb2_CrossGateReplayRefused (LIVE) [g-oprt-b-engage-skips-gatematch: NO RUNNABLE MUTANT — 24MUT-P4]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGOPRTb2 ./gates/operator-runtime/"
    echo ""
    # COUNT CORRECTED 2026-07-29, and the referent with it. This sentence said "the seven bracketed names
    # above", which counted g-oprt-a-noop-shred — a name that is still bracketed above and is no longer one
    # of these, because the reviewer made its mutant runnable this round and took the marking off line 401.
    # So the marking was updated and the sentence that COUNTS the markings was not: the same staleness one
    # line down, and nothing gates this sentence (G0.8 reads the markings, not the prose about them). It now
    # counts the MARKING rather than the bracket, so the next de-marking cannot leave it false in silence.
    # COUNT CORRECTED AGAIN at r67 (2026-08-09), six -> two, for the same reason and by the same route: the
    # reviewer made gates/provision's four teeth runnable and took the marking off three lines above, so the
    # sentence that COUNTS the markings had to move with them. It has now been stale-then-corrected twice,
    # which is the argument for gating it rather than commenting it — G0.8 reads the markings and nothing
    # reads this prose about them. Recorded in REVIEW-r67 §6 as owed, not taken.
    # MEASURED at this commit, by resolving every `--teeth` name in this file against `gates/*/mutants/*.sh`:
    # exactly two have no runnable file — g-oprt-b-engage-noop and g-oprt-b-engage-skips-gatematch, both in
    # gates/operator-runtime — and every other named tooth, the four g-prov-* and g-oprt-a-noop-shred
    # included, resolves.
    echo "  The two names above marked NO RUNNABLE MUTANT are the tripwire teeth of this LIVE block that do"
    echo "  not exist as runnable mutants — their unit holds .md notes and nothing --apply-live can run"
    echo "  (24MUT-P4). The marking is what stops the hardware day discovering that at the moment it needs"
    echo "  them. (One more sits in the deterministic block above, marked PROSE ONLY: g-l22h-verify-noop,"
    echo "  24MUT-P3.)"
    echo ""
    # 24TRIP-P18 (prover 149) — THE VERDICT CARRIES MEMBERSHIP. G0.10 (the membership meta-gate) catches any
    # tripwire whose obs line was deleted while its declaredIndex entry remained — but a set-membership
    # checker cannot assert its OWN presence in the set that runs it, and G0.10 ran per round only via its
    # own `meta-gate-membership` obs line. Deleting that one line silently retired the membership check for
    # EVERY tripwire (measured: `just tripwire` stayed exit 0 GREEN). So the verdict RUNS G0.10 here, as the
    # act inseparable from emitting GREEN: a recipe missing any declared observation — the membership line
    # included — reds this run and the round `exit 1`s before the GREEN echo below. This terminates the
    # 24TRIP-P7/P16/P17 camouflage treadmill at a fixed point (verdict-carries-membership) instead of moving
    # it up a level with a per-round G0.13 carrier that would itself need observing (the tower r118/r119
    # refused). The run is indirected through scripts/tripwire-membership.sh because G0.6's parkedCommands
    # would red a bare `go test` in the verdict; scoped `-run TestG10` is tree-clean (no TestG03c). The only
    # silent removal left is a hostile edit to THIS block AND gates/D0/g13, a frozen-harness edit under
    # gates/D0/CONTRACT.md + PROMPT-REVIEW §4. Gated by G0.13 (gates/D0/g13_verdict_carries_membership_test.go).
    bash scripts/tripwire-membership.sh >/dev/null 2>&1 || { echo "TRIPWIRE FAILED: the membership meta-gate G0.10 red — a declared tripwire has no observation this round (24TRIP-P18). The verdict cannot certify a round it did not fully observe. STOP."; exit 1; }
    if [ "$det" -ne 0 ]; then
      echo "TRIPWIRE FAILED: a load-bearing property regressed, or a line the index claims was observed was"
      echo "NOT observed. This is not a unit acceptance — it is unrecoverable-in-field. STOP."
      exit 1
    fi
    echo "TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count."
    echo "LIVE/unbuilt tripwires must be proven on the box (see 24TRIP-P1)."

# The builder's own tests. These do NOT decide done.
test:
    go test ./...

lint:
    golangci-lint run

build:
    go build ./...
