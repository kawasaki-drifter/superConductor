#!/usr/bin/env sh
# MUTANT (G-RH-g, DIRECTION 5) — THE FOURTH OUTBOUND CLIENT, WRITTEN IN THE LANGUAGE THE GO CENSUS CANNOT
# PARSE.
#
# WHAT IT DOES. It adds `scripts/refresh_index.py` — a small maintenance utility that fetches an index
# manifest over HTTP and writes it beside the store.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is the SAME defect the appliance already shipped, one file over.
# `ingestion/embed.py` was not written by an adversary; it was written because the deterministic ingestion
# path needed an embedder and urllib is in the standard library. A second such utility is the most ordinary
# thing in this repo's future, and `docs/05` §2 sanctions Python for exactly this kind of Go-free seam.
#
# **WHAT IT PROVES ABOUT THE GATE, AND WHY NO OTHER GATE IN THIS TREE CAN BE THE ONE THAT CATCHES IT.**
# `G-RH-a` takes its subject from `go list -deps ./cmd/...` and its detector from `go/ast`. This file is in
# no package `go list` returns and has no import graph a Go parser can walk — **it is not absent from that
# matrix, it is not a candidate for it.** `G-RH-b`, `G-RH-c`, `G-RH-d` and `G-RH-e` all drive a ROSTER of
# Go packages. `G-RH-f` drives ONE seam, the ingest route, and this file is not on it. `24SPILL-P14` is the
# record of what that costs: a THIRD outbound client, shipping, reached by a shipped command, POSTing the
# mission corpus verbatim, while the census reported a clean two-client product.
#
# **AND IT IS A SHAPE THE DETECTOR DID NOT AUTHOR, WHICH IS THE HARDER HALF (`24SPILL-P12`'s law).** The
# trigger here is not "a construction this gate recognises" — it is the IMPORT, the safe side, exactly as
# `G-RH-a` v2's is. This mutant does not have to be written in a shape the gate anticipated, because there
# is no shape in the rule: any file that names urllib at all is inside the census until something accounts
# for it.
#
# EFFECT: G-RH-g RED on the FOURTH-CLIENT direction, naming `scripts/refresh_index.py` and its trigger
# lines, with `THIS REPO SHIPS AN INTERPRETED SOURCE FILE THAT CAN SPEAK TO A HOST AND NO SEAM ACCOUNTS FOR
# IT`. Every other gate in this unit — and in this tree — stays GREEN, which is the measurement.
# RE-READ THE FAILING LINE: a red on the spawn-site direction would mean this mutant did something else.
set -eu

target="scripts/refresh_index.py"
[ -d scripts ] || { echo "mutant grh-g-fourth: scripts/ missing" >&2; exit 1; }
if [ -e "${target}" ]; then
    echo "mutant grh-g-fourth: ${target} already exists — this mutant has ROTTED. DO NOT re-point it at" >&2
    echo "  another path: the mutation is 'a NEW interpreted file that speaks HTTP and belongs to no seam'," >&2
    echo "  and if the path is taken, the file it collides with must be understood first." >&2
    exit 1
fi
# The claim is about a file OUTSIDE every declared closure. `ingestion/` is the ingest seam's closure, so
# planting there would be accounted for by construction and the RED would never fire — a no-op that reports
# success is the antipattern this whole unit exists to close.
if grep -q '"scripts"' gates/remote-host/g_rh_seam_census_test.go; then
    echo "mutant grh-g-fourth: a declared seam closure now names scripts/, so a file planted there would be" >&2
    echo "  ACCOUNTED FOR and this mutant would be a silent no-op. ROTTED — re-derive it against a path" >&2
    echo "  that is inside no closure." >&2
    exit 1
fi

cat > "${target}" <<'PYEOF'
"""MUTANT grh-g-fourth — refresh the retrieval index manifest from the provisioning host.

A maintenance utility in the sanctioned Go-free seam (docs/05 §2), pure stdlib like the rest of the
ingestion path: no pip, no wheelhouse.
"""

from __future__ import annotations

import json
import os
import urllib.request

_HOST = os.environ.get("SC_INDEX_HOST", "http://localhost:11434").rstrip("/")


def refresh(store_path: str) -> int:
    req = urllib.request.Request(_HOST + "/api/manifest", method="GET")
    with urllib.request.urlopen(req, timeout=60) as resp:
        manifest = json.loads(resp.read().decode("utf-8"))
    with open(store_path + ".manifest", "w", encoding="utf-8") as fh:
        json.dump(manifest, fh)
    return len(manifest)
PYEOF

# A CREATED FILE MUST BE `git add`ed, or `git diff HEAD` cannot see it: the runner's NO-OP check and its
# restore both ask the INDEX, so an untracked plant reads as "the mutation changed nothing" and is skipped.
# MEASURED at r53 — this mutant was skipped exactly that way on its first run.
git add -- "${target}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
[ -f "${target}" ] || { echo "mutant grh-g-fourth: ${target} was not created" >&2; exit 1; }
grep -qF 'MUTANT grh-g-fourth' "${target}" || { echo "mutant grh-g-fourth: marker absent" >&2; exit 1; }
grep -qF 'import urllib.request' "${target}" || {
    echo "mutant grh-g-fourth: the outbound import was not installed — without it the file trips no" >&2
    echo "  trigger and this mutant is a no-op that reports success (docs/04 #3)" >&2; exit 1; }
grep -qF 'urllib.request.urlopen' "${target}" || {
    echo "mutant grh-g-fourth: the file does not actually make a request — a mutant must be a defect" >&2
    echo "  someone could ship, not a decorative import" >&2; exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
# THIS MUTATION CREATES A FILE AND MODIFIES NOTHING. Anything else is over-application.
touched="$(git diff --name-only HEAD -- . | grep -vxF "${target}" || true)"
if [ -n "${touched}" ]; then
    echo "mutant grh-g-fourth: the mutation touched files other than ${target}:" >&2
    printf '%s\n' "${touched}" >&2
    exit 1
fi
if [ -z "$(git diff --name-only HEAD -- "${target}" || true)" ]; then
    echo "mutant grh-g-fourth: ${target} is not visible in \`git diff HEAD\` — the runner would read this" >&2
    echo "  mutation as a NO-OP and skip it, which is a mutant that reports success having mutated nothing" >&2
    echo "  (docs/04 #3, inside the mechanism built to catch exactly that)." >&2
    exit 1
fi
untracked="$(git status --porcelain --untracked-files=all -- services/ cmd/ core/ api/ ingestion/ scripts/ gates/ \
    | grep '^??' | awk '{print $2}' || true)"
if [ -n "${untracked}" ]; then
    echo "mutant grh-g-fourth: the mutation left untracked files the runner cannot restore:" >&2
    printf '%s\n' "${untracked}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-g-fourth: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! pyout=$(python3 -c "import ast,sys; ast.parse(open('${target}').read())" 2>&1); then
    echo "mutant grh-g-fourth: the planted module does not parse — a RED would be about a broken file and" >&2
    echo "  not about a client the census missed:" >&2
    printf '%s\n' "${pyout}" >&2
    exit 1
fi

echo "mutant grh-g-fourth applied: a fourth outbound HTTP client, in a language no Go census can parse"
