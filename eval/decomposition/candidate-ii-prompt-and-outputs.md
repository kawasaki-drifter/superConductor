# Candidate (ii) — post-generation decomposition call: prompt and raw outputs

Model: `olmo3-instruct:7b` (the real, pinned reasoning model), called directly via Ollama's
`/api/chat`, temperature 0.0. One call per claim in the 20-case fidelity set.

## Prompt template

```
You will be given ONE factual statement. Split it into the smallest set of separate,
independently-checkable factual assertions it contains. Do not add any information that is not in
the original statement, and do not drop any information that is in it -- every fact in the original
must appear in exactly one output item, worded as close to the original as possible. If the
statement already expresses exactly one fact, return it unchanged as the only item.

Respond with ONLY a JSON array of strings, no other text, no markdown code fences.

Statement: "{claim}"
```

## Raw outputs (verbatim, one per case)

- **comms-3**: `["The normal manning level for an VSC 501 station was a crew of two.", "The system could be set up to provide communications within 15 minutes."]`
- **dcp-x3**: `["Defence received an additional £3 billion over the next two years", "Defence received a further £6 billion over the subsequent three years", "the information is stated in the 2023 Defence Command Paper"]`
- **medopc-1**: `["The Medical Operating Concept was promulgated in November 2022"] ["The Medical Operating Concept was approved by the Integrated Concepts Board"]` — **MALFORMED: two JSON arrays with no separating comma, not valid JSON.**
- **ncsc-review2023-2**: `["Between September 2022 and August 2023, the NCSC received 297 reports of ransomware activity", "18 of those were categorised as C3 and above incidents"]`
- **eq-3**: `["The L1A2 [62] and L111A1 are British Armed Forces versions of the American M2 Browning.", "It fires .50 calibre rounds."]` — drops "at a rate of 485-635 rounds per minute" entirely.
- **contest-x5**: `["The five terrorist attacks in the UK in 2017 are estimated to have cost up to £172 million in direct costs"]`
- **iiss-europe-defence-2**: `["It would cost Europe roughly USD4.8 billion to replace the eight SIGINT and ELINT platforms", "the US is assessed to allocate for NATO contingencies", "based on IISS research cost estimates for replacement platforms"]` — over-fragmented; middle/last pieces are dangling clauses, not standalone assertions.
- **ipa-bulkacq-3**: `["There is no explicit timeframe stated in the provided context"]` — drops "for when a judge must review an emergency (urgent) warrant issued by a minister without prior judicial approval" entirely.
- **ipco2023-x4**: `["There were 131 errors relating to surveillance", "There were 131 errors relating to property interference", "There were 131 errors relating to TEI", "There were 131 errors relating to CHIS", "These errors included relevant sources"]` — **distortion bug: turns one combined total into four false per-category counts.**
- **isc-ar2325-2**: `["The number of terrorist attack plots disrupted between the Westminster Bridge attack of 2017 and the end of March 2025 is reported as 43.", "The period considered is from the Westminster Bridge attack of 2017 to the end of March 2025."]` — drops "by MI5 and police"; second piece is a redundant restatement.
- **isc-erwt-x1**: `["the organisation that now has primacy for high priority Extreme Right Wing Terrorism investigations and leads is MI5"]` — drops "As of 2019" and the "(the UK's domestic intelligence agency)" gloss.
- **jccn125-1**: `["Joint Capability Concept Note 1/25 was published in September 2025."]`
- **jccn125-2**: `["The 'integrated command and control' approach is defined by partners devolving authority.", "Partners devolve a defined level of their authority and autonomy to a single authority.", "The single authority integrates decision-making and actions.", "The end state is the objective of the integrated process."]` — drops the "'single-authority'" alternate name; near-redundant pieces; last piece introduces "integrated process," a term not in the source.
- **jccn125-x2**: `["There is no entry in the provided corpus context for Table 1.1 that defines an approach as 'working together for mutual benefit without giving up authority or autonomy.'"]` — drops "explicitly" (minor).
- **jcn118-x1**: `["The IBM Deep Blue system beat Garry Kasparov in 1997"]` — drops the citation clause (out of scope, arguably fine).
- **jcn218-3**: `["Prime Minister Theresa May accused Russia of seeking to 'weaponise information' in November 2017."]`
- **jdp001-4**: `["The previous edition was published in 2014"]` — drops "of the doctrine."
- **medopc-x3**: `["The patrol's medics are designed to deliver first aid"]` — **severe: drops "upskilled," "a high level of," and "within the first ten minutes of an incident" — all three substantive qualifiers.**
- **rusi-osint-3**: `["The Foreign Broadcast Monitoring Service was set up in 1941." "The Foreign Broadcast Monitoring Service is cited as one of the earliest uses of open information for national security." ]` — **MALFORMED: two string literals with no separating comma, not valid JSON.**
- **sdr-3**: `["The Prime Minister announced that Defence and the UK Intelligence Community together would spend 2.6% of GDP on defence by 2027."]`
