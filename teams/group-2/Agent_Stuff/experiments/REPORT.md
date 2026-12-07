# Group 2 Amoeboid Agent — Multi-Scenario & Grid-Search Experimental Report

## 1. Executive Summary
This report evaluates **Group 2** (`teams/group-2/agent_main.go`) across **132 full 12-month simulations** (`1,584` simulated months total, `15` agents per team × `6` teams = `90` agents per world) with **zero panics or runtime errors**, following the API-contract bugfix pass on `Justice` sanction orders (`"fine"` `Amount` and `"lastPlace"` order kind) and social-event attribution (`"sanction_applied"` / `"received"`).

- **Strengths:** Group 2 achieved the **highest proposal pass rate of all 6 coursework groups (`72%`)**, the **lowest within-team Gini inequality of all 6 coursework groups (`0.157`)** (validating its accountable, non-extractive office design), the **highest passed-proposal count (`162.4` passed, `84%` pass rate) and highest sanction enforcement (`47.7` sanctions/run) against default presets**, and beat both `G4: The Organisation` (`225.0`) and `G5: Team F.R.E.D` (`233.8`) in `Abundance` (`236.3/mo`).
- **Impact of Sanction & Event Bug Fixes:** Fixing `"last_place"` → `"lastPlace"` and populating `Amount` on `"fine"` orders eliminated silent `order_rejected` errors, raising Group 2's sanctions issued from **`0.0` → `47.7`** in Suite A (leading all 6 teams) and **`2.1` → `32.5`** (`15×`) in Suite B, while improving within-team Gini from `0.214 → 0.206` (Suite A) and `0.160 → 0.157` (Suite B) and lifting Suite B `Abundance` score from `225.8 → 236.3`.
- **Core Bottleneck ("King-Maker" Trap):** Against strategic peer coursework agents (`Suite B`), Group 2's office capture collapsed from **`0.75×` to `0.15×`** while `G1: Self Org Friends` rose to **`2.07×` (`164.1` avg monthly score)** and `G6: TBD` reached **`1.04×` (`146.4`)**. Group 2's unilateral deference to any rule-aligned nominee caused it to spend its own Political Mind (`223.7`/agent) and voting tokens electing rival strategic groups into `Trade` and `Justice` without verifying **reciprocal support**.

---

## 2. Experimental Setup

### Opponent Suites
- **Suite A (`presets`):** `Group 2` vs. 5 built-in presets (`Envoys`, `Barons`, `Locusts`, `Tinkerers`, `Stockpilers`).
- **Suite B (`groups`):** All 6 repository coursework groups competing head-to-head (`G1: Self Org Friends`, `Group 2`, `G3: 8 Agents`, `G4: The Organisation`, `G5: Team F.R.E.D`, `G6: TBD`).

### Scenarios & Grid Design
1. **Six Named Stress Scenarios** (`5` seeds `[7, 19, 42, 73, 101]` × `12` months × `30` days = `60` simulated months per scenario/suite):
   - `default`: Baseline `DefaultSettings()` (`DailyGrowthPercent=40%`, `BlightChance=0.04`, `BumperChance=0.04`, `DailyFood=2`, `CapacityPerAgent=10`, `GovernmentCost=10`, `WeatherRates=[12,8,4]`).
   - `food_scarcity`: `DailyGrowthPercent=20%`, `StartingStock=0.5`, `CapacityPerAgent=7`, `BumperChance=0.01`.
   - `frequent_disasters`: `BlightChance=0.14`, `BumperChance=0.02`.
   - `abundance`: `DailyGrowthPercent=70%`, `StartingStock=1.0`, `CapacityPerAgent=14`, `BumperChance=0.12`, `BlightChance=0.01`.
   - `expensive_governance`: `GovernmentCost=18`, `ProposalCost=2`, `VoteCost=1.5`.
   - `mind_scarcity`: `WeatherRates=[6,4,2]`, `StartingMind=3`, `MindCapacity=8`.
2. **2D Parameter Grid Search** (`3 × 4 = 12` cells × `3` seeds `[7, 42, 101]` × `12` months):
   - `DailyGrowthPercent ∈ {20%, 40%, 60%}` × `BlightChance ∈ {0%, 4%, 10%, 16%}`.

Raw data is stored in [`results/raw_runs.csv`](results/raw_runs.csv), [`results/monthly_scores.csv`](results/monthly_scores.csv), [`results/summary.json`](results/summary.json), and [`results/tables.md`](results/tables.md).

---

## 3. Stress Scenario Performance & Survival

### Suite A: Group 2 vs. Default Presets (Average Monthly Score, mean ± SD)
| Team | Default | Food Scarcity | Frequent Disasters | Abundance | Expensive Gov. | Mind Scarcity | Overall Mean | Avg Rank |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Group 2** | 127.4 ± 11.4 | 9.5 ± 0.9 | 70.1 ± 13.1 | 221.5 ± 15.0 | 112.1 ± 10.8 | 60.4 ± 3.1 | **100.2** | 5.87 |
| **Envoys** | 175.0 ± 13.7 | 10.4 ± 0.4 | 97.9 ± 16.7 | 228.1 ± 5.0 | 167.8 ± 9.5 | 81.1 ± 4.1 | **126.7** | 4.20 |
| **Barons** | 182.6 ± 17.4 | 11.2 ± 0.5 | 101.6 ± 11.8 | 253.9 ± 33.2 | 173.0 ± 14.6 | 92.4 ± 10.9 | **135.8** | 2.93 |
| **Locusts** | 186.3 ± 22.0 | 11.7 ± 0.6 | 98.0 ± 19.3 | 264.0 ± 24.3 | 182.4 ± 30.3 | 92.4 ± 15.3 | **139.1** | 2.77 |
| **Tinkerers** | 173.5 ± 14.0 | 11.4 ± 0.5 | 99.7 ± 18.1 | 240.1 ± 11.1 | 167.3 ± 9.4 | 82.2 ± 5.3 | **129.0** | 3.53 |
| **Stockpilers** | 192.8 ± 12.3 | 28.3 ± 0.6 | 110.8 ± 20.2 | 235.8 ± 5.5 | 190.4 ± 2.7 | 94.4 ± 4.1 | **142.1** | 1.70 |

![Suite A: Group 2 vs Default Presets](figures/01_scenarios_presets_scores.png)

### Suite B: All 6 Coursework Groups (Average Monthly Score, mean ± SD)
| Team | Default | Food Scarcity | Frequent Disasters | Abundance | Expensive Gov. | Mind Scarcity | Overall Mean | Avg Rank |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Group 2** | 134.5 ± 15.0 | 9.5 ± 0.3 | 67.1 ± 3.9 | 236.3 ± 10.1 | 118.1 ± 5.9 | 65.8 ± 3.5 | **105.2** | 5.63 |
| **G1: Self Org Friends** | 213.2 ± 7.0 | 11.7 ± 0.3 | 120.5 ± 12.0 | 319.1 ± 7.4 | 203.2 ± 7.8 | 117.0 ± 6.1 | **164.1** | 1.40 |
| **G3: 8 Agents** | 177.6 ± 9.4 | 12.5 ± 0.7 | 94.3 ± 14.6 | 271.6 ± 8.4 | 177.6 ± 16.4 | 92.6 ± 4.5 | **137.7** | 3.13 |
| **G4: The Organisation** | 165.7 ± 8.7 | 10.0 ± 0.4 | 90.7 ± 9.1 | 225.0 ± 5.7 | 159.9 ± 8.9 | 77.5 ± 7.4 | **121.5** | 5.00 |
| **G5: Team F.R.E.D** | 194.9 ± 6.5 | 19.2 ± 0.9 | 115.9 ± 13.5 | 233.8 ± 5.3 | 175.4 ± 10.8 | 92.2 ± 5.0 | **138.5** | 2.60 |
| **G6: TBD** | 190.4 ± 4.8 | 10.1 ± 0.7 | 109.7 ± 10.0 | 305.3 ± 9.7 | 177.0 ± 4.3 | 86.1 ± 2.5 | **146.4** | 3.23 |

![Suite B: All 6 Coursework Groups](figures/02_scenarios_groups_scores.png)

![Survival Rate Across Stress Scenarios](figures/03_exclusions_and_survival.png)

**Observations:**
- Under extreme **Food Scarcity**, nearly every team collapses to `9.5–12.5/mo` except stockpiling strategies (`Stockpilers`: `28.3`, `G5: Team F.R.E.D`: `19.2`).
- Under **Abundance**, Group 2 reaches `221.5/mo` in Suite A and **`236.3/mo` in Suite B** (outscoring both `G4: The Organisation` at `225.0` and `G5: Team F.R.E.D` at `233.8`), showing its consumption/blight-reserve and sanction-enforcement logic scales well when field stock is plentiful.
- Across all 6 scenarios, Group 2's active-day survival (`51.3%` in Suite A, `55.4%` in Suite B) trails the field (`62.2%–72.8%`), which directly explains much of its cumulative score gap.

---

## 4. 2D Parameter Grid Search (`DailyGrowthPercent × BlightChance`)

![2D Grid Heatmaps](figures/04_grid_heatmap_score_and_rank.png)

![Monthly Adaptation Trajectories](figures/05_monthly_adaptation_curves.png)

- **Growth vs. Blight sensitivity:** Group 2's average monthly score peaks at **`171.9/mo`** (`40%` growth, `0%` blight in Suite B) and **`155.6/mo`** (`60%` growth, `0%` blight in Suite A), falling sharply as `BlightChance` rises to `10%–16%` (`60.5–73.8/mo` at `40–60%` growth).
- **Relative standing:** Group 2's score delta vs. field average is tightest at `20%` growth (`-8.5` to `-18.5`, improving to `5.33` average rank in Suite B at `4%` and `16%` blight), and widest at `60%` growth (`-37.0` to `-107.1`), where aggressive surplus-harvesting strategies (`G1`, `G6`, `Locusts`, `Barons`) convert extra carrots into `OvereatingReward` faster.

---

## 5. Power Accumulation & Political Influence Verification

### Suite A: Power, Fairness & Survival Metrics (Averaged Across All 6 Scenarios)
| Team | Survival % | Team Gini | World Gini | Office Ratio (×1/6) | Trade Days | Justice Days | Avg Tokens | Props Passed (Rate) | Sanctions | Relief Gifted | Pol. Mind |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Group 2** | 51.3% | 0.206 | 0.251 | 0.75× | 166 | 223 | 3.62 | **162.4 (84%)** | **47.7** | 864 | 99.8 |
| **Envoys** | 62.7% | 0.206 | 0.251 | **1.05×** | **352** | 211 | 5.84 | 79.9 (97%) | 10.7 | **3152** | 86.4 |
| **Barons** | 62.3% | 0.234 | 0.251 | 0.86× | 265 | 190 | 6.03 | 137.1 (97%) | 13.6 | 111 | 99.8 |
| **Locusts** | 63.7% | 0.221 | 0.251 | 0.51× | 171 | 107 | 5.99 | 0.0 (0%) | 5.3 | 84 | 75.6 |
| **Tinkerers** | 62.2% | 0.212 | 0.251 | 0.48× | 88 | 165 | 6.00 | 51.9 (96%) | 16.3 | 1315 | 65.6 |
| **Stockpilers** | **66.5%** | **0.169** | 0.251 | 0.51× | 139 | 128 | **6.34** | 0.0 (0%) | 0.0 | 0 | 0.0 |

### Suite B: Power, Fairness & Survival Metrics (Averaged Across All 6 Scenarios)
| Team | Survival % | Team Gini | World Gini | Office Ratio (×1/6) | Trade Days | Justice Days | Avg Tokens | Props Passed (Rate) | Sanctions | Relief Gifted | Pol. Mind |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Group 2** | 55.4% | **0.157** | 0.226 | 0.15× | 30 | 59 | 1.74 | 70.5 (**72%**) | 32.5 | 1020 | 223.7 |
| **G1: Self Org Friends** | 67.3% | 0.193 | 0.226 | **2.07×** | **611** | **586** | 1.71 | 329.1 (47%) | **199.7** | 683 | 277.8 |
| **G3: 8 Agents** | 66.4% | 0.178 | 0.226 | 0.22× | 49 | 67 | 2.33 | 178.6 (32%) | 23.9 | 1589 | 308.0 |
| **G4: The Organisation** | 64.5% | 0.183 | 0.226 | 0.44× | 134 | 121 | **5.12** | 100.1 (39%) | 38.8 | **3725** | 263.9 |
| **G5: Team F.R.E.D** | **72.8%** | 0.159 | 0.226 | 0.51× | 115 | 187 | 2.75 | **423.1** (44%) | 116.0 | 1463 | 421.9 |
| **G6: TBD** | 70.2% | 0.190 | 0.226 | 1.04× | 405 | 158 | 1.96 | 267.0 (56%) | 0.0 | 1949 | 360.6 |

![Power Accumulation Dashboard](figures/06_governance_and_power_accumulation.png)

![Power vs Score Trade-off](figures/07_power_vs_score_tradeoff.png)

---

## 6. Distributive Fairness: Gini Inequality Analysis

![Distributive Fairness: Gini Inequality](figures/08_gini_inequality.png)

- **Lowest within-team inequality in Suite B (`0.157`):** Across all 6 coursework groups, Group 2 achieves the **most egalitarian internal score distribution (`0.157`)**, beating `G5` (`0.159`), `G3` (`0.178`), `G4` (`0.183`), `G6` (`0.190`), and especially `G1: Self Org Friends` (`0.193`). The gap is most pronounced in `Abundance` (`~0.035` for Group 2 vs. `~0.148` for `G1`) and `Food Scarcity` (`~0.080` for Group 2 vs. `~0.167–0.268` for rival groups). This directly confirms that Group 2's accountable `Trade` war-chest and fairness-weighted harvesting prevent office holders from extracting unequal personal gains.
- **Suite A fairness (`0.206`):** Against default presets, Group 2 ties `Envoys` (`0.206`) and is substantially more internally equal than `Barons` (`0.234`) and `Locusts` (`0.221`).
- **Societal (`World`) Gini:** Overall societal inequality is lower in the all-groups lobby (`0.226`) than in the default-presets lobby (`0.251`), peaking under `Frequent Disasters` (`~0.303–0.307`) and `Food Scarcity` (`~0.264–0.307`) where plot-level exclusions create sharp disparities between surviving and excluded plots, and dropping to `~0.112–0.132` under `Abundance`.

---

## 7. Deep Dive: The "King-Maker" Failure Mode Against Strategic Peer Agents

Comparing the two panels of [`07_power_vs_score_tradeoff.png`](figures/07_power_vs_score_tradeoff.png) reveals a sharp structural shift:
- Against **default presets (Suite A)**, there is a classic free-rider trade-off: passive teams (`Stockpilers`, `Locusts`) score highest by spending zero Mind on governance, while `Group 2` holds substantial office share (`0.75×` overall; `223` Justice days — the highest in Suite A), passes the most motions (`162.4` at `84%`), and enforces the most sanctions (`47.7`).
- Against **strategic peer agents (Suite B)**, the trade-off **reverses into a positive correlation**. `G1: Self Org Friends` (`2.07×` office ratio, `164.1` score) and `G6: TBD` (`1.04×`, `146.4`) sit in the top-right, demonstrating that capturing `Trade` and `Justice` *amplifies* both survival (`67–70%`) and satisfaction when facing active political opponents.

Meanwhile, **Group 2 collapses from `0.75×` to `0.15×` office capture** (`30` Trade days, `59` Justice days) despite spending **`223.7` Political Mind per agent** — yet when it *does* hold Justice (`59` days), it now enforces **`32.5` sanctions/run** (`0.55` sanctions per Justice-day, out-enforcing `G3`'s `23.9` on `67` days and `G6`'s `0.0` on `158` days). Three interacting mechanisms in `agent_main.go` cause Group 2 to fall into a **"king-maker" role**:

1. **Conflating ideological alignment with true alliance (`isLikeMindedProposal` → `AllySupport++`):**
   - `updateSocialAndEnv` increments `AllySupport` for any agent who authors or co-sponsors `found`, `harvestOrder: ranked`, `quota: limited`, or `tokenAllocation: participation`.
   - Because strategic peers like `G1` and `G6` also favour founding governments and ranked/quota rules, Group 2 classifies rival team members as "allies" even when they never support Group 2's own candidates.
2. **Unilateral deference in nominations and voting (`openAllyNominee` & `decideVoting`):**
   - Guided by the PDF's *"willing to support competent existing leadership"* principle, `openAllyNominee` defers self-nomination whenever an open `elect` proposal exists for a trustworthy "ally" (`trust >= 0.45`), and `decideVoting` pours Group 2's voting tokens (`100%` apportioned via largest-remainder) and Mind into electing that nominee.
   - Because `G1` and `G6` do **not** defer in return, Group 2 subsidises their campaigns—paying Mind and tokens to install `G1` (`611` Trade days, `586` Justice days) and `G6` (`405` Trade days) into office while holding almost none itself.
3. **Proposal-throttling asymmetry:**
   - `isDesignatedProposer` throttles Group 2 to one proposer per day and `decideProposals` submits only one motion per turn (`~98` total proposals/run, `70.5` passed at `72%`). Aggressive groups submit `5×–10×` more motions (`G1`: `329.1` passed, `G5`: `423.1` passed, `G6`: `267.0` passed), capturing open `Trade` and `Justice` ballots first so Group 2's deference logic immediately locks behind them.

---

## 8. Future Work: Guarding Against Non-Reciprocal Exploitation

All of the following improvements stay strictly within the PDF's **Conditional Cooperation & Reciprocity (L8)** and **Instrumental Authority (L6, L10)** pillars:

1. **Separate *Ideological Alignment* from *Reciprocal Support* in `AgentProfile`:**
   - Track two distinct counters per known agent:
     - `PolicyAlignment`: agrees on general rules (`found`, `ranked`, `quota`, `participation`).
     - `ReciprocalSupport`: voted `Yes` on ballots **authored/targeted at us or our confirmed allies** (especially `elect` ballots), vs. `AsymmetricDefection` (we voted `Yes` to elect them, yet they voted `No` or abstained on our nominations).
2. **Gate `openAllyNominee` deference on verified reciprocity:**
   - Only defer a `Trade` or `Justice` nomination to another resident if they have **positive reciprocal support** (`ReciprocalSupport > AsymmetricDefection`) or clearly superior competence/existing vote lead—never simply because they proposed a standard `found`/`ranked` rule.
3. **Reciprocity-aware voting & sanctioning:**
   - In `evaluateProposalInput`, discount `allyInfl` for agents who have repeatedly received our election support without reciprocating, preventing Group 2 from spending `224` Mind/agent king-making for rival coalitions.
   - Preserve a small `VotingTokens` / Mind reserve for contested elections where a Group 2 or reciprocal-ally nominee is on the ballot.
4. **Prevent nomination lockout on vacant offices:**
   - Allow `decideProposals` to submit an `elect` proposal for a vacant `Trade`/`Justice` office **without** being blocked by non-urgent policy proposals on the same turn, and avoid deferring `isDesignatedProposer` to unverified "ideological" allies.

---

## 9. Conclusion

Taken together, the 132-run evaluation shows that **Group 2 is a principled, institutionalist agent** that faithfully executes its civic and egalitarian design, but pays a measurable competitive price for being overly trusting in politics and overly conservative on personal survival.

### What Works Well
- **Egalitarian outcomes:** Group 2 achieves the **lowest within-team Gini inequality (`0.157`)** of all six coursework groups, confirming that its accountable `Trade` war-chest and fairness-weighted harvesting prevent office holders from extracting unequal gains.
- **Legitimate, targeted governance:** Rather than spamming ballots, Group 2 achieves the **highest proposal pass rate in the all-groups lobby (`72%`)** and the **most passed motions (`162.4` at `84%`)** against default presets.
- **Reliable rule enforcement:** With the `Justice` order contract fixed, Group 2 leads the preset lobby in sanctions (`47.7/run`) and enforces decisively whenever it holds office against peer groups (`32.5` sanctions across `59` Justice days), all with **zero panics** across `1,584` simulated months.
- **Scales in abundant environments:** When field stock is plentiful (`Abundance`), Group 2 reaches `236.3/mo` in Suite B, outscoring both `G4: The Organisation` (`225.0`) and `G5: Team F.R.E.D` (`233.8`).

### What Limits Its Score
- **Survival gap:** Active-day survival (`51.3%` in Suite A, `55.4%` in Suite B) lags behind rival teams (`62%–73%`). Being excluded for nearly half the month caps both satisfaction and political influence, particularly under `Food Scarcity` and high `BlightChance`.
- **Unilateral political deference:** Against strategic peer groups, equating *"proposes similar rules"* with *"ally"* traps Group 2 in a **king-maker** role—spending `223.7` Political Mind per agent to elect `G1` (`2.07×` office share) and `G6` (`1.04×`) while dropping to `0.15×` itself.
- **Conservative surplus harvesting:** In high-growth settings (`60%` daily growth), more aggressive harvesters convert excess carrots into `OvereatingReward` faster.

### Final Takeaway
From a multi-agent systems perspective, the results tell a clear and coherent story: Group 2's institutional mechanisms genuinely deliver **fairness, legislative legitimacy, and active enforcement**, while exposing a classic multi-agent trade-off where unconditional cooperation is exploited by non-reciprocal peers. Closing the **survival-buffer gap** and gating political deference on **verified reciprocity** are the two highest-leverage next steps to lift Group 2's competitive standing without compromising its core design principles.
