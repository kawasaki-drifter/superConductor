#!/usr/bin/env sh
# The mutant runner (docs/02-DELIVERABLES.md D0.3, docs/03-METHOD.md §3).
#
# A gate is not done until a recorded mutant makes it RED — a gate that stays green under the deletion
# of the thing it guards is vacuous. This runner calibrates that judgement on two real historical broker
# tests preserved in gates/D0/fixtures/: the vacuous one (empty playbook map — passes with the allow-list
# deleted) and its fix (rm_rf_everything registered — the allow-list must actively refuse it).
#
#   --calibrate <fixture>        report VACUOUS (stayed green under the mutant) or SOUND (went red)
#   --verify-coverage <gatesdir> report MISSING for any gate that has no recorded mutant that still APPLIES
#   --verify-applies <gatesdir>  APPLY-ONLY, verdict-free: run every mutation, assert it still lands, run no
#                                gate. Seconds per unit; it is the ROT check, not the RED check.
#                                EXIT 4 is distinct and means THE WORKING TREE WAS NOT RESTORED — see
#                                tree_sig. It is not a coverage finding; it is lost source.
#   --apply <mutant.sh>          apply one recorded mutant, assert its gate goes RED, restore
#   --apply-all <gatesdir>       CI pass: apply every gate-tagged mutant; livegate ones are DEFERRED to the box
#   --apply-live <gatesdir>      box pass: apply every recorded mutant, including //go:build livegate ones
#                                (needs Ollama + provisioning/loadout.json). Run by hand where the hardware is.
#   --exam-residue               exit 1 iff an interrupted exam's temp-commit has entered this repository's
#                                history SINCE THE LAST RECORDED CLEAN POINT, naming it; 0 = clean.
#                                It asks the REPOSITORY, not the worktree — the residue is a COMMIT and
#                                `git status` reports clean over it (24RUN-P11) — and it asks a RANGE, not
#                                HEAD alone, because the driver's own in-round commits bury it (24RUN-P12).
#                                drive.sh refuses to start a round on one.
#   --exam-clear [--dismiss <sha>…]
#                                record HEAD as the last known clean point: the deliberate act that closes
#                                an incident, and the only thing that moves the bound above. CONDITIONED ON
#                                THE DETECTOR over the range it retires (24RUN-P13) — while that is red the
#                                bare form refuses and names what it refused over, and the only way through
#                                is to name EVERY residue in the range. Refusing outright would be
#                                permanent: a repair cannot take the commit out of history.
#   --exam-mark <name>           create that residue, by this runner's own temp-commit path, so the marker
#                                cannot drift in one of the two places unobserved.
#
# WHY --verify-applies EXISTS, and why --verify-coverage is DOWNSTREAM of it (OPEN-FINDINGS 24STAGE-P5,
# builder hole H-p4-5; authorised in REVIEW-24STAGE-P4-24SWEEP-P3-accept.md §5). A mutant's mutation is a
# COPY OF A PRODUCT LINE, so a fix that changes that line stops the mutant applying — and then the gate it
# certified is certified by nothing. Nothing re-ran the mutants when their product file moved, and
# --verify-coverage could not notice, because it counted FILES: a rotted mutant is a file.
#
# MEASURED TWICE, one round apart. Reviewer pass: THREE certified mutants stopped applying and the uncovered
# tally was 36 before and 36 after. Builder pass 24STAGE-P5: SIX stopped applying (four in
# gates/zeroize-shred, whose anchors are the two lines obligation 5 necessarily rewrites; one on the boot
# sweep's call shape; one whose guard COUNTS an idiom the fix legitimately introduced a second instance of)
# — and `just mutants` reported 39 before and 39 after, item for item.
#
# So coverage now keys on the same thing --apply-all runs, and on whether it still LANDS: one list, checked
# one way. Two lists is the 24TRIP-P6 defect (an index and an execution that can drift), and this is the
# mechanism that would have caught g13j's 39 silent commits.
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

# --- THE EXAM'S OWN RESIDUE (OPEN-FINDINGS 24RUN-P11) -------------------------------------------
#
# apply_one puts a mutation in front of `go test` by COMMITTING it and resetting afterwards. Anything
# between those two — ^C, SIGPIPE, a CI timeout, a session limit, two runs racing — leaves a commit
# AUTHORED TO MAKE A GATE RED sitting on main. 24RUN-P3 records the working-tree half of this and
# states the interim mitigation: "check `git status` after any interrupted pass." THAT MITIGATION
# NAMES THE ONE CHANNEL THAT CANNOT SEE THIS ONE. The runner does not leave the mutation dirty; it
# commits it and moves HEAD, so `git status` reports CLEAN and the next round commits honest work on
# top. It happened here on 2026-07-31 — main parked on a temp-mutant of the justfile that made
# `just tripwire` unable to carry a failure, printing "deterministic subset GREEN" while mutated.
#
# So the marker has ONE definition, written by the temp-commit and read by the detector, and
# --exam-mark is that same path rather than a second implementation of it: a marker that drifts in
# one place and not the other must BREAK gates/D0's G0.3q rather than rot it in silence.
exam_marker_prefix='temp-mutant '
exam_marker() { printf '%s%s' "${exam_marker_prefix}" "$1"; }

# $1 root · $2 mutant name · $3 the path list, word-split exactly as it was when this was inline.
exam_temp_commit() {
  etc_root="$1"; etc_name="$2"; etc_paths="$3"
  ( cd "${etc_root}" && git add -- ${etc_paths} \
      && git commit --no-verify -q -m "$(exam_marker "${etc_name}")" -- ${etc_paths} )
}

# --- THE BOUND (OPEN-FINDINGS 24RUN-P12) --------------------------------------------------------
#
# THE HEAD-ONLY BOUND WAS DESTROYED BY THE DETECTOR'S OWN CALLER. The bound was stated deliberately
# and justified on the ground that the consumer is a guard which refuses to START a round — which
# assumes the residue SURVIVES TO THE NEXT ROUND START. It does not: drive.sh commits at the reviewer
# stage and again at the prover stage, IN THE SAME ROUND, so HEAD moves off the residue before the
# guard can be asked again. MEASURED at 4be26bf8: --exam-mark → rc=1; one honest commit → rc=0, while
# `git show HEAD:.exam-residue` still returned the payload. AND IT HAPPENED HERE — cf0d1d0a was
# buried by 9591c320, carrying a mutation that made rot silently UNDER-report tree-wide.
#
# So the question is asked over a RANGE. The range is the whole design problem, because both obvious
# answers are measurably wrong in THIS repository:
#
#   HEAD-only          is the defect above.
#   the whole ancestry  is PERMANENTLY RED here: cf0d1d0a is in main's ancestry and history is not
#                       being rewritten. A guard that can never go green is a guard everyone learns
#                       to pass with --force.
#
# The answer is a LAST RECORDED CLEAN POINT, moved by a deliberate act (--exam-clear) and by nothing
# else. It lives in the git directory, NOT in the tree: recording it must not be a commit, or the act
# of closing an incident lands inside the very history being scanned, and the loop's own `git add`
# stages would sweep it. It is per-clone, and that is the honest scope — "this clone has been
# inspected and declared clean" is not a fact about the project.
#
# ABSENCE OF A CLEAN POINT IS NOT CLEANLINESS. With none recorded — a fresh clone, a wiped git dir, a
# renamed file, a value that no longer resolves — the scan widens to the WHOLE history rather than
# narrowing to nothing. Fail-safe for the thing the detector exists to find; the escape is an act.
exam_clean_point_file() {
  ecpf_dir="$(cd "${root}" && git rev-parse --absolute-git-dir 2>/dev/null)"
  [ -n "${ecpf_dir}" ] || return 1
  printf '%s/exam-clean-point' "${ecpf_dir}"
}

# The WORKTREE marker (24EXAM-P5). A companion to the clean point above and in the same place — the git
# directory, per-clone, never tracked, never committed. mutant_applies writes it (the mutant's name) BEFORE
# a mutation goes live in the working tree and removes it only on a CONFIRMED restore, so a kill or a failed
# restore at any point leaves it. It is how the residue detector answers over the WORKTREE as well as the
# history: committed and uncommitted residue are one incident in two states.
exam_worktree_marker_file() {
  ewmf_dir="$(cd "${root}" && git rev-parse --absolute-git-dir 2>/dev/null)"
  [ -n "${ewmf_dir}" ] || return 1
  printf '%s/exam-worktree-active' "${ewmf_dir}"
}

# THE ACT, WITH ONE DEFINITION (OPEN-FINDINGS 24EXAM-P6, prover pass 155). The paragraph above says "the
# runner leaves a marker on such an apply" as a fact about THE RUNNER. It was true of ONE runner:
# mutant_applies (--verify-applies) wrote it inline, and apply_one — what --apply, --apply-all and
# --apply-live call, i.e. the path every mutant certification and every acceptance in this project takes —
# wrote nothing at all. So an interrupted certification was invisible to --exam-residue and to the
# pre-commit hook that consults it, which is prover pass 154's end state exactly: a mutated tracked file
# sitting uncommitted with every guard reading EXIT=0.
#
# The claim is now true of both because there is ONE act, named, and every path that puts a mutation in the
# working tree calls it. A census of the writes is a census of the callers of this function, which is a
# question that can be asked of one name — the previous shape was four inline lines in one function and a
# silence in the other, and a silence is not something a reader can grep for.
#
# CLEARED ONLY ON A CONFIRMED RESTORE, at every call site. A marker that outlives its mutation is worse than
# none: it flags every legitimate commit afterwards and everyone learns to ignore the detector. A marker that
# is cleared unconditionally is worse still — it is cleared precisely on the paths where the mutation is
# still in the tree.
exam_worktree_mark() {
  ewm_marker="$(exam_worktree_marker_file 2>/dev/null)" || ewm_marker=""
  [ -n "${ewm_marker}" ] || return 0
  printf '%s\n' "${1:-(unnamed)}" > "${ewm_marker}"
  return 0
}

exam_worktree_unmark() {
  ewu_marker="$(exam_worktree_marker_file 2>/dev/null)" || ewu_marker=""
  [ -n "${ewu_marker}" ] || return 0
  rm -f "${ewu_marker}"
  return 0
}

# The recorded clean point, or EMPTY. Empty means "no bound", never "clean" — see above. A recorded
# value that does not resolve to a commit in THIS repository is treated as absent for the same
# reason: a stale or forged bound must widen the scan, not silence it.
exam_clean_point() {
  ecp_file="$(exam_clean_point_file)" || return 0
  [ -f "${ecp_file}" ] || return 0
  ecp_rec="$(tr -d ' \t\n\r' < "${ecp_file}" 2>/dev/null)"
  [ -n "${ecp_rec}" ] || return 0
  ecp_ok="$(cd "${root}" && git rev-parse --verify --quiet "${ecp_rec}^{commit}" 2>/dev/null)"
  [ -n "${ecp_ok}" ] || return 0
  printf '%s' "${ecp_ok}"
}

# --exam-residue — exit 1 iff an interrupted exam's residue has entered this repository's history
# SINCE THE LAST RECORDED CLEAN POINT, naming every one it finds.
#
# It asks the REPOSITORY, never `git status`: the residue lives in a commit and the worktree is clean
# (24RUN-P11, and that is still the whole finding). It asks a RANGE, never HEAD alone (24RUN-P12).
# Exit 0 = clean, 1 = residue, 2 = the question could not be answered — and 2 is never read as 0.
#
# THE QUESTION HAS ONE DEFINITION AND TWO CONSUMERS (24RUN-P13). exam_residue_scan is that
# definition: --exam-residue RENDERS its answer, and --exam-clear is CONDITIONED on it. The two
# alternatives are both defects this unit has already recorded — exam_clear asking its own, narrower
# question (that is the row) and exam_clear parsing this one's RENDERING (three separate defects
# whose root was comparing a rendering instead of the thing rendered).
#
# It publishes its findings in SHELL VARIABLES rather than on stdout: `er_hits` (one "<sha>
# <subject>" line per residue, empty when clean), `er_scope`, `er_head`. POSIX sh has no other way
# to hand a caller a list, and the caller rule that follows from it is absolute: A CALLER MAY NOT
# WRAP THIS IN `$( )`, because a command substitution is a subshell and every finding would be
# discarded at the closing paren. Exit 0 = answered (look at er_hits), 2 = could not answer.
exam_residue_scan() {
  er_hits=""
  er_scope="an empty history"
  er_head="$(cd "${root}" && git rev-parse --verify --quiet HEAD 2>/dev/null)"
  if [ -z "${er_head}" ]; then
    # No commits at all. Nothing can have been buried in an empty history, and this is the one
    # honest "clean" that does not depend on a bound.
    return 0
  fi

  er_bound="$(exam_clean_point)"
  if [ -n "${er_bound}" ]; then
    er_range="${er_bound}..HEAD"
    er_scope="the commits since the last recorded clean point (${er_bound})"
  else
    er_range="HEAD"
    er_scope="THE WHOLE HISTORY — no clean point has ever been recorded in this clone"
  fi

  # THE LINE BELOW CARRIES THE HEAD-vs-HISTORY DECISION, and it is the one an exam mutant must
  # perturb to keep 24RUN-P11's property honest: it is both the REPOSITORY read (rather than the
  # worktree) and the RANGE read (rather than HEAD alone).
  er_log="$(cd "${root}" && git log --format='%H %s' "${er_range}" 2>&1)"
  er_rc=$?
  if [ "${er_rc}" -ne 0 ]; then
    echo "mutants: --exam-residue could not read this repository's history (git exit ${er_rc})." >&2
    echo "         REFUSING TO ANSWER. This is not 'clean' — a detector that cannot run is not a" >&2
    echo "         detector, and the quiet version of that is the one this project keeps paying for." >&2
    printf '%s\n' "${er_log}" >&2
    return 2
  fi

  # BOTH LOOPS READ FROM A HERE-DOCUMENT RATHER THAN A PIPE OR A COMMAND SUBSTITUTION, and neither is
  # a style choice. (1) An unquoted `case` pattern's `)` inside `$( … )` is MIS-PARSED by bash 3.2,
  # which is /bin/sh on this platform — and `sh -n` does NOT catch it, because the body of a command
  # substitution is not parsed until it is executed. MEASURED: `sh -n` clean, every call
  # `syntax error`. That is a validity check that passes over a file which cannot run. (2) A `while`
  # on the right of a pipe runs in a SUBSHELL, so anything it accumulates is discarded at the `done`.
  er_hits=""
  while IFS= read -r er_line; do
    case "${er_line#* }" in
      "${exam_marker_prefix}"*) er_hits="${er_hits}${er_line}
" ;;
    esac
  done <<EOF
${er_log}
EOF

  # THE WORKTREE HALF (24EXAM-P5). The history read above is blind to an un-restored mutant sitting
  # UNCOMMITTED in the working tree: the runner mutates the tree, and an interruption before restore leaves
  # ` M product.go` with no commit — which `git status` shows, which a G0.5-class gate goes RED against, and
  # which the history-only scan (24RUN-P11) could not see. The runner leaves a marker on such an apply
  # (exam_worktree_marker_file); the detector answers over the UNION. A marker OVER A DIRTY tree is live
  # residue; a marker over a CLEAN tree is stale (the mutation was restored, the marker outlived it) and is
  # cleared here so it cannot false-flag legitimate later work.
  er_worktree=""
  ewm="$(exam_worktree_marker_file)" || ewm=""
  if [ -n "${ewm}" ] && [ -f "${ewm}" ]; then
    if [ -n "$(cd "${root}" && git status --porcelain --untracked-files=no 2>/dev/null)" ]; then
      er_worktree="$(cat "${ewm}" 2>/dev/null)"
      [ -n "${er_worktree}" ] || er_worktree="(unnamed)"
    else
      rm -f "${ewm}"
    fi
  fi
  return 0
}

exam_residue() {
  exam_residue_scan || return $?
  { [ -n "${er_hits}" ] || [ -n "${er_worktree:-}" ]; } || return 0

  if [ -n "${er_worktree:-}" ]; then
    echo "EXAM RESIDUE (WORKING TREE): an interrupted exam left a mutation UNCOMMITTED in the working tree."
    echo "  mutant:  ${er_worktree}"
    echo "  \`git status\` shows it and a G0.5-class gate is RED against it, but a history-only scan is blind"
    echo "  to it (24EXAM-P5). Restore the mutated file(s) deliberately — e.g. \`git checkout -- <file>\` — which"
    echo "  clears this marker on the next scan; then re-run. Do NOT \`git add -A\`: it would bury the mutation."
  fi
  [ -n "${er_hits}" ] || return 1

  echo "EXAM RESIDUE: an interrupted exam's temp-commit is IN THIS REPOSITORY'S HISTORY."
  echo "  scanned: ${er_scope}"
  while IFS= read -r er_line; do
    [ -n "${er_line}" ] || continue
    er_sha="${er_line%% *}"
    er_subj="${er_line#* }"
    er_name="${er_subj#"${exam_marker_prefix}"}"
    if [ "${er_sha}" = "${er_head}" ]; then
      echo "  commit:  ${er_sha}   (and it is HEAD)"
    else
      echo "  commit:  ${er_sha}   (BURIED — honest work has been committed on top of it)"
    fi
    echo "  subject: ${er_subj}"
    echo "  mutant:  ${er_name}"
  done <<EOF
${er_hits}
EOF
  echo "  \`git status\` is clean and will stay clean; that is the finding, not a symptom."
  echo "  Inspect each (\`git show <commit>\`) before undoing it — they carry real mutations."
  echo "  A repair cannot remove them from history, so when the tree HAS been repaired, close the"
  echo "  incident by NAMING every one of them (a bare --exam-clear refuses while this is red):"
  echo "      sh scripts/mutants.sh --exam-clear --dismiss <sha> [<sha>…]"
  return 1
}

# Renders the residue records held in $1 (exam_residue_scan's "<sha> <subject>" lines), indented by
# $2. Only the RENDERING is duplicated from exam_residue above; the DECISION has one definition and
# that is the part that must never be written twice.
exam_render_hits() {
  erh_list="$1"; erh_pad="$2"
  while IFS= read -r erh_line; do
    [ -n "${erh_line}" ] || continue
    erh_subj="${erh_line#* }"
    echo "${erh_pad}${erh_line%% *}"
    echo "${erh_pad}  subject: ${erh_subj}"
    echo "${erh_pad}  mutant:  ${erh_subj#"${exam_marker_prefix}"}"
  done <<EOF
${erh_list}
EOF
}

# --exam-clear [--dismiss <sha>…] — record HEAD as the last known clean point. The deliberate act,
# and the ONLY thing that moves the bound.
#
# IT IS CONDITIONED ON THE DETECTOR, OVER THE RANGE IT IS ABOUT TO RETIRE (24RUN-P13). It used to
# decide by reading `git log -1 --format=%s` — HEAD's subject, ONE COMMIT WIDE — while exam_residue,
# eighty lines above it in this same file, already computed the answer over the bounded range and
# was not called. So the refusal guarded the state a bare `git log --oneline -1` already reveals and
# stood down for the state `git status` cannot see, which is the only state the detector exists for.
# The comment that used to sit here said "it cannot stop someone committing on top and then clearing
# — NOTHING CAN". That was false, and the thing that can was in the same file. It has already run
# live in this repository: .git/exam-clean-point = 6b415e85 with cf0d1d0a in its ancestry, cleared
# over a buried residue without a word. That clear was sound only because the repair had been
# verified by hand first; the tool required none of it.
#
# A BLANKET "REFUSE WHILE RED" IS NOT THE PROPERTY AND IS NOT BUILT HERE. A repair cannot remove the
# residue commit from history — main is not being rewritten — so at the moment the tree is actually
# fixed the detector is STILL red. A clear that merely refused while red could never close any
# incident, in any clone, ever, and a guard that can never go green is one everyone learns to pass
# with --force. Hence --dismiss: the escape exists, and it costs NAMING EVERY residue the new bound
# will retire. Naming some is not naming every, or whatever the operator happened to look at
# licenses the one they never saw.
#
# THE HEAD REFUSAL STAYS ABSOLUTE AND --dismiss MAY NOT REACH IT. Declaring the mutation you are
# standing on inspected is the control-that-cannot-fail shape; repair first, then dismiss. A widened
# control that quietly deletes the narrow one it replaces is this project's recorded failure mode,
# so the narrow one is still here, first, and unconditional.
exam_clear() {
  # --- what the operator named -------------------------------------------------------------------
  # A leading and trailing newline are load-bearing: membership is tested by matching "\n<sha>\n",
  # so a bare sha can never match a prefix of a longer one.
  ec_dismiss="
"
  ec_named_count=0
  ec_mode=""
  for ec_arg in "$@"; do
    case "${ec_arg}" in
      --dismiss)
        ec_mode="dismiss"
        ;;
      -*)
        echo "mutants: --exam-clear does not understand ${ec_arg}. Refusing to report success —" >&2
        echo "         an unrecognised argument on the act that CLOSES an incident is the one place" >&2
        echo "         a typo must not be read as a plain --exam-clear." >&2
        return 2
        ;;
      *)
        if [ "${ec_mode}" != "dismiss" ]; then
          echo "mutants: --exam-clear takes no bare arguments (got ${ec_arg}); commits are named" >&2
          echo "         after --dismiss. Refusing to report success." >&2
          return 2
        fi
        # Resolved to a full sha HERE, so that an abbreviation the operator read out of the
        # detector's own report is accepted and an unresolvable one is refused rather than silently
        # accounting for nothing.
        ec_full="$(cd "${root}" && git rev-parse --verify --quiet "${ec_arg}^{commit}" 2>/dev/null)"
        if [ -z "${ec_full}" ]; then
          echo "mutants: --exam-clear --dismiss ${ec_arg} does not resolve to a commit in this" >&2
          echo "         repository. Refusing to report success." >&2
          return 2
        fi
        ec_dismiss="${ec_dismiss}${ec_full}
"
        ec_named_count=$((ec_named_count + 1))
        ;;
    esac
  done
  if [ "${ec_mode}" = "dismiss" ] && [ "${ec_named_count}" -eq 0 ]; then
    echo "mutants: --exam-clear --dismiss needs at least one commit to name. A dismissal that names" >&2
    echo "         nothing is exactly the blanket escape this refuses to be." >&2
    return 2
  fi

  ec_file="$(exam_clean_point_file)"
  if [ -z "${ec_file}" ]; then
    echo "mutants: --exam-clear cannot locate this repository's git directory, so there is nowhere" >&2
    echo "         to record a clean point. Refusing to report success." >&2
    return 2
  fi
  ec_head="$(cd "${root}" && git rev-parse --verify --quiet HEAD 2>/dev/null)"
  if [ -z "${ec_head}" ]; then
    echo "mutants: --exam-clear needs a commit to record and HEAD does not resolve." >&2
    return 2
  fi
  ec_subject="$(cd "${root}" && git log -1 --format=%s 2>/dev/null)"
  case "${ec_subject}" in
    "${exam_marker_prefix}"*)
      echo "mutants: --exam-clear REFUSES — HEAD is itself an interrupted exam's temp-commit." >&2
      echo "         subject: ${ec_subject}" >&2
      echo "         Repair the tree first. A clean point recorded here would declare the mutation" >&2
      echo "         clean rather than remove it, which is a control that cannot fail." >&2
      return 1
      ;;
  esac

  # THE CONDITIONING. The same question --exam-residue answers, over the same range this clean point
  # is about to retire — not HEAD's subject, not the worktree. Called directly and never inside
  # `$( )`: a subshell would discard er_hits and this would silently become an unconditional clear.
  exam_residue_scan
  ec_scan_rc=$?
  if [ "${ec_scan_rc}" -ne 0 ]; then
    echo "mutants: --exam-clear REFUSES — the detector could not answer (exit ${ec_scan_rc}), so" >&2
    echo "         nothing is known about the range this clean point would retire. 'Cannot answer'" >&2
    echo "         WIDENS the refusal; reading it as 'clean' is the quiet failure this whole" >&2
    echo "         mechanism exists to stop." >&2
    return 2
  fi

  ec_unnamed=""
  ec_retired=""
  while IFS= read -r ec_line; do
    [ -n "${ec_line}" ] || continue
    case "${ec_dismiss}" in
      *"
${ec_line%% *}
"*)
        ec_retired="${ec_retired}${ec_line}
" ;;
      *)
        ec_unnamed="${ec_unnamed}${ec_line}
" ;;
    esac
  done <<EOF
${er_hits}
EOF

  if [ -n "${ec_unnamed}" ]; then
    echo "mutants: --exam-clear REFUSES — the detector is RED over the range this clean point would" >&2
    echo "         retire, and these residues are NOT accounted for:" >&2
    exam_render_hits "${ec_unnamed}" "           " >&2
    echo "         scanned: ${er_scope}" >&2
    echo "         Recording the bound here would declare them inspected, which is the whole of" >&2
    echo "         what a clean point means, on commits nobody has looked at." >&2
    echo "         Inspect each (\`git show <commit>\`) and repair the tree. The repair cannot remove" >&2
    echo "         them from history, so then close the incident by naming every one:" >&2
    echo "             sh scripts/mutants.sh --exam-clear --dismiss <sha> [<sha>…]" >&2
    return 1
  fi

  if ! printf '%s\n' "${ec_head}" > "${ec_file}"; then
    echo "mutants: --exam-clear could not write ${ec_file}" >&2
    return 1
  fi
  echo "EXAM CLEAN POINT RECORDED: ${ec_head}"
  echo "  subject: ${ec_subject}"
  if [ -n "${ec_retired}" ]; then
    echo "  DISMISSED — named by this act, and therefore declared inspected:"
    exam_render_hits "${ec_retired}" "    "
    echo "  Nothing durable records who dismissed these, when, or why: this output is the only"
    echo "  artefact there is, so keep it with the round it belongs to."
  fi
  echo "  --exam-residue now asks about the commits AFTER this one. Anything already in the"
  echo "  ancestry is declared inspected — which is what makes the bound a decision and not a"
  echo "  default. It lives in the git directory, so it is per-clone and is never committed."
  return 0
}

# --exam-mark <name> — create that residue, exactly as an interruption leaves it.
#
# It exists so the round trip is gateable at all: the residue is made by the SAME temp-commit path
# the exam uses, so the two markers cannot drift apart unobserved.
exam_mark() {
  em_name="${1:-}"
  if [ -z "${em_name}" ]; then
    echo "usage: mutants.sh --exam-mark <mutant-name>" >&2
    return 2
  fi
  em_before_dirty="$(cd "${root}" && git status --porcelain)"
  if [ -n "${em_before_dirty}" ]; then
    echo "mutants: --exam-mark refuses to run on a dirty tree. The state it reproduces is the" >&2
    echo "         COMMITTED one (24RUN-P11), which is defined by the worktree being clean; starting" >&2
    echo "         from a dirty tree would reproduce 24RUN-P3 instead and prove something else." >&2
    printf '%s\n' "${em_before_dirty}" >&2
    return 2
  fi
  em_head="$(cd "${root}" && git rev-parse HEAD)"
  printf 'an interrupted exam left this behind: %s\n' "${em_name}" >> "${root}/.exam-residue"
  exam_temp_commit "${root}" "${em_name}" ".exam-residue"

  em_new="$(cd "${root}" && git rev-parse HEAD)"
  if [ "${em_new}" = "${em_head}" ]; then
    echo "mutants: --exam-mark did not move HEAD (git busy, or a stale .git/index.lock?). The residue" >&2
    echo "         this reproduces lives in a COMMIT, so nothing was reproduced." >&2
    return 1
  fi
  em_after_dirty="$(cd "${root}" && git status --porcelain)"
  if [ -n "${em_after_dirty}" ]; then
    echo "mutants: --exam-mark left the worktree DIRTY, so it did NOT reproduce 24RUN-P11." >&2
    printf '%s\n' "${em_after_dirty}" >&2
    return 1
  fi
  echo "EXAM RESIDUE CREATED: ${em_new}  $(exam_marker "${em_name}")"
  echo "  the worktree is clean, which is the whole point — \`git status\` cannot see this."
  return 0
}

# --exam-mark-worktree <name> [<tracked-file>] — create WORKTREE residue, as an interruption BEFORE restore
# leaves it: a tracked file mutated and UNcommitted, plus the marker mutant_applies would have written. The
# worktree companion to --exam-mark (the COMMITTED form), so the state --exam-residue's worktree half reads
# has ONE definition and the gate for it cannot drift from the runner.
exam_mark_worktree() {
  emw_name="${1:-}"
  emw_file="${2:-gates/D0/fixtures/g99-synthetic-target.txt}"
  if [ -z "${emw_name}" ]; then
    echo "usage: mutants.sh --exam-mark-worktree <mutant-name> [<tracked-file>]" >&2
    return 2
  fi
  emw_marker="$(exam_worktree_marker_file)" || {
    echo "mutants: --exam-mark-worktree cannot locate the git directory." >&2
    return 2
  }
  if [ ! -f "${root}/${emw_file}" ]; then
    echo "mutants: --exam-mark-worktree needs a tracked file to dirty; ${emw_file} is absent." >&2
    return 2
  fi
  printf '\n# 24EXAM-P5 worktree-residue probe (%s) — an un-restored mutant\n' "${emw_name}" >> "${root}/${emw_file}"
  # Through the shared act (24EXAM-P6), so that "every marker write in this file is a call to
  # exam_worktree_mark" is a property a reader can check by grepping ONE name. The locate check above stays:
  # this path is a fixture and must fail LOUDLY when it cannot produce the state it promises, whereas the
  # runners' marks are best-effort beside a mutation that is going live either way.
  exam_worktree_mark "${emw_name}"
  echo "WORKTREE EXAM RESIDUE CREATED: ${emw_name}"
  echo "  ${emw_file} is dirty and UNCOMMITTED, and the marker records the interrupted apply — the state"
  echo "  --exam-residue's worktree half must catch and a history-only scan cannot."
  return 0
}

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

# refuse_on_index_lock is the precondition for anything that WRITES to the tree. restore_tree's git
# checkout needs the index, and a restore that cannot run leaves a mutation LIVE in the working tree —
# which is the one outcome none of these modes may produce. Same refusal, same reasoning, as apply_all's.
refuse_on_index_lock() {
  ril_lock="${root}/.git/index.lock"
  [ -e "${ril_lock}" ] || return 0
  echo "mutants: ${ril_lock} exists — another git process, or a stale lock. Refusing to run:" >&2
  echo "        this mode applies mutations and must be able to restore them." >&2
  return 2
}

# mutant_applies is the APPLY-ONLY check: does this mutant still find the thing it targets? It applies the
# mutation, asserts it landed and changed something outside its own gate dir, and restores. IT RUNS NO
# GATE and returns no verdict about RED — that is --apply-all's job and it costs minutes; this costs one
# perl and two git calls.
#
# The three ways a mutant can be rotted are kept apart, because they need different repairs. ALL THREE ARE
# NOW DISQUALIFYING, which for one round the third was not:
#   ROTTED (1) the script exited non-zero — its anchor, its post-check or its guard no longer matches.
#              This is the measured rot mode, all six of 24STAGE-P5's and all three of the round before.
#   SELF   (1) it modified the gate dir it certifies — theatre, refused exactly as in apply_one.
#   NO-OP  (3) it exited 0 and changed nothing. A DISQUALIFICATION FROM COVERAGE as of 2026-07-30, with a
#              distinct exit code kept because it needs a distinct repair: a rotted mutant needs a new
#              anchor, a no-op needs a mutation.
#
# And a fourth state, which is NOT a fact about the mutant at all (2026-07-30, 24RUN-P4):
#   DAMAGE (4) the mutation was applied and the tree DID NOT COME BACK. See tree_sig and restore_tree.
#              It outranks all three above — a rotted mutant that also ate a tracked file is reported as
#              the tree damage, because that is the one of the two facts that is losing source right now.
#
# WHY IT IS AN EXIT CODE AND NOT JUST A MESSAGE, and this is the whole of 24RUN-P4's last clause: the
# caller of record is applies_cached, which sends this function's ENTIRE output — stdout and stderr — to a
# per-mutant log file that verify_applies reads back ONLY WHEN THE MUTANT'S RC IS NON-ZERO. So a destructive
# restore under a SUCCEEDING mutant printed its diagnostic into a temp file nobody opens. Making the damage
# a non-zero rc is not a second way of saying it; it is what routes it to a reader, and it denies the clean
# verdict in the same move.
#
# WHY IT WAS NOT, AND WHY IT NOW IS. `--apply-all` always refused a no-op outright, but COVERAGE — the check
# that decides whether a gate is certified by anything — exempted it, and the exemption was not a judgement.
# gates/D0's G0.3b certifies the COVERED direction of --verify-coverage with a synthetic mutant, and that
# mutant was `#!/bin/sh` + `exit 0`: a no-op by construction, in an untracked scratch dir, so no mutation it
# wrote could have shown up in `git diff HEAD` either. Making a no-op disqualifying RED THAT GATE.
#
# So THE LAST CARVE-OUT FOR *a mutant that mutates nothing and reports success* — docs/04 #3, and the defect
# this mechanism exists to catch — was sitting inside the mechanism built to catch it. The builder measured
# that and recorded it three times (H-p5-6, H-r8-3, H-r9-7) naming the one line that would unblock it, and
# could not make the change: gates/ is not the builder's (docs/03 §3). The reviewer landed it at ee0a5262 —
# G0.3b's synthetic mutant now performs a REAL mutation of a TRACKED fixture
# (gates/D0/fixtures/g99-synthetic-target.txt) which restore_tree puts back. This is the other half.
# Echoes one line per mutant on stdout; returns 0 when the mutation still lands.
mutant_applies() {
  ma_msh="$1"
  ma_name="$(basename "${ma_msh}")"
  ma_pkg="$(cd "$(dirname "${ma_msh}")/.." 2>/dev/null && pwd)"
  if [ ! -f "${ma_msh}" ] || [ -z "${ma_pkg}" ]; then
    echo "  ${ma_name}: mutant script not found"
    return 2
  fi
  ma_unit="${ma_pkg#${root}/}"
  ma_esc="$(printf '%s' "${ma_unit}" | sed 's/[][^$.*\/]/\\&/g')"

  ma_head="$(cd "${root}" && git rev-parse HEAD)"
  ma_snap="$(mktemp -d)"
  snapshot_dirty "${ma_snap}"
  # The tree as it was handed to us. Taken AFTER the snapshot, so the two describe the same instant.
  ma_sig="$(tree_sig)"
  ma_pre="$(cd "${root}" && git diff HEAD | git hash-object --stdin)"
  ma_dmg=0
  # 24EXAM-P5: mark that a mutation is about to be LIVE in the working tree, so an interruption before
  # the restore below leaves a marker --exam-residue reads. Removed only on a CONFIRMED restore (each
  # branch, while ma_dmg is still 0); a kill or a failed restore leaves it, which is the whole point.
  # 24EXAM-P6: through the shared act, not inline — apply_one marks through the same two functions, and
  # that is the whole of the repair (this call site's BEHAVIOUR is unchanged; its DEFINITION moved).
  exam_worktree_mark "${ma_name}"

  ma_out="$(cd "${root}" && sh "${ma_msh}" 2>&1)"
  ma_rc=$?
  if [ "${ma_rc}" -ne 0 ]; then
    echo "  ${ma_name}: ROTTED — the mutation no longer applies to the source it targets."
    printf '%s\n' "${ma_out}" | head -4 | sed 's/^/           /'
    restore_tree "${ma_head}" "${ma_snap}" "${ma_sig}" || ma_dmg=1
    rm -rf "${ma_snap}"
    [ "${ma_dmg}" -eq 0 ] && exam_worktree_unmark
    # DAMAGE outranks ROT: a mutant that half-applied and then could not be undone is losing source now,
    # and "re-author this mutant" is not the instruction the reader needs first.
    if [ "${ma_dmg}" -eq 1 ]; then
      echo "  ${ma_name}: TREE NOT RESTORED (and the mutant is also ROTTED) — see the restore_tree report."
      return 4
    fi
    return 1
  fi

  ma_changed="$(cd "${root}" && git diff HEAD --name-only --no-renames)"
  ma_self="$(printf '%s\n' "${ma_changed}" | grep "^${ma_esc}/")"
  if [ -n "${ma_self}" ]; then
    echo "  ${ma_name}: SELF-MUTATION — it modified the gate dir it certifies (${ma_unit}). Certifies nothing."
    restore_tree "${ma_head}" "${ma_snap}" "${ma_sig}" || ma_dmg=1
    rm -rf "${ma_snap}"
    [ "${ma_dmg}" -eq 0 ] && exam_worktree_unmark
    if [ "${ma_dmg}" -eq 1 ]; then
      echo "  ${ma_name}: TREE NOT RESTORED (and the mutant is also SELF-MUTATING) — see above."
      return 4
    fi
    return 1
  fi

  ma_post="$(cd "${root}" && git diff HEAD | git hash-object --stdin)"
  restore_tree "${ma_head}" "${ma_snap}" "${ma_sig}" || ma_dmg=1
  rm -rf "${ma_snap}"
  [ "${ma_dmg}" -eq 0 ] && exam_worktree_unmark
  # Asked BEFORE the no-op question and before the success line, because either of those is a verdict about
  # the mutant and there is no verdict to give about a mutant whose tree did not come back.
  if [ "${ma_dmg}" -eq 1 ]; then
    echo "  ${ma_name}: TREE NOT RESTORED — the mutation applied cleanly and the restore did not undo it."
    echo "           This mutant certifies nothing here, and the tree needs repairing before anything else"
    echo "           in this pass can be believed. See the restore_tree report above."
    return 4
  fi
  if [ "${ma_pre}" = "${ma_post}" ]; then
    echo "  ${ma_name}: NO-OP — it exited 0 and changed nothing. A mutant that mutates nothing certifies"
    echo "           nothing, so it does not count as coverage. The repair is a MUTATION, not a new anchor:"
    echo "           an anchor that no longer matches exits non-zero and is reported as ROTTED instead."
    return 3
  fi
  echo "  ${ma_name}: applies"
  return 0
}

# applies_cached answers mutant_applies once per pass. The cache is what lets verify_coverage consult the
# apply check for every gate it judges without applying the same mutant a dozen times — and, more
# importantly, what makes coverage and the rot sweep ONE list rather than two that can drift.
#
# BOTH BRANCHES SURFACE THE OUTPUT WHEN THE MUTANT FAILS, and that is 24RUN-P4's last clause applied to the
# branch it did not name. The cached branch below writes to a log verify_applies reads back on a non-zero
# rc; the uncached branch used to send stdout AND stderr to /dev/null unconditionally, so if it ever ran it
# would swallow the tree-destruction report entirely — the same defect, one branch over, and worse. It is
# unreachable from this file today (every caller sets ap_cache), which is exactly the condition under which
# the other one went unnoticed: a hole nobody walks through is still a hole, and this function is one
# `applies_cached` call away from a future caller that does not set the cache.
applies_cached() {
  ac_msh="$1"
  if [ -z "${ap_cache:-}" ]; then
    ac_out="$(mutant_applies "${ac_msh}" 2>&1)"
    ac_urc=$?
    if [ "${ac_urc}" -ne 0 ]; then
      printf '%s\n' "${ac_out}"
    fi
    return "${ac_urc}"
  fi
  ac_key="${ap_cache}/$(printf '%s' "${ac_msh}" | git hash-object --stdin)"
  if [ -f "${ac_key}" ]; then
    return "$(cat "${ac_key}")"
  fi
  mutant_applies "${ac_msh}" > "${ac_key}.log" 2>&1
  ac_rc=$?
  printf '%s\n' "${ac_rc}" > "${ac_key}"
  return "${ac_rc}"
}

# verify_applies is the standalone apply-only sweep: EVERY recorded mutant in the unit, whether or not any
# gate's coverage happens to rest on it. verify_coverage below consults the same cache, so a mutant is
# applied once per pass and judged one way.
verify_applies() {
  dir="$1"
  va_mut="${root}/${dir}/mutants"
  if [ ! -d "${va_mut}" ]; then
    echo "mutants: no mutants directory at ${va_mut}" >&2
    return 2
  fi
  refuse_on_index_lock || return 2
  va_fail=0
  va_n=0
  va_noop=0
  va_dmg=0
  for va_msh in "${va_mut}"/*.sh; do
    [ -f "${va_msh}" ] || continue
    va_n=$((va_n + 1))
    applies_cached "${va_msh}"
    case "$?" in
      0) ;;                                   # the mutation still lands
      3) va_noop=$((va_noop + 1)); va_fail=1; va_report=1 ;; # a no-op certifies nothing — 2026-07-30
      4) va_dmg=1; va_fail=1; va_report=1 ;;  # the tree did not come back — 2026-07-30, 24RUN-P4
      *) va_fail=1; va_report=1 ;;
    esac
    if [ "${va_report:-0}" -eq 1 ] && [ -n "${ap_cache:-}" ]; then
      cat "${ap_cache}/$(printf '%s' "${va_msh}" | git hash-object --stdin).log"
    fi
    va_report=0
    # A rot is a fact about one mutant and the sweep goes on to measure the rest. TREE DAMAGE IS NOT: the
    # next mutation would be applied to a tree that is already not what it was, so it would be measuring
    # something nobody asked about while adding to the damage. Stop, with a code of its own.
    if [ "${va_dmg}" -eq 1 ]; then
      echo "STOPPED in ${dir} after ${va_n} of the recorded mutants: THE WORKING TREE WAS NOT RESTORED."
      echo "This is not a coverage finding. It is lost source, and the remaining mutants in this unit were"
      echo "NOT run — so this sweep says nothing about them in either direction."
      return 4
    fi
  done
  if [ "${va_n}" -eq 0 ]; then
    echo "no runnable mutants in ${dir}"
    return 0
  fi
  if [ "${va_fail}" -ne 0 ]; then
    if [ "${va_noop}" -ne 0 ]; then
      echo "ROT in ${dir}: ${va_noop} recorded mutant(s) applied and MUTATED NOTHING (see above), so the"
      echo "gate they certified is certified by nothing — docs/04 #3 wearing a mutant's name."
    fi
    echo "ROT in ${dir}: a recorded mutant no longer applies, so the gate it certified is certified by"
    echo "nothing. Re-author it against the source as it now stands — this is the reviewer's file"
    echo "(docs/03-METHOD.md §3); the builder reports it and does not repair it."
    return 1
  fi
  echo "all ${va_n} recorded mutant(s) in ${dir} still apply"
  return 0
}

# gate_tests: print the names of the TOP-LEVEL `func Test…` declarations in one gate file, one per line.
# Exit 3 — and print nothing usable — if the file could not be scanned to the end.
#
# F-fd-2 (builder, standing since a027d83; recorded STANDS by REVIEW-24TRIP-P7-P8-P9 §, REVIEW-24TRIP-P10 §4
# and two REPORT-frontier-dry-*.md). `grep -c '^func Test'` counts a declaration written inside a RAW-STRING
# LITERAL, which is how this project writes a synthetic gate package. Its stated live-condition —
# *"latent; live the moment the per-GATE form generalises"* — WAS MET on 2026-07-29, when F-vc-1 deleted the
# `gate_count -eq 1` condition and the per-GATE rule started running in every directory.
#
# MEASURED at e575a185 with a go/parser oracle over all 143 `g*_test.go` files in the tree. Exactly ONE file
# disagrees with the old grep, and it is the one that writes a whole gate package as a literal:
#
#   gates/D0/g03d_runner_baseline_test.go   grep = 4   AST = 1
#     phantoms: TestA01Sound, TestA02AlreadyRed, TestA03Skips   (the synthetic fixture's own source)
#
# It is MASKED today and the mask is one rot deep, which is why this lands rather than waits: `g03d` carries
# an id, so `id_evidence` finds mutants/g03d-*.sh and the primary match short-circuits before the per-GATE
# scan ever reads the file. If either g03d mutant stops applying, gates/D0 reports MISSING for three gates
# THAT DO NOT EXIST, in the same line as one that does — and a coverage check that cries wolf gets its output
# skimmed, which is the argument F-vc-1 already wrote into this function.
#
# CORRECTED 2026-07-30 (F-r16-1, builder). The mechanism in that paragraph was wrong, and wrong in the
# direction that matters: `id_evidence` did not short-circuit on finding a `.sh`, it short-circuited on the
# `.gate` SIBLING (see that function's header). So the mask was not "one rot deep" — it was UNCONDITIONAL,
# because no rot could ever reach the per-GATE scan. The claim above is true again as of this commit, which
# is exactly why the lexer had to be in place first: fixing `id_evidence` is what makes this hazard live.
#
# WHY THIS IS A LEXER AND NOT A BACKTICK-PARITY TRACKER. The two directions are not symmetric: a phantom name
# can only ADD to `uncovered` (a false ACCUSATION), while a scanner that mis-tracks its state SKIPS a real
# declaration (a false COVER) — the failure this whole mechanism exists to prevent. A parity tracker was
# written first and MEASURED against real files in this tree, and it fails in the dangerous direction:
#
#   gates/retraction/g_ret_sweep_test.go:195   `"```"`   three backticks in an ORDINARY string
#   gates/D0/g09_finding_routing_test.go:19    an unpaired backtick inside a `// comment`
#   and on three minimal probes (a backtick in a comment / in a "…" string / as a '`' rune) the parity form
#   returned ZERO top-level tests where the AST returns one. Zero tests in a file reads as "nothing here to
#   certify" and the unit's coverage question is never asked.
#
# So the scan tracks the five states Go actually has — code, `//` comment, `/* */` comment, "…" string (with
# escapes), '…' rune, `…` raw string — and a line is a declaration only if it begins in CODE state.
#
# VALIDATED, not asserted: 143/143 files agree with go/parser, including g03d, and six adversarial probes
# (raw-string decoy, block-comment decoy, odd backtick in a comment, "```", '`' rune, escaped quote before a
# backtick) all match the AST. The unterminated-raw-string case exits 3 rather than guessing.
#
# CORRECTED 2026-07-31 (OPEN-FINDINGS 24MUT-P6, gates/D0 G0.3k, reviewer-gated). The state machine above was
# upgraded to AST grade and the ANCHOR was left at grep grade: a start-of-line anchor on the declaration
# carries an unstated SECOND condition — *and at column 0* — which is a property of gofmt, not of Go. A
# top-level declaration behind a tab is legal Go, is listed by `go test -list`, is targetable by `-run`, and
# the scan returned nothing for it. In a multi-gate-FILE directory a file the scan finds zero names in falls
# through with no entry recorded, so such a gate was not enumerated, not flagged, and read COVERED — the
# false-cover direction this function's header names as the one it exists to prevent. The anchor now admits
# leading blanks, in the test and in the extraction, which is what "top-level declaration" means in Go.
#
# AND THE VALIDATION ABOVE COULD NOT HAVE FOUND IT, which is the reusable half: every file in that corpus is
# gofmt'd, so the corpus cannot contain the counterexample, and the run would still have printed 143/143 the
# day the anchor broke. Ask what corpus a validation could not contain.
#
# RE-VALIDATED after this change, same oracle, every gate file in the tree — 156 of them now, not the 143 of
# the earlier run: 156/156 agree with go/parser. The widening added no phantom, and a phantom is the
# direction a widening fails in (a false ACCUSATION). And because that corpus still cannot hold the
# counterexample, the widening was measured a second time on a probe file written to be everything the
# corpus is not: a tab-indented declaration, a space-indented one, a tab between the keyword and the name, a
# declaration inside a raw string, one inside a block comment, one inside a line comment, and a METHOD whose
# name begins with Test. The scan returns the first three and the plain one, nothing else, and go/parser
# agrees exactly. The one construct go/parser accepts and this still cannot see is a declaration whose
# keyword and name are split across lines; that is recorded in REPORT-r19 as a known residual, measured
# rather than guessed at.
gate_tests() {
  awk '
    {
      line = $0
      # A declaration only counts if the scanner is in CODE state at the START of the line — that is the
      # whole of F-fd-2. Inside a raw string or a block comment, `func Test…` is text. Leading BLANKS are
      # not part of the question (24MUT-P6): Go does not require column 0, only gofmt does.
      if (state == "" && line ~ /^[[:blank:]]*func[[:blank:]]+Test/) {
        name = line
        sub(/^[[:blank:]]*func[[:blank:]]+/, "", name)
        sub(/[^A-Za-z0-9_].*$/, "", name)
        if (name != "") print name
      }
      n = length(line); i = 1
      while (i <= n) {
        c = substr(line, i, 1); d = substr(line, i+1, 1)
        if (state == "raw")   { if (c == "`")  state = "";  i++; continue }
        if (state == "block") { if (c == "*" && d == "/") { state = ""; i += 2; continue } i++; continue }
        if (state == "str")   { if (c == "\\") { i += 2; continue } if (c == "\"") state = ""; i++; continue }
        if (state == "rune")  { if (c == "\\") { i += 2; continue } if (c == "'"'"'") state = ""; i++; continue }
        if (c == "/" && d == "/") break   # a line comment: nothing later on the line can change the state
        if (c == "/" && d == "*") { state = "block"; i += 2; continue }
        if (c == "\"")   { state = "str";  i++; continue }
        if (c == "'"'"'") { state = "rune"; i++; continue }
        if (c == "`")    { state = "raw";  i++; continue }
        i++
      }
      # Only a raw string and a block comment may span lines in Go. Resetting the other two stops a
      # malformed line leaking its state into the next one and silencing every declaration below it.
      if (state == "str" || state == "rune") state = ""
    }
    END { if (state == "raw" || state == "block") exit 3 }
  ' "$1"
}

# top_alternatives: split a `-run` pattern on its TOP-LEVEL `|`, one alternative per line.
#
# 24MUT-P12, gates/D0 G0.3m (reviewer-gated 2026-07-31). A `.gate` file holds a `go test -run` pattern,
# which is an UNANCHORED ERE, and the coverage route below has to answer "which gates does this mutant
# NAME" — not "which gates does this pattern happen to select". A pattern names one gate per alternative,
# so the alternatives are the unit of that question and they must be split out before it can be asked.
#
# TOP-LEVEL, and the qualifier is the whole function. `A|B` is two claims; `A(B|C)` and `A[B|C]` are ONE
# claim each, and a naive `tr '|' '\n'` would turn both into two half-patterns that are not even valid
# EREs. Nothing in this tree writes either form today — the census in TODO-r21 §4 found one multi-
# alternative `.gate` in 440 (`gates/L1.3/mutants/g13c-refuse-all.gate`, two plain names) — and that is
# exactly why the parser is written now rather than when the first one appears: the failure mode of the
# naive form is a pattern that resolves to nothing, which reads as an UNCOVERED gate, which is a false
# accusation against a fixture that is fine.
#
# PROVEN TO BITE BEFORE IT WAS TRUSTED (the builder's standing rule), ten inputs, each read:
#
#   A|B -> <A> <B>          A(B|C) -> <A(B|C)>       A[B|C] -> <A[B|C]>      A\|B -> <A\|B>
#   A[]|]B -> <A[]|]B>      A[^]|]B|C -> <A[^]|]B> <C>                       "" -> <>
#   X[[:alpha:]|q]Y -> <X[[:alpha:]|q]Y>             Top/sub|Other/sub -> <Top/sub> <Other/sub>
#   A(B|C)|D -> <A(B|C)> <D>
#
# so: paren depth, bracket expressions including the `[]…]` and `[^]…]` forms where the first `]` is a
# LITERAL, POSIX `[: :] [. .] [= =]` classes (whose inner `[` must not open a second bracket expression),
# and backslash escapes. An empty pattern yields one empty alternative, which resolves to nothing — see
# alternatives_resolve_to_one.
top_alternatives() {
  printf '%s\n' "$1" | awk '
    {
      s = $0; n = length(s); d = 0; inb = 0; bs = 0; cur = ""
      for (i = 1; i <= n; i++) {
        c = substr(s, i, 1)
        if (c == "\\") { cur = cur c substr(s, i + 1, 1); i++; continue }
        if (inb) {
          if (c == "[" && (substr(s, i+1, 1) == ":" || substr(s, i+1, 1) == "." || substr(s, i+1, 1) == "=")) {
            k = index(substr(s, i + 2), substr(s, i+1, 1) "]")
            if (k > 0) { cur = cur substr(s, i, k + 3); i += k + 2; continue }
          }
          if (c == "]" && i > bs + 1) inb = 0
          cur = cur c; continue
        }
        if (c == "[") { inb = 1; bs = i; if (substr(s, i+1, 1) == "^") bs = i + 1; cur = cur c; continue }
        if (c == "(") { d++; cur = cur c; continue }
        if (c == ")") { if (d > 0) d--; cur = cur c; continue }
        if (c == "|" && d == 0) { print cur; cur = ""; continue }
        cur = cur c
      }
      print cur
    }
  '
}

# alternatives_resolve_to_one: does EVERY top-level alternative of this `-run` pattern name exactly one of
# the gates the unit declares? rc 0 = yes, this mutant NAMES the gates it selects. rc 1 = no.
#
# 24MUT-P12, gates/D0 G0.3m. This is the predicate the whole finding turns on, and the reviewer's §1a
# records where its shape came from: it was DISCOVERED IN THE TREE, not invented. `g13c-refuse-all.gate`
# names both of its gates in an explicit alternation; `g-l23p-present-key-reads-absent.gate` named one and
# swept up a second with the bare prefix `TestG_L23p_`. **The declaration is the evidence.**
#
# WHY NOT "a pattern must select exactly one gate" — the arity rule the finding first offered. `G0.3j2`, on
# the certification route, requires that a mutant reddening EVERY gate its pattern selects still PASSES: one
# mutation really can red two gates, that is a true statement about the product, and an exam that cannot
# record a true statement gets routed around. A bare arity rule would make the two routes irreconcilable.
# Per-ALTERNATIVE arity says the same thing about a single claim and lets an honest multi-gate mutant
# declare itself. G0.3m arm 3 is that control on this route.
#
# THE SEGMENT, not the alternative: `${a%%/*}`, the top level of a `-run` path. `H-r20-2` asked which
# granularity this rule means and the reviewer ruled it (REVIEW-24MUT-P12-gate.md §4): the GATE — a
# top-level `func Test` — is the unit of certification, because that is what docs/03 §3 counts, what this
# function reports, and what a `-run` pattern's top-level segment selects. 13 recorded `.gate` patterns in
# this tree are written `Top/subtest` and 5 are anchored `Test…$`; a byte-equality rule would break all 18,
# which is why the predicate is a MATCH COUNT and not a string compare. G0.3m arm 2 is that control.
#
# `grep -E`, NOT awk's regex engine, and that is deliberate: the selection at the bottom of verify_coverage
# is `grep -Eq`, and a pre-pass that decides what a pattern matches with a DIFFERENT engine than the line it
# guards can disagree with it. One engine, one answer.
#
# AN UNPARSEABLE ERE RESOLVES TO NOTHING (grep exits 2, the `||` takes it to 0 matches, the mutant names no
# gate). That is the fail-safe direction and it is also the CONSISTENT one: `grep -Eq` on the same pattern
# would have failed too, so the gate was never going to be credited by it either way.
#
# ZERO TOP-LEVEL ALTERNATIVES — an empty `.gate`, or a pattern that splits to nothing — is REFUSED (rc 1).
# Today `grep -Eq ""` is true of every gate name, so an empty `.gate` beside a runnable `.sh` currently
# certifies the entire unit. Nothing in the tree is in that state (TODO-r21 §4: 440 `.gate` files, 441
# alternatives, 0 failing to resolve) and no finding named it; it is closed here because this is the
# function that now owns the question, and it is recorded as H-r21-1 rather than smuggled.
alternatives_resolve_to_one() {
  ar_pat="$1"
  ar_all="$2"
  ar_oifs="${IFS}"
  # Split on NEWLINE only: an alternative may legitimately contain blanks, and the default IFS would tear
  # one in half and then judge the halves.
  IFS='
'
  # shellcheck disable=SC2046
  set -- $(top_alternatives "${ar_pat}")
  IFS="${ar_oifs}"
  [ "$#" -gt 0 ] || return 1
  for ar_a in "$@"; do
    ar_n="$(printf '%s\n' "${ar_all}" | grep -Ec -- "${ar_a%%/*}" 2>/dev/null)" || ar_n=0
    [ "${ar_n}" -eq 1 ] || return 1
  done
  return 0
}

# run_pattern_heads: a `-run` pattern rewritten as THE SET OF TOP-LEVEL TEST NAMES IT SELECTS — every
# top-level alternative reduced to its own first `/`-segment, the segments re-joined with `|`.
#
#   A/whole|B      -> A|B          B|A/whole -> B|A          A/whole -> A          A|B -> A|B
#
# 24MUT-P14 arm A, gates/D0 G0.3p (reviewer-gated 2026-07-31, authored before this function existed).
#
# THE DEFECT THIS CLOSES, and it is a defect in 24MUT-P12's own fix, one round old. That fix took care over
# the ENGINE — `grep -E` on both sides, one engine one answer — and left the DECOMPOSITION split:
# alternatives_resolve_to_one above splits the top-level alternation FIRST and then takes `%%/*` of each
# alternative, while the line it guards (verify_coverage's per-gate `grep -Eq`) took `%%/*` of the WHOLE
# pattern and discarded every alternative after the first `/`. So the guard and the line it guards read one
# `.gate` file differently: `A/whole|B` credited both gates in the pre-pass and only `A` at the decision,
# and B was reported MISSING while `--apply` on byte-identical input certified the same mutant RED.
# **And the verdict turned on WORD ORDER** — `B|A/whole` has no `/` before its first alternative ends, so
# `%%/*` left `B|A`, which matches both, and the same claim in the other spelling read COVERED.
#
# THE ORACLE IS `go test` ITSELF and the prover executed it — seven discriminating patterns against a
# mutated scratch package (AUDIT-FINDINGS-2026-07-31-PROVER56.md §1):
#
#   A/whole|B -> both run      ZZZNOSUCH/whole|B -> B runs      A/whole|ZZZNOSUCH -> A runs
#   A/who|le|B -> both run     A/nosuchsub -> A runs and PASSES
#
# The only rule that fits all seven is *split the top-level alternation first, then take each alternative's
# first `/`-segment* — which is the rule alternatives_resolve_to_one was already applying. This function is
# that one rule, named once, so that both halves can be made to call it instead of each open-coding a cut.
#
# WHY IT RETURNS A PATTERN AND NOT A LIST. The consumer is a `grep -Eq` that asks *does this gate name match*
# of one gate at a time, and it is the verbatim anchor of gates/D0/mutants/g03i2-any-mutant-covers-any-gate.sh
# (a whole-file `grep -cF`, eight-space indent included). Rewriting it into a loop over alternatives would rot
# that mutant for no behavioural gain; a `|`-joined pattern asks the identical question and leaves the line
# byte-identical. The heads carry no `/` by construction, so the `${p%%/*}` still written on that line is the
# identity — see the note there, which records that the operator is now inert rather than leaving it to read
# as if it were still deciding something.
#
# `grep -E`'s alternation, not a shell loop, is also the SAME ENGINE the pre-pass counts with, so the two
# halves cannot disagree about what one head matches — the property 24MUT-P12's header stated and this row
# extends from the engine to the decomposition.
#
# ZERO ALTERNATIVES yields the empty pattern, exactly as `${p%%/*}` did for an empty `.gate` file: `grep -Eq
# ""` is true of every name. Nothing reaches the decision in that state — alternatives_resolve_to_one refuses
# a zero-alternative pattern (H-r21-1, G0.3n) and the caller skips every `.gate` it refused — and this
# function does not re-litigate it, because a second, differently-worded refusal is a second rule.
#
# AN ALTERNATIVE WHOSE `/` FALLS INSIDE A BRACKET OR GROUP (`A(x/y)`) is cut to an unparseable head, and the
# joined pattern is then unparseable too, so `grep -E` fails and the mutant names NO gate. That is the same
# fail-safe direction, reached by the same cut, as the pre-pass — which refuses the file first, so the case
# is unreachable from the decision. Consistent by construction rather than by two matching accidents.
#
# PROVEN TO BITE BEFORE IT WAS TRUSTED (the standing rule), ten inputs, each read — see REPORT-r23 §2.
run_pattern_heads() {
  rph_pat="$1"
  rph_out=""
  rph_first=1
  rph_oifs="${IFS}"
  # Split on NEWLINE only, for alternatives_resolve_to_one's reason: an alternative may legitimately
  # contain blanks, and the default IFS would tear one in half.
  IFS='
'
  # shellcheck disable=SC2046
  set -- $(top_alternatives "${rph_pat}")
  IFS="${rph_oifs}"
  for rph_a in "$@"; do
    if [ "${rph_first}" -eq 1 ]; then
      rph_out="${rph_a%%/*}"
      rph_first=0
    else
      rph_out="${rph_out}|${rph_a%%/*}"
    fi
  done
  printf '%s\n' "${rph_out}"
}

# enumerable_or_refuse: the coverage check's ONE PREMISE is that it can enumerate the gates of the directory
# it was handed. Where it cannot, the only honest answer is a REFUSAL — never the success line.
#
# H-p10-3 (reviewer, REVIEW-24COST-P2-24STAGE-P8-accept.md §1 + §6.6, handed to the builder because
# scripts/ is the builder's file). MEASURED at e575a185, before this function existed:
#
#   $ sh scripts/mutants.sh --verify-coverage gates              -> "all gates in gates have a recorded
#                                                                    mutant that still applies", EXIT 0
#
# over a tree the same reviewer knew held THREE rotted mutants. That was the baseline measurement for an
# acceptance, and it reported success. The mechanism: verify_coverage globs `${gates_dir}/g*_test.go`, which
# matches nothing at `gates/` itself, so `gate_count` is 0, the per-gate loop never executes, `missing` stays
# empty and the function falls through to its success line — a directory holding FIFTY-FOUR units judges as
# one unit holding zero gates. coverage_and_rot skips the apply sweep on the same argument, because
# `gates/mutants` does not exist either. `docs/04` #3 — a check that checks nothing and reports success —
# living in the instrument `docs/03` §3 makes load-bearing for *done*, and reachable by typing the obvious
# thing.
#
# THE CLASS IS WIDER THAN THE ROW RECORDS, measured the same way (builder H-r11-3): a directory that does not
# EXIST answers COVERED too, and that is what a misspelled unit name is —
#
#   $ sh scripts/mutants.sh --verify-coverage gates/does-not-exist   -> "all gates in … still applies", EXIT 0
#   $ sh scripts/mutants.sh --verify-coverage ""                     -> "all gates in  … still applies", EXIT 0
#
# so `gates/zeroise-staging` was a green light for a unit nobody had checked. Both are the same hole; both are
# refused here.
#
# The rule this restores is already written in verify_coverage, one level down, for the zero-`func Test` FILE:
# "A directory this cannot enumerate gates from must NOT be reported covered by a rule whose entire premise is
# enumerating them." It was never applied to the zero-gate-FILE DIRECTORY.
#
# WHY THIS CANNOT FIRE ON THE LOOP'S OWN TARGET, measured before it was written rather than reasoned: `just
# mutants` walks `find gates -name 'g*_*.go' -not -path '*/mutants/*' -exec dirname`, which is 54 directories
# at this HEAD, and every one of them holds at least one `g*_test.go` (loop run over all 54; zero hits). The
# glob here is `g*_test.go` and the justfile's is `g*_*.go` — a directory holding only a NON-test gate seam
# (gates/L2.3/g_l23n_plant.go is the shape) would be refused rather than false-covered, which is the correct
# direction for a directory whose gates cannot be enumerated. G0.3b's synthetic scratch holds one
# `g99_synthetic_test.go`, so both of its halves are untouched; G0.3c/G0.3d go through --apply-all/--apply.
enumerable_or_refuse() {
  eor_dir="$1"
  if [ -z "${eor_dir}" ]; then
    echo "mutants: --verify-coverage needs a gate directory (e.g. gates/D0). REFUSING." >&2
    echo "  An empty argument used to report every gate covered, which is a check that checks nothing." >&2
    return 2
  fi
  if [ ! -d "${root}/${eor_dir}" ]; then
    echo "mutants: no such gate directory: ${eor_dir} — REFUSING, this is not coverage." >&2
    echo "  A directory that does not exist has no gates to be uncovered, and answering COVERED for one" >&2
    echo "  makes a MISSPELLED UNIT NAME read as a clean pass (builder H-r11-3)." >&2
    return 2
  fi
  eor_n=0
  for eor_g in "${root}/${eor_dir}"/g*_test.go; do
    [ -f "${eor_g}" ] && eor_n=$((eor_n + 1))
  done
  if [ "${eor_n}" -eq 0 ]; then
    eor_units="$(find "${root}/${eor_dir}" -name 'g*_test.go' -not -path '*/mutants/*' \
      -exec dirname {} \; 2>/dev/null | sort -u | wc -l | tr -d ' ')"
    echo "mutants: ${eor_dir} holds no gate files (g*_test.go) — REFUSING to judge its coverage." >&2
    if [ "${eor_units}" -gt 0 ]; then
      echo "  It is a directory of ${eor_units} gate UNIT(S), not a unit. Coverage is judged per unit:" >&2
      echo "    just mutants                                  (every unit at any depth, + the rot sweep)" >&2
      echo "    sh scripts/mutants.sh --verify-coverage gates/<unit>" >&2
      echo "  Handed a tree root this used to print 'all gates … have a recorded mutant' and exit 0 — over a" >&2
      echo "  tree with three known ROTS in it (H-p10-3). A check whose premise is enumerating this" >&2
      echo "  directory's gates must refuse when it cannot enumerate them, not report success." >&2
    else
      echo "  There are no gate files anywhere beneath it either, so there is nothing here to certify." >&2
    fi
    return 2
  fi
  return 0
}

verify_coverage() {
  dir="$1"
  # Defensive: coverage_and_rot refuses before it reaches the sweep, so this cannot fire through
  # --verify-coverage. It is here so a FUTURE caller of verify_coverage cannot inherit the hole.
  enumerable_or_refuse "${dir}" || return 2
  gates_dir="${root}/${dir}"
  mut_dir="${gates_dir}/mutants"

  # Count the gate files up front — the zero-Test-function branch below is the one place that still
  # genuinely needs to know whether this directory has anything else to enumerate gates from.
  gate_count=0
  for gate in "${gates_dir}"/g*_test.go; do
    [ -f "${gate}" ] && gate_count=$((gate_count + 1))
  done

  # ------------------------------------------------------------------------------------------------------
  # THE PRE-PASS: WHICH RECORDED MUTANTS NAME A GATE AT ALL. 24MUT-P12, gates/D0 G0.3m, reviewer-gated.
  #
  # THE DEFECT IT CLOSES, in the finding's own one-byte control on the real gates/L2.3: with `.gate` = the
  # exact gate name -> 10 MISSING, the second gate LISTED; with `.gate` = the bare prefix `TestG_L23p_` ->
  # 9 MISSING, not listed. **Deleting characters from a `.gate` file moved a gate OUT of the MISSING set**,
  # with no mutant written and nothing certified — and MISSING is the one figure this project's standing
  # instruction says to diff between rounds. Meanwhile `--apply` on that same byte-identical input said
  # `NOT CERTIFIED … the gate is VACUOUS`, because 24MUT-P11's fix landed on the CERTIFICATION route and
  # this one was left alone on the argument (G0.3j:53-57) that the two compose. They do not: that
  # composition's first link is a human narrowing the pattern, and `--verify-coverage` — the ONLY automated
  # invocation of this runner in the repository — never asked the question.
  #
  # A PRE-PASS THAT REMOVES CREDIT, NOT A REPLACEMENT FOR THE SELECTION BELOW. Two reasons, and the second
  # is the one that could not be seen from the report:
  #
  #   1. The pattern-match line in the per-gate loop is the exact-text anchor of
  #      gates/D0/mutants/g03i2-any-mutant-covers-any-gate.sh (a whole-file `grep -cF … -ne 1`, eight-space
  #      indent included). Rewriting it ROTS that mutant. Guarding beside it leaves it byte-identical.
  #   2. If this rule REPLACED that line, deleting it would become a NO-OP and g03i2 would go VACUOUS —
  #      applying cleanly, leaving its gate green, certifying nothing. A rotted mutant is loud
  #      (`--verify-applies` sees it); a vacuous one is silent until the next `--apply-all`. Under a
  #      pre-pass g03i2 stays live: a well-declared mutant passes here and is then credited to EVERY gate
  #      in the file once the selection is gone, which is precisely what G0.3i arm 2 asserts against.
  #      Predicted in TODO-r21 §1 before this was written, and measured after (REPORT-r21 §3).
  #
  # THE UNION, not this file's gates. A `.gate` lives in `mutants/` and belongs to the UNIT, so "exactly one
  # gate" is asked of everything the unit declares — which is also the granularity the reviewer's own census
  # used. Per-FILE would call a pattern naming a sibling file's gate under-declared and flag a fixture that
  # is fine, and gates/L2.3 has twelve gate files.
  #
  # A FILE gate_tests CANNOT SCAN IS SKIPPED HERE RATHER THAN REFUSED HERE, and that is safe rather than
  # lax: the per-gate loop below REFUSES (return 2) the moment it reaches such a file, and it returns before
  # any MISSING line or covered line is printed. So an incomplete union can never reach a verdict.
  unit_gates=""
  for gate in "${gates_dir}"/g*_test.go; do
    [ -f "${gate}" ] || continue
    ug_names="$(gate_tests "${gate}")" || continue
    unit_gates="${unit_gates}
${ug_names}"
  done
  unit_gates="$(printf '%s\n' "${unit_gates}" | grep '^Test' | sort -u)"

  undeclared=""
  for ugf in "${mut_dir}"/*.gate; do
    [ -f "${ugf}" ] || continue
    [ -f "${ugf%.gate}.sh" ] || continue # a .gate with no runnable .sh certifies nothing either way
    alternatives_resolve_to_one "$(head -1 "${ugf}")" "${unit_gates}" || undeclared="${undeclared} ${ugf}"
  done
  if [ -n "${undeclared}" ]; then
    # SAY SO. A narrowing that is silent reads as a missing mutant, and the reviewer is then sent to write
    # a second mutant for a gate that already has one — the false-ACCUSATION direction this function has
    # already shipped twice (G0.2a, G0.3a). Fires ZERO times on this tree as landed (TODO-r21 §4), so the
    # output of `just mutants` is unchanged by this paragraph today; it is here for the first pattern that
    # earns it.
    echo "mutants: in ${dir}, the following recorded mutant(s) do NOT name a single gate, so they were" >&2
    echo "  credited to NONE. A -run pattern is an unanchored regex; each top-level alternative must" >&2
    echo "  resolve to exactly one gate this unit declares." >&2
    for ugf in ${undeclared}; do
      echo "    ${ugf#"${root}/"}  ->  $(head -1 "${ugf}")" >&2
    done
    echo "  Narrow the pattern to the gate it certifies, or NAME every gate it reddens in an explicit" >&2
    echo "  alternation — gates/L1.3/mutants/g13c-refuse-all.gate is that shape and it stays covered." >&2
  fi
  # ------------------------------------------------------------------------------------------------------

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
    #
    # AMENDED 2026-07-30 (H-p4-5, builder). The match is no longer "a file exists": a `.sh` mutant counts
    # as coverage only if it still APPLIES. A rotted mutant is a file, so the old form reported COVERED
    # over a gate certified by nothing — measured twice, three rotted mutants in one round and six in the
    # next, with the uncovered tally unchanged both times. Non-`.sh` evidence (a livegate dir's
    # box-deferred `.md` notes) is unchanged and still counts, exactly as 24MUT-P2 left it: there is
    # nothing to apply in a note, and narrowing that here would flip units this amendment is not about.
    #
    # AMENDED 2026-07-30 (F-r16-1, builder — the SAME DAY, and it is the correction to the paragraph
    # directly above). "A `.sh` mutant counts as coverage only if it still APPLIES" was not true on this
    # path when it was written and was not true for the two rounds it has been quoted since: the `.gate`
    # sibling short-circuited id_evidence before any `.sh` was examined. The amendment was real and its
    # measurement was real; it simply never executed here. The whole mechanism is in id_evidence's header,
    # including why the `.md` narrowing REVIEW-F-r13-1-24CITE-P2.md §4b asked for could not be applied on
    # its own. The third argument is the gate file, because livegate-ness is a property of the GATE, not of
    # the directory it sits in — gates/L2.4 holds both livegate and deterministic gates.
    # NARROWED 2026-07-31 (OPEN-FINDINGS 24MUT-P10, gates/D0 G0.3i, reviewer-gated). THE ID ROUTE NO LONGER
    # DECIDES COVERAGE, AND THE PER-GATE CHECK BELOW IS NOW THE ONE RULE. It used to answer "does SOME mutant
    # in this file's id family still apply" and then go on to the next FILE, skipping the only code in this
    # function that ever asks whether a mutant NAMES this gate. So the verdict was REPORTED per gate and
    # DECIDED per file: in a file holding two gates, one mutant naming the first certified the second.
    #
    # THE COST WAS EIGHT GATES TREE-WIDE, all reading COVERED with no mutant naming them, three of them in
    # this very directory — one of which is the gate this unit's own contract credits with catching two of
    # the reviewer's restore bugs. The deferral that let it stand (H-r17-3) accepted the collapse because "it
    # errs toward MISSING": true of ROT, false of ABSENCE. The same mechanism is fail-SAFE in the direction
    # that was enumerated and fail-OPEN in the direction that was not.
    #
    # WHAT SURVIVES OF THE ID ROUTE, and it is the one thing the per-GATE rule cannot express: PROSE for a
    # livegate gate (24MUT-P2's carve-out). A note has no `.gate` beside it, so it can never name a gate, and
    # for a gate CI cannot run at all it is the only evidence that can exist. id_evidence answers that case
    # with a code of its own; every other answer it can give now falls through to the rule below.
    #
    # WHAT THIS DELIBERATELY DOES NOT DO: flag the whole file when one gate in it is uncovered. That passes a
    # "the missing gate is named" assertion and is still wrong — it is F-r13-1's per-FILE collapse wearing
    # the fix's uniform, and it sends the reviewer to re-author a mutant that is fine.
    #
    # AND THE ROT DIRECTION IS NOT LOST WITH IT, which was the thing to check before removing a fail-safe: a
    # rotted mutant that NAMES a gate is denied below (G0.3g), a rot that names no gate leaves that gate with
    # no applying mutant and so reaches the same line by the absence rule, and a rot whose pattern names
    # nothing at all is what the apply sweep is for — coverage_and_rot runs both and reports the sweep first.
    # MEASURED tree-wide before and after this change: the rot count is 0 on both sides, so nothing that was
    # being caught by the removed answer stopped being caught.
    # Reset per FILE, and it is not decoration: this script has no locals (POSIX sh), so a stale value from
    # the previous gate file would answer a question about this one.
    ie_rc=1
    if [ "${id}" != "g" ]; then
      id_evidence "${mut_dir}" "${id}" "${gate}"
      ie_rc=$?
      if [ "${ie_rc}" -eq 5 ]; then
        continue # prose, for a gate CI cannot run — the one evidence no `.gate` will ever name
      fi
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
    # recorded .gate whose .sh sibling exists. Measured before landing across the single-gate-file dirs:
    # the only unit this newly flags is gates/worthalook (G-WAL-a), and it is a true flag.
    #
    # CORRECTED 2026-07-30 (F-fd-3, builder, recorded STANDS by three reviews and unactioned in each). That
    # sentence said "all 18 single-gate-file dirs". THE NUMBER WAS NEVER RIGHT: re-measured at e575a185 there
    # are 33 such directories out of 54 holding gates, by either reading (exactly one g*_test.go, or exactly
    # one g*_*.go — both are 33 here). The claim it supports is unaffected — worthalook is still the only unit
    # the rule newly flagged — but the number IS the recorded evidence for a landed change, and an evidence
    # figure that is wrong by 15 is worse than no figure: the next reader sizes the blast radius from it.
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
    # gate_tests, not `grep '^func Test'` — F-fd-2, and see that function's header for the measurement.
    # A REFUSAL (rc 3) is a file the scanner could not read to the end, and a coverage verdict over a file
    # whose gate list is a guess is worth nothing.
    gt_names="$(gate_tests "${gate}")"
    gt_rc=$?
    if [ "${gt_rc}" -ne 0 ]; then
      echo "mutants: cannot enumerate the gates in ${gate} — REFUSING to judge this unit's coverage." >&2
      echo "  The scan ended inside an unterminated raw string or block comment, so the gate list would be" >&2
      echo "  a guess, and a guess in this direction READS AS COVERED (F-fd-2)." >&2
      return 2
    fi
    ngates="$(printf '%s\n' "${gt_names}" | grep -c '^Test')"
    if [ "${ngates}" -eq 0 ]; then
      # WHERE NO GATE CAN BE NAMED, THE FILE IS THE ONLY GRANULARITY THERE IS, and this is the one place the
      # id route still decides anything (24MUT-P10 narrowed it everywhere else; see its comment above). The
      # rule below asks *which gate does this mutant name* — of a file that declares none, that question
      # cannot be put at all, and the paragraph above already settles that in a ONE-gate-file directory
      # "no gates found" is a fact about the directory rather than about the file. So id-prefixed evidence
      # that still applies is the whole of what can be known here, and it is accepted rather than the unit
      # being flagged for a mutant nobody could write a `.gate` for.
      #
      # MEASURED, and it is why this branch is here rather than a paragraph in a report: with the id route
      # narrowed and this case not carved out, G0.3b's ANTI-VACUITY half went red — one gate file whose
      # contents are a one-line comment, one recorded mutant that really applies, reported MISSING. That is
      # "a runner that flags everything", which is the failure this project has shipped twice and which
      # G0.2a and G0.3a exist for. The fix for a false COVER must not be delivered as a false ACCUSATION.
      if [ "${gate_count}" -eq 1 ] && [ "${ie_rc}" -eq 0 ]; then
        continue
      fi
      if [ "${gate_count}" -eq 1 ]; then
        missing="${missing} ${id}"
      fi
      continue
    fi
    # THE SAME ONE DEFINITION AS id_evidence, and it is asked here in the same words: does EVERY recorded
    # mutant naming this gate still apply? Two amendments landed here together on 2026-07-30 and they are
    # two different findings that this loop was expressing as one line of code.
    #
    # 24RUN-P5 (3), gates/D0 G0.3g — the loop used to `break` on the first `.gate` whose `.sh` applied, so a
    # gate's SECOND mutant could rot silently forever. This route is not a corner: bare-`g` filenames are 21
    # of the 33 gate directories, gates/L2.3's twelve gate files and gates/guard-output's five among them.
    #
    # 24MUT-P9, gates/D0 G0.3f — the applies check read `-eq 1`, i.e. it dropped ROTTED and let a NO-OP
    # (rc 3) through. `mutant_applies` has declared since 2026-07-30 that all three of its failure modes are
    # disqualifying, and the change landed in the producer and in two of its three consumers; this was the
    # third. So the strict rc-0 rule added to id_evidence the same day was bypassable one line later — a gate
    # whose id-prefixed evidence fails does not go to MISSING, it FALLS THROUGH TO HERE. The predicate is now
    # `-eq 0`, which is what "all three are disqualifying" says.
    #
    # AND THE COMMENT THAT USED TO SIT ON THAT LINE — "3 (NO-OP) still counts" — WAS PART OF THE FINDING.
    # It was one line under a producer whose header said the exact opposite, and it is the third time in this
    # file a comment has outlived its rule. docs/04: comments are not evidence.
    #
    # The pattern match now happens BEFORE the applies check, and that order is load-bearing in the new
    # shape: a rotted mutant that does not name this gate must not be able to flag it, and under `break` the
    # ordering was unobservable because the first match ended the loop.
    uncovered=""
    for t in ${gt_names}; do
      hit=0
      rot=0
      for gf in "${mut_dir}"/*.gate; do
        [ -f "${gf}" ] || continue
        [ -f "${gf%.gate}.sh" ] || continue # a .gate with no runnable .sh certifies nothing
        # 24MUT-P12, gates/D0 G0.3m: a mutant whose pattern does not NAME a single gate is credited to no
        # gate at all. Decided once per unit in the pre-pass above; this is only the membership test, and
        # it is a `case` rather than a grep so that a path holding a blank still matches as one word.
        case " ${undeclared} " in
          *" ${gf} "*) continue ;;
        esac
        # -run patterns are unanchored regexes, '/'-split per subtest level; the top-level segment is
        # what selects the Test function (gates/verbs-substance declares Top/Sub patterns).
        #
        # 24MUT-P14 arm A, gates/D0 G0.3p: A PATTERN HAS AS MANY TOP-LEVEL SEGMENTS AS IT HAS TOP-LEVEL
        # ALTERNATIVES, and the alternation is split FIRST. `A/whole|B` names two gates and `go test -run`
        # runs both; `${p%%/*}` of the whole pattern is `A`, so B was reported MISSING while `--apply`
        # certified the same mutant RED — and the verdict moved when the two alternatives were SWAPPED.
        # run_pattern_heads is the one decomposition, shared with the pre-pass that guards this line.
        #
        # SO `${p%%/*}` BELOW IS NOW THE IDENTITY, and this comment is the record of that rather than a
        # reader's discovery: run_pattern_heads returns the heads already cut, joined by `|`, and no head
        # can contain a `/`. The cut is left on the line because that line is the verbatim anchor of
        # gates/D0/mutants/g03i2-any-mutant-covers-any-gate.sh — rewriting it rots a live mutant and buys
        # no behaviour. If a later round has reason to touch the line anyway, DELETE the cut with it; an
        # operator kept only for an anchor must not outlive the anchor.
        p="$(run_pattern_heads "$(head -1 "${gf}")")"
        printf '%s\n' "${t}" | grep -Eq "${p%%/*}" || continue
        # This mutant names this gate. Now: does it still apply? ONLY 0 is evidence — 1 is ROTTED or
        # self-mutating, 3 is a NO-OP, 4 is a tree that did not come back. See mutant_applies.
        applies_cached "${gf%.gate}.sh"
        if [ "$?" -eq 0 ]; then hit=1; else rot=1; fi
      done
      # One rot among this gate's mutants denies coverage even when a sibling applies. That sibling
      # certifies its own half of the property and says nothing about the half whose mutant has rotted.
      if [ "${rot}" -eq 1 ]; then
        hit=0
      fi
      [ "${hit}" -eq 0 ] && uncovered="${uncovered} ${t}"
    done
    missing="${missing}${uncovered}"
  done

  if [ -n "${missing}" ]; then
    echo "MISSING mutants for:${missing}"
    echo "A gate with no recorded RED mutant is not done (docs/03-METHOD.md §3). The reviewer writes"
    echo "the mutants at acceptance, against the now-existing implementation."
    echo "A gate that WAS covered and is listed here has had its mutant ROT — see the apply sweep above"
    echo "for which one and why; it is re-authored, not deleted (H-p4-5)."
    return 1
  fi
  echo "all gates in ${dir} have a recorded mutant that still applies"
  return 0
}

# gate_is_livegate: does this gate FILE carry the `livegate` build constraint? The discriminator for the
# one carve-out in id_evidence, and it reads the `//go:build` line and nothing else.
#
# NOT a grep of the file, and the difference is not theoretical: `grep -l livegate gates/*/g*_test.go`
# returns 35 files here, and gates/D0/g06_tripwire_honesty_test.go is one of them — the word appears in its
# prose TEN times and its constraint is `//go:build gate`. It is a deterministic gate. A carve-out keyed on
# that grep would hand the "nothing can be applied in CI" exemption to a gate that runs in CI every round,
# which is the whole defect this function exists to close, re-created by the fix for it. docs/04: comments
# are not evidence — two reviewer mutants have already died on prose that described behaviour the code did
# not have.
#
# The scan stops at `^package `, because that is where Go stops honouring build constraints: a `//go:build`
# line below the package clause is an ordinary comment, and one inside a raw-string literal (this project
# writes whole synthetic gate packages that way — see gate_tests) is not even that. Measured across the
# tree: every g*_test.go carries its constraint on line 1, and there is no legacy `// +build` anywhere, so
# the stop condition changes no verdict today. It is here so that it cannot start changing them silently.
gate_is_livegate() {
  gil_f="$1"
  [ -f "${gil_f}" ] || return 1
  gil_line="$(sed -n '/^package /q; /^\/\/go:build/{p;q;}' "${gil_f}")"
  [ -n "${gil_line}" ] || return 1
  # word-boundary, so a hypothetical `notlivegate` or `livegate2` term never satisfies it
  printf '%s\n' "${gil_line}" | grep -Eq '(^|[^A-Za-z0-9_])livegate([^A-Za-z0-9_]|$)'
}

# id_evidence: is there an id-prefixed mutant that counts as coverage for <gate file>? A `.sh` counts only
# if its mutation still lands. A `.gate` is not evidence at all. Anything else — prose — counts only for a
# livegate gate, the one case where there is genuinely nothing a CI run could apply.
#
# READ THIS FIRST, 2026-07-31 (24MUT-P10, gates/D0 G0.3i): ITS ANSWER NO LONGER DECIDES COVERAGE, except for
# the prose case, which returns 5 and is the only answer its caller now acts on. Everything below this line
# is the history of a route that used to short-circuit the per-GATE rule, and it is kept because the per-GATE
# rule inherited every one of its lessons — the `.gate`-is-not-evidence rule, the applies-check, and the
# `does EVERY mutant naming this gate still apply` question, which is now asked in one place instead of two.
# What none of those lessons ever asked is whether a mutant NAMES the gate it is credited with, and at FILE
# granularity that question cannot even be put. See verify_coverage's id-route comment for the eight gates.
#
# REWRITTEN 2026-07-30 (F-r16-1, builder, MEASURED — and the measurement is why the shape is not the one
# REVIEW-F-r13-1-24CITE-P2.md §4b asked for). That row asked for one change: narrow the non-`.sh` arm to
# livegate. Applied literally to the old body it would have flipped EVERY id-carrying gate in the tree to
# MISSING, because of a defect the row had not seen:
#
#   The old `case` had two arms, `*.sh` (applies-checked) and `*)` (counts unconditionally). Every mutant
#   in this tree has a `.gate` control file — 346 `.sh`, 346 `.gate`, zero unpaired in either direction —
#   and `.gate` sorts BEFORE `.sh`. So for every id the first glob hit was the `.gate`, it fell into `*)`,
#   and the function returned 0 having never looked at the mutant.
#
# **The applies-check on this path had therefore never run once.** The H-p4-5 amendment in verify_coverage
# ("a `.sh` counts as coverage only if it still APPLIES") was live only on the per-GATE fallback route and
# was dead code here from the day it landed. Measured end-to-end in a throwaway clone at f0169194 by rotting
# a mutant the realistic way — a behaviour-preserving rename in the production source it anchors on, here
# `info` -> `st` in services/inference/ollama_store.go, go build clean:
#
#   gstoreh-revert-size-guard.sh: ROTTED — the mutation no longer applies to the source it targets.
#   all gates in gates/STORE have a recorded mutant that still applies    <-- SAME RUN, next line
#
# Two adjacent lines of one run contradicting each other, and the coverage verdict is the false one. With
# this rewrite the same rot reports `MISSING mutants for: … TestGStoreH_AvailableImpliesNonEmptyBlobs`.
# That is docs/04 #3 — a check that checks nothing and reports success — on a third distinct route into
# this function, after 24MUT-P2 (the `ls -A` fallback) and F-r13-1 (the per-file collapse).
#
# THE UNIT MUST BE A GATE FILE HOLDING ONE GATE WITH ONE MUTANT, and that is not fussiness — it is what
# makes the RED attribute. The first attempt used gates/D0's g05d, and it produced the same two
# contradictory lines but PROVES NOTHING HERE: g05_registration_test.go holds four gates and its id `g05`
# matches four mutants, so three still apply and the file reads covered no matter what this function does.
# That output is F-r13-1's per-FILE collapse, a different defect downstream of this one, and the rewrite
# does not change it. gates/STORE/gstoreh_blob_nonempty_test.go is 1 gate : 1 mutant, so the flip is
# attributable to this function and nothing else. A RED is not a right-reason RED.
#
# So `.gate` is now skipped outright. It is not weaker evidence than a `.sh`; it is not evidence at all —
# it is the `-run` pattern belonging to a `.sh`, and treating a mutant's own control file as proof that the
# mutant works is circular. The `.sh` beside it is what decides, and it decides by APPLYING.
#
# AMENDED 2026-07-30 (OPEN-FINDINGS 24RUN-P5 fix shape (3), gates/D0 G0.3g). THE QUESTION WAS THE WRONG
# ONE. This function returned COVERED on the FIRST id-matching `.sh` that applied, i.e. it asked
#
#   does SOME recorded mutant naming this gate still apply?
#
# and the honest question — given that a gate has two mutants precisely because they observe two DIFFERENT
# halves of its property — is
#
#   does EVERY recorded mutant naming this gate still apply?
#
# MEASURED, and it cost a whole round. At HEAD-of-round-16 gates/D0's `g03b-missing-is-not-a-hard-stop` had
# rotted (a doc comment in the round's own REPORT commit defeated its census). `--verify-coverage gates/D0`
# printed the ROT line from the sweep and then `all gates in gates/D0 have a recorded mutant that still
# applies` IN THE SAME RUN — because G0.3b's OTHER mutant still applied. So the rot never entered the
# MISSING set, and MISSING is the set this project's own standing instruction says to diff between rounds
# ("MEASURE THE COVERAGE DELTA, NEVER THE EXIT CODE"). A rot that cannot reach the line everyone reads is a
# rot nobody reads, and the round reported `0 rot`.
#
# G0.3b is exactly the case in point: half 1 asserts the word MISSING, half 2 asserts the hard stop, and an
# applying sibling certifies its own half and nothing else. H-p4-5 already settled what happens to a rotted
# mutant — it is RE-AUTHORED, not deleted — and MISSING is the only line that ever asks for that.
#
# THE COST, stated because it is real and is not a defect: at this route the granularity is the FILE, not
# the gate (`g05` matches every `g05*` mutant, and g05_registration_test.go holds four gates). So one rot
# now flags all four. That is F-r13-1's per-file collapse, which this change does not fix and does not
# worsen — and it errs toward MISSING, which is a request to re-author a mutant somebody does have to
# re-author. The opposite error hid a real rot for a round.
#
# Census before landing, over every id-carrying gate file, asking what this function matches with `.gate`
# skipped: exactly TWO are not covered by a `.sh` first. gates/L1.3/g13_live_serving_test.go matches
# g13a-query-blind-retrieve.md and is `//go:build livegate` — the carve-out's one intended case, preserved.
# gates/L2.4/g24i_deterministic_stages_test.go matches nothing (the .md that falsely certified it was
# deleted at 907c0344 and its five real replacements are named g-l24i-*), so it falls through to the
# per-GATE check, which certifies it correctly. No other gate in the tree relies on prose.
id_evidence() {
  ie_dir="$1"; ie_id="$2"; ie_gate="$3"
  ie_ok=0; ie_bad=0; ie_prose=0
  # EVERY id-matching mutant is examined; the loop no longer leaves on the first one that applies. See the
  # `does EVERY` paragraph in the header — the first-hit return is the defect, not the traversal.
  for ie_f in "${ie_dir}/${ie_id}"*; do
    [ -f "${ie_f}" ] || continue
    case "${ie_f}" in
      # The mutant's own control file. Never evidence — see the header.
      *.gate) continue ;;
      # ONLY 0 is evidence. 1 is ROTTED (or self-mutating); 3 is a NO-OP, and a mutant that mutates nothing
      # certifies nothing — that used to read `-ne 1`, i.e. a no-op counted as coverage. See mutant_applies.
      # 4 is a tree that did not come back, which is not a fact about this mutant but is certainly not
      # evidence from it.
      *.sh)
        applies_cached "${ie_f}"
        if [ "$?" -eq 0 ]; then ie_ok=1; else ie_bad=1; fi
        ;;
      # Prose. A livegate gate cannot be applied in CI at all, so a box-deferred note is the only evidence
      # that can exist for it (24MUT-P2 wrote the carve-out for exactly that). For a DETERMINISTIC gate a
      # note is a report, and G0.3c's own doc comment says what a report is worth: "the reviewer SAYING he
      # ran them. That is a report." Four deterministic G24i gates were certified by one (§4b).
      *) ie_prose=1 ;;
    esac
  done
  # ANY rot denies coverage, ahead of every other consideration and including for a livegate gate: the
  # question this function answers is now `does EVERY recorded mutant naming this gate still apply`, and one
  # that does not is a mutant somebody has to re-author. MISSING is the only line that ever asks for that.
  if [ "${ie_bad}" -eq 1 ]; then
    return 1
  fi
  if [ "${ie_ok}" -eq 1 ]; then
    return 0
  fi
  # 5, not 0, since 2026-07-31 (24MUT-P10, gates/D0 G0.3i). This is the ONE answer of this function that
  # still decides anything on its own, and it needed a code of its own to say so: a caller must be able to
  # act on "prose, for a gate CI cannot run" without also acting on "some mutant in the family applies",
  # which is the answer that used to certify gates no mutant had ever named. The two are one return value
  # apart and were one return value the same for two rounds.
  if [ "${ie_prose}" -eq 1 ] && gate_is_livegate "${ie_gate}"; then
    return 5
  fi
  return 1
}

# coverage_and_rot is what --verify-coverage now runs, and the ORDER is the point: the apply sweep first,
# over EVERY recorded mutant, then the coverage check consulting the same cached results. One list, judged
# once. Two lists — an index and an execution — is the 24TRIP-P6 defect, and the reviewer's authorisation
# of this mechanism named that hazard as its one requirement.
coverage_and_rot() {
  car_dir="$1"
  # BEFORE the sweep, and with its own exit code. A refusal must not arrive as `1`, because 1 is the verdict
  # "this unit has a rot or an uncovered gate" — a caller that cannot tell a refusal from a finding will
  # eventually be written to tolerate one of them.
  enumerable_or_refuse "${car_dir}" || return 2
  ap_cache="$(mktemp -d)"
  export ap_cache
  car_rc=0
  if [ -d "${root}/${car_dir}/mutants" ]; then
    verify_applies "${car_dir}"
    car_va=$?
    # 4 is tree damage, and it is the one sweep result that must not be followed by a coverage verdict:
    # verify_coverage's whole method is applying more mutants, and applying them to a tree that is already
    # not what it was would both compound the damage and produce a coverage answer about a tree nobody has.
    # A finding, not a refusal — rc 1 — because something WAS observed and it was bad.
    if [ "${car_va}" -eq 4 ]; then
      echo "mutants: NOT judging the coverage of ${car_dir} — the tree is not what it was (see above)." >&2
      echo "  Repair the tree first. A coverage verdict measured over a damaged tree is worth nothing," >&2
      echo "  and reaching one costs applying every remaining mutant to that same damaged tree." >&2
      rm -rf "${ap_cache}"
      unset ap_cache
      return 1
    fi
    [ "${car_va}" -eq 0 ] || car_rc=1
  fi
  verify_coverage "${car_dir}" || car_rc=1
  rm -rf "${ap_cache}"
  unset ap_cache
  return "${car_rc}"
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

# ao_restore is apply_one's restore, and it exists so that the check cannot be applied to six of the seven
# paths. apply_one leaves through SEVEN exits after it has mutated the tree — livegate-failed-to-apply,
# livegate-deferred, failed-to-apply, self-mutation, no-op, temp-commit-did-not-land, and the verdict path —
# and a restore that is verified on six of them is a restore that is not verified. It reads apply_one's
# globals (POSIX sh has no locals; the whole file works this way) and returns non-zero when the tree did not
# come back, having already had restore_tree say why.
#
# IT IS ALSO WHERE THE WORKTREE MARKER IS CLEARED (OPEN-FINDINGS 24EXAM-P6), and for the same reason it
# exists at all. The clear must happen on a CONFIRMED restore and nowhere else — seven exits, and a clear
# spelled at six of them is a marker left behind on the seventh (a false residue report over a clean tree,
# which is how a detector stops being read) or, in the other direction, a marker CLEARED on the path where
# the mutation is still in the tree, which is the finding itself with extra steps. One choke point, one
# condition: `restore_tree` said yes.
ao_restore() {
  restore_tree "${orig_head}" "${snap}" "${tree_before}"
  aor_rc=$?
  rm -rf "${snap}"
  [ "${aor_rc}" -eq 0 ] && exam_worktree_unmark
  return "${aor_rc}"
}

# ao_damaged prints apply_one's half of the tree-damage report — the mutant's name, which restore_tree does
# not know — and is the single place that decides what a damaged tree costs: rc 8, which apply_all counts
# as a failure and stops the pass on.
ao_damaged() {
  echo "  ${name}: TREE NOT RESTORED — this mutant's verdict is VOID. Whatever the gate did, it did it" >&2
  echo "         over a tree this runner could not hand back, and the next mutant would be applied to" >&2
  echo "         that same tree. See the restore_tree report above (OPEN-FINDINGS 24RUN-P4)." >&2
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
  # …and the tree's IDENTITY, which is a different question from pre_sig and is asked for a different
  # reason. pre_sig answers "did the mutation change anything" (the no-op check) and is content-only;
  # tree_before answers "is this the tree we were handed" and includes the index/worktree split, because
  # returning the operator's staged-new file as an untracked one is work lost. See tree_sig, 24RUN-P4.
  tree_before="$(tree_sig)"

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
    # 24EXAM-P6 — see the second mark below; this branch mutates the tree too (that is the whole of
    # 24RUN-P2's amendment) and an interruption inside it leaves exactly the same un-restored mutation.
    exam_worktree_mark "${name}"
    if ! ( cd "${root}" && sh "${msh}" ); then
      echo "  ${name}: FAILED TO APPLY — the mutation did not take (livegate, verdict deferred). The"
      echo "         mutant has ROTTED against the source it targets; re-author it."
      if ! ao_restore; then ao_damaged; return 8; fi
      return 3
    fi
    defer_sig="$(cd "${root}" && git diff HEAD | git hash-object --stdin)"
    if ! ao_restore; then ao_damaged; return 8; fi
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

  # 24EXAM-P6 — MARK BEFORE THE MUTATION GOES LIVE, and not one line earlier. Everything above this point
  # returns over a tree no mutation has touched (classification, and the baseline's NORUN/RED/UNREACHABLE
  # refusals), so a mark taken up there would be stale over a clean tree the moment any of them fired — and
  # a stale marker flags every later commit, which is the failure that teaches people to ignore the
  # detector. Below this line every exit passes through ao_restore, which clears it iff the tree came back.
  #
  # The residual window is inverted on purpose: a kill between this call and the mutation landing leaves a
  # marker over a CLEAN tree, and --exam-residue reads that as stale and removes it. The other order would
  # leave a mutation nothing recorded, which is the finding.
  exam_worktree_mark "${name}"
  if ! ( cd "${root}" && sh "${msh}" ); then
    echo "  ${name}: FAILED TO APPLY — the mutation did not take. That is a bug in the mutant "
    echo "         (it misread the source), not in the code. Restoring and continuing."
    if ! ao_restore; then ao_damaged; return 8; fi
    return 3
  fi

  # --no-renames: this set is what gets `git add`ed into the temp commit, so a heuristic that reports the
  # destination of a move and not its source would temp-commit half a mutation and run the gate against a
  # tree neither the mutant nor the restore ever described. Same reasoning as restore_tree's; see 24RUN-P4.
  changed="$(cd "${root}" && git diff HEAD --name-only --no-renames)"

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
    if ! ao_restore; then ao_damaged; return 8; fi
    return 3
  fi

  post_sig="$(cd "${root}" && git diff HEAD | git hash-object --stdin)"
  if [ "${pre_sig}" = "${post_sig}" ]; then
    echo "  ${name}: the mutation changed nothing — a mutant bug, not a passing gate. Skipping."
    if ! ao_restore; then ao_damaged; return 8; fi
    return 3
  fi

  # Temp-commit only what the mutation dirtied. --no-verify: the mutated source may not pass the wall,
  # and this commit is internal and immediately undone.
  exam_temp_commit "${root}" "${name}" "${changed}"

  # Did the commit actually land? If not (git busy / lock), do NOT reset — that would destroy a real
  # commit. HEAD is still orig_head, so just clean the working tree back to it and bail loudly.
  new_head="$(cd "${root}" && git rev-parse HEAD)"
  if [ "${new_head}" = "${orig_head}" ]; then
    echo "  ${name}: temp-commit did not land (git busy or a stale .git/index.lock?) — NOT resetting." >&2
    if ! ao_restore; then ao_damaged; return 8; fi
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
  # COMMIT-SAFETY GUARD (24RUN — the sweep's commit-eating engine, measured H-b65-1/H-b65-11). The reset
  # below is `--soft ${orig_head}`, ABSOLUTE: safe ONLY if HEAD is exactly THIS runner's temp-mutant sitting
  # directly on orig_head. If a concurrent writer committed into the tree during this apply — a role
  # committing a report mid-sweep is the MEASURED case — then orig_head..HEAD holds THEIR commit too, and
  # `reset --soft ${orig_head}` discards it; restore_tree then reverts its file and `git status` goes clean,
  # which is the 24RUN lost-source class that ships on the next `git commit -a`. The "did it land" check
  # above only catches HEAD == orig_head (nothing committed); it CANNOT see a commit that landed alongside
  # ours, because HEAD moved either way. So verify the shape precisely, and REFUSE rather than destroy.
  expected_marker="$(exam_marker "${name}")"
  head_subject_now="$(cd "${root}" && git log -1 --format=%s 2>/dev/null)"
  # ⚠️ THE SWALLOWING IDIOM A04 FORBIDS IS NOT USED HERE, AND THIS COMMENT MAY NOT SPELL IT (r68, H-b68-7
  # hand-back). HEAD~1 genuinely does not exist on a first commit, so the failure has to be absorbed — but
  # the two-character-or-else idiom gates/antipattern's A04 scans scripts/ for was RED on this line, and a
  # SECOND standing red beside A03's is worse than the thing it would excuse: the next round cannot then
  # tell a NEW fake control from the recorded one by exit code, which is the whole property that arm has.
  # The `if !` form absorbs the same failure, keeps `set -e` from firing, and is explicit about what an
  # absent parent means — the empty value below fails the shape check and REFUSES, the safe direction.
  # ⭐ AND A04 IS A TEXT SCAN, SO THE FIRST DRAFT OF THIS COMMENT — which quoted the idiom in order to
  # explain avoiding it — KEPT THE GATE RED. That is not pedantry on the arm's part: a scanner that
  # exempted "mentions" would be defeated by writing the control inside one.
  if ! head_parent_now="$(cd "${root}" && git rev-parse --verify -q HEAD~1 2>/dev/null)"; then
    head_parent_now=""
  fi
  if [ "${head_subject_now}" != "${expected_marker}" ] || [ "${head_parent_now}" != "${orig_head}" ]; then
    echo "  ${name}: A COMMIT LANDED DURING THIS APPLY — refusing the reset that would eat it." >&2
    echo "         orig_head was ${orig_head}." >&2
    echo "         HEAD is now: '${head_subject_now}' (parent ${head_parent_now})." >&2
    echo "         Expected HEAD to be exactly this runner's temp-commit ('${expected_marker}') on orig_head." >&2
    echo "         \`git reset --soft \${orig_head}\` here would discard the intervening commit and restore_tree" >&2
    echo "         would wipe its file, leaving \`git status\` clean — the 24RUN lost-source class (H-b65-1)." >&2
    echo "         REFUSING, and NOT restoring: the temp-mutant is left committed (\`--exam-residue\` will name" >&2
    echo "         it) and the other commit is intact beneath it. No role may commit during a D0/mutant sweep;" >&2
    echo "         resolve deliberately — drop only the temp-mutant, keep the rest. STOPPING (24RUN-P4 class)." >&2
    return 4
  fi
  ( cd "${root}" && git reset -q --soft "${orig_head}" )
  ao_restore
  ao_dmg=$?

  # Asked FIRST, ahead of every verdict below, and that order is the property: a tree that is not what it
  # was must never coexist with a clean verdict. RED, GREEN and UNREACHABLE are all statements about a tree
  # this runner can no longer produce, so none of them may be printed here — including, and especially,
  # `RED (caught it)`, which is the one that reads as success.
  if [ "${ao_dmg}" -ne 0 ]; then
    ao_damaged
    return 8
  fi

  # Zero tests ran under the mutant (compile failure under the mutation, or the pattern stopped matching)
  # — regardless of exit code, this is a runner error, never a passing gate. Classification made this
  # near-impossible; the assertion is the load-bearing backstop the reviewer asked for.
  if [ "${ran}" -eq 0 ]; then
    echo "  ${name}: GATE DID NOT EXECUTE under the mutant — 0 tests ran (-tags '${run_tags}'). Runner"
    echo "         error, NOT a passing gate." >&2
    return 4
  fi

  # WHICH GATES DID THIS MUTATION ACTUALLY REDDEN? (OPEN-FINDINGS 24MUT-P11, gates/D0 G0.3j, 2026-07-31.)
  #
  # `gate_rc` is the exit code of the PACKAGE for the WHOLE `-run` selection, and a `-run` pattern is an
  # unanchored regex that may select more than one top-level gate. One failing test plus one passing test is
  # indistinguishable, at that exit code, from all-failing — so a gate could be GREEN BEFORE the mutation and
  # GREEN UNDER IT, which is this function's own definition of VACUOUS a few lines down, and be counted as
  # caught. LIVE INSTANCE: gates/L2.3's presence/absence pair, where the mutant's own over-application guards
  # assert that the arm the SECOND gate observes is left standing, so that gate could not have gone red under
  # the only mutant recorded for it.
  #
  # The contract requires the TRANSCRIPT, not the pattern-arity proxy. Refusing every pattern that matches
  # two gates would equalise the exit code with one gate's outcome without ever asking whether that gate went
  # PASS → FAIL, and it would make a TRUE statement unrecordable — one mutation really can red two gates, and
  # gates/L1.3's refuse-all mutant says so on purpose. Pattern arity is a fact about a filename; redness is
  # the property. Observe the EFFECT.
  #
  # TOP-LEVEL LINES ONLY (no leading blanks in the match): a subtest result is indented, and a subtest is not
  # a gate — the `.gate` pattern's top-level segment is what selects a Test function.
  #
  # AND THE VERDICT IS TAKEN FROM POSITIVE EVIDENCE ON BOTH SIDES — a gate is uncertified when it is observed
  # PASS at baseline and observed PASS or SKIP under the mutation, never merely when a FAIL line is absent.
  # A mutation that makes the gate package panic can leave no result line at all for a test that did red, and
  # inferring "left green" from a missing line would refuse a mutant that certified everything it claimed.
  post_red="$(printf '%s\n' "${run_out}" | sed -n 's/^--- FAIL: \([A-Za-z0-9_][A-Za-z0-9_]*\).*/\1/p')"
  post_live="$(printf '%s\n' "${run_out}" | sed -n 's/^--- PASS: \([A-Za-z0-9_][A-Za-z0-9_]*\).*/\1/p'
                printf '%s\n' "${run_out}" | sed -n 's/^--- SKIP: \([A-Za-z0-9_][A-Za-z0-9_]*\).*/\1/p')"
  base_green="$(printf '%s\n' "${base_out}" | sed -n 's/^--- PASS: \([A-Za-z0-9_][A-Za-z0-9_]*\).*/\1/p')"

  # The premise of everything below is that the baseline transcript is readable. A GREEN baseline with no
  # named passing gate in it means the cached transcript is gone, not that there is nothing to certify, and
  # answering the coverage question from an empty set is how a check reports success having checked nothing.
  if [ -z "${base_green}" ]; then
    echo "  ${name}: BASELINE TRANSCRIPT UNREADABLE — the gate passed before the mutation but no top-level" >&2
    echo "         result line can be read back, so which gates this mutant certifies cannot be decided." >&2
    echo "         Runner error (a lost baseline cache entry), NOT a verdict about the gate." >&2
    return 2
  fi

  uncertified=""
  for bg in ${base_green}; do
    printf '%s\n' "${post_red}" | grep -qxF "${bg}" && continue
    printf '%s\n' "${post_live}" | grep -qxF "${bg}" || continue
    uncertified="${uncertified} ${bg}"
  done

  if [ "${gate_rc}" -ne 0 ]; then
    # Some gate in the selection went red — but not this one, and NAMING it is the actionable half. A
    # refusal that says "something in this selection stayed green" leaves the reviewer to find which.
    if [ -n "${uncertified}" ]; then
      echo "  ${name}: NOT CERTIFIED —${uncertified}" >&2
      echo "         was GREEN before this mutation and is GREEN (or SKIPPED) under it, while other gates" >&2
      echo "         its \`-run\` pattern selects went red. A mutant certifies the gates it REDDENS, not the" >&2
      echo "         gates its pattern selects; for the gate above this mutant is VACUOUS and the pass may" >&2
      echo "         not count it. Narrow the pattern in ${name%.sh}.gate to the gate this mutation really" >&2
      echo "         reddens, and record a mutant for the one it does not (OPEN-FINDINGS 24MUT-P11)." >&2
      return 1
    fi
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

# tree_sig is the working tree's IDENTITY — what the runner borrowed and must hand back. It is taken before
# a mutation is applied and again after the restore, and if the two differ the restore was NOT TOTAL and no
# clean verdict may be reported over it (OPEN-FINDINGS 24RUN-P4; gates/D0 G0.3e).
#
# TWO OBSERVATIONS, not one, because each is blind where the other sees:
#   git status --porcelain   the INDEX/worktree SPLIT. The operator's staged-new file coming back as `??`
#                            where it went in as `A ` is work this runner lost, and no content digest of
#                            any kind can see that difference.
#   git diff HEAD            the CONTENT. A mutation that lands ON an already-dirty file leaves the
#                            porcelain letter identical, so status alone reads that damage as no change.
#
# --untracked-files=no, deliberately, and this is the one judgement call in the function. gates/D0's own
# gate tests create untracked scratch UNITS UNDER THE REPO ROOT and run this runner inside them — a
# fingerprint that reads untracked state would trip on the exam observing itself, and a hard refusal that
# fires at random is worse than no hard refusal, because it is the one people learn to re-run past. THAT
# IS THE WHOLE OF THE REASON, and it is the reason recorded because it is the one that was measured.
#
# WHAT THE CARVE-OUT COSTS, AND THE ARGUMENT THAT USED TO HIDE IT (OPEN-FINDINGS 24RUN-P8, prover pass 52;
# re-measured by the builder before this text was changed). This header also used to argue that an
# untracked path is not restore_tree's responsibility because a mutation that creates one is invisible to
# the content diff, "so it is already refused as a NO-OP one check earlier". FALSE — and false in a way
# that mattered, because it read as though the carve-out cost nothing. Two arms, one-mutant synthetic unit,
# throwaway clone, tracked state clean and committed before each run:
#
#   creation ONLY               refused, rc 3 (no-op) — AND BOTH CREATED PATHS ARE STILL THERE afterwards.
#                               The refusal is a verdict about coverage. It removes nothing.
#   creation PLUS a tracked     `all 1 recorded mutant(s) in gates/AAP still apply`, rc 0, tracked state
#   edit (a real mutation)      clean, and both created paths still there.
#
# The no-op question is asked ONCE, of the WHOLE mutation's tracked diff (pre_sig, in apply_one) — never of
# each created path. So the moment a mutant does anything to tracked source, which is what a mutant is for,
# its untracked litter rides through a clean verdict untouched. That is outside what this fingerprint
# promises, by choice and for the reason above; it is not something the refusal above ever prevented.
# The standing measurement of what the choice permits is the gates/D0 mutant
# g03e-created-path-is-left-behind: a path unstaged and left on disk is invisible HERE, and visible to
# G0.3e, because the gate takes its porcelain observation WITHOUT this carve-out.
#
# --no-renames for the same reason it now appears at every dirty-set site in this file: a similarity
# heuristic makes the fingerprint depend on how much the damage happens to RESEMBLE something else.
tree_sig() {
  ( cd "${root}" && { git status --porcelain --untracked-files=no; git diff HEAD --no-renames; } ) \
    | git hash-object --stdin
}

# snapshot_dirty copies every dirty tracked file's CURRENT content into <snapdir>, preserving repo-relative
# paths. This is the only record of uncommitted work that a mutant is about to overwrite; without it the
# restore has nothing to return the tree to but HEAD, which is not where it started.
#
# --no-renames (2026-07-30, 24RUN-P4): without it a mutation that MOVES an operator's dirty file is reported
# as the destination alone, the source is never snapshotted, and the copy-back has nothing to give back.
snapshot_dirty() {
  sd="$1"
  ( cd "${root}" && git diff HEAD --name-only --no-renames ) | while IFS= read -r p; do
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
# THE DIRTY SET IS PARTITIONED, and the partition is the difference between a repair and a report of one
# (REVIEW-F-r13-1-24CITE-P2.md §4a, reviewer-measured; reproduced here against this exact function text
# before changing it). A mutant that CREATES a file must `git add` it, or `git diff HEAD` cannot see the
# mutation at all and the runner reads it as "changed nothing". But a created path does not exist at
# <base>, and `git checkout <base> -- <paths>` VALIDATES THE WHOLE PATHSPEC FIRST AND ABORTS AS A UNIT:
#
#   $ printf 'mutated\n' > tracked.txt                      # the ordinary half of the mutation
#   $ mkdir gate && printf … > gate/g_test.go && git add gate/g_test.go
#   DIRTY SET: gate/g_test.go tracked.txt
#   error: pathspec 'gate/g_test.go' did not match any file(s) known to git
#   restore_tree rc=0
#   AFTER: tracked.txt=mutated  gate-exists=yes
#
# So the created file survived AND the unrelated tracked file was left mutated — and the function
# returned 0. That is 24RUN-P3's shape (a repair path that reports success and repairs nothing) inside
# the mechanism built to catch exactly that, and the snapshot half cannot help: on a clean tree the
# snapshot is empty. It is also why G0.2b — whose only red-making mutation CREATES the `gate/` directory
# it forbids — was recorded UNCERTIFIABLE rather than merely uncovered.
#
# Hence: paths that exist at <base> are checked out ONE AT A TIME (a batch is what "aborts as a unit"
# means), paths that do not are deleted and unstaged, and neither kind can abort the other.
#
# --no-renames, AND A THIRD ARGUMENT (2026-07-30, OPEN-FINDINGS 24RUN-P4, gates/D0 G0.3e). Both halves are
# needed and they answer different questions.
#
# THE HEURISTIC. `git diff HEAD --name-only` PERFORMS RENAME DETECTION AND PRINTS ONLY THE DESTINATION.
# Measured, git 2.50.1, `diff.renames` unset (it defaults to true):
#
#   $ git mv a.txt b.txt
#   $ git diff HEAD --name-only                b.txt
#   $ git diff HEAD --name-only --no-renames   a.txt
#                                              b.txt
#
# So for a mutation that MOVES a tracked file the SOURCE was never in the dirty set — never checked out,
# left deleted in the worktree AND in the index — while the DESTINATION, absent at <base>, was deleted by
# the created-path arm below. Both paths left the tree, and the sweep printed `all 1 recorded mutant(s)
# still apply` and exited 0. A TRACKED FILE DESTROYED BY THE EXAM, shipping on the next `git commit -a`.
#
# The fix is NOT "handle renames" — it is *never let a similarity heuristic collapse two paths into one*,
# which is one layer up from rename and from copy, and is why no branch here mentions either.
#
# THE ASSERTION is the half that generalises past the heuristic. The partition models create and modify; it
# does not model mode change, symlink or submodule, and the shape after those is not enumerable from here.
# So the caller passes the tree_sig it took BEFORE the mutation and this function checks it afterwards: a
# mismatch is a HARD REFUSAL, whatever produced it. That closes the class rather than one member of it —
# and it is the sentence this function's own error path has been violating since it was written, which
# prints `could not restore … CONTINUING with the rest.` and returns 0 regardless (docs/04 A04, a control
# that reports success having observed a failure, inside the mechanism built to catch exactly that).
#
# The third argument is OPTIONAL only so that a caller which has not yet taken a fingerprint cannot silently
# pass an empty one and get a green answer; every caller in this file passes it.
#
# RE-ENTRANCY (added 2026-07-29 with the interrupt trap): POSIX sh has no locals, so every name here is
# global. The first draft used `base`, `sd`, `c`, `p` — and the signal handler calls this function, so a
# signal arriving while an ERROR path was already inside it re-entered with `c` half-assigned. MEASURED:
# `git checkout` was handed the runner's own console text as a pathspec ("error: pathspec 'FAILED' did not
# match any file"), the restore silently did nothing, and the mutation stayed live in the tree — a repair
# path that reports success and repairs nothing, inside the mechanism built to catch exactly that. The
# `rt_` prefix is not decoration; it is what makes the handler safe to call from anywhere.
restore_tree() {
  rt_base="$1"; rt_sd="$2"; rt_want="${3:-}"
  # `git diff HEAD`, not `git diff`: on the success path this runs AFTER `git reset --soft ${orig_head}`,
  # which leaves the mutation STAGED — so worktree-vs-index is empty and a plain `git diff` would find
  # nothing to restore and silently leave the mutation in the tree. Measured: the first draft did exactly
  # that and ended a green pass with three files still mutated.
  rt_c="$(cd "${root}" && git diff HEAD --name-only --no-renames)"
  if [ -n "${rt_c}" ]; then
    printf '%s\n' "${rt_c}" | while IFS= read -r rt_p; do
      [ -n "${rt_p}" ] || continue
      if ( cd "${root}" && git cat-file -e "${rt_base}:${rt_p}" 2>/dev/null ); then
        # Exists at base: an ordinary restore. PER PATH, never `xargs ... --` over the whole set — see
        # the header. A failure here reports and does NOT abort the paths behind it.
        if ! ( cd "${root}" && git checkout -q "${rt_base}" -- "${rt_p}" 2>/dev/null ); then
          echo "  restore_tree: could not restore ${rt_p} from ${rt_base} — CONTINUING with the rest." >&2
        fi
      else
        # Absent at base: this path was CREATED. `git checkout` cannot restore a path that does not
        # exist in the base tree, and that is the whole defect — it refuses the entire pathspec.
        #
        # …unless the SNAPSHOT holds it, and that third term is what keeps this non-destructive. The
        # snapshot is taken BEFORE the mutant runs, so a created-path that appears in it is not the
        # mutant's: it is the operator's own staged-new work, dirty before we started. Deleting that
        # would make the runner destroy uncommitted work, which is the failure `snapshot_dirty` was
        # added to prevent. We leave it, and the copy-back below restores its content.
        if [ -n "${rt_sd}" ] && [ -f "${rt_sd}/${rt_p}" ]; then
          continue
        fi
        ( cd "${root}" && git rm -q --cached --ignore-unmatch -- "${rt_p}" >/dev/null 2>&1 )
        rm -f "${root}/${rt_p}"
        echo "  restore_tree: removed ${rt_p} — created by this mutation, absent at ${rt_base}." >&2
        # …and the DIRECTORIES it created with it. G0.2b's subject is a second gates-shaped DIRECTORY
        # (`gate/` singular, which defeated G0.2a's first version in eleven minutes), so a restore that
        # leaves an empty `gate/` behind has not restored the property the gate is about. `rmdir` only
        # ever removes an EMPTY directory, so this cannot reach anything the mutation did not create.
        rt_d="$(dirname "${rt_p}")"
        while [ "${rt_d}" != "." ] && [ "${rt_d}" != "/" ] && [ -n "${rt_d}" ]; do
          rmdir "${root}/${rt_d}" 2>/dev/null || break
          rt_d="$(dirname "${rt_d}")"
        done
      fi
    done
  fi
  if [ -d "${rt_sd}" ]; then
    ( cd "${rt_sd}" && find . -type f ) | sed 's#^\./##' | while IFS= read -r rt_p; do
      [ -n "${rt_p}" ] || continue
      cp "${rt_sd}/${rt_p}" "${root}/${rt_p}"
    done
  fi

  # AND NOW ASK WHETHER ANY OF THAT WORKED. Everything above is a hypothesis about the shapes a mutation
  # can take; this is the measurement. It is deliberately the LAST thing the function does, and its answer
  # is the function's return value, because a restore whose success is assumed is a restore that has
  # already been observed to fail silently three times in this file's history.
  [ -n "${rt_want}" ] || return 0
  rt_got="$(tree_sig)"
  if [ "${rt_got}" = "${rt_want}" ]; then
    return 0
  fi
  echo "  restore_tree: THE TREE IS NOT WHAT IT WAS. The mutation was applied and the restore did not put" >&2
  echo "         it back — some tracked path has gained or lost a difference against HEAD, or changed" >&2
  echo "         content, across this apply/restore cycle. This is LOST SOURCE, not a wrong verdict: it" >&2
  echo "         ships on the next \`git commit -a\`. Refusing to report a clean verdict over it, and" >&2
  echo "         REFUSING TO MUTATE ANY FURTHER — a second mutation on a tree that is already not what it" >&2
  echo "         was compounds the damage and makes every verdict after it uninterpretable (24RUN-P4)." >&2
  echo "         \`git status --porcelain\` is now:" >&2
  ( cd "${root}" && git status --porcelain --untracked-files=no ) | head -20 | sed 's/^/           /' >&2
  echo "         Recover with \`git status\` and \`git checkout -- <path>\` before re-running." >&2
  return 1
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

  damaged=0
  for msh in "${mut_dir}"/*.sh; do
    [ -f "${msh}" ] || continue
    any=1
    apply_one "${msh}" "${mode}"
    case "$?" in
      0) certified=$((certified + 1)) ;;      # RED — green before, red after: the gate caught its mutant
      5) deferred=$((deferred + 1)) ;;        # livegate mutant, verdict deferred to the box (CI mode)
      7) unreachable=$((unreachable + 1)) ;;  # the gate observed nothing here — missing ingredient
      8) fail=1; damaged=1 ;;                 # the tree did not come back — 2026-07-30, 24RUN-P4
      *) fail=1 ;;                            # 1 vacuous / 2 infra / 3 no-op / 4 no-execute / 6 red-before
    esac
    # Every other outcome is a fact about one mutant and the pass carries on to measure the next. This one
    # is a fact about the TREE, and the next mutant would be applied on top of it: the damage compounds and
    # every verdict after it describes a tree nobody has. Stop where the damage is still one mutant wide.
    if [ "${damaged}" -eq 1 ]; then
      echo "STOPPING THE PASS: the working tree was not restored (see above). The mutants after ${name}"
      echo "in ${dir} were NOT run, so this pass says nothing about them in either direction."
      break
    fi
  done
  rm -rf "${bl_cache}"
  unset bl_cache

  if [ "${any}" -eq 0 ]; then
    echo "mutants: no mutants in ${mut_dir}" >&2
    exit 2
  fi
  if [ "${damaged}" -ne 0 ]; then
    echo "MUTANT PASS ABORTED: THE WORKING TREE WAS NOT RESTORED. This is not a verdict about any gate —"
    echo "it is lost source in your checkout. Run \`git status\` and repair it before anything else."
    exit 1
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
  --verify-coverage) coverage_and_rot "${2:-}"; exit $? ;;
  --verify-applies)
    ap_cache="$(mktemp -d)"; export ap_cache
    verify_applies "${2:-}"; va_rc=$?
    rm -rf "${ap_cache}"; unset ap_cache
    exit "${va_rc}"
    ;;
  --apply)           apply_one "${2:-}" live; exit $? ;;
  --apply-all)       apply_all "${2:-}" ci ;;
  --apply-live)      apply_all "${2:-}" live ;;
  --exam-residue)    exam_residue; exit $? ;;
  --exam-clear)      shift; exam_clear "$@"; exit $? ;;
  --exam-mark)       exam_mark "${2:-}"; exit $? ;;
  --exam-mark-worktree) exam_mark_worktree "${2:-}" "${3:-}"; exit $? ;;
  *)
    echo "usage: mutants.sh --calibrate <fixture> | --verify-coverage <dir> | --verify-applies <dir> |" >&2
    echo "       --apply <mutant> | --apply-all <dir> (CI, defers livegate) | --apply-live <dir> (box)" >&2
    echo "       --exam-residue (has a residue entered history since the last clean point?) |" >&2
    echo "       --exam-clear [--dismiss <sha>…] (record HEAD as that clean point, naming every" >&2
    echo "       residue the bound retires when the detector is red) | --exam-mark <name>" >&2
    exit 2
    ;;
esac
