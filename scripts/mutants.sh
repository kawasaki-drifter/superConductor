#!/usr/bin/env sh
# The mutant runner (docs/02-DELIVERABLES.md D0.3, docs/03-METHOD.md §3).
#
# A gate is not done until a recorded mutant makes it RED — a gate that stays green under the deletion
# of the thing it guards is vacuous. This runner calibrates that judgement on two real historical broker
# tests preserved in gates/D0/fixtures/: the vacuous one (empty playbook map — passes with the allow-list
# deleted) and its fix (rm_rf_everything registered — the allow-list must actively refuse it).
#
#   --calibrate <fixture>        report VACUOUS (stayed green under the mutant) or SOUND (went red)
#   --verify-coverage <gatesdir> report MISSING for any gate that has no recorded mutant yet
#   --apply <mutant.sh>          apply one recorded mutant, assert its gate goes RED, restore
#   --apply-all <gatesdir>       CI pass: apply every gate-tagged mutant; livegate ones are DEFERRED to the box
#   --apply-live <gatesdir>      box pass: apply every recorded mutant, including //go:build livegate ones
#                                (needs Ollama + provisioning/loadout.json). Run by hand where the hardware is.
#
# BUILD TAGS (the runner's own load-bearing trap): a //go:build livegate gate is not compiled under -tags gate,
# so running it there matches ZERO tests, `go test` exits 0 ("no tests to run"), and a naive runner misreads
# that exit-0 as "the gate stayed green ⇒ VACUOUS". A gate that never ran is the exact false-green the whole
# regime exists to prevent. So the runner (a) classifies each mutant's gate by asking `go test -list` which
# build tags its -run pattern compiles under, runs it under exactly those tags, and (b) treats a
# zero-tests-matched run as a RUNNER ERROR that fails the pass loudly — never as green or vacuous.
#
# BASELINE (the runner's other load-bearing trap, added 2026-07-29 for OPEN-FINDINGS 24RUN-P1): every
# mutant is judged against a run of its gate on the UNMUTATED tree. "The gate went red under the mutant"
# is only evidence if the gate was GREEN without it. An already-RED gate reds for every mutant, so it
# certifies all of them and the pass exits 0 — the false-RED mirror of the false-GREEN traps above, and
# the one that looks like success. Three states are kept apart and never collapsed:
#   RED (caught it)     green before, red after — the only state that counts as certified
#   INCONCLUSIVE        the gate was already failing; the mutant certifies nothing; FAILS the pass
#   UNREACHABLE HERE    the gate skipped (either side): this machine lacks an ingredient. Never VACUOUS.
set -u

root="$(cd "$(dirname "$0")/.." && pwd)"

calibrate() {
  fixture="$1"
  if [ ! -f "${fixture}" ]; then
    echo "mutants: fixture not found: ${fixture}" >&2
    exit 2
  fi

  scratch="$(mktemp -d)"
  trap 'rm -rf "${scratch}"' EXIT

  cat > "${scratch}/go.mod" <<'EOF'
module brokertest

go 1.26
EOF
  cp "${root}/scripts/mutants/broker.go.tmpl" "${scratch}/broker.go"

  # The fixture is just the test function; wrap it into a compilable test file.
  {
    printf 'package brokertest\n\nimport (\n\t"context"\n\t"testing"\n)\n\n'
    cat "${fixture}"
  } > "${scratch}/broker_test.go"

  # Baseline: the fixture MUST pass on the UNMUTATED broker, or the calibration means nothing.
  if ! ( cd "${scratch}" && go test ./... >/dev/null 2>&1 ); then
    echo "mutants: the fixture does not pass on the unmutated broker — cannot calibrate" >&2
    ( cd "${scratch}" && go test ./... 2>&1 | sed 's/^/  /' >&2 )
    exit 2
  fi

  # The mutant: delete the allow-list check (everything between the MUTANT-TARGET markers).
  sed '/MUTANT-TARGET-BEGIN/,/MUTANT-TARGET-END/d' "${scratch}/broker.go" > "${scratch}/broker.mut"
  mv "${scratch}/broker.mut" "${scratch}/broker.go"

  # Re-run under the mutant. Green ⇒ the gate guards nothing (VACUOUS). Red ⇒ it observes the effect (SOUND).
  if ( cd "${scratch}" && go test ./... >/dev/null 2>&1 ); then
    echo "VACUOUS"
  else
    echo "SOUND"
  fi
}

verify_coverage() {
  dir="$1"
  gates_dir="${root}/${dir}"
  mut_dir="${gates_dir}/mutants"

  # Count the gate files up front — the zero-Test-function branch below is the one place that still
  # genuinely needs to know whether this directory has anything else to enumerate gates from.
  gate_count=0
  for gate in "${gates_dir}"/g*_test.go; do
    [ -f "${gate}" ] && gate_count=$((gate_count + 1))
  done

  missing=""
  # `g*_test.go`, not `g*_*.go` (F-vc-1, 2026-07-29). The old glob swept in ordinary .go files that live
  # in a gate directory and are not gates: gates/L2.3/g_l23n_plant.go is the cgo plant seam 24SEAL-P5
  # needed, and cgo is not permitted in a _test.go file, so a seam like it has nowhere else to be. Under
  # the id collapse it was invisible; with the collapse fixed it would have been reported as an uncovered
  # gate, which is a false accusation against a fixture — and a coverage check that cries wolf gets its
  # output skimmed, which is how the real MISSING line stops being read.
  for gate in "${gates_dir}"/g*_test.go; do
    [ -f "${gate}" ] || continue
    id="$(basename "${gate}" | sed 's/_.*//')" # g05_registration_test.go -> g05
    # F-vc-1, MEASURED at 124b12c and again here. `sed 's/_.*//'` does not extract an id from a gate file
    # whose name carries none: `g_dek_blob_custody_test.go` -> `g`, and `ls mutants/g*` then matches EVERY
    # mutant in the directory, because every mutant in this project is named `g...`. So the primary match
    # succeeded off any mutant at all and short-circuited before the per-gate check below — reporting
    # `all gates in gates/provision-dek have a recorded mutant` while G-DEK-g had none.
    #
    # The blast radius is not one gate. Measured across the tree: the bare `g` "id" occurs in 21 of the 33
    # gate directories, SEVEN of them multi-file — gates/L2.3 has TWELVE gate files and every one of them
    # collapses to `g`, so one recorded mutant certified all twelve. That is `docs/04` #3 living inside the
    # mechanism `docs/03` §3 makes load-bearing for *done*: a check that checks nothing and reports success.
    #
    # The discriminator is "does this filename carry an id at all", not "is the id short": `g05`, `g12g`,
    # `gstorei` and `g24b` all name one gate, `g` names the project's naming convention. When it does not,
    # coverage falls through to the per-GATE check, which is the only rule that was ever specific enough.
    if [ "${id}" != "g" ] && ls "${mut_dir}/${id}"* >/dev/null 2>&1; then
      continue # a mutant file prefixed by a gate id that actually identifies a gate — covered
    fi
    # Fallback for a WHOLE-DIR gate whose mutants use a dir-specific prefix, not the gate-file id:
    # gates/worthalook holds one gate file g_worthalook_test.go (id "g") but its mutants are named for
    # the G-WAL gate family (wal-accepts-post, wal-nil-not-empty), so the id-prefix match above finds
    # nothing and false-flags a covered unit MISSING. With EXACTLY ONE gate file in the dir, a recorded
    # mutant unambiguously covers it — there is no other gate the mutants could belong to.
    #
    # The predicate is a RUNNABLE mutant (a *.sh apply_one can execute + certify RED), NOT `ls -A`
    # (any file). 24MUT-P2 measured the `ls -A` form false-covering worthalook off two `.md` PROSE
    # notes: `--verify-coverage` read COVERED while `--apply-all` found "no mutants" (exit 2) — the
    # coverage invariant's notion of a mutant (any file) and apply_all's (a `.sh`) had diverged and a
    # DETERMINISTIC gate sat in the gap, certified only by prose. `verify_coverage` must key on the
    # same thing `--apply-all`/`--apply-live` run. This fallback deliberately does NOT gate on `.md`:
    # a livegate dir's box-deferred `.md` mutants are id-prefixed (multi-gate) and pass the primary
    # match above; only the single-gate fallback ever reached the `ls -A` form, and worthalook is the
    # sole dir that used it — so requiring a `.sh` here weakens nothing for livegate.
    #
    # AMENDED 2026-07-28 (builder finding F-RET-2 — see REVIEW-retraction-accept.md). The premise
    # above, "with EXACTLY ONE gate file there is no other gate the mutants could belong to", is true
    # of the gate FILE and false of the GATE: gates/retraction holds one file and TWO gates, and the
    # `ls *.sh` form would have flipped it from MISSING to covered off a single G-RET-a mutant, leaving
    # G-RET-b — the anti-vacuity half, the half that makes G-RET-a's green mean anything — certified by
    # nothing. That is 24MUT-P2's own shape (an honest gate with an unobserved verdict) reappearing one
    # layer up, in the same function that row corrected. So in the single-file case coverage is now
    # decided per GATE: every top-level Test function in the file must be the -run target of some
    # recorded .gate whose .sh sibling exists. Measured across all 18 single-gate-file dirs before
    # landing: the only unit this newly flags is gates/worthalook (G-WAL-a), and it is a true flag.
    #
    # AMENDED 2026-07-29 (F-vc-1, builder). The `gate_count -eq 1` condition is GONE. It was the other
    # half of the same defect: this per-GATE rule — the only rule in this function specific enough to
    # notice a missing mutant — was reachable ONLY in single-gate-file directories, so gates/L2.3's
    # twelve files and gates/guard-output's five could never be judged by it at all. With the id
    # collapse above fixed, a multi-file directory whose filenames carry no id now lands here, which is
    # where it always belonged.
    #
    # A directory this cannot enumerate gates from must NOT be reported covered by a rule whose entire
    # premise is enumerating them: zero Test functions would leave `uncovered` empty and read as covered
    # off nothing at all — a check that checks nothing and reports success, docs/04 #3, in the amendment
    # written to close docs/04 #3 one layer up. G0.3b caught this in the first draft (its synthetic
    # g99_synthetic_test.go is a one-line comment), which is the only reason it is not shipped.
    #
    # `gate_count` is what separates that case from a HELPER: gates/L2.3/g_l23i_helper_test.go declares
    # shared fixtures and no top-level Test, and it is one of twelve files whose gates the other eleven
    # enumerate perfectly well. G0.3b's g99 is the ONLY file in its directory, so there is nothing else
    # to enumerate from and "no gates found" is a fact about the directory rather than about the file.
    ngates="$(grep -c '^func Test' "${gate}")"
    if [ "${ngates}" -eq 0 ]; then
      if [ "${gate_count}" -eq 1 ]; then
        missing="${missing} ${id}"
      fi
      continue
    fi
    uncovered=""
    for t in $(grep -h '^func Test' "${gate}" | sed 's/^func \([A-Za-z0-9_]*\).*/\1/'); do
      hit=0
      for gf in "${mut_dir}"/*.gate; do
        [ -f "${gf}" ] || continue
        [ -f "${gf%.gate}.sh" ] || continue # a .gate with no runnable .sh certifies nothing
        # -run patterns are unanchored regexes, '/'-split per subtest level; the top-level segment is
        # what selects the Test function (gates/verbs-substance declares Top/Sub patterns).
        p="$(head -1 "${gf}")"
        if printf '%s\n' "${t}" | grep -Eq "${p%%/*}"; then hit=1; break; fi
      done
      [ "${hit}" -eq 0 ] && uncovered="${uncovered} ${t}"
    done
    missing="${missing}${uncovered}"
  done

  if [ -n "${missing}" ]; then
    echo "MISSING mutants for:${missing}"
    echo "A gate with no recorded RED mutant is not done (docs/03-METHOD.md §3). The reviewer writes"
    echo "the mutants at acceptance, against the now-existing implementation."
    exit 1
  fi
  echo "all gates in ${dir} have a recorded mutant"
}

# count_matches echoes how many tests the -run <pattern> matches in <pkg> when compiled under <tags>.
# `go test -list` COMPILES the test binary but does not RUN it — so it needs no Ollama and is safe in CI,
# yet it tells us truthfully whether a //go:build livegate test is even present under a given tag set. A
# compile failure (or no match) yields 0. This is the primitive that closes the wrong-build-tag hole.
count_matches() {
  _pkg="$1"; _pattern="$2"; _tags="$3"
  ( cd "${root}" && go test -tags "${_tags}" -list "${_pattern}" "${_pkg}/" 2>/dev/null ) \
    | grep -cE '^(Test|Example|Benchmark|Fuzz)'
}

# apply_one applies ONE recorded mutant and asserts its gate goes RED. This is what makes acceptance
# mechanical rather than a report (docs/04 #3, docs/03-METHOD.md): --verify-coverage only checks a file
# exists — a mutant that mutates nothing satisfies it — so the gate must actually observe the effect.
#
# Sequence: apply the mutation to the working tree → TEMP-COMMIT only what the mutation itself dirtied
# (--no-verify; so G0.1, which clones committed HEAD, sees the mutation too) → run the gate → require
# it RED → restore.
#
# WHAT A MUTANT MAY TOUCH (amended 2026-07-28, builder finding F-RET-1 — see REVIEW-retraction-accept.md).
# The old rule was `grep -v '^gates/'`: every gates/ path was filtered out of the changed set, so a
# gates/-only mutation collapsed to "changed nothing" and FAILED the pass, while a mutation touching both
# left its gates/ half dirty after the restore. That rule assumed the thing a gate observes always lives
# outside gates/. It does not: gates/retraction's G-RET-b observes the RETRACTED directives, whose entire
# input surface is gates/*/CONTRACT.md, so the anti-vacuity half of that unit had no runnable mutant at
# all. The rule is now the one that was actually meant — a mutant may mutate anything EXCEPT the gate
# directory of the unit it is certifying. Mutating the gate under test is theatre: it goes red by editing
# the exam rather than by deleting the thing the exam guards, and that is refused loudly (return 3).
#
# SCOPING (also amended): the restore now returns the tree to its PRE-MUTATION state, not to HEAD. Every
# dirty tracked file's content is snapshotted aside before the mutation runs; the restore checks the
# changed files out of ${orig_head} and then copies the snapshot back over. Previously ${changed} was
# every dirty non-gates file and the restore reverted them all to HEAD, so an operator's uncommitted work
# was silently destroyed by any pass — with gates/ now in scope that would have reached the reviewer's
# own in-flight contract edits. (The first draft of this amendment instead SUBTRACTED the pre-dirty set,
# which is worse: gates/D0's g03-always-sound.sh mutates this very script, and against a dirty copy of it
# the mutation was neither seen nor undone — it left `calibrate` reporting SOUND unconditionally, the
# runner's own fake control, live in the working tree. Measured, not reasoned: G0.3c went red and the
# clobbered line is in this file's history. Snapshot-and-restore has no such branch.)
#
# The no-op check is a digest of `git diff` taken before and after, so a mutation that lands ON an
# already-dirty file is still detected as a real change rather than misread as a no-op.
#
# SAFETY (this bit is load-bearing): the restore records the ORIGINAL HEAD sha up front and resets to
# that ABSOLUTE sha — never `HEAD~1`. And it only resets at all once it has confirmed the temp-commit
# actually landed (HEAD moved). A relative `reset --soft HEAD~1` that fires when the commit silently
# failed (a stale .git/index.lock, git busy) eats a REAL commit; resetting to the recorded sha is a
# no-op in that case instead. The restore also checks out ${orig_head}, not the string "HEAD" — so a
# mutant that targets an uncommitted file (mutants.sh itself) is restored to its recorded content, not
# to whatever HEAD names. NOTE: because ${changed} is EVERY dirty non-gates file, an operator's own
# uncommitted edits (e.g. to this script) get swept into the restore and reverted to HEAD — commit your
# work before running a pass. Returns 0 iff the gate went red.
apply_one() {
  msh="$1"
  mode="${2:-live}"   # "ci": DEFER livegate mutants (no hardware); "live": run them (box, Ollama present)
  gate="${msh%.sh}.gate"
  name="$(basename "${msh}")"
  if [ ! -f "${msh}" ]; then
    echo "  ${name}: mutant script not found" >&2
    return 2
  fi
  if [ ! -f "${gate}" ]; then
    echo "  ${name}: no matching .gate (the go test -run pattern that must go red)" >&2
    return 2
  fi
  pattern="$(head -1 "${gate}")"

  # The gate package to run is THIS mutant's own unit — the parent of its mutants/ dir
  # (gates/<unit>/mutants/x.sh -> gates/<unit>/). Deriving it, rather than hardcoding one unit's
  # path, is what lets --apply-all certify any unit: a fixed target runs a non-matching -run pattern
  # against the wrong package, matches zero tests, and `go test` exits 0 on "no tests to run" — so
  # every mutant reads GREEN/VACUOUS regardless of whether its real gate would have caught it.
  gate_pkg="$(cd "$(dirname "${msh}")/.." 2>/dev/null && pwd)"
  if [ -z "${gate_pkg}" ] || [ ! -d "${gate_pkg}" ]; then
    echo "  ${name}: cannot derive gate package from mutant path ${msh}" >&2
    return 2
  fi
  unit_rel="${gate_pkg#${root}/}"

  # Classify the gate on the CLEAN tree, before mutating, by asking which tags its -run pattern compiles
  # under. A gate visible under -tags gate is CI-runnable; one visible only under -tags "gate livegate" is
  # a livegate gate (needs Ollama). Neither ⇒ the pattern matches nothing anywhere: a runner error.
  #
  # `go test -list` enumerates only TOP-LEVEL Test functions — a subtest pattern (Top/Sub, as gates/
  # verbs-substance uses) matches NOTHING under -list even when the subtest is a perfectly good gate, so
  # classification must key on the top-level segment (everything before the first '/'). The actual gate
  # RUN below keeps the FULL subtest -run pattern, so the observed effect still targets the exact subtest
  # — this widens nothing. (Backstopped: line ~221 fails loud if 0 tests actually run under the mutant.)
  list_pattern="${pattern%%/*}"
  n_ci="$(count_matches "${gate_pkg}" "${list_pattern}" "gate")"
  n_live="$(count_matches "${gate_pkg}" "${list_pattern}" "gate livegate")"
  if [ "${n_ci}" -ge 1 ]; then
    run_tags="gate"; kind="gate"
  elif [ "${n_live}" -ge 1 ]; then
    run_tags="gate livegate"; kind="livegate"
  else
    # ZERO tests match under any tag set: wrong pattern, wrong package, or the gate package fails to
    # compile. This is the false-green the whole regime exists to prevent — never call it green/vacuous.
    echo "  ${name}: GATE DID NOT EXECUTE — the -run pattern '${pattern}' matches no test in ${unit_rel}"
    echo "         under -tags gate or -tags 'gate livegate'. Runner/gate error, NOT a passing mutant." >&2
    return 4
  fi

  orig_head="$(cd "${root}" && git rev-parse HEAD)"

  # Snapshot every dirty tracked file's CURRENT content, and digest the working tree's diff. The first
  # is what the restore returns the tree to; the second is how a no-op mutation is detected.
  snap="$(mktemp -d)"
  snapshot_dirty "${snap}"
  pre_sig="$(cd "${root}" && git diff HEAD | git hash-object --stdin)"

  # A KILLED pass leaves the product MUTATED. `restore_tree`'s comment says "used on every path, error or
  # success" — MEASURED FALSE 2026-07-29 for signals: `sh scripts/mutants.sh --apply-all gates/guard-output
  # | head -6` SIGPIPEs the runner mid-pass, and `g-go-f-silent-brick`'s mutation (a dead guard model
  # returns Blocked:true — the silent brick) was still live in services/guard/content.go afterwards. Only
  # `git status` noticed; the next `git commit -a` ships it. Ctrl-C and a CI timeout are the same path.
  #
  # A `trap ... INT TERM HUP PIPE` handler calling restore_tree was WRITTEN AND WITHDRAWN in this round.
  # It fired correctly and repaired nothing: under SIGPIPE its restore was handed the runner's own console
  # text as a pathspec ("error: pathspec 'FAILED' did not match any file") and as a snapshot filename, so
  # it printed "the tree is restored to its pre-mutation state" over a tree that was still mutated. Twice.
  # A repair path that reports success and repairs nothing is strictly worse than none — it is the defect
  # this whole regime exists to catch, wearing the uniform. Recorded as 24RUN-P3 with the reproduction in
  # REVIEW-24RET-P1-P2-24TRIP-P5.md §11, to be built deliberately rather than at the end of a long round.
  # UNTIL THEN: do not pipe this runner into `head`, and check `git status` after any interrupted pass.

  # The gate dir of the unit under test, as a grep-safe anchored prefix (gates/L1.2 has a regex '.').
  unit_esc="$(printf '%s' "${unit_rel}" | sed 's/[][^$.*\/]/\\&/g')"

  # A livegate gate cannot RUN in CI (no Ollama, no provisioning/loadout.json). In CI mode, DEFER the
  # verdict to the box — never silently skip it and count it as passed. This branch sits BEFORE the
  # baseline deliberately: the baseline would itself have to run the livegate, which is the one thing
  # CI cannot do, and a baseline that fails for want of hardware would read as INCONCLUSIVE.
  #
  # AMENDED 2026-07-29 (OPEN-FINDINGS 24RUN-P2). The deferral used to return before the mutation was
  # ever attempted, which made the project's own prescribed rot check — "re-run --apply-all across ALL
  # units after any runner change" (REVIEW-retraction-accept.md) — blind to every livegate mutant BY
  # CONSTRUCTION: a corpus-wide --apply-all defers 35 of them. MEASURED consequence: g13j's anchor
  # stopped matching at 2b6293a and G1.3j — the standing observer of the `just run` loadout seam — went
  # 39 commits with no working mutant, invisibly. So a CI deferral now still APPLIES and RESTORES the
  # mutation without running the gate: whether the mutant still finds its target is a property of the
  # SOURCE, and needs no hardware to answer. Only the RED/GREEN verdict is deferred.
  if [ "${kind}" = "livegate" ] && [ "${mode}" = "ci" ]; then
    if ! ( cd "${root}" && sh "${msh}" ); then
      echo "  ${name}: FAILED TO APPLY — the mutation did not take (livegate, verdict deferred). The"
      echo "         mutant has ROTTED against the source it targets; re-author it."
      restore_tree "${orig_head}" "${snap}"
      rm -rf "${snap}"
      return 3
    fi
    defer_sig="$(cd "${root}" && git diff HEAD | git hash-object --stdin)"
    restore_tree "${orig_head}" "${snap}"
    rm -rf "${snap}"
    if [ "${pre_sig}" = "${defer_sig}" ]; then
      echo "  ${name}: the mutation changed nothing (livegate, verdict deferred) — a mutant bug."
      return 3
    fi
    echo "  ${name}: DEFERRED to the box (livegate — needs Ollama + provisioning/loadout.json)."
    echo "         Mutation still applies to the source; only its RED verdict is deferred."
    echo "         Certify on hardware:  sh scripts/mutants.sh --apply-live ${unit_rel}"
    return 5
  fi

  # ---- BASELINE (24RUN-P1) ------------------------------------------------------------------------
  # Establish that the gate is GREEN on the PRE-MUTATION tree, BEFORE mutating. Without this the whole
  # verdict comes from one post-mutation run, so a gate that is ALREADY RED — a rotted fixture, a
  # missing ingredient, a genuine regression — certifies 100% of its mutants: it "went red under the
  # mutant" because it was red without one. MEASURED (prover pass 27, OPEN-FINDINGS 24RUN-P1): a clone
  # in which one plausible rot made TestGRetB fail at HEAD had `--apply-all gates/retraction` print
  # `MUTANT PASS`, 4/4, exit 0 — including both mutants of the unit's own ANTI-VACUITY half.
  #
  # The runner's own `calibrate()` has had this check since it was written, and says why at line ~49
  # ("the fixture MUST pass on the UNMUTATED broker, or the calibration means nothing"). It was enforced
  # on the 40-line synthetic broker that certifies nothing and omitted from the production path that
  # certifies every unit. Three guards existed against the MIRROR failure (false GREEN from zero tests,
  # wrong tags, a stale test cache) and none against false RED — the direction that looks like success.
  #
  # Three states, kept distinguishable, because collapsing them is the whole defect:
  #   GREEN before  -> proceed; only this state may ever print "RED (caught it)"
  #   RED before    -> INCONCLUSIVE (return 6). The mutant certifies nothing. FAILS the pass.
  #   nothing ran   -> UNREACHABLE HERE (return 7). Never VACUOUS, never RED. Names the ingredient.
  # The last one is not hypothetical either: in a throwaway clone without the (gitignored) operator
  # loadout, TestG13h/TestG13i were measured `--- SKIP` and reported "GREEN … the gate is VACUOUS".
  # `ran -eq 0` cannot see it — a t.Fatalf in a preflight and a t.Skip both emit `=== RUN`.
  base_verdict=""
  base_out=""
  bkey=""
  if [ -n "${bl_cache:-}" ]; then
    # Cache the baseline across the mutants of one pass. Keyed on the pre-mutation TREE STATE as well
    # as the gate, so a mutant whose restore failed cannot serve its predecessor's baseline to the next.
    bkey="${bl_cache}/$(printf '%s|%s|%s|%s' "${gate_pkg}" "${pattern}" "${run_tags}" "${pre_sig}" \
      | git hash-object --stdin)"
    if [ -f "${bkey}" ]; then
      base_verdict="$(cat "${bkey}")"
      [ -f "${bkey}.out" ] && base_out="$(cat "${bkey}.out")"
    fi
  fi
  if [ -z "${base_verdict}" ]; then
    base_out="$(cd "${root}" && go test -tags "${run_tags}" -count=1 "${gate_pkg}/" -run "${pattern}" -v 2>&1)"
    base_rc=$?
    base_ran="$(printf '%s\n' "${base_out}" | grep -cE '^=== RUN ')"
    base_pass="$(printf '%s\n' "${base_out}" | grep -cE '^ *--- PASS: ')"
    base_skip="$(printf '%s\n' "${base_out}" | grep -cE '^ *--- SKIP: ')"
    if [ "${base_ran}" -eq 0 ]; then
      base_verdict="NORUN"
    elif [ "${base_rc}" -ne 0 ]; then
      base_verdict="RED"
    elif [ "${base_pass}" -eq 0 ]; then
      # Everything the pattern selected skipped (or reported nothing at all). The gate observed NOTHING
      # on the clean tree, so whatever it does under the mutation is uninterpretable.
      base_verdict="UNREACHABLE"
    else
      base_verdict="GREEN"
      [ "${base_skip}" -gt 0 ] && base_verdict="GREEN-PARTIAL"
    fi
    if [ -n "${bkey}" ]; then
      printf '%s\n' "${base_verdict}" > "${bkey}"
      printf '%s\n' "${base_out}" > "${bkey}.out"
    fi
  fi

  case "${base_verdict}" in
    NORUN)
      echo "  ${name}: GATE DID NOT EXECUTE on the CLEAN tree — 0 tests ran (-tags '${run_tags}',"
      echo "         -run '${pattern}'). Runner/gate error, NOT a baseline." >&2
      rm -rf "${snap}"
      return 4
      ;;
    RED)
      echo "  ${name}: INCONCLUSIVE — the gate was already failing on the UNMUTATED tree; this mutant"
      echo "         certifies nothing. Fix the gate (or the ingredient it is missing) and re-run; a"
      echo "         RED-before-mutation gate goes red for any mutant, including one that mutates the"
      echo "         wrong thing entirely. Gate: ${pattern} (-tags '${run_tags}') in ${unit_rel}." >&2
      printf '%s\n' "${base_out}" | grep -E '^( *--- FAIL| *[a-z_]+\.go:|FAIL|--- FAIL)' | head -12 | sed 's/^/           /' >&2
      rm -rf "${snap}"
      return 6
      ;;
    UNREACHABLE)
      echo "  ${name}: UNREACHABLE HERE — the gate ran but observed nothing on the clean tree (every"
      echo "         selected test skipped). This machine is missing an ingredient the gate needs; it is"
      echo "         NOT a vacuous gate and NOT a certified mutant. The skip says what is missing:" >&2
      printf '%s\n' "${base_out}" | grep -E '^ *--- SKIP: |^ *[a-z_]+\.go:' | head -6 | sed 's/^/           /' >&2
      rm -rf "${snap}"
      return 7
      ;;
    GREEN-PARTIAL)
      echo "  ${name}: note — the baseline PASSED but some selected tests skipped; only the tests that"
      echo "         actually ran can certify this mutant."
      ;;
  esac

  if ! ( cd "${root}" && sh "${msh}" ); then
    echo "  ${name}: FAILED TO APPLY — the mutation did not take. That is a bug in the mutant "
    echo "         (it misread the source), not in the code. Restoring and continuing."
    restore_tree "${orig_head}" "${snap}"
    rm -rf "${snap}"
    return 3
  fi

  changed="$(cd "${root}" && git diff HEAD --name-only)"

  # A mutant that edits the gate it is certifying reds by rewriting the exam. Refuse, never count it.
  # The grep below is deliberately UNMASKED: this script sets -u, not -e, so a non-matching grep yields
  # the empty string and its exit status is read by nothing. The first draft masked it anyway, out of
  # habit, and A04 red on the fake control — correctly. (A04 scans source TEXT and does not strip shell
  # comments, so it also reds on a comment that merely quotes the forbidden idiom; that is why this note
  # is worded around it. Over-strict is the safe direction for that gate and it is left alone.)
  self="$(printf '%s\n' "${changed}" | grep "^${unit_esc}/")"
  if [ -n "${self}" ]; then
    echo "  ${name}: SELF-MUTATION — the mutant modified the gate dir it is certifying (${unit_rel}):"
    printf '%s\n' "${self}" | sed 's/^/           /'
    echo "         A gate made red by editing itself certifies nothing. Restoring and continuing." >&2
    restore_tree "${orig_head}" "${snap}"
    rm -rf "${snap}"
    return 3
  fi

  post_sig="$(cd "${root}" && git diff HEAD | git hash-object --stdin)"
  if [ "${pre_sig}" = "${post_sig}" ]; then
    echo "  ${name}: the mutation changed nothing — a mutant bug, not a passing gate. Skipping."
    restore_tree "${orig_head}" "${snap}"
    rm -rf "${snap}"
    return 3
  fi

  # Temp-commit only what the mutation dirtied. --no-verify: the mutated source may not pass the wall,
  # and this commit is internal and immediately undone.
  ( cd "${root}" && git add -- ${changed} && git commit --no-verify -q -m "temp-mutant ${name}" -- ${changed} )

  # Did the commit actually land? If not (git busy / lock), do NOT reset — that would destroy a real
  # commit. HEAD is still orig_head, so just clean the working tree back to it and bail loudly.
  new_head="$(cd "${root}" && git rev-parse HEAD)"
  if [ "${new_head}" = "${orig_head}" ]; then
    echo "  ${name}: temp-commit did not land (git busy or a stale .git/index.lock?) — NOT resetting." >&2
    restore_tree "${orig_head}" "${snap}"
    rm -rf "${snap}"
    return 2
  fi

  # Run the gate under the tags it actually needs (classified above), capturing -v output so we can
  # PROVE at least one test executed. A run that matches zero tests must never be read as green.
  #
  # -count=1 is LOAD-BEARING, not a habit (REVIEW-compute.md, reviewer finding): go test caches a PASS
  # keyed on the test package's COMPILE-TIME inputs. A gate that boots the daemon as an EXTERNAL process
  # (clone + `just run`, e.g. gates/compute) observes cmd/scd over HTTP but does NOT import it — so a
  # mutation to cmd/scd changes nothing go test can see, and every mutant reads the STALE baseline green
  # (false VACUOUS). That is the "runner reports green for everything" failure the whole regime exists to
  # prevent. -count=1 forces a real re-run each time. (Import-driven gates like gates/L1.2 invalidate the
  # cache naturally because they import the mutated package; -count=1 costs them nothing.)
  run_out="$(cd "${root}" && go test -tags "${run_tags}" -count=1 "${gate_pkg}/" -run "${pattern}" -v 2>&1)"
  gate_rc=$?
  ran="$(printf '%s\n' "${run_out}" | grep -cE '^=== RUN ')"
  post_pass="$(printf '%s\n' "${run_out}" | grep -cE '^ *--- PASS: ')"
  post_skip="$(printf '%s\n' "${run_out}" | grep -cE '^ *--- SKIP: ')"

  # Restore: unwind the temp-commit by resetting to the RECORDED sha (absolute, never HEAD~1), then put
  # the tree back to its PRE-MUTATION state — checkout of ${orig_head} followed by the snapshot, so work
  # that was uncommitted before the pass is returned byte-for-byte rather than reverted to HEAD.
  ( cd "${root}" && git reset -q --soft "${orig_head}" )
  restore_tree "${orig_head}" "${snap}"
  rm -rf "${snap}"

  # Zero tests ran under the mutant (compile failure under the mutation, or the pattern stopped matching)
  # — regardless of exit code, this is a runner error, never a passing gate. Classification made this
  # near-impossible; the assertion is the load-bearing backstop the reviewer asked for.
  if [ "${ran}" -eq 0 ]; then
    echo "  ${name}: GATE DID NOT EXECUTE under the mutant — 0 tests ran (-tags '${run_tags}'). Runner"
    echo "         error, NOT a passing gate." >&2
    return 4
  fi

  if [ "${gate_rc}" -ne 0 ]; then
    echo "  ${name}: RED  (gate ${pattern} caught it, -tags '${run_tags}'; GREEN before the mutation)"
    return 0
  fi

  # Green under the mutant, but did it OBSERVE anything? The mutation can remove the very ingredient the
  # gate preflights on, turning every selected test into a skip — exit 0, `=== RUN` lines present, and
  # the old code called that VACUOUS. The gate did not stay green; it never ran. Same three states as the
  # baseline, in the same order of honesty (24RUN-P1).
  if [ "${post_pass}" -eq 0 ] && [ "${post_skip}" -gt 0 ]; then
    echo "  ${name}: UNREACHABLE HERE — the gate was GREEN before the mutation but every selected test"
    echo "         SKIPPED under it, so nothing was observed. Not VACUOUS, not certified." >&2
    printf '%s\n' "${run_out}" | grep -E '^ *--- SKIP: |^ *[a-z_]+\.go:' | head -6 | sed 's/^/           /' >&2
    return 7
  fi
  echo "  ${name}: GREEN (gate ${pattern} STAYED GREEN under this mutant — the gate is VACUOUS)"
  return 1
}

# snapshot_dirty copies every dirty tracked file's CURRENT content into <snapdir>, preserving repo-relative
# paths. This is the only record of uncommitted work that a mutant is about to overwrite; without it the
# restore has nothing to return the tree to but HEAD, which is not where it started.
snapshot_dirty() {
  sd="$1"
  ( cd "${root}" && git diff HEAD --name-only ) | while IFS= read -r p; do
    [ -n "${p}" ] || continue
    [ -f "${root}/${p}" ] || continue   # dirty-as-deleted: nothing to copy, checkout restores it
    mkdir -p "${sd}/$(dirname "${p}")"
    cp "${root}/${p}" "${sd}/${p}"
  done
}

# restore_tree returns the working tree to its PRE-MUTATION state: every currently-dirty tracked file is
# checked out of <base>, then the snapshot is copied back over. Used on every path, error or success.
# Restoring to <base> alone would be the old behaviour and would eat uncommitted work; restoring the
# snapshot alone would leave files the mutant CREATED-as-tracked-changes behind. Both halves are needed.
#
# RE-ENTRANCY (added 2026-07-29 with the interrupt trap): POSIX sh has no locals, so every name here is
# global. The first draft used `base`, `sd`, `c`, `p` — and the signal handler calls this function, so a
# signal arriving while an ERROR path was already inside it re-entered with `c` half-assigned. MEASURED:
# `git checkout` was handed the runner's own console text as a pathspec ("error: pathspec 'FAILED' did not
# match any file"), the restore silently did nothing, and the mutation stayed live in the tree — a repair
# path that reports success and repairs nothing, inside the mechanism built to catch exactly that. The
# `rt_` prefix is not decoration; it is what makes the handler safe to call from anywhere.
restore_tree() {
  rt_base="$1"; rt_sd="$2"
  # `git diff HEAD`, not `git diff`: on the success path this runs AFTER `git reset --soft ${orig_head}`,
  # which leaves the mutation STAGED — so worktree-vs-index is empty and a plain `git diff` would find
  # nothing to restore and silently leave the mutation in the tree. Measured: the first draft did exactly
  # that and ended a green pass with three files still mutated.
  rt_c="$(cd "${root}" && git diff HEAD --name-only)"
  if [ -n "${rt_c}" ]; then
    ( cd "${root}" && printf '%s\n' "${rt_c}" | xargs git checkout -q "${rt_base}" -- )
  fi
  if [ -d "${rt_sd}" ]; then
    ( cd "${rt_sd}" && find . -type f ) | sed 's#^\./##' | while IFS= read -r rt_p; do
      [ -n "${rt_p}" ] || continue
      cp "${rt_sd}/${rt_p}" "${root}/${rt_p}"
    done
  fi
  return 0
}

apply_all() {
  dir="$1"
  mode="${2:-ci}"   # "ci": defer livegate mutants to the box; "live": run everything (--apply-live)
  mut_dir="${root}/${dir}/mutants"
  if [ ! -d "${mut_dir}" ]; then
    echo "mutants: no mutants directory at ${mut_dir}" >&2
    exit 2
  fi
  # Fail fast on a stale lock: apply_one commits and resets, and a lock makes those silently no-op —
  # the exact condition that must never be met with a live reset. Refuse rather than risk the branch.
  #
  # We do NOT auto-remove the lock, even when it looks stale. git writes no pid into index.lock, so
  # "stale vs live" cannot be decided without a race, and removing a live lock corrupts a concurrent
  # index op — the precise disaster this guard exists to prevent. Instead we surface the one honest
  # signal (an empty, size-0 lock is the interrupted-op artifact REPORT-L2.1 HOLE 1 describes) and
  # hand the operator the exact manual remediation. The refusal itself is unconditional.
  lock="${root}/.git/index.lock"
  if [ -e "${lock}" ]; then
    echo "mutants: ${lock} exists — another git process, or a stale lock. Refusing to run." >&2
    if [ -f "${lock}" ] && [ ! -s "${lock}" ]; then
      echo "        the lock is empty (size 0): likely an interrupted-op artifact, not a live git." >&2
      echo "        if you have confirmed no git process is running, clear it with:" >&2
      echo "            rm '${lock}'" >&2
    fi
    exit 2
  fi
  fail=0
  any=0
  deferred=0
  unreachable=0
  certified=0

  # One baseline per (gate, tags, pre-mutation tree state) for the whole pass, rather than per mutant.
  # apply_one restores the tree between mutants, so the baseline is genuinely the same measurement; the
  # tree-state digest in the key is what makes that a fact rather than an assumption.
  bl_cache="$(mktemp -d)"
  export bl_cache

  for msh in "${mut_dir}"/*.sh; do
    [ -f "${msh}" ] || continue
    any=1
    apply_one "${msh}" "${mode}"
    case "$?" in
      0) certified=$((certified + 1)) ;;      # RED — green before, red after: the gate caught its mutant
      5) deferred=$((deferred + 1)) ;;        # livegate mutant, verdict deferred to the box (CI mode)
      7) unreachable=$((unreachable + 1)) ;;  # the gate observed nothing here — missing ingredient
      *) fail=1 ;;                            # 1 vacuous / 2 infra / 3 no-op / 4 no-execute / 6 red-before
    esac
  done
  rm -rf "${bl_cache}"
  unset bl_cache

  if [ "${any}" -eq 0 ]; then
    echo "mutants: no mutants in ${mut_dir}" >&2
    exit 2
  fi
  if [ "${fail}" -ne 0 ]; then
    echo "MUTANT PASS FAILED: a gate stayed green under its mutant (vacuous), a gate was ALREADY RED"
    echo "before its mutant (INCONCLUSIVE — it certifies nothing), a mutant failed to apply, or a gate"
    echo "did not execute (runner error)."
    exit 1
  fi
  # An UNREACHABLE is not a failure of the gate or the mutant — it is this machine lacking an ingredient.
  # It is also NOT a certification, so it must never be summarised as one. Same shape as DEFERRED: named,
  # counted, and never folded into "every recorded mutant made its gate RED".
  if [ "${unreachable}" -ne 0 ] || [ "${deferred}" -ne 0 ]; then
    echo "MUTANT PASS (PARTIAL): ${certified} mutant(s) made their gate RED."
    [ "${deferred}" -ne 0 ] && echo "  ${deferred} livegate mutant(s) DEFERRED — mutation applies, verdict NOT certified here." \
      && echo "  Certify on hardware:  sh scripts/mutants.sh --apply-live ${dir}"
    [ "${unreachable}" -ne 0 ] && echo "  ${unreachable} mutant(s) UNREACHABLE HERE — the gate observed nothing on this machine." \
      && echo "  That is a missing ingredient, not a certification. Re-run where the gate can observe."
    exit 0
  fi
  echo "MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation)."
}

case "${1:-}" in
  --calibrate)       calibrate "${2:-}" ;;
  --verify-coverage) verify_coverage "${2:-}" ;;
  --apply)           apply_one "${2:-}" live; exit $? ;;
  --apply-all)       apply_all "${2:-}" ci ;;
  --apply-live)      apply_all "${2:-}" live ;;
  *)
    echo "usage: mutants.sh --calibrate <fixture> | --verify-coverage <dir> | --apply <mutant> |" >&2
    echo "       --apply-all <dir> (CI, defers livegate) | --apply-live <dir> (box, runs livegate)" >&2
    exit 2
    ;;
esac
