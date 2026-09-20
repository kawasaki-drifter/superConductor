#!/bin/sh
# citations.sh — THE CITATION CENSUS. Built to the frozen contract in
# `gates/citation-routing/CONTRACT.md` (§2 the declaration form, §3 this script). OPEN-FINDINGS 24TRIP-P20.
#
#   sh scripts/citations.sh --check [--root <dir>]
#
# THE PROPERTY, one sentence: a citation of a finding id that has no ledger row is legitimate exactly when
# it is DECLARED PROSPECTIVE at the site that makes it, and a row filed later at that number does not
# silently satisfy it.
#
# WHY THIS LIVES IN `scripts/` AND NOT IN `gates/`. `G0.9` asks one question of every cited id — does a row
# exist — and both remedies it prints, file the row and fix the typo, are unavailable to the party that
# trips it. Its escape hatch is a Go map inside the exam, capped and shrink-only, which the builder cannot
# reach at all. This census is the reachable mechanism: the party that writes the citations can write the
# declaration, and can run the thing that judges it.
#
# THIS IS NOT A SECOND `G0.9`. `G0.9` stays as the exam's own independent control and reads the same form at
# FILE granularity; this resolves PER SITE and is therefore the stricter of the two. Where they differ, the
# census refusing what `G0.9` admits is the census doing its job (gates/D0/CONTRACT.md's r133 change log).
#
# EXIT: 0 no violations · 1 one or more violations · 2 the census CANNOT ANSWER. On 2 it prints
# `CENSUS: CANNOT ANSWER — <reason>` and NO summary line, because a summary is a claim that the census ran.
#
# ONE EXEMPTION, AND IT IS NOT THIS SCRIPT'S. See §"the backlog" below and REPORT-24TRIP-P20-builder.md
# HOLE 1: the tree carries five ids that are cited with no row and that no builder-reachable edit can clear
# (their sites are in `gates/` and in the reviewer's own REVIEW files, and they are OWED ROWS rather than
# prospective, so a declaration would be false at them). The exam already declares them, by name, with a
# reason, capped and shrink-only. This census reads THAT list and keeps none of its own — a second
# hand-maintained list that must agree with the first is 24TRIP-P6 in miniature, which this unit's contract
# invokes to refuse a registry file. Growing the exemption therefore remains a `gates/` edit.
set -u

self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
default_root=$(CDPATH= cd -- "${self_dir}/.." && pwd)

mode=""
root=""

cannot() {
    printf 'CENSUS: CANNOT ANSWER — %s\n' "$1"
    exit 2
}

while [ $# -gt 0 ]; do
    case "$1" in
    --check)
        mode="check"
        shift
        ;;
    --root)
        if [ $# -lt 2 ]; then
            cannot "--root needs a directory"
        fi
        root="$2"
        shift 2
        ;;
    -h | --help)
        printf 'usage: sh scripts/citations.sh --check [--root <dir>]\n'
        printf '  the citation census (OPEN-FINDINGS 24TRIP-P20, gates/citation-routing/CONTRACT.md)\n'
        exit 0
        ;;
    *)
        cannot "unknown argument \`$1\` — usage: sh scripts/citations.sh --check [--root <dir>]"
        ;;
    esac
done

if [ "${mode}" != "check" ]; then
    cannot "no mode given — usage: sh scripts/citations.sh --check [--root <dir>]"
fi

if [ -z "${root}" ]; then
    root="${default_root}"
fi
if [ ! -d "${root}" ]; then
    cannot "the root \`${root}\` is not a directory"
fi
root=$(CDPATH= cd -- "${root}" && pwd)

# THE COMMIT-TIME LEDGER READ (`G-CIT-k`, `24CONF-P2`). The two declared ledger files decide whether a
# citation resolves, and a `git commit` landing right now commits the INDEX, not the working tree — so a
# tracked ledger row edited on disk but never `git add`ed must not resolve a citation here, the same as it
# would not exist in the commit about to land. When `${root}` is a git working tree, read each ledger file
# out of the INDEX (`git show :<path>`, i.e. HEAD plus anything staged) into a scratch copy and point the
# census at that instead of the live file; a file not tracked there (or no git at all — every constructed
# fixture that never calls `git init`) falls back to the plain disk read, unchanged from before this arm.
ledger_src="${root}/OPEN-FINDINGS.md"
ledgerarchive_src="${root}/OPEN-FINDINGS-ARCHIVE.md"
citations_tmpdir=""
citations_snapdir=""
cleanup_citations_tmpdir() {
    if [ -n "${citations_tmpdir}" ]; then
        rm -rf "${citations_tmpdir}"
    fi
    if [ -n "${citations_snapdir}" ]; then
        rm -rf "${citations_snapdir}"
    fi
}
trap cleanup_citations_tmpdir EXIT INT TERM

is_git_worktree=0
if git -C "${root}" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    is_git_worktree=1
    citations_tmpdir=$(mktemp -d 2>/dev/null) || cannot "could not create a scratch directory for the commit-time ledger read"
    if git -C "${root}" show ":OPEN-FINDINGS.md" >"${citations_tmpdir}/OPEN-FINDINGS.md" 2>/dev/null; then
        ledger_src="${citations_tmpdir}/OPEN-FINDINGS.md"
    fi
    if git -C "${root}" show ":OPEN-FINDINGS-ARCHIVE.md" >"${citations_tmpdir}/OPEN-FINDINGS-ARCHIVE.md" 2>/dev/null; then
        ledgerarchive_src="${citations_tmpdir}/OPEN-FINDINGS-ARCHIVE.md"
    fi
fi

# THE WINDOW — identical to `G0.9`'s, deliberately. Three exclusions, all narrow: `AUDIT-*` is where an
# out-of-loop pass FILES ids before the operator routes them, and both declared ledger files' own row
# bodies cross-reference other rows (24LEDGER-P3: the archived ledger's rows cite other ids in their text
# same as the live one's), so scanning either would make every citation self-satisfying.
#
# The census reads the whole tree, so the walk is the mechanism most able to report success over nothing:
# the anti-vacuity floors below (50 ledger rows, 20 distinct cited ids) are what make its silence mean
# something.
LC_ALL=C
export LC_ALL

# THE COMMIT-TIME CITING WALK (`G-CIT-l`, `24CONF-P11`). Same property as the ledger read above, applied
# to the OTHER half of the census: the files scanned FOR citations must be the ones a `git commit` landing
# right now would actually contain, not whatever happens to be on disk. When `${root}` is a git working
# tree, the candidate set is `git ls-files` (tracked + staged paths only — an untracked scratch file never
# appears there, which is direction A's fix for free) and each candidate's CONTENT is read out of the
# INDEX (`git show :<path>`, i.e. what `git commit` would produce) into a scratch snapshot tree mirroring
# the same relative layout — so a working-tree edit that was never re-staged (direction B) is invisible to
# the scan and the staged content is what gets read. Falls back to the plain disk `find`, unchanged from
# before this arm, when `${root}` is not a git work tree (every constructed fixture in every other arm).
walk_root="${root}"

if [ "${is_git_worktree}" = "1" ]; then
    citations_snapdir=$(mktemp -d 2>/dev/null) || cannot "could not create a scratch directory for the commit-time citing-walk snapshot"
    git -C "${root}" ls-files | while IFS= read -r relpath; do
        case "${relpath}" in
        .git/* | */.git/* | node_modules/* | */node_modules/* | .build/* | */.build/*)
            continue
            ;;
        esac
        base=$(basename -- "${relpath}")
        case "${base}" in
        AUDIT-* | OPEN-FINDINGS.md | OPEN-FINDINGS-ARCHIVE.md)
            continue
            ;;
        esac
        case "${base}" in
        *.md | *.go | *.sh | *.json | *.txt | *.yaml | *.yml | *.swift | *.gate | *.plist | justfile) ;;
        *)
            continue
            ;;
        esac
        destfile="${citations_snapdir}/${relpath}"
        mkdir -p "$(dirname -- "${destfile}")" 2>/dev/null
        git -C "${root}" show ":${relpath}" >"${destfile}" 2>/dev/null
    done
    walk_root="${citations_snapdir}"
fi

if [ "${is_git_worktree}" = "1" ]; then
    find "${walk_root}" -type f -print
else
    find "${walk_root}" \
        \( -name .git -o -name node_modules -o -name .build \) -prune -o \
        -type f \
        \( -name '*.md' -o -name '*.go' -o -name '*.sh' -o -name '*.json' -o -name '*.txt' \
        -o -name '*.yaml' -o -name '*.yml' -o -name '*.swift' -o -name '*.gate' -o -name '*.plist' \
        -o -name justfile \) \
        ! -name 'AUDIT-*' ! -name 'OPEN-FINDINGS.md' ! -name 'OPEN-FINDINGS-ARCHIVE.md' \
        -print
fi |
    awk \
        -v root="${walk_root}" \
        -v ledger="${ledger_src}" \
        -v ledgerarchive="${ledgerarchive_src}" \
        -v control="${root}/gates/D0/g09_finding_routing_test.go" '
# ------------------------------------------------------------------------------------------------
# The id shape is `G0.9`s, character for character. The two scanners must not drift into recognising
# two different kinds of token: the census would then refuse citations the control never saw, or admit
# ones it reds, and neither disagreement would be about the property.
#
# POSIX ERE has no \b, so the word boundary is checked by hand on the bytes either side of the match —
# same semantics as Gos [0-9A-Za-z_].
# ------------------------------------------------------------------------------------------------
function trim(s) {
    sub(/^[ \t\r]+/, "", s)
    sub(/[ \t\r]+$/, "", s)
    return s
}

function words(s,   a) {
    s = trim(s)
    if (s == "") return 0
    return split(s, a, "[ \t]+")
}

function wordchar(c) {
    if (c == "") return 0
    return (c ~ /[A-Za-z0-9_]/)
}

# idsOn fills IDS[1..n] with every finding id cited on one line, in order. Duplicates included: the
# de-duplication is per (line, id) at classification time, because a site is the unit of the verdict.
#
# THE NEIGHBOUR ON EITHER SIDE MAY BE ABSENT, AND ABSENT IS NOT A WORD CHARACTER. At the first byte of a
# line there is no preceding byte — and asking for one BY INDEX does not answer "nothing". Measured on this
# host, `awk version 20200816`: `substr("ABC", 0, 1)` is `A`, not `""`. For a token at column 1 that is the
# FIRST BYTE OF THE TOKEN ITSELF, always a digit, so the id was judged as though a word character preceded
# it — judged against itself — and discarded. `wordchar("")` already answers 0, which is the whole reason
# the TRAILING side has been right all along: an index PAST the end does return the empty string. So the
# fix is to ask only when there IS a byte to ask about, and the two sides become one rule.
#
# THE BOUNDARY TEST ITSELF IS UNTOUCHED. Deleting it is the cheapest way to admit column 1, and it would
# make every version string and every date a citation. 24TRIP-P21; gates/citation-position/CONTRACT.md §1.
#
# THE FIX IS IN THE EXTRACTOR, NOT IN THE REPORTER, and deliberately: the anti-vacuity floor counts the
# distinct ids this function returns. A census that saw column 1 when reporting violations but not when
# counting them would answer CANNOT ANSWER over a fully routed tree — silence with a reason attached.
#
# NO APOSTROPHE APPEARS IN THIS COMMENT, or anywhere in this awk program. The program is one single-quoted
# shell word, so an apostrophe ends it and the rest of the census becomes shell. Measured the hard way
# while writing this block: sh reported a syntax error on the function header below.
function idsOn(line,   s, base, cnt, tok, start, before) {
    split("", IDS)
    cnt = 0
    s = line
    base = 0
    while (match(s, IDRE)) {
        start = base + RSTART
        tok = substr(s, RSTART, RLENGTH)
        before = ""
        if (start > 1) before = substr(line, start - 1, 1)
        if (!wordchar(before) && !wordchar(substr(line, start + RLENGTH, 1))) {
            cnt++
            IDS[cnt] = tok
        }
        base = start + RLENGTH - 1
        s = substr(s, RSTART + RLENGTH)
    }
    return cnt
}

# readdecl reads ONE line and answers what the citer wrote there, in RD_STATE / RD_ID:
#
#   "decl" — a well-formed declaration of RD_ID (contract §2: the literal marker, the id optionally
#            backticked, a spaced em/en/ASCII separator, and a subject of >= 24 bytes AND >= 4 words).
#   "mal"  — a `PROSPECTIVE:` marker naming RD_ID that is NOT well formed.
#   "none" — no marker this census can judge.
#
# BOTH floors, never one. A byte floor alone is satisfied by one long token; a word floor alone by four
# one-letter words. And a bare marker must not declare: if it did, the escape hatch would be ONE WORD and
# the property would be satisfied by writing the string somewhere — which is the sentence 24LEDGER-P1 was
# filed about.
#
# A marker with NO id-shaped token after it reads as "none" and not as "mal". Contract §3 lists "missing
# id" among the malformed cases; taken literally that reds this tree on the two files that TEACH the form
# (`G0.9`s own remedy text, `PROSPECTIVE: <the id> — ...`, and the contracts own example, which is
# deliberately not id-shaped for exactly this reason). Recorded as a deviation with the argument in
# REPORT-24TRIP-P20-builder.md HOLE 2 rather than taken silently.
function readdecl(line, p,   rest, tick, id, subj) {
    RD_STATE = "none"
    RD_ID = ""
    rest = substr(line, p + 12)
    sub(/^[ \t]+/, "", rest)
    tick = 0
    if (substr(rest, 1, 1) == "`") {
        tick = 1
        rest = substr(rest, 2)
    }
    if (!match(rest, "^" IDRE)) return
    id = substr(rest, 1, RLENGTH)
    rest = substr(rest, RLENGTH + 1)
    if (wordchar(substr(rest, 1, 1))) return
    RD_ID = id
    RD_STATE = "mal"
    if (tick) {
        if (substr(rest, 1, 1) != "`") return
        rest = substr(rest, 2)
    }
    if (!match(rest, "^[ \t]+(—|–|-)[ \t]+")) return
    subj = trim(substr(rest, RLENGTH + 1))
    if (length(subj) >= MINBYTES && words(subj) >= MINWORDS) RD_STATE = "decl"
}

function emit(class, id, rel, line) {
    nviol++
    OUT[++nout] = class " " id " " rel ":" line
}

# parseLedgerFile reads ONE ledger file, if it opens, and adds its rows to the shared `rows` set and
# `nrows` count. Returns 1 if the file opened (even if empty), 0 if it could not be opened — the caller
# sums this over the CLOSED file set so "fatal" means "neither could be opened", not "one was empty".
function parseLedgerFile(file,   line, r, s, p) {
    r = (getline line < file)
    if (r < 0) return 0
    while (r > 0) {
        if (substr(line, 1, 1) == "|") {
            s = substr(line, 2)
            p = index(s, "|")
            if (p > 0) s = substr(s, 1, p - 1)
            gsub(/[ \t`*]/, "", s)
            if (s ~ ("^" IDRE "$") && !(s in rows)) {
                rows[s] = 1
                nrows++
            }
        }
        r = (getline line < file)
    }
    close(file)
    return 1
}

# ------------------------------------------------------------------------------------------------
BEGIN {
    IDRE = "2[0-9][A-Z][A-Z0-9]{1,9}-(P|Q|F|M)[0-9]+[A-Z]?"
    MINBYTES = 24
    MINWORDS = 4
    MINROWS = 50            # a parser that reads no rows reports every citation unrouted; one that reads
    MINCITED = 20           # them wrongly reports none. An empty input set reports success forever.
    rootcut = length(root) + 2
    nrows = 0; ncited = 0; nres = 0; ndecl = 0; nviol = 0; nout = 0
    nknown = 0; nknownsites = 0; maxknown = -1
    bad = ""

    # --- the ledger — the CLOSED set {OPEN-FINDINGS.md, OPEN-FINDINGS-ARCHIVE.md}, mirroring the
    # --- `ledgerFileNames` closed set in gates/D0/g09_finding_routing_test.go exactly (24LEDGER-P3:
    # --- `4b2308487` split 155 settled rows into the archive and this census still resolved against one
    # --- hard-coded name). A ROW is the first `|`-delimited cell of a `|` line. Presence anywhere in the
    # --- file is NOT a row: at the commit that filed 24LEDGER-P1, `grep -c` answered 2 for an id with no
    # --- row, because the new rows MENTION the unrouted ids in their bodies.
    #
    # A missing file is skipped, not fatal — OPEN-FINDINGS-ARCHIVE.md did not exist before `4b2308487`.
    # Fatal only when NEITHER can be opened: one of them is the only thing that routes a finding to a lane.
    nfound = 0
    nfound += parseLedgerFile(ledger)
    nfound += parseLedgerFile(ledgerarchive)
    if (nfound == 0) {
        bad = "neither OPEN-FINDINGS.md nor OPEN-FINDINGS-ARCHIVE.md is readable under this root — one of them is the only thing that routes a finding to a lane, and their combined absence is not `everything is fine`"
    }

    # --- the backlog, read from the EXAM and never kept here. See the header. An absent control (every
    # --- constructed fixture) means NO exemptions, which is the strict direction; a control that stops
    # --- parsing means the same. The failure mode is a loud red naming the ids, not a silent pass.
    r = (getline line < control)
    while (r > 0) {
        if (index(line, "var knownUnrouted = map") == 1) inmap = 1
        else if (inmap && index(line, "}") == 1) inmap = 0
        else if (inmap && match(line, "\"" IDRE "\"[ \t]*:")) {
            id = substr(line, RSTART + 1, RLENGTH - 1)
            sub(/"[ \t]*:$/, "", id)
            if (!(id in known)) {
                known[id] = 1
                nknown++
            }
        }
        if (index(line, "const maxKnown = ") == 1) maxknown = substr(line, 18) + 0
        r = (getline line < control)
    }
    close(control)
}

# ------------------------------------------------------------------------------------------------
# One file per input line, from the walk above.
# ------------------------------------------------------------------------------------------------
{
    path = $0
    rel = substr(path, rootcut)
    split("", L); split("", D); split("", M); split("", SEEN)
    n = 0
    while ((getline line < path) > 0) {
        n++
        L[n] = line
    }
    close(path)

    # Pass one: what the citer DECLARED. A declaration is read before any citation is judged, because it
    # is the thing that decides the verdict of the site it covers.
    for (i = 1; i <= n; i++) {
        p = index(L[i], "PROSPECTIVE:")
        if (p == 0) continue
        readdecl(L[i], p)
        if (RD_STATE == "decl") {
            D[i] = RD_ID
            ndecl++
        } else if (RD_STATE == "mal") {
            M[i] = RD_ID
        }
    }

    # Pass two: every citation, at its own SITE.
    #
    # SCOPE IS PER SITE — the same line as the declaration, or the line immediately following it. A
    # declaration is one person having looked at one sentence; a file-wide licence would be inherited by
    # the next citation someone adds to that file, which is a judgement nobody made about it.
    for (i = 1; i <= n; i++) {
        cnt = idsOn(L[i])
        for (j = 1; j <= cnt; j++) {
            id = IDS[j]
            cited[id] = 1
            if ((i SUBSEP id) in SEEN) continue
            SEEN[i SUBSEP id] = 1
            if ((i in M) && M[i] == id) {
                emit("MALFORMED", id, rel, i)
                continue
            }
            if (id in rows) continue
            if (((i in D) && D[i] == id) || (((i - 1) in D) && D[i - 1] == id)) continue
            if (id in known) {
                nknownsites++
                if (!(id in knownseen)) {
                    knownseen[id] = rel ":" i
                    knowncount[id] = 0
                }
                knowncount[id]++
                continue
            }
            emit("UNROUTED", id, rel, i)
        }
    }

    # A DECLARED id and a ROW of that number MAY NOT COEXIST. Reported at the DECLARATION line, because
    # the declaration is the thing that must be edited — and NOT as UNROUTED, because the remedy is the
    # opposite one: re-point the citation at the row that is actually its subject, or drop the number and
    # describe the successor in prose. A row filed later by someone else about something else is what
    # greened this tree BY COINCIDENCE onto the wrong referent.
    for (i = 1; i <= n; i++) {
        if ((i in D) && (D[i] in rows)) emit("COLLIDES", D[i], rel, i)
    }
}

# ------------------------------------------------------------------------------------------------
END {
    if (bad != "") {
        print "CENSUS: CANNOT ANSWER — " bad
        exit 2
    }
    if (nrows < MINROWS) {
        print "CENSUS: CANNOT ANSWER — only " nrows " ledger row id(s) parsed out of {OPEN-FINDINGS.md, OPEN-FINDINGS-ARCHIVE.md}, floor " MINROWS ". A parser that reads no rows reports EVERY citation unrouted; one that reads them wrongly reports none. Either way it is not observing, and the second failure is silent."
        exit 2
    }
    for (id in cited) {
        ncited++
        if (id in rows) nres++
    }
    if (ncited < MINCITED) {
        print "CENSUS: CANNOT ANSWER — only " ncited " distinct finding id(s) cited anywhere under this root, floor " MINCITED ". The walk is not reaching the files it must read, and an empty input set reports success forever."
        exit 2
    }
    if (maxknown >= 0 && nknown > maxknown) {
        print "CENSUS: CANNOT ANSWER — " nknown " declared-unrouted id(s) parsed out of the exam control, ceiling " maxknown ". This census keeps no exemption list of its own; if the exam control no longer parses coherently the census cannot know what is exempt, and guessing in the lenient direction is how an exemption list becomes permanent."
        exit 2
    }

    for (k = 1; k <= nout; k++) print OUT[k]

    # The exemptions are PRINTED. An exemption nobody sees is the thing this whole unit was filed about.
    for (id in knownseen) {
        print "KNOWN " id " " knowncount[id] " site(s), first at " knownseen[id] " — declared unrouted by the exam control (gates/D0 G0.9), not by this census"
    }
    if (nknown > 0) {
        print "CENSUS: known-unrouted=" nknown " id(s) over " nknownsites " site(s), sourced from gates/D0/g09_finding_routing_test.go and exempt there; this census keeps no list of its own"
    }

    printf "CENSUS: cited=%d resolving=%d declared=%d violations=%d\n", ncited, nres, ndecl, nviol

    if (nviol > 0) exit 1
    exit 0
}
'
