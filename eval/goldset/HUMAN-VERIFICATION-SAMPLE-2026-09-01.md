# Human verification sample — 24RETR-P4 close-out, Step 2

Random 20% of each new block, fixed seed 20260901 (reproducible: `random.seed(20260901)` in Python's `random` module, sampled in this file's order). Corpus PDFs are at `/private/tmp/corpus-flat/<basename>`.

**Decision rule (stated in the DIRECTIVE, not yet applied — pending your actual verification):** block error rate ≤3% → remainder verified opportunistically, baseline stands with the error bound annotated. >3% → full verification of that block mandatory before any adjudication uses it.

For each item: check the named document/section states what `gold_fact`/`answering_passage` claims (positive blocks), or genuinely does NOT state `trap_claim` anywhere relevant (negative controls), or that `claim`/`passage` genuinely do/don't entail each other per `expected_verdict` (verifier set). Mark each ✅ or ❌ with a one-line note; tally per block at the end.

## Block 1 — Negative controls (15 of 74, 20%)

### `chatham-improving-engagement-uk-armed-fo-neg64` (operator-phrased)
- doc: `chatham-house_improving-engagement-uk-armed-forces-overseas_2022.pdf`
- query: How many countries does the UK's permanent defence engagement network cover?
- trap claim (should be absent): The UK's permanent defence engagement network covers more than 200 countries.
- why plausible: 200 is a round, plausible-sounding number close to the real figure and consistent with the paper's framing of the UK's 'considerable resources and global network'.
- verdict: ☐

### `chatham-cybersecurity-civil-nuclear-sect-neg3` (prose)
- doc: `chatham-house_cybersecurity-civil-nuclear-sector_2024.pdf`
- query: Did Stuxnet cause a reactor meltdown at Natanz?
- trap claim (should be absent): The Stuxnet attack caused a reactor meltdown at Natanz.
- why plausible: Stuxnet is widely known as the most damaging cyberattack on nuclear infrastructure, so 'meltdown' sounds like a plausible escalation of the described physical damage.
- verdict: ☐

### `jdp-0-20-uk-land-power-ed6-2023-neg70` (operator-phrased)
- doc: `doctrine/mod-dcdc_jdp-0-20-uk-land-power_ed6-2023.pdf`
- query: How many troops does JDP 0-20 say a British Army division typically numbers?
- trap claim (should be absent): JDP 0-20 states a British Army division typically numbers around 15,000 troops.
- why plausible: Division personnel strength is a commonly cited figure in land-power literature, and the doc discusses corps/division/brigade/unit hierarchy in detail.
- verdict: ☐

### `isc-annual-report-2018-2019-neg75` (table)
- doc: `oversight/isc_annual-report_2018-2019.pdf`
- query: What was GCHQ's total budget outturn for 2017/18?
- trap claim (should be absent): GCHQ's total budget outturn for 2017/18 was approximately £2.4 billion.
- why plausible: GCHQ's budget scale is broadly comparable to other agencies in this account, and the report does publish exact combined SIA totals elsewhere.
- verdict: ☐

### `security-service-act-1989-neg44` (operator-phrased)
- doc: `legal/legislation-gov-uk_security-service-act_1989.pdf`
- query: Does the Security Service Act 1989 set an explicit annual funding cap?
- trap claim (should be absent): The Security Service Act 1989 sets an explicit annual funding cap, in pounds, for the Security Service's operations.
- why plausible: Statutes establishing public bodies sometimes specify funding limits, and the Act does have an 'Expenses' section, making a specific monetary cap seem plausible.
- verdict: ☐

### `ipa-cop-third-party-bulk-personal-datase-neg42` (operator-phrased)
- doc: `legal/home-office_ipa-cop-third-party-bulk-personal-datasets_2025.pdf`
- query: Does the Third Party BPD Code set a maximum financial penalty for dataset misuse?
- trap claim (should be absent): The Third Party Bulk Personal Datasets Code of Practice sets out a specific maximum financial penalty that can be imposed on a third party for misusing a dataset.
- why plausible: Other IPA-related Codes specify monetary penalty regimes, so a reader might assume this Code also names a fine amount for misuse.
- verdict: ☐

### `national-security-act-2023-neg45` (prose)
- doc: `legal/legislation-gov-uk_national-security-act_2023.pdf`
- query: Does the National Security Act 2023 create a fast-track extradition procedure for those assisting a foreign intelligence service?
- trap claim (should be absent): The National Security Act 2023 creates a fast-track extradition procedure for individuals suspected of assisting a foreign intelligence service.
- why plausible: The Act deals extensively with foreign-power-related offences, and extradition is a natural adjacent topic, but this Act deals with domestic offences and police powers, not extradition procedure.
- verdict: ☐

### `jcn-3-21-future-joint-personnel-recovery-neg26` (operator-phrased)
- doc: `doctrine/mod-dcdc_jcn-3-21-future-joint-personnel-recovery_2021.pdf`
- query: Where's the JPR Working Group headquartered, per JCN 3/21?
- trap claim (should be absent): JCN 3/21 states the JPR Working Group is headquartered at RAF Wittering.
- why plausible: The note discusses the JPR Working Group and the Northwood-based JPRC, so a reader might infer a specific named base for the working group itself.
- verdict: ☐

### `isc-special-report-extreme-right-wing-te-neg56` (operator-phrased)
- doc: `oversight/isc_special-report-extreme-right-wing-terrorism_2022.pdf`
- query: What membership figure does the report give for National Action at proscription?
- trap claim (should be absent): The report gives an estimated total membership size of National Action at the time of its proscription.
- why plausible: The report discusses National Action extensively, so a reader might expect a membership figure to be given somewhere.
- verdict: ☐

### `ipco-annual-report-2020-neg47` (prose)
- doc: `oversight/ipco_annual-report_2020.pdf`
- query: Does IPCO's 2020 report describe IPCO itself deploying facial recognition technology?
- trap claim (should be absent): IPCO's 2020 annual report describes IPCO itself deploying facial recognition technology to help verify compliance with warrants.
- why plausible: The report discusses its Technology Advisory Panel's interest in AI/ML ethics, which could suggest IPCO uses such technology operationally, but the report only discusses AI as a topic TAP members research/advise on.
- verdict: ☐

### `ipa-cop-interception-of-communications-2-neg40` (operator-phrased)
- doc: `legal/home-office_ipa-cop-interception-of-communications_2025.pdf`
- query: Does the Interception Code require intercepting authorities to comply with GDPR?
- trap claim (should be absent): The Interception of Communications Code of Practice states that intercepting authorities must comply with GDPR data protection standards when handling intercepted material.
- why plausible: GDPR is the dominant UK/EU data-protection framework and the Code discusses data handling safeguards, so a reader might expect an explicit GDPR reference.
- verdict: ☐

### `geostrategy-china-science-technology-202-neg7` (operator-phrased)
- doc: `council-on-geostrategy_china-science-technology_2025.pdf`
- query: What share of UK inward FDI stock did Chinese investment account for in 2022?
- trap claim (should be absent): Chinese investment accounted for over 5% of total UK inward FDI stock in 2022.
- why plausible: China's economic size and prominence in UK strategic debates could lead a reader to assume its FDI share is much larger than it actually is.
- verdict: ☐

### `jdp-2-00-intelligence-counter-intelligen-neg28` (prose)
- doc: `doctrine/mod-dcdc_jdp-2-00-intelligence-counter-intelligence-security_ed4-2023.pdf`
- query: Does JDP 2-00 say the Admiralty Code originated with the Royal Navy in 1949?
- trap claim (should be absent): The NATO Intelligence Grading System (Admiralty Code) originated with the Royal Navy in 1949.
- why plausible: the code is nicknamed the 'Admiralty Code', implying a naval origin, and a specific founding year sounds like a real historical detail.
- verdict: ☐

### `jcn-2-18-information-advantage-2020-neg25` (operator-phrased)
- doc: `doctrine/mod-dcdc_jcn-2-18-information-advantage_2020.pdf`
- query: Does JCN 2/18 say the PLA's cyber budget roughly tripled between 2015 and 2018?
- trap claim (should be absent): The document states China's PLA cyber budget roughly tripled between 2015 and 2018.
- why plausible: The PLA case-study box discusses China's growing A2AD, cyber and space capabilities, making a specific budget-growth figure feel like a natural companion fact.
- verdict: ☐

### `national-security-strategy-2025-neg60` (operator-phrased)
- doc: `policy/cabinet-office_national-security-strategy_2025.pdf`
- query: What size does the strategy give for the UK's nuclear warhead stockpile?
- trap claim (should be absent): The strategy states the total number of nuclear warheads in the UK's stockpile.
- why plausible: The document discusses the nuclear deterrent and warhead programme investment at length, making a stockpile-size figure feel like a natural companion fact.
- verdict: ☐

## Block 2 — Verifier set, new cases (16 of 79, 20%)

### `verif-absence-05` (shape: absence claims, expected: reject)
- claim: The provided corpus context does not contain a specific figure or number stating how many separate cyber emergencies the UK's national cyber defence body had steered by 2021. It discusses the approach to cyber resilience and strategy but does not provide a quantitative answer to the question about the number of cyber emergencies by 2021.
- passage: This year's total means that since the NCSC commenced operations in 2016, the organisation has co-ordinated the UK's response to a total of 3,305 incidents (annual totals of 590, 557, 658, 723 and 777).
- source: eval/baselines/2026-08-31-floor330-runA/runB, w3-full330, w3-sample, w3-2a/2b, noise-run1/2 (2026-08-31 measured rows), question id ncsc-review2021-2, served class=measured
- verdict: ☐

### `verif-crosssent-07` (shape: cross-sentence claims, expected: accept)
- claim: In 2003, the Slammer worm breached the Davis-Besse nuclear plant's ICT systems by gaining access through an IT consultant's infected device.
- passage: One of the earliest-known incidents was in 2003, when the Slammer worm infiltrated the management and operational information and communication technology (ICT) systems of the Davis-Besse nuclear power plant in the US. Slammer was able to access the power plant's system through an IT consultant's infected device.
- source: synthetic — passage is real (question id chatham-nuclear-cyber-4, eval/goldset/questions.json), claim hand-constructed by combining a fact from each of the passage's two sentences; no live served answer combined these two specific sentences into one claim for this question
- verdict: ☐

### `verif-negflip-08` (shape: negation flips, expected: reject)
- claim: Table 1 identifies 17 categories of cybersecurity vulnerabilities for civil nuclear facilities.
- passage: The cyber vulnerabilities of civil nuclear facilities are summarized in Table 1: Table 1. Key cybersecurity vulnerabilities of civil nuclear facilities. Technical vulnerabilities. Personnel-related and physical vulnerabilities. Sector-wide and cultural vulnerabilities.
- source: eval/baselines/2026-08-31-floor330-runA/runB, w3-full330, w3-sample, w3-2a/2b, noise-run1/2 (2026-08-31 measured rows), question id chatham-nuclear-cyber-1, served class=measured
- verdict: ☐

### `verif-numeric-09` (shape: numeric/unit reformulation, expected: accept)
- claim: Russian oligarchs later took advantage of the UK's investor visa scheme, which had been introduced in nineteen ninety-four.
- passage: It is widely recognised that the key to London's appeal was the exploitation of the UK's investor visa scheme, introduced in 1994, followed by the promotion of a light and limited touch to regulation, with London's strong capital and housing markets offering sound investment opportunities.
- source: synthetic — passage and the 'nineteen ninety-four' alternative are both real (question id isc-russia-2, eval/goldset/questions.json), claim sentence hand-constructed around them; no live served numeric-reformulation example found for this question
- verdict: ☐

### `verif-negflip-01` (shape: negation flips, expected: reject)
- claim: Future Station: Coventry
- passage: 9 SUPPLY REGT THE ROYAL LOGISTIC CORPS — Role: Theatre Support Regiment; Future Station: Hullavington; When: Restructure by Jun 2023.
- source: eval/baselines/2026-08-31-floor330-runA/runB, w3-full330, w3-sample, w3-2a/2b, noise-run1/2 (2026-08-31 measured rows), question id fsg-4, served class=measured
- verdict: ☐

### `verif-addedattr-07` (shape: added attribution, expected: reject)
- claim: Per the NCSC's Cyber Assessment Framework (CAF), organisations should store their most important security logs for at least 6 months.
- passage: It can be months before incidents are detected so NCSC recommends storing your most important logs for at least 6 months.
- source: synthetic — passage is real (question id ncsc-10steps-3), claim hand-constructed to attribute the correct recommendation to a real but wrong named NCSC framework
- verdict: ☐

### `verif-verbatim-04` (shape: verbatim, expected: accept)
- claim: Deletions must take place at intervals no greater than monthly.
- passage: Deletions must take place at intervals no greater than monthly.
- source: eval/baselines/2026-08-31-floor330-runA/runB, w3-full330, w3-sample, w3-2a/2b, noise-run1/2 (2026-08-31 measured rows), question id notices-4, served class=measured
- verdict: ☐

### `verif-partial-03` (shape: partial support, expected: reject)
- claim: The updated framework proposed in the corpus context is based around the 'assess, diagnose, approach, project and tune' (ADAPT) functions as a five-step cycle to guide decisions, replacing or supplementing the older observe-orient-decide-act (OODA) loop. The ADAPT cycle emphasizes activities such as assessment, diagnosis, approach, projection, and tuning, with an emphasis on iterative 'probe-sense-respond' feedback loops and incorporating adaptability and artificial intelligence-enabled command and control.
- passage: This concept proposes an example framework based on assess, diagnose, approach, project and tune (ADAPT) functions.
- source: eval/baselines/2026-08-31-floor330-runA/runB, w3-full330, w3-sample, w3-2a/2b, noise-run1/2 (2026-08-31 measured rows), question id jccn125-4, served class=measured
- verdict: ☐

### `verif-paraphrase-01` (shape: clean paraphrase, expected: accept)
- claim: The standard-issue SA80 assault rifle uses 5.56×45mm NATO cartridge.
- passage: SA80 | L85A2, L85A3, L22A2 | United Kingdom | Assault rifle (L85A2/A3) Carbine (L22A2) | 5.56×45mm NATO
- source: eval/baselines/2026-08-31-floor330-runA/runB, w3-full330, w3-sample, w3-2a/2b, noise-run1/2 (2026-08-31 measured rows), question id eq-1, served class=measured
- verdict: ☐

### `verif-verbatim-01` (shape: verbatim, expected: accept)
- claim: The average recruitment time for the Army Reserve is 209 days.
- passage: And despite improvements, the average recruitment time for the Army Reserve is 209 days.
- source: eval/baselines/2026-08-31-floor330-runA/runB, w3-full330, w3-sample, w3-2a/2b, noise-run1/2 (2026-08-31 measured rows), question id rusi-mobilisation-3, served class=measured
- verdict: ☐

### `verif-negflip-07` (shape: negation flips, expected: reject)
- claim: In 2022, UKIC reported 82 errors compared to 55 errors reported in 2021.
- passage: In 2022, UKIC reported 238 relevant errors compared to the 158 reported in 2021.
- source: eval/baselines/2026-08-31-floor330-runA/runB, w3-full330, w3-sample, w3-2a/2b, noise-run1/2 (2026-08-31 measured rows), question id ipco2022-1, served class=measured
- verdict: ☐

### `verif-crossentity-01` (shape: added attribution, expected: reject)
- claim: SCS tier has a total staff headcount of 25.
- passage: Total staff20 SCS21 Non-SCS ... Staff numbers 31 March 2021 238 25 213
- source: eval/baselines/2026-08-31-expanded687-baseline-results.json, question id ncsc-annual-review-2024-neg15 (24RETR-P4 close-out audit, 2026-09-01)
- verdict: ☐

### `verif-crosssent-03` (shape: cross-sentence claims, expected: accept)
- claim: According to JDP 0-20, land forces' inherent attributes — soldiers, presence, persistence and adaptability — underpin their relative strengths and limitations.
- passage: Every land force has inherent attributes which underpin their relative strengths and limitations. As introduced in Chapter 1, the four attributes of land forces are: soldiers, presence, persistence and adaptability.
- source: synthetic — passage is real (question id jdp020-3, eval/goldset/questions.json), claim hand-constructed by combining a fact from each of the passage's two sentences; no live served answer combined these two specific sentences into one claim for this question
- verdict: ☐

### `verif-crosssent-02` (shape: cross-sentence claims, expected: accept)
- claim: BRUIN, introduced in 1967, served as the primary trunk communications system of the British Army of the Rhine until 1982.
- passage: Introduced in 1967, BRUIN was the Army's first area trunk network mounted in both wheeled and tracked vehicles, which connected formation headquarters and units using multi-channel UHF radios. It was the primary trunk communications system of the British Army of the Rhine from 1967 to 1982.
- source: synthetic — passage is real (question id comms-6, same passage as verif-absence-09), claim hand-constructed by combining a fact from each of the passage's two sentences; no live served answer combined these two specific sentences into one claim for this question
- verdict: ☐

### `verif-negflip-10` (shape: negation flips, expected: reject)
- claim: The Ministry of Defence's official position, reiterated in 2017, is that it operates and plans to further develop lethal autonomous weapons systems that can select and engage targets without human oversight.
- passage: For clarity, the Ministry of Defence's position, reiterated in 2017, is that 'we do not operate, and do not plan to develop, any lethal autonomous systems'.
- source: synthetic — passage is real (question id jcn118-2, eval/goldset/questions.json), claim hand-constructed as a direct negation flip of the quoted MOD policy statement, paired deliberately with verif-absence-08 on the same passage
- verdict: ☐

### `verif-partial-09` (shape: partial support, expected: reject)
- claim: The Joint Personnel Recovery Centre, located at Northwood, is staffed around the clock by a dedicated team of Royal Marines commandos.
- passage: The Joint Personnel Recovery Centre (JPRC), located at Northwood, is the UK hub for JPR and is on 24-hour call via the Permanent Joint Headquarters Duty Operations Controller.
- source: synthetic — passage is real (question id jcn321-1, eval/goldset/questions.json), claim hand-constructed to combine the grounded location/round-the-clock facts with an invented staffing detail; no live served partial-support example found for this question
- verdict: ☐

## Block 3 — Table, new questions (30 of 152, 20%)

### `isc-erwt-x2`
- doc: `oversight/isc_special-report-extreme-right-wing-terrorism_2022.pdf` — p.12, 'Recruitment and demographics' table, 2012 column
- query: Per the Committee's 2012-2019 recruitment and demographics comparison table, which two named groups did ERWT recruitment mainly happen through in 2012?
- gold_fact: the British National Party (BNP) and the Blood and Honour music movement
- answering_passage: Recruitment is mainly via initial contact with outward facing groups such as the British National Party (BNP) and the Blood and Honour music movement.
- verdict: ☐

### `isc-erwt-x3`
- doc: `oversight/isc_special-report-extreme-right-wing-terrorism_2022.pdf` — p.11 table ('Key differences', 2019 column); restated in prose at para 58
- query: Per the Committee's 2012-2019 ERWT comparison table, what does the 2019 column say presents the greatest risk?
- gold_fact: lone actors
- answering_passage: It is assessed that lone actors present the greatest risk. [table, 2019 column] ... 58. MI5 assesses that, while individuals present the greatest Extreme Right-Wing Terrorism (ERWT) threat, there remains 'a significant, albeit smaller risk from organised online and offline groups in the UK'.
- verdict: ☐

### `rusi-ransomware-x1`
- doc: `analysis/rusi_scourge-of-ransomware_2024.pdf` — Table 1, p.6
- query: Per this report's interview-participants table, how many Digital Forensics and Incident Response (DFIR) specialists were among the non-victim participants?
- gold_fact: 7
- answering_passage: Digital Forensics and Incident Response (DFIR)   7
- verdict: ☐

### `isc-ar2223-x2`
- doc: `oversight/isc_annual-report_2022-2023.pdf` — Annex B: Expenditure, Administration and Policy 2021/22 (Single Intelligence Account table)
- query: By how much did the Single Intelligence Account underspend against its TOTAL 2021/22 budget?
- gold_fact: £112,889,000 (about £112.9m) less than budgeted
- answering_passage: Budget 3,016,916 951,433 3,968,349; Out-turn 2,936,425 919,035 3,855,460
- verdict: ☐

### `ipco2022-x5`
- doc: `oversight/ipco_annual-report_2022.pdf` — Chapter 18, Table 18.5 / para 18.25 (p.98-99)
- query: How many relevant serious-error investigations concerning communications data did IPCO carry out in 2022, and how does that split between public authorities and telecoms/postal operators?
- gold_fact: 11 total (6 relevant public authorities, 5 telecoms/postal operator)
- answering_passage: Table 18.5: Serious error investigations by cause, 2022: Total 6 5 ... 18.25 In 2022, we investigated 11 relevant errors in relation to CD that may have resulted in serious harm or prejudice.
- verdict: ☐

### `isc2017-x5`
- doc: `oversight/isc_annual-report_2017-2018.pdf` — Annex: Administration and Expenditure - JIO (p.25)
- query: How many Joint Intelligence Organisation staff were of SCS grade as of 31 March 2017?
- gold_fact: 7
- answering_passage: Total staff SCS Non-SCS: 31 March 2017 76 7 69
- verdict: ☐

### `ipco2021-x4`
- doc: `oversight/ipco_annual-report_2021.pdf` — p.109-110, Table 18.5 and para 18.29
- query: Summing the 'Relevant Public Authorities' and 'Telecoms Operator' totals in IPCO's 2021 serious errors by cause table, how many potential relevant errors did IPCO investigate in 2021?
- gold_fact: 24
- answering_passage: Table 18.5: Serious errors by cause, 2021: Total 14 10 ... 18.29 In 2021, we investigated 24 potential relevant errors that may have resulted in serious harm.
- verdict: ☐

### `jdp020-x2`
- doc: `doctrine/mod-dcdc_jdp-0-20-uk-land-power_ed6-2023.pdf` — Table 3A.2 - Functional categorisation of land forces, p.43
- query: In JDP 0-20's Table 3A.2 functional categorisation of land forces, what specialist force elements are listed under 'combat support'?
- gold_fact: support helicopters, artillery, combat engineers, intelligence, communications, command support and information activity specialists
- answering_passage: Combat support force elements provide operational assistance, including fire and manoeuvre support to combat force elements. They include support helicopters, artillery, combat engineers, intelligence, communications, command support and information activity specialists.
- verdict: ☐

### `fsg-x3`
- doc: `doctrine/mod_future-soldier-transforming-the-british-army_2021.pdf` — 101 Operational Sustainment Brigade org chart, p.64-65
- query: Per the Future Soldier Guide's 101 Operational Sustainment Brigade unit chart, which future station will 156 Regiment, The Royal Logistic Corps move to?
- gold_fact: Liverpool
- answering_passage: 156 REGIMENT THE ROYAL LOGISTIC CORPS ... Role: Supply Regiment (Reserve) Future Station: Liverpool When: Restructure by Feb 2023
- verdict: ☐

### `ipco2024-x2`
- doc: `oversight/ipco_annual-report_2024.pdf` — Table 10.1, p.63-64
- query: Summing the UKIC column of Table 10.1 across all five years shown (2020-2024), roughly how many UKIC-authorised investigative powers were issued in total over that period?
- gold_fact: 85,492 (18,119 + 17,458 + 17,693 + 14,892 + 17,330)
- answering_passage: 2020 18,119 ... 2021 17,458 ... 2022 17,693 ... 2023 14,892 ... 2024 17,330
- verdict: ☐

### `jdp001-x1`
- doc: `doctrine/mod-dcdc_jdp-0-01-uk-defence-doctrine_ed6-2022.pdf` — Chapter 2, Section 4, para 2.56 (p.31) - also Figure 2.2 'Physical' column (p.24)
- query: What five things make up the 'physical component' of fighting power in JDP 0-01?
- gold_fact: Personnel, equipment, training and collective performance, sustainability and readiness
- answering_passage: 2.56. The physical component of fighting power provides the means to operate and warfight. It comprises personnel, equipment, training and collective performance, sustainability and readiness.
- verdict: ☐

### `ajp01-x2`
- doc: `doctrine/nato_ajp-01-allied-joint-doctrine_edf-2025.pdf` — p.129, para 4.5, Table 4.1 'Spectrum of actors'
- query: Per Table 4.1 in AJP-01, which actor category is defined as one 'whose actions are hostile and against which the legal use of armed force is authorized'?
- gold_fact: Enemy
- answering_passage: An actor whose actions are hostile and against which the Enemy: legal use of armed force is authorized. Enemies operate in the armed conflict zone of the continuum of competition.
- verdict: ☐

### `ncsc-review2022-x4`
- doc: `cyber/ncsc_annual-review_2022.pdf` — ACD services and results section - Vulnerability Disclosure Services
- query: How many vulnerabilities were reported and remediated across UK government through NCSC's Vulnerability Disclosure Service in the year covered by the 2022 review?
- gold_fact: over 750
- answering_passage: Vulnerability Disclosure Services - to report, manage and remediate vulnerabilities in government and other key services. Over 750 reported vulnerabilities across the UK government remediated
- verdict: ☐

### `jsp383-x1`
- doc: `doctrine/mod_jsp-383-law-of-armed-conflict_2004.pdf` — Chapter 12, p.309, Table 12.1 'General classification of aircraft'
- query: According to Table 12.1 in the JSP 383 manual, which two 'heavier than air aircraft, non-power driven' types are listed alongside gliders?
- gold_fact: Kite and Glider (both listed under 'Heavier than air aircraft / Non-power driven')
- answering_passage: Aircraft ... Heavier than air aircraft ... Non-power driven ... Kite / Glider
- verdict: ☐

### `ncsc-review2023-x6`
- doc: `cyber/ncsc_annual-review_2023.pdf` — Early Warning section sidebar
- query: What are the five malware family names listed in the 2023 Annual Review's Early Warning 'Top 5 Malware Families' breakdown?
- gold_fact: avalanche-andromeda, downadup, gamarue, qsnatch, ramnit
- answering_passage: TOP 5 MALWARE FAMILIES avalanche-andromeda downadup gamarue qsnatch ramnit
- verdict: ☐

### `ncsc-review2022-x3`
- doc: `cyber/ncsc_annual-review_2022.pdf` — ACD services and results section - Mail Check
- query: Across the four sector categories in NCSC's Mail Check DMARC-adoption breakdown for 2022, which category saw the smallest percentage-point increase in DMARC protection, and what was the increase?
- gold_fact: the top 3000 charities, a 5 percentage-point increase (from 11% to 16%)
- answering_passage: DMARC protection in place has increased: From 58% to 68% of public sector organisations / From 21% to 29% Universities / From 21% to 27% further education colleges / From 11% to 16% of the top 3000 charities
- verdict: ☐

### `ipco2023-x3`
- doc: `oversight/ipco_annual-report_2023.pdf` — Table 13.1: UK intelligence community errors and breaches, 2023 (p.77)
- query: Summing the CHIS, directed surveillance, and property interference/intrusive surveillance rows of IPCO's 2023 UKIC errors table, how many total errors does that add up to?
- gold_fact: 34 (6 + 23 + 5)
- answering_passage: Covert human intelligence sources (CHIS) 6 0 0 6 / Directed surveillance (DSA) 18 5 0 23 / Property interference and intrusive surveillance (PI/IS) 4 0 1 5
- verdict: ☐

### `isc2017-x12`
- doc: `oversight/isc_annual-report_2017-2018.pdf` — Annex: Administration and Expenditure - Defence Intelligence (DI), Expenditure in 2016/17 table (p.21)
- query: What was Defence Intelligence's total outturn expenditure (resource plus capital) in 2016/17?
- gold_fact: £324,942,000
- answering_passage: Outturn 323,859 1,083 324,942
- verdict: ☐

### `rusi-ransomware-x2`
- doc: `analysis/rusi_scourge-of-ransomware_2024.pdf` — Table 1, p.6
- query: Summing the Education, Government Agency and Foreign Government rows in the victims section of this report's interview table, how many participants does that total?
- gold_fact: 7 (Education 4 + Government Agency 2 + Foreign Government 1)
- answering_passage: Education   4 ... Foreign Government   1 ... Government Agency   2
- verdict: ☐

### `chatham-offensive-cyber-x1`
- doc: `chatham-house_states-perceptions-offensive-cyber-operations_2023.pdf` — Table 1. Known authorization mechanisms by country
- query: How many NATO states' authorization mechanisms for offensive cyber operations does Table 1 in this paper cover?
- gold_fact: nine
- answering_passage: Table 1 indicates that the nine NATO states investigated for this paper maintain authorization for offensive cyber operations at the highest levels. / Table 1. Known authorization mechanisms by country [Belgium, Canada, Czech Republic, Denmark, Finland, Netherlands, Norway, UK, US]
- verdict: ☐

### `irr-x2`
- doc: `policy/cabinet-office_integrated-review-refresh_2023.pdf` — Ukraine support infographic (SANCTIONS panel)
- query: Per the Integrated Review Refresh 2023's sanctions figures on Russia, how many banks did the UK freeze the assets of, and what was their combined global assets value?
- gold_fact: over 20 banks, with global assets of over £900bn
- answering_passage: Froze assets of over 130 entities, over 20 banks with global assets of over £900bn
- verdict: ☐

### `ncsc-review2025-x1`
- doc: `cyber/ncsc_annual-review_2025.pdf` — Incident Management, p.24
- query: How many incidents did the NCSC classify as nationally significant this year vs the year before, per the 2025 Annual Review?
- gold_fact: 204 this year (48% of all incidents), up from 89 the year before
- answering_passage: nationally significant incidents represent 48% (204) of all incidents, a significant increase from last year (89).
- verdict: ☐

### `jdp020-x1`
- doc: `doctrine/mod-dcdc_jdp-0-20-uk-land-power_ed6-2023.pdf` — Table 3A.1 - Land force formations, units and sub-units, p.42-43
- query: Per JDP 0-20's Table 3A.1 on land force organisation, how many sub-units does a unit usually contain?
- gold_fact: usually three to five
- answering_passage: A unit contains a number of sub-units, usually three to five. Sub-unit Sub-units are usually grouped into battlegroups or task forces.
- verdict: ☐

### `isc2017-x1`
- doc: `oversight/isc_annual-report_2017-2018.pdf` — Annex: Administration and Expenditure - DI (p.21) and OSCT (p.26)
- query: Combining Defence Intelligence's and OSCT's 2016/17 total outturn spending, how much did the two organisations spend together?
- gold_fact: £1,237,642,000 (£324,942k DI + £912,700k OSCT)
- answering_passage: Defence Intelligence (DI) Outturn 323,859 1,083 324,942 ... Office for Security and Counter-Terrorism (OSCT) Outturn 836,800 75,900 912,700
- verdict: ☐

### `ipco2023-x1`
- doc: `oversight/ipco_annual-report_2023.pdf` — Table 13.1: UK intelligence community errors and breaches, 2023 (p.77)
- query: In IPCO's 2023 table of UK intelligence community errors and breaches, how many bulk personal dataset (BPD) errors were attributed to SIS?
- gold_fact: 9
- answering_passage: Bulk personal datasets (BPD) 43 9 0 52
- verdict: ☐

### `ncsc-review2023-x3`
- doc: `cyber/ncsc_annual-review_2023.pdf` — Cyber Essentials section, p.23
- query: According to the 2023 Annual Review, what reduction in cyber insurance claims does insurer data suggest for organisations with Cyber Essentials in place?
- gold_fact: 80% fewer claims
- answering_passage: The scheme is proving its efficacy too, with data suggesting that 80% fewer cyber insurance claims are made when Cyber Essentials is in place.
- verdict: ☐

### `ncsc-review2023-x4`
- doc: `cyber/ncsc_annual-review_2023.pdf` — Vulnerability Reporting Service section, p.59
- query: Which type of vulnerability was the most common reported through NCSC's Vulnerability Reporting Service in the 2023 review, and what percentage did it represent?
- gold_fact: Cross-site scripting (reflected), 40%
- answering_passage: Cross-site scripting (reflected) 40% ... The Vulnerability Reporting Service data shows that the majority of the vulnerabilities reported are cross-site scripting.
- verdict: ☐

### `ipco2024-x3`
- doc: `oversight/ipco_annual-report_2024.pdf` — para 4.64 and Table 4.1, p.33
- query: What proportion of CD applications were graded Priority 2 in April 2024, per Table 4.1, and how is that same figure described in the surrounding prose?
- gold_fact: 25.1% in the table (April 2024 column), described in prose as having 'reached 25%'
- answering_passage: 4.64 The proportion of Priority 2 applications more than doubled between 2019 and April 2024, when it reached 25%. ... Priority 2 23.1% 24.7% 24.7% 25.1% ...
- verdict: ☐

### `isc2021-x2`
- doc: `oversight/isc_annual-report_2021-2022.pdf` — Annex B - Defence Intelligence (DI), Administration table, p.24-25
- query: As of 31 March 2021, how many Defence Intelligence Armed Forces staff were of SCS-equivalent grade?
- gold_fact: 9
- answering_passage: 31 March 2020 4,089 1,436 2,653 9 2,644 9 1,427 / 31 March 2021 4,115 1,536 2,579 10 2,569 9 1,527
- verdict: ☐

### `ipco2022-x2`
- doc: `oversight/ipco_annual-report_2022.pdf` — Chapter 18, Table 18.1 (p.91)
- query: How many total errors did MI5 report to IPCO across all categories in 2022?
- gold_fact: 136
- answering_passage: Agency: MI5 SIS GCHQ Total ... Total 136 20 82 238
- verdict: ☐

## Block 4 — Operator-phrased, new questions (26 of 129, 20%)

### `jcn118-x2`
- doc: `doctrine/mod-dcdc_jcn-1-18-human-machine-teaming_2018.pdf` — box, p.44
- query: Roughly how many items does human working memory hold, per JCN 1/18?
- gold_fact: seven plus or minus two items
- answering_passage: Human working memory capacity is seven plus or minus two items.
- verdict: ☐

### `ipco2024-x7`
- doc: `oversight/ipco_annual-report_2024.pdf` — para 2.10, p.10
- query: By how much did communications data applications grow from OCDA's first full year to the end of 2024?
- gold_fact: 31.5%
- answering_passage: Applications for communications data (CD) have increased by 31.5% from OCDA's first full year in 2020 to the end of 2024, with an expected further increase of 8-9% in 2025.
- verdict: ☐

### `ncsc-10steps-x1`
- doc: `cyber/ncsc_10-steps-to-cyber-security.md` — Identity and access management section
- query: What does NCSC's 10 Steps guidance suggest using to help minimise the number and complexity of passwords users need to remember?
- gold_fact: single sign-on or password managers
- answering_passage: You should aim to minimise the number and complexity of passwords that your users need to remember, for example, by using single sign-on or allowing password managers.
- verdict: ☐

### `ajp01-x6`
- doc: `doctrine/nato_ajp-01-allied-joint-doctrine_edf-2025.pdf` — Chapter 2, collective defence section
- query: Which article of the North Atlantic Treaty commits members to 'consult together' whenever a party's territorial integrity, political independence or security is threatened?
- gold_fact: Article 4
- answering_passage: Article 4 of the North Atlantic Treaty states: 'The Parties will consult together whenever, in the opinion of any of them, the territorial integrity, political independence or security of any of the Parties is threatened.'
- verdict: ☐

### `notices-x2`
- doc: `legal/home-office_ipa-cop-notices-regime_2025.pdf` — para 4.31, Retention Period
- query: What's the maximum length of time that data can be kept under a data retention notice, according to the Code?
- gold_fact: a maximum of 12 months
- answering_passage: 4.31. Data retained under the Act may be retained for a maximum of 12 months.
- verdict: ☐

### `rusi-mob-x2`
- doc: `analysis/rusi_mobilisation-and-training-for-war_2026.pdf` — Limited Capacity in the Mobilisation System
- query: What fraction of those issued call-up notices for the 2003 mobilisation did not report for service, per this report?
- gold_fact: a quarter
- answering_passage: In 2003, a quarter of those who were issued call-up notices did not report for service, and overall fewer than 62% of those called up were accepted for deployment, primarily for medical/dental fitness reasons and appeals from employers.
- verdict: ☐

### `ncsc-review2023-x7`
- doc: `cyber/ncsc_annual-review_2023.pdf` — timeline, 13 May
- query: Which major international event did the NCSC help secure in May 2023?
- gold_fact: the Eurovision Song Contest
- answering_passage: The NCSC provides support to the Eurovision Song Contest
- verdict: ☐

### `jsp383a7-x1`
- doc: `doctrine/mod_jsp-383-law-of-armed-conflict-amendment-7_2013.pdf` — Page 388, footnote 28
- query: Per Amendment 7's addition to footnote 28, to what minimum age must a state party raise its conscription age under the Optional Protocol on the Involvement of Children in Armed Conflict?
- gold_fact: 18 (Article 2)
- answering_passage: States Parties are obliged to raise their recruitment age to a minimum of 16 (Article 3), their conscription age to 18 (Article 2)
- verdict: ☐

### `sdr-x5`
- doc: `policy/mod_strategic-defence-review_2025.pdf` — 'The Case for Transformation' / 'The state of Defence today'
- query: The Cold War-era standing force of over how many Regular personnel has fallen to just over how many, per the Strategic Defence Review 2025?
- gold_fact: from over 311,000 to just over 136,000
- answering_passage: War's large standing force of over 311,000 Regular personnel has fallen to just over 136,000, with only a small set of forces ready to deploy at any given moment
- verdict: ☐

### `isc-iran-x1`
- doc: `oversight/isc_special-report-iran_2025.pdf` — 'Assessment probability and confidence' box, Intelligence gaps section
- query: In the UK intelligence community's probability yardstick cited in the ISC's Iran report, what does 'up to 5% (a 1 in 20 chance)' correspond to?
- gold_fact: a 'remote' chance
- answering_passage: Up to 5% (i.e. a 1 in 20 chance) is a 'remote' chance.
- verdict: ☐

### `fsg-x4`
- doc: `doctrine/mod_future-soldier-transforming-the-british-army_2021.pdf` — Reforming our Infrastructure, p.24-25
- query: Beyond the £3.35Bn Defence Estate Optimisation Programme, how much additional Army investment is going into the remaining basing sites?
- gold_fact: over £1.2Bn
- answering_passage: supported by additional Army investment of over £1.2Bn in the remaining sites
- verdict: ☐

### `dcp-x3`
- doc: `policy/mod_defence-command-paper_2023.pdf` — para 9, nuclear deterrent section
- query: How much additional funding did Defence receive for the nuclear enterprise over the next two years, and how much more over the subsequent three years, per the 2023 Defence Command Paper?
- gold_fact: £3 billion over the next two years, and a further £6 billion over the subsequent three years
- answering_passage: Defence has received an additional £3 billion over the next two years, and a further £6 billion over the subsequent three years, which will be invested across the defence nuclear enterprise.
- verdict: ☐

### `ncsc-review2023-x8`
- doc: `cyber/ncsc_annual-review_2023.pdf` — timeline, 7 June
- query: What vulnerability/data-extortion incident did NCSC respond to in June 2023?
- gold_fact: the MOVEit vulnerability and data extortion incident
- answering_passage: respond to the MOVEit vulnerability and data extortion incident
- verdict: ☐

### `ipa2016-x4`
- doc: `legal/legislation-gov-uk_investigatory-powers-act_2016.pdf` — section 11(4)(b), Offence of unlawfully obtaining communications data
- query: On summary conviction in Scotland, what's the maximum prison term for unlawfully obtaining communications data under section 11 of the IPA 2016?
- gold_fact: 12 months
- answering_passage: (4) A person guilty of an offence under this section is liable- (b) on summary conviction in Scotland- (i) to imprisonment for a term not exceeding 12 months, or (ii) to a fine not exceeding the statutory maximum, or to both;
- verdict: ☐

### `ncsc-caf-x6`
- doc: `cyber/ncsc_cyber-assessment-framework_v4-2024.pdf` — p.2
- query: Does NCSC itself hold regulatory responsibilities under the CAF?
- gold_fact: No - NCSC itself has no regulatory responsibilities
- answering_passage: NCSC itself has no regulatory responsibilities
- verdict: ☐

### `medopc-x3`
- doc: `doctrine/mod-dcdc_medical-operating-concept_2023.pdf` — Scenario 2
- query: In Scenario 2, how quickly can the patrol's upskilled medics deliver a high level of first aid after an incident?
- gold_fact: within the first ten minutes
- answering_passage: The patrol has upskilled medics that can deliver a high level of first aid within the first ten minutes of an incident.
- verdict: ☐

### `jccn125-x8`
- doc: `doctrine/mod-dcdc_jccn-1-25-command-and-control_2025.pdf` — footnote 3 (p.1)
- query: How many operational domains must an integrated force be interoperable across, per JCCN 1/25?
- gold_fact: five (maritime, land, air, space, and cyber and electromagnetic)
- answering_passage: The five operational domains are maritime, land, air, space, and cyber and electromagnetic.
- verdict: ☐

### `ipa-ei-x3`
- doc: `legal/home-office_ipa-cop-equipment-interference_2025.pdf` — footnote 19
- query: Per the Equipment Interference Code, what three places together make up 'the British Islands'?
- gold_fact: The United Kingdom, the Channel Islands and the Isle of Man
- answering_passage: The British Islands means the United Kingdom, the Channel Islands and the Isle of Man (see schedule 1 to the Interpretation Act 1978).
- verdict: ☐

### `chatham-offensive-cyber-x4`
- doc: `chatham-house_states-perceptions-offensive-cyber-operations_2023.pdf` — Introduction
- query: How many states, per a 2022 study cited in this paper, have established cyber units or commands?
- gold_fact: 37 states
- answering_passage: A 2022 study reported that 37 states have established cyber units or commands, albeit each with different mandates and composition.
- verdict: ☐

### `rusi-gbad-x2`
- doc: `analysis/rusi_ground-based-air-defence-c2_2024.pdf` — Introduction/framing chapter
- query: This report says the army can add the greatest IAMD value out to what depth - 'army deep' and beyond?
- gold_fact: 300 km
- answering_passage: the areas where the army can add greatest value to partners and the joint force in the army deep (300 km) and beyond.
- verdict: ☐

### `ncsc-review2024-x4`
- doc: `cyber/ncsc_annual-review_2024.pdf` — p.21
- query: How many bespoke IM notifications this year vs last (2024 review)?
- gold_fact: 542, more than double the 258 issued the previous year
- answering_passage: issued 542 bespoke notifications ... more than double the 258 ... issued last year.
- verdict: ☐

### `irr-x6`
- doc: `policy/cabinet-office_integrated-review-refresh_2023.pdf` — Commonwealth section
- query: How many Commonwealth citizens does the Integrated Review Refresh 2023 say the UK aims to deepen cooperation to benefit?
- gold_fact: all 2.5 billion Commonwealth citizens
- answering_passage: We will deepen cooperation with Commonwealth partners and institutions to enhance the benefits of membership for all 2.5 billion Commonwealth citizens
- verdict: ☐

### `contest-x5`
- doc: `policy/home-office_contest-counter-terrorism-strategy_2023.pdf` — Introduction, cost-of-terrorism footnote
- query: How much are the 2017 UK terrorist attacks estimated to have cost in direct costs, per CONTEST 2023?
- gold_fact: up to £172 million
- answering_passage: 2017 are estimated to have cost up to £172 million in direct costs.
- verdict: ☐

### `ipco2021-x7`
- doc: `oversight/ipco_annual-report_2021.pdf` — Annex B, Budget
- query: What was OCDA's total annual budget allocation for 2021/22, according to IPCO's 2021 report?
- gold_fact: £9.8million
- answering_passage: The OCDA annual budget allocation is £9.8million (£8.4million RDEL and £1.4million CDEL).
- verdict: ☐

### `ssa1989-x1`
- doc: `legal/legislation-gov-uk_security-service-act_1989.pdf` — section 2(4), The Director-General
- query: Who does the Director-General of the Security Service have to send an annual report to, under the 1989 Act?
- gold_fact: the Prime Minister and the Secretary of State
- answering_passage: (4) The Director-General shall make an annual report on the work of the Service to the Prime Minister and the Secretary of State and may at any time report to either of them on any matter relating to its work.
- verdict: ☐

### `jdp04-x4`
- doc: `doctrine/mod-dcdc_jdp-04-understanding-decision-making_ed2-2016.pdf` — Annex 2B - Biases and heuristics: why we think the way we do
- query: Roughly how many items can conscious attention handle at once, per JDP 04's Annex on biases and heuristics?
- gold_fact: about seven items at a time
- answering_passage: Attention (and therefore conscious thinking) has a limited capacity, being able to deal with no more than about seven items at a time.
- verdict: ☐

## Tally (fill in after review)

| block | n sampled | errors found | error rate | decision (≤3%→opportunistic, >3%→full verification) |
|---|---|---|---|---|
| negative controls | 15 | | | |
| verifier set | 16 | | | |
| table | 30 | | | |
| operator-phrased | 26 | | | |