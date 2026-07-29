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

# THE EXAM. Reads gates/ and NOTHING else — the builder's own tests do not decide done
# (docs/03-METHOD.md §2). Do not widen this target.
gates:
    go test -tags gate ./gates/...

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
mutants:
    #!/usr/bin/env bash
    set -uo pipefail
    fail=0
    for d in $(find gates -name 'g*_*.go' -not -path '*/mutants/*' -exec dirname {} \; | sort -u); do
      bash scripts/mutants.sh --verify-coverage "$d" || fail=1
    done
    if [ "$fail" -ne 0 ]; then
      echo ""
      echo "mutants: at least one gate has no recorded mutant. A gate with no recorded RED mutant is not done."
      exit 1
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
    echo "== TRIPWIRES — deterministic, executed this round (PROMPT-PROVE §3) =="
    # A bracketed [name] in the index below is the mutant that proves the line has teeth. Four of them are
    # marked PROSE ONLY: a `.md` note in mutants/ asserting "Certified RED <date>", which `--apply-all`
    # cannot run. MEASURED 2026-07-29 while wiring 24TRIP-P5 — gates/guard-output had five of them and
    # `--verify-coverage` passed the unit, because every gate file there derives the id "g" and every
    # mutant filename starts with "g". Those five are re-authored and RED (10/10). The four marked below
    # are NOT, and the marking is there so the index does not claim a mechanism it does not have — the
    # same honesty this whole target exists for. Recorded for the next round as 24MUT-P3.
    go test -tags gate -count=1 \
      -run 'TestGStoreI_TraversalTagFailsClosed|TestG22a_RecordIsAppendOnly|TestG22g_RecordRefusesRawDML|TestG_L22h_|TestG12g_SandboxProvenanceIsComputedOnly|TestG24i_InjectionTagged' \
      ./gates/STORE/ ./gates/L2.2/ ./gates/L1.2/ ./gates/L2.4/
    det=$?
    # deterministic seal tripwires (no signing needed): zeroize canary + orphan-scratch sweep
    go test -tags gate -count=1 -run 'TestG_L23e_ZeroizeCanaryScan|TestG_L23g_OrphanScratchSwept' ./gates/L2.3/
    det2=$?
    [ "$det2" -ne 0 ] && det=$det2
    # the green-lie detector ITSELF (OPEN-FINDINGS 24TRIP-P2). The antipattern package's whole-package
    # verdict is permanently FAIL from the A03 governance-precedes-consumer ledger (dead-wire seal symbols),
    # so `go test ./gates/antipattern/` cannot distinguish A04-green from A04-red — a fake control regressed
    # SILENTLY for 9 commits behind that red. This -run selects exactly the LIVE antipatterns (every one but
    # A03), so a fake control / constant predicate / declared-but-not-real flag / core-Python regression reds
    # the per-round tripwire independent of the A03-red package. Teeth: gates/antipattern/mutants/ (A04 fake
    # control reintroduced -> this line reds; certified via scripts/mutants.sh --apply).
    go test -tags gate -count=1 -run 'TestA01_NoDeclaredButNotRealFlag|TestA02_NoConstantPredicate|TestA04_NoFakeControls|TestA05_PythonZoning' ./gates/antipattern/
    det3=$?
    [ "$det3" -ne 0 ] && det=$det3
    # online-reopen route to the append-only record (OPEN-FINDINGS 24TRIP-P3 + builder HOLE #1). A corpus
    # reopen (Q2) is a live DELETION route to the §3 append-only record (24PROV-P2). Two observers:
    #  - G-REOPEN-g (UNSEALED, HOST-INDEPENDENT): plain knowledge.Open, no hdiutil — runs and reds on EVERY
    #    host, so the record-carry has teeth even on non-macOS CI. Teeth: g-reopen-g-unsealed-drops-carry
    #    (the unsealed carry) AND g-reopen-e-carryrecord-noop (the SHARED carryRecord) both red this line.
    #  - G-REOPEN-e (SEALED, anchor-authenticated): richer, but needs macOS hdiutil for its RAM-scratch
    #    store; on a host WITHOUT hdiutil it SKIPS, and a skip must NOT read as green (docs/06
    #    never-fired-vs-working) — so run it -v and classify a SKIP as unreachable-per-round.
    go test -tags gate -count=1 -run 'TestGReopenG_UnsealedReopenCarriesRecord' ./gates/provision-reopen/
    detg=$?
    [ "$detg" -ne 0 ] && det=$detg
    reopen_out="$(go test -tags gate -count=1 -v -run 'TestGReopenE_RecordSurvivesCorpusReopen' ./gates/provision-reopen/ 2>&1)"
    reopen_rc=$?
    if printf '%s\n' "$reopen_out" | grep -q -- '--- SKIP: TestGReopenE'; then
      reopen_state="UNREACHABLE-PER-ROUND (no hdiutil; certify on the box)"
    elif [ "$reopen_rc" -ne 0 ]; then
      det=$reopen_rc
      reopen_state="RED"
    else
      reopen_state="green (observed this round)"
    fi
    # worth-a-look Tier-2 list (OPEN-FINDINGS 24MUT-P2). DETERMINISTIC (boots scd, no model): pull-only and
    # empty->[] are §3-class (docs/01 §2.4 — a PULLED list with NO push/interrupt channel; an empty record
    # serves [] not a fabricated/null entry). These were PARKED below under "unreachable-per-round (LIVE)"
    # while printing -tags gate commands — a deterministic gate mislabelled LIVE, unobserved every round. They
    # run HERE. Teeth: gates/worthalook/mutants/{wal-accepts-post,wal-nil-not-empty}.sh (certified RED via
    # --apply-all, replacing the prose .md notes 24MUT-P2 found never-run).
    go test -tags gate -count=1 -run 'TestGWALb_EmptyRecordIsEmptyList|TestGWALd_PullOnly' ./gates/worthalook/
    detw=$?
    [ "$detw" -ne 0 ] && det=$detw
    # content-guard tripwires (OPEN-FINDINGS 24TRIP-P5) — the SAME defect as the worthalook block above,
    # in the same list, one correction later: four DETERMINISTIC gates parked under "unreachable-per-round
    # (LIVE hardware / unbuilt)" while printing -tags gate commands. MEASURED under -tags gate alone:
    # rc=0 ran=1 skip=0 for all four, 2.75s total. The Ollama-dependent members of these families are the
    # SEPARATE TestGGOb_LiveUnsafeBlocksAtMax / TestGGOd_LiveOpAccessLiftsBlock in
    # g_guard_output_live_test.go (//go:build gate && livegate), which is why the shared TestGGOb prefix
    # reads as live at a glance and is not.
    #
    # All four are docs/00 §3 substance: the block at max screening, the operational-access lift, the
    # fail-degraded-and-VISIBLE path when the guard dies, and the wire-level withhold. A silent regression
    # here widens the op-access boundary, which is the one thing that bullet forbids.
    #
    # Teeth (all certified RED via scripts/mutants.sh --apply-all gates/guard-output):
    #   g-go-b-max-doesnt-block · g-go-d-opaccess-still-blocks · g-go-f-silent-brick · g-go-wire-b-no-withhold
    # G0.6 is what stops this recurring a third time: it reds if any entry parked under the unreachable
    # heading is actually runnable in this round.
    go test -tags gate -count=1 \
      -run 'TestGGOb_MaxScreeningBlocksUnsafe|TestGGOd_OperationalModeLiftsBlock|TestGGOf_GuardOfflineDegradesVisibly|TestGGOWireB_UnsafeOperatorFacingWithheld' \
      ./gates/guard-output/
    detgo=$?
    [ "$detgo" -ne 0 ] && det=$detgo
    # seal-fails-closed — TRIPWIRE #1, and docs/00 §3 makes the seal the whole product (OPEN-FINDINGS
    # 24TRIP-P4). This was classified unreachable-per-round for want of ONE ingredient: the test binary has
    # to be codesigned before the Secure Enclave will issue a key. It is not hardware-bound at all — it
    # costs ~0.06s on a box with a codesigning identity, and the classification was self-fulfilling because
    # the gates t.Skip when SE is absent, so nothing ever tried and nobody discovered the capability was
    # there. So: build the test binary, sign it on the fly, run it.
    #
    # The three states are kept DISTINGUISHABLE, which is the whole point (docs/06 never-fired vs working,
    # 24MUT-P1): green only when the tests actually EXECUTED; a SKIP (signed but no SE — Intel, a VM) is
    # UNREACHABLE and says so; no identity at all is UNREACHABLE and says so. A skip is never coverage.
    #
    # Teeth: gates/L2.3/mutants/g-l23a-software-key-accepted.sh (certified RED by --apply; it needs no SE,
    # because refusing a software key does not). G-L23c/d hand-certified against the SIGNED binary with a
    # degrade-to-open mutation — see REVIEW-Q4-runsh-banner-accept.md §4; G-L23b is the family's
    # anti-vacuity half (without it, a+c+d pass by refusing everything) and has no mutant of its own.
    seal_state="UNREACHABLE-PER-ROUND (no codesigning identity on this host; certify on the box)"
    sign_id="${SC_SIGN_IDENTITY:-$(security find-identity -v -p codesigning 2>/dev/null | sed -n 's/.*"\(.*\)".*/\1/p' | head -1)}"
    if [ -n "${sign_id}" ]; then
      seal_bin="$(mktemp -d)/l23seal.test"
      if go test -tags gate -c -o "${seal_bin}" ./gates/L2.3/ >/dev/null 2>&1 && \
         codesign --force --sign "${sign_id}" "${seal_bin}" >/dev/null 2>&1; then
        seal_out="$("${seal_bin}" -test.run 'TestG_L23[abcd]_' -test.count=1 -test.v 2>&1)"
        seal_rc=$?
        seal_ran="$(printf '%s\n' "${seal_out}" | grep -c -- '--- PASS')"
        if [ "$seal_rc" -ne 0 ]; then
          det=$seal_rc
          seal_state="RED"
          printf '%s\n' "${seal_out}" | tail -20
        elif printf '%s\n' "${seal_out}" | grep -q -- '--- SKIP'; then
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
            seal_state="UNREACHABLE-THIS-ROUND (signed, but the screen is LOCKED — the SEP will not issue a key; unlock and re-run. NOT a pass)"
          else
            seal_state="UNREACHABLE-PER-ROUND (signed, but SE unavailable — a SKIP is NOT a pass)"
          fi
        elif [ "$seal_ran" -lt 4 ]; then
          det=1
          seal_state="RED (only ${seal_ran}/4 of the family executed — a gate that did not run is not green)"
        else
          seal_state="green (4/4 EXECUTED this round, signed as '${sign_id}')"
        fi
      else
        seal_state="UNREACHABLE-PER-ROUND (test binary would not build or codesign refused the identity)"
      fi
      rm -rf "$(dirname "${seal_bin}")"
    fi
    echo ""
    echo "  no-unauthenticated-file-read  -> STORE/TestGStoreI_TraversalTagFailsClosed   [gstorei-revert-traversal-guard]"
    echo "  record-append-only (surface)  -> L2.2/TestG22a_RecordIsAppendOnly            [g22a-add-delete-method]"
    echo "  record-append-only (EFFECT)   -> L2.2/TestG22g_RecordRefusesRawDML           [g22g-drop-triggers]"
    echo "  record-tamper-EVIDENT (DDL)   -> L2.2/TestG_L22h_         [g-l22h-verify-noop: PROSE ONLY, no runnable mutant — 24MUT-P3]"
    echo "  record-survives-reopen unsealed(§3)-> provision-reopen/TestGReopenG_UnsealedReopenCarriesRecord [g-reopen-g-unsealed-drops-carry]"
    echo "  record-survives-reopen sealed  (§3)-> provision-reopen/TestGReopenE_RecordSurvivesCorpusReopen [g-reopen-e-carryrecord-noop]  ${reopen_state}"
    echo "  provenance-never-launders     -> L1.2/TestG12g_SandboxProvenanceIsComputedOnly [g12g-launder-measured]"
    echo "  injection-tag-at-ingest       -> L2.4/TestG24i_InjectionTagged            [g24i-screen-never-tags: PROSE ONLY, no runnable mutant — 24MUT-P3]"
    echo "  no-fake-controls (A04)        -> antipattern/TestA04_NoFakeControls          [a04-fake-control-in-script]"
    echo "  antipattern-live-set (A01/A02/A05) -> antipattern/TestA0{1,2,5} (same -run; teeth proven-by-hand in REVIEW-24TRIP-P2)"
    echo "  worthalook-pull-only          -> worthalook/TestGWALd_PullOnly              [wal-accepts-post]"
    echo "  worthalook-empty-not-null     -> worthalook/TestGWALb_EmptyRecordIsEmptyList [wal-nil-not-empty]"
    echo "  seal-fails-closed (§3 #1)     -> L2.3/TestG_L23{a,b,c,d}, signed on the fly [g-l23a-software-key-accepted]"
    echo "                                   ${seal_state}"
    echo "  zeroize-crypto-shred (canary) -> L2.3/TestG_L23e_ZeroizeCanaryScan (deterministic, unsigned) [teeth PROSE ONLY — 24MUT-P3]"
    echo "  seal-orphan-scratch-swept     -> L2.3/TestG_L23g_OrphanScratchSwept (deterministic, unsigned) [teeth PROSE ONLY — 24MUT-P3]"
    echo "  guard-output-blocks-max       -> guard-output/TestGGOb_MaxScreeningBlocksUnsafe [g-go-b-max-doesnt-block]"
    echo "  guard-output-opaccess-lifts   -> guard-output/TestGGOd_OperationalModeLiftsBlock [g-go-d-opaccess-still-blocks]"
    echo "  guard-output-degrades-visible -> guard-output/TestGGOf_GuardOfflineDegradesVisibly [g-go-f-silent-brick]"
    echo "  guard-wire-withholds-block    -> guard-output/TestGGOWireB_UnsafeOperatorFacingWithheld [g-go-wire-b-no-withhold]"
    echo ""
    echo "  If the seal line above says UNREACHABLE, certify it by hand — this is NOT a parked tripwire, it"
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
    echo "  zeroize-RUNTIME-trigger       -> operator-runtime/TestGOprtA_ZeroizeRuntimeTrigger (LIVE — hdiutil seal) [g-oprt-a-noop-shred]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGOprtA ./gates/operator-runtime/"
    echo "  provision-ingest-wiring       -> provision/TestGProvA_IngestWiring (LIVE — resident embedder) [g-prov-a-hollow-200, g-prov-a-promote-on-failure]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGProvA ./gates/provision/"
    echo "  provision-refresh-atomicity   -> provision/TestGProvB_RefreshAtomic (LIVE) [g-prov-b-refresh-nonatomic]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGProvB ./gates/provision/"
    echo "  provision-dark-acknowledges     -> provision/TestGProvC_DarkAcknowledgesTransition (LIVE) [g-prov-c-dark-invents-lockout]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGProvC ./gates/provision/"
    echo "  opaccess-engage-trigger       -> operator-runtime/TestGOPRTb_ValidGrantEngagesOpAccess (LIVE) [g-oprt-b-engage-noop]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGOPRTb ./gates/operator-runtime/"
    echo "  opaccess-cross-gate-refused   -> operator-runtime/TestGOPRTb2_CrossGateReplayRefused (LIVE) [g-oprt-b-engage-skips-gatematch]"
    echo "        go test -tags 'gate livegate' -count=1 -run TestGOPRTb2 ./gates/operator-runtime/"
    echo ""
    if [ "$det" -ne 0 ]; then
      echo "TRIPWIRE FAILED: a load-bearing property regressed. This is not a unit acceptance — it is unrecoverable-in-field. STOP."
      exit 1
    fi
    echo "TRIPWIRE: deterministic subset GREEN. LIVE/unbuilt tripwires above must be proven on the box (see 24TRIP-P1)."

# The builder's own tests. These do NOT decide done.
test:
    go test ./...

lint:
    golangci-lint run

build:
    go build ./...
