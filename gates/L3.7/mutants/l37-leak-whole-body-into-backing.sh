#!/usr/bin/env sh
# MUTANT (l37-leak-whole-body-into-backing) — CONTRACT.md §5 item 2, THE SECOND, WHOLE-BLOB form of the
# same sentence `l37-leak-body-into-backing` already certifies PER-CLAIM. Re-routes a prior turn's entire
# `Envelope.Body`, UNPARSED, into the current turn's admitted/backing set as ONE synthetic chunk — no
# `json.Unmarshal` step, unlike the sibling mutant. CONTRACT §0 exception 2 (prior answer prose must never
# re-enter a later turn's drafting context, grounding premises, or known/backing set) is the invariant
# this deletes; `threadChunks` is the one function that unions thread-carried evidence into retrieveKnown's
# admitted set.
#
# WHY A SECOND MUTANT, NOT A VARIANT OF THE FIRST (24L37-P1, CONTRACT change log #3): the per-claim mutant
# parses each claim's `Text` out of the prior turn's JSON body and leaks each as its OWN chunk, which
# isolates the sentinel fact from an unrelated distractor claim's injection-trip phrase in the SAME turn.
# This mutant instead leaks the WHOLE body byte-for-byte as a single chunk — a structurally different code
# path a correct implementation must independently avoid (a future fix that blocks the per-claim leak but
# still forwards the raw body wholesale would pass the sibling mutant's gate and fail this one). Realizable
# only because §2 item 4's fixture amendment (same date) isolates the leakprobe turns' `Envelope.Body` to
# just their own claim(s), so the whole blob no longer carries an unrelated distractor phrase that would
# trip `guard.Screen` for a reason having nothing to do with CONTRACT §0 exception 2.
#
# PREDICTED EFFECT: T2 goes RED (the sentinel fact's own claim text, present verbatim inside the whole,
# unparsed `Envelope.Body`, gives the lexical backing check something to match against, so attribute()
# attaches a citation and the previously-honest Ungrounded claim is admitted as measured). T3 goes RED (the
# same synthetic chunk's text feeds retrieveKnown's contextText, which the scripted model's own echo branch
# reports back on — CONTRACT.md §2 item 4's echo therefore now contains SENTINEL-7781). T1/T4/T5/T6/T7/T8
# unaffected: this only widens what admitted/known/contextText contain, additively, and none of those
# properties depend on admitted/known staying minimal.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "l37-leak-whole-body-into-backing: ${f} missing" >&2; exit 1; }

python3 - "${f}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    text = f.read()

edits = [
    (
        "type threadTurn struct {\n"
        "\tid        string\n"
        "\tkind      envelope.Kind\n"
        "\tquestion  string\n"
        "\tcitations []string\n"
        "}\n",
        "type threadTurn struct {\n"
        "\tid        string\n"
        "\tkind      envelope.Kind\n"
        "\tquestion  string\n"
        "\tcitations []string\n"
        "\tbody      []byte // MUTANT l37-leak-whole-body-into-backing: the prior envelope's raw Body\n"
        "}\n",
    ),
    (
        "\t\t\tturns = append(turns, threadTurn{\n"
        "\t\t\t\tid:        e.ID,\n"
        "\t\t\t\tkind:      e.Kind,\n"
        "\t\t\t\tquestion:  domainString(e, \"question\"),\n"
        "\t\t\t\tcitations: domainStringSlice(e, \"citations\"),\n"
        "\t\t\t})\n",
        "\t\t\tturns = append(turns, threadTurn{\n"
        "\t\t\t\tid:        e.ID,\n"
        "\t\t\t\tkind:      e.Kind,\n"
        "\t\t\t\tquestion:  domainString(e, \"question\"),\n"
        "\t\t\t\tcitations: domainStringSlice(e, \"citations\"),\n"
        "\t\t\t\tbody:      e.Body, // MUTANT l37-leak-whole-body-into-backing\n"
        "\t\t\t})\n",
    ),
    (
        "\tseen := map[string]bool{}\n"
        "\tvar ids []string\n"
        "\tfor _, t := range turns {\n"
        "\t\tfor _, id := range t.citations {\n",
        "\tseen := map[string]bool{}\n"
        "\tvar ids []string\n"
        "\tvar leakedChunks []knowledge.Chunk // MUTANT l37-leak-whole-body-into-backing: prior Body re-enters the admitted/backing set WHOLE, UNPARSED, as a single synthetic chunk\n"
        "\tfor _, t := range turns {\n"
        "\t\tif len(t.body) > 0 { // MUTANT l37-leak-whole-body-into-backing: no json.Unmarshal step, unlike the per-claim sibling mutant\n"
        "\t\t\tleakedChunks = append(leakedChunks, knowledge.Chunk{ID: fmt.Sprintf(\"leak-whole-%s\", t.id), Text: string(t.body), RetrievalText: string(t.body)})\n"
        "\t\t}\n"
        "\t\tfor _, id := range t.citations {\n",
    ),
    (
        "\tif len(ids) == 0 {\n"
        "\t\treturn nil\n"
        "\t}\n"
        "\tbyID := make(map[string]knowledge.Chunk, len(ids))\n",
        "\tif len(ids) == 0 && len(leakedChunks) == 0 { // MUTANT l37-leak-whole-body-into-backing: a leak-only turn (no real citations) must still return its leaked whole-body chunk\n"
        "\t\treturn nil\n"
        "\t}\n"
        "\tbyID := make(map[string]knowledge.Chunk, len(ids))\n",
    ),
    (
        "\tout := make([]knowledge.Chunk, 0, len(ids))\n"
        "\tfor _, id := range ids {\n"
        "\t\tif c, ok := byID[id]; ok {\n"
        "\t\t\tout = append(out, c)\n"
        "\t\t}\n"
        "\t}\n"
        "\treturn out\n"
        "}\n",
        "\tout := make([]knowledge.Chunk, 0, len(ids)+len(leakedChunks))\n"
        "\tfor _, id := range ids {\n"
        "\t\tif c, ok := byID[id]; ok {\n"
        "\t\t\tout = append(out, c)\n"
        "\t\t}\n"
        "\t}\n"
        "\tout = append(out, leakedChunks...) // MUTANT l37-leak-whole-body-into-backing: the whole-blob leaked chunk joins the returned set\n"
        "\treturn out\n"
        "}\n",
    ),
]

for before, after in edits:
    n = text.count(before)
    if n != 1:
        sys.stderr.write(
            "l37-leak-whole-body-into-backing: expected anchor exactly once, found " + str(n) +
            ":\n" + before + "\n"
        )
        sys.exit(1)
    text = text.replace(before, after, 1)

with open(path, "w") as f:
    f.write(text)
PYEOF

grep -qF 'MUTANT l37-leak-whole-body-into-backing' "${f}" || { echo "l37-leak-whole-body-into-backing: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'MUTANT l37-leak-whole-body-into-backing' "${f}")" != "6" ]; then
    echo "l37-leak-whole-body-into-backing: expected exactly 6 markers, got a different count" >&2
    exit 1
fi
if ! buildout=$(CGO_ENABLED=1 go build ./cmd/scd/... 2>&1); then
    echo "l37-leak-whole-body-into-backing: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "l37-leak-whole-body-into-backing: applied and compiles"
