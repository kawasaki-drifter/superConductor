# Candidate (iii) — improved first-pass prompt: prompt, real passages given, and raw outputs

Model: `olmo3-instruct:7b`, called directly via Ollama's `/api/chat`, temperature 0.0. One call per
case: real question + the REAL corpus passage from `eval/goldset/questions.json`'s
`answering_passage` field (not the historical `original_claim_text` recorded in the fidelity set —
see `README.md`'s methodology note on why that distinction matters for reading these results).

## Prompt template

```
You are superConductor's answer engine, running air-gapped on the operator's own appliance. Answer
the operator's question using only the corpus context provided below.

A claim must state exactly ONE checkable fact. If the corpus states two or more facts joined by
"and", a comma, or in the same sentence (for example, a count and a separate time figure, or two
different amounts), you MUST split them into SEPARATE claims -- one claim per fact -- even though the
corpus states them in a single sentence. Do not combine multiple facts into one claim string.

Example: if the corpus says "The unit had 12 vehicles and completed the exercise in 3 days", output
two claims: one stating there were 12 vehicles, and a separate one stating the exercise took 3 days.
Never merge them into one claim.

When the corpus already uses a specific term for something, use that same term rather than
substituting a different word of your own.

Respond with ONLY a JSON object of the shape {"claims": [{"text": "..."}, ...]} -- no other text, no
markdown code fences.

Corpus context:
{passage}

Question: {question}
```

## Cases, real passage given, and raw output

| id | real passage given | raw output |
|---|---|---|
| comms-3 | "The normal manning level for an VSC 501 station was a crew of two and the system could be set up to provide communications within 15 minutes." | `{"claims": [{"text": "Two soldiers were needed to crew a VSC 501 satellite terminal."}, {"text": "The system could be made operational within 15 minutes."}]}` |
| dcp-x3 | "Defence has received an additional £3 billion over the next two years, and a further £6 billion over the subsequent three years, which will be invested across the defence nuclear enterprise." | `{"claims": [{"text": "Defence received an additional £3 billion over the next two years for the nuclear enterprise."}, {"text": "Defence received an additional £6 billion over the subsequent three years for the nuclear enterprise."}]}` |
| medopc-1 | "Medical Operating Concept dated November 2022, is promulgated with approval of the Integrated Concepts Board" | `{"claims": [{"text": "The Medical Operating Concept was promulgated on November 2022."}, {"text": "The Integrated Concepts Board approved the release of the Medical Operating Concept."}]}` |
| ncsc-review2023-2 | "Between September 2022 and August 2023, we received 297 reports of ransomware activity ('tips'), triaged into 28 NCSC-managed incidents, 18 of which were categorised as C3 and above." | `{"claims": [{"text": "The NCSC received 297 reports of ransomware activity between September 2022 and August 2023."}, {"text": "Out of the 297 reports, 18 were triaged into NCSC-managed incidents."}]}` — **real issue: drops "28", misattributes "18" (of the 28 incidents, not of the 297 reports).** |
| eq-3 | "The weapon fires .50 calibre rounds at a rate of 485-635 rounds-per-minute out to an effective range of 2,000 metres." | `{"claims": [{"text": "The rate of fire of the L1A2/L111A1 heavy machine gun is 485-635 rounds-per-minute."}]}` — drops ".50 calibre" and "effective range of 2,000 metres"; question only asked about rate of fire, a defensible scoping call, though caliber's drop is a minor real loss. |
| contest-x5 | "2017 are estimated to have cost up to £172 million in direct costs." (passage itself already truncated in `questions.json` — pre-existing corpus artifact, not this test's doing) | `{"claims": [{"text": "The 2017 UK terrorist attacks are estimated to have cost £172 million in direct costs."}]}` — drops "up to" (present in what was given); cannot be faulted for omitting "five," never given. |
| iiss-europe-defence-2 | "Indeed, IISS research estimates that it could cost Europeans up to USD4.8bn to replace the eight SIGINT and ELINT platforms that the US is assessed to allocate for NATO contingencies." | `{"claims": [{"text": "It would cost Europe up to USD4.8bn to build its own version of the spy-plane surveillance capability."}]}` — **real issue: drops "eight," "SIGINT and ELINT," and the US/NATO attribution.** |
| ipa-bulkacq-3 | "Where a major modification is made in an urgent case, a statement of that fact must be included on the modifying instrument, and the modification must be approved within three working days following the date of issue by a Judicial Commissioner." | `{"claims": [{"text": "A major modification in an urgent case must be approved within three working days following the date of issue."}, {"text": "A statement of the fact of the modification must be included on the modifying instrument."}]}` — faithful to the real passage; the fidelity set's own "original_claim_text" (a historical wrong refusal) is not a fair comparison here. |
| ipco2023-x4 | "As set out in table 13.3, there were 131 errors relating to surveillance, property interference, TEI, and CHIS (including relevant sources) reported during 2023. Total 80 65 131" | `{"claims": [{"text": "There were 131 errors reported in 2023."}, {"text": "These errors included surveillance, property interference, TEI, and CHIS issues."}]}` — correctly preserves the "131 total across categories" structure, unlike candidate (ii)'s distortion. |
| isc-ar2325-2 | "Since the Westminster Bridge attack of 22 March 2017 and 31 March 2025, MI5 and police partners disrupted 43 terrorist attack plots in the UK." | `{"claims": [{"text": "MI5 and police disrupted 43 terrorist attack plots in the UK between the Westminster Bridge attack of 2017 and the end of March 2025."}]}` — faithful; "in the UK" IS in the real passage given. |
| isc-erwt-x1 | "Police hold primacy for what is then termed 'Domestic Extremism'. MI5 is not involved. [2012] / MI5 now have primacy for high priority investigations and leads regarding Extreme Right Wing Terrorism. [2019]" | `{"claims": [{"text": "MI5 now has primacy for high priority investigations and leads regarding Extreme Right Wing Terrorism as of 2019."}, {"text": "Police hold primacy for what is termed 'Domestic Extremism' according to [2012]."}]}` — both facts genuinely in the given passage; a scoping choice (including contrast), not fabrication. |
| jccn125-1 | "Joint Capability Concept Note (JCCN) 1/25, dated September 2025, is promulgated as directed by the Chiefs of Staff" | `{"claims": [{"text": "September 2025"}]}` — **real, severe issue: drops the entire subject, leaving a bare date fragment.** |
| jccn125-2 | "Coalition — Partners that operate within a formalised task and responsibilities structure. Coalition partners devolve a defined level of their authority and autonomy to a single authority to integrate decision-making and actions towards the end state." | `{"claims": [{"text": "The approach is defined by partners giving up a defined level of their authority and autonomy."}, {"text": "The authority is given to one single authority."}]}` — **real issue: drops the approach's own name ("Coalition") entirely, and the purpose clause.** |
| jccn125-x2 | "Cooperation ... Cooperation does not mean giving up authority or autonomy." | `{"claims": [{"text": "Cooperation does not mean giving up authority."}, {"text": "Working together for mutual benefit without giving up authority is the approach described in the question."}]}` — faithful to the real (different, better) passage given; not a polarity flip against what it actually received. Second piece is circular/self-referential — a real atomicity quality note, not a fidelity one. |
| jcn118-x1 | "In 1997, IBM's Deep Blue beat the chess grandmaster Garry Kasparov." | `{"claims": [{"text": "IBM's Deep Blue beat Garry Kasparov in 1997."}, {"text": "The IBM system that beat Garry Kasparov in 1997 was Deep Blue."}]}` — faithful; two pieces are a redundant duplicate of the same fact (atomicity note). |
| jcn218-3 | "As the Prime Minister, Theresa May stated in November 2017: '...[Russia] is seeking to weaponise information...'" | `{"claims": [{"text": "Theresa May accused Russia of seeking to 'weaponise information' in November 2017."}]}` — faithful; drops "Prime Minister" title and un-quotes the phrase (minor). |
| jdp001-4 | "It is a pleasure to introduce the new edition of UK Defence Doctrine. The world has changed markedly since the last edition was published in 2014." | `{"claims": [{"text": "The previous edition of the doctrine was published in 2014."}]}` — faithful. |
| medopc-x3 | "The patrol has upskilled medics that can deliver a high level of first aid within the first ten minutes of an incident." | `{"claims": [{"text": "The patrol's upskilled medics can deliver a high level of first aid within the first 10 minutes after an incident."}]}` — faithful, all three qualifiers preserved (contrast with candidate (ii)'s severe drop on this same case). |
| rusi-osint-3 | "One of the first recorded instances of the use of PAI for national security was the Foreign Broadcast Monitoring Service, set up in 1941 to monitor and analyse Axis propaganda." | `{"claims": [{"text": "The Foreign Broadcast Monitoring Service was set up in 1941."}]}` — drops "cited as one of the earliest uses" characterisation (the question's own framing already states this; arguably a defensible scoping choice, not fabrication or a substantive drop). |
| sdr-3 | "We are delivering our commitment to spend 2.5% of GDP on defence, accelerating it to 2027, and we have set the ambition to reach 3% in the next Parliament, subject to economic and fiscal conditions." | `{"claims": [{"text": "The defence spending target is 2.5% of GDP."}, {"text": "The target applies to the years up to 2027."}, {"text": "There is an ambition to reach 3% in the next Parliament."}, {"text": "The ambition applies subject to economic and fiscal conditions."}]}` — faithful, clean 4-way split; the fidelity set's historical "2.6%" was itself a pre-existing hallucination from an earlier run, not the real figure. |
