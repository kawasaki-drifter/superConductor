# Human verification sample — 24RETR-P21 Phase 1 reframe, spot-check construction

Deterministic stride sample (every 5th of 50 fresh, non-eval, non-wall pairs; see
`build_spotcheck_sample.py`). For each item: confirm (a) the `pos_claim` genuinely
preserves every fact in `orig_sentence` (pure clause reorder, no content loss/corruption
from the mechanical splice), and (b) the `neg_claim` genuinely changes one factual value
from the passage (the perturbation column names which). Mark each ✅ or ❌.

Two truncation defects were already found and fixed in this sample (sentence-splitter was
breaking on "Rt Hon." mid-title — `isc_annual-report_2017-2018.pdf` and
`isc_annual-report_2018-2019.pdf`); this build is post-fix. Flag anything else you find —
the fix so far only guards a fixed abbreviation list.

## Item 1 — `Communications_and_information_systems_of_the_British_Armed_Forces.pdf`
- orig_sentence: In 2013, new types of Skynet terminals were delivered, utilising Skynet's new Internet Protocol (IP) based modular infrastructure.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=YES): New types of Skynet terminals were delivered, utilising Skynet's new Internet Protocol (IP) based modular infrastructure., in 2013.
  - construction sound? ☐
- neg_claim [year 2013->2016] (ensemble: gpt-oss=NO, olmo-think=NO): New types of Skynet terminals were delivered, utilising Skynet's new Internet Protocol (IP) based modular infrastructure., in 2016.
  - construction sound? ☐

## Item 2 — `cabinet-office_integrated-review-refresh_2023.pdf`
- orig_sentence: In 2022, the Government announced a £2 billion investment in the UK's submarine delivery across Barrow-in-Furness and Derby, as part of the current phase of Dreadnought.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=YES): The Government announced a £2 billion investment in the UK's submarine delivery across Barrow-in-Furness and Derby, as part of the current phase of Dreadnought., in 2022.
  - construction sound? ☐
- neg_claim [year 2022->2025] (ensemble: gpt-oss=NO, olmo-think=NO): The Government announced a £2 billion investment in the UK's submarine delivery across Barrow-in-Furness and Derby, as part of the current phase of Dreadnought., in 2025.
  - construction sound? ☐

## Item 3 — `council-on-geostrategy_britains-world-geopolitical-maps_2026.pdf`
- orig_sentence: In 2025, the Strategic Defence Review defined the UK's alliance strategy as 'NATO first' but not 'NATO only'.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=YES): The Strategic Defence Review defined the UK's alliance strategy as 'NATO first' but not 'NATO only'., in 2025.
  - construction sound? ☐
- neg_claim [year 2025->2028] (ensemble: gpt-oss=NO, olmo-think=NO): The Strategic Defence Review defined the UK's alliance strategy as 'NATO first' but not 'NATO only'., in 2028.
  - construction sound? ☐

## Item 4 — `home-office_contest-counter-terrorism-strategy_2023.pdf`
- orig_sentence: In 2015, in reference to an al-Qaeda affiliate's truck bombing in Syria, CAGE's Director told a parliamentary select committee that suicide bombings can be 'a price worth paying'.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=YES): In reference to an al-Qaeda affiliate's truck bombing in Syria, CAGE's Director told a parliamentary select committee that suicide bombings can be 'a price worth paying'., in 2015.
  - construction sound? ☐
- neg_claim [year 2015->2018] (ensemble: gpt-oss=NO, olmo-think=NO): In reference to an al-Qaeda affiliate's truck bombing in Syria, CAGE's Director told a parliamentary select committee that suicide bombings can be 'a price worth paying'., in 2018.
  - construction sound? ☐

## Item 5 — `iiss_progress-shortfalls-europes-defence_2025.pdf`
- orig_sentence: In 2021, Thales and Google Cloud formed a joint venture called S3NS to deliver a sovereign cloud that offers hyperscale capability to Frenchgovernment users, including the armed forces.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=YES): Thales and Google Cloud formed a joint venture called S3NS to deliver a sovereign cloud that offers hyperscale capability to Frenchgovernment users, including the armed forces., in 2021.
  - construction sound? ☐
- neg_claim [year 2021->2024] (ensemble: gpt-oss=NO, olmo-think=NO): Thales and Google Cloud formed a joint venture called S3NS to deliver a sovereign cloud that offers hyperscale capability to Frenchgovernment users, including the armed forces., in 2024.
  - construction sound? ☐

## Item 6 — `ipco_annual-report_2020.pdf`
- orig_sentence: On 23 March 2020, the Prime Minister announced the UK's first national lockdown, telling the public to 'stay home'.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=YES): The Prime Minister announced the UK's first national lockdown, telling the public to 'stay home'., on 23 March 2020.
  - construction sound? ☐
- neg_claim [year 2020->2023] (ensemble: gpt-oss=NO, olmo-think=NO): The Prime Minister announced the UK's first national lockdown, telling the public to 'stay home'., on 23 March 2023.
  - construction sound? ☐

## Item 7 — `ipco_annual-report_2021.pdf`
- orig_sentence: In 2021, we examined a number of these warrants and, in a very small number, we suggested that GCHQ may wish to consider narrowing the scope of the general descriptor to be more consistent with the actual category of individuals the warrant is intended to cover.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=YES): We examined a number of these warrants and, in a very small number, we suggested that GCHQ may wish to consider narrowing the scope of the general descriptor to be more consistent with the actual category of individuals the warrant is intended to cover., in 2021.
  - construction sound? ☐
- neg_claim [year 2021->2024] (ensemble: gpt-oss=NO, olmo-think=NO): We examined a number of these warrants and, in a very small number, we suggested that GCHQ may wish to consider narrowing the scope of the general descriptor to be more consistent with the actual category of individuals the warrant is intended to cover., in 2024.
  - construction sound? ☐

## Item 8 — `ipco_annual-report_2022.pdf`
- orig_sentence: In 2022, there were 31 warrant applications to identify a journalistic source and a further 30 CD applications were considered under section 77.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=YES): There were 31 warrant applications to identify a journalistic source and a further 30 CD applications were considered under section 77., in 2022.
  - construction sound? ☐
- neg_claim [section 77->78] (ensemble: gpt-oss=NO, olmo-think=NO): There were 31 warrant applications to identify a journalistic source and a further 30 CD applications were considered under section 78., in 2022.
  - construction sound? ☐

## Item 9 — `ipco_annual-report_2024.pdf`
- orig_sentence: In 2024, I spoke more widely and publicly about our work and will continue to do so in 2025 as part of an enhanced engagement strategy.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=NO): I spoke more widely and publicly about our work and will continue to do so in 2025 as part of an enhanced engagement strategy., in 2024.
  - construction sound? ☐
- neg_claim [year 2025->2028] (ensemble: gpt-oss=NO, olmo-think=NO): I spoke more widely and publicly about our work and will continue to do so in 2028 as part of an enhanced engagement strategy., in 2024.
  - construction sound? ☐

## Item 10 — `isc_annual-report_2017-2018.pdf`
- orig_sentence: In 2016, the Committee - through the Rt Hon. Fiona Mactaggart MP - began a more detailed review of diversity across the Agencies and organisations we oversee.
- pos_claim (ensemble: gpt-oss=YES, olmo-think=YES): The Committee - through the Rt Hon. Fiona Mactaggart MP - began a more detailed review of diversity across the Agencies and organisations we oversee., in 2016.
  - construction sound? ☐
- neg_claim [year 2016->2019] (ensemble: gpt-oss=NO, olmo-think=NO): The Committee - through the Rt Hon. Fiona Mactaggart MP - began a more detailed review of diversity across the Agencies and organisations we oversee., in 2019.
  - construction sound? ☐
