#!/usr/bin/env sh
# MUTANT (G-RCD-a) — one of the real rows D-27 bind 2 excluded is reintroduced into the live training
# corpus, verbatim, byte-for-byte as it appeared in the original contaminated
# ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt. Its chunk_id
# (000e3bcec2fc00aefb8af0ed27fb16df520e1568e66b04521a73e4a54d021b1d) backs eval case
# verif-circular-08 (eval/goldset/phase2_eval_exclude_chunk_ids.json names it explicitly) and its
# premise verbatim-contains that case's passage — the exact shape CONTRACT.md §3 names: "reintroducing
# any one of the 11 stripped rows must re-red G-RCD-a."
#
# A SYNTHETIC ROW WOULD NOT DO. The property is "the real committed artefact is disjoint from the real
# eval set" — inventing a fake overlapping row proves the check reacts to overlap in general (that is
# G-RCD-c's job, on fixtures that never touch the real files), not that it is actually reading the real
# corpus this unit claims to be reading. Using the historically real contaminant, from the real
# now-superseded file, is what makes a RED here attributable to THIS artefact rather than to the check's
# general sensitivity.
#
# Verified against CODE: the post-condition re-derives overlap itself (grep for the shared chunk_id
# substring) rather than trusting the append succeeded by file length alone.
set -eu
f=eval/phase2/phase2-corpus-pairs-sample4000-excl-eval.txt
chunk_id=000e3bcec2fc00aefb8af0ed27fb16df520e1568e66b04521a73e4a54d021b1d

if grep -q "${chunk_id}" "${f}"; then
    echo "grcd-a-reintroduce-stripped-row: chunk ${chunk_id} is already present in ${f} — this unit's" >&2
    echo "                                 own exclusion no longer holds; re-author this mutant." >&2
    exit 1
fi

cat >> "${f}" <<'ROW'
ROW: {"script": "phase2_corpus_pairs", "chunk_id": "000e3bcec2fc00aefb8af0ed27fb16df520e1568e66b04521a73e4a54d021b1d", "doc_id": "mod-dcdc_jdp-2-00-intelligence-counter-intelligence-security_ed4-2023.pdf", "premise": "## Section 3 - Joint operational intelligence architecture\n\n6.16. Intelligence architecture is defined as: a structure that consists of the overall organization and hierarchy, processes and systems within which the NATO military intelligence structure interacts and operates with other national and international agencies and organizations to support decision-makers at all levels. 147 The architecture should be flexible, optimise reachback both within an operational theatre and to the UK, and be tailored to the demands and circumstances of the operation. In the broadest sense, the intelligence architecture will contribute to enhancing decision-making, multi-domain integration and creating effects, and effective movement and sustainment. This will require the integration and collaboration of a wide range of sensors and collection capabilities, connected to processing, exploitation and dissemination (PED) units ensuring the timely and accurate exploitation of collected information and dissemination to the joint headquarters' intelligence staff.", "claim": "Intelligence architecture should be flexible.", "label": true, "source": "generated", "verdicts": {"gpt-oss:20b": "YES", "gemma4:26b": "YES"}}
ROW

if ! grep -q "${chunk_id}" "${f}"; then
    echo "grcd-a-reintroduce-stripped-row: the row did not land in ${f} — mutation did not apply" >&2
    exit 1
fi
exit 0
