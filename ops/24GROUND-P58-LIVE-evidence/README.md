# LIVE, 2026-10-13 20:54–20:55: a follow-up answered with a FALSE claim marked MEASURED

The operator asked the installed appliance (`7da49d359`, installed 20:09) about the SA80 and then a
follow-up about its replacement. He reported: "It gave me the wrong answer — *No plan to replace the SA80
is mentioned in the provided corpus* — when the corpus names a project to replace it." Read by the session
hand from the appliance's own `target.log` (`trace.txt` here, ids shortened). No question was asked by the
session hand.

## What happened, in order

1. **Turn 1** (20:54): entities `[SA80]`, 8 passages retrieved; six claims measured against the SA80 row of
   the equipment list (`a38f35c1…`) and the vision-systems passage (`46ffbb5d…`); three claims about the
   sights and attachments refused at 0.0000 although that text is in `a38f35c1…` (the `24GROUND-P53` frame
   family: "can also be attached").
2. **Turn 2** (20:55:11), the follow-up: the bare question carries no entity, so retrieval ran content-only.
   The Project Grayburn passage (`bc465ac4…`, "Project Grayburn is the replacement project for the SA80,
   expected to be delivered in 2026") was in the funnel at **rrf_rank 9 (dense rank 4)** and was cut at the
   top-8. Thread memory worked as built: `admitted=10` = 8 retrieved + the 2 passages turn 1 cited.
3. The model, given the SA80 row but not the Grayburn passage, drafted **"No plan to replace the SA80 is
   mentioned in the provided corpus."** Attribution scored it **0.9898 against the SA80 row** and classed it
   **MEASURED**. The absence cap (`assertsAbsence`, `cmd/scd/attribute.go`) did not fire: its marker list
   has "does not mention" and "was not mentioned" but not "no … is mentioned".

## Three defects

- **`24GROUND-P58` (HIGH, over-admission, on the glass):** a claim about what the corpus does NOT contain was
  marked measured against one passage. One passage cannot witness absence from a corpus; the cap exists for
  exactly this and its lexical list missed the shape.
- **`24THREAD-P2` (HIGH for dogfood):** a threaded follow-up is retrieved on its bare text. On a 45k-passage
  corpus the right passage ranked 9th of 147 and was cut at 8; on the 1,243-passage dev corpus the same pair
  answered "Project Grayburn" (`ops/L57-P13-thread-view-evidence/`), which is why this was not seen before
  install. The thread's prior questions reach the model but not retrieval.
- **`24RETR-P26` (LOW, label honesty):** every boot logs "cross-encoder reranker active (retrieval funnel)"
  while the funnel retired the reranker on 2026-08-31 (`FusedOnlyTrim`; `rerank_score=0.0000` on every funnel
  line since 16:56 that day). The log line describes a component that is wired, not one that is in the funnel.

## Not measured here

Whether adding the thread's entity terms to the follow-up's retrieval would have put Grayburn in the top 8
(bm25 on "SA80" + "replace" almost certainly; not run). Whether other absence shapes slip the cap ("X is not
mentioned", "no mention of X", "nothing in the corpus …", "the corpus does not …" with verbs outside the list).
