# Group 2 Amoeboid Agent — Multi-Scenario & Grid-Search Experimental Report

## 1. Executive Summary
This report evaluates **Group 2** (`teams/group-2/agent_main.go`) across **132 full 12-month simulations** (`1,584` simulated months total, `15` agents per team × `6` teams = `90` agents per world) with **zero panics or runtime errors**.

- **Strengths:** Group 2 achieved the **highest proposal pass rate of all 6 coursework groups (`71%`)** and the **highest passed-proposal count against default presets (`166.9` passed, `84%` pass rate)**, while maintaining near-fair office capture against presets in `Default` (`1.12×`), `Frequent Disasters` (`1.03×`), and `Mind Scarcity` (`1.03×`).
- **Core Bottleneck ("King-Maker" Trap):** Against strategic peer coursework agents (`Suite B`), Group 2's office capture collapsed from **`0.82×` to `0.17×`** while `G1: Self Org Friends` rose to **`2.08×` (`164.1` avg monthly score)** and `G6: TBD` reached **`1.06×` (`147.9`)**. Group 2's unilateral deference to any rule-aligned nominee caused it to spend its own Political Mind (`233.0`/agent) and voting tokens electing rival strategic groups into `Trade` and `Justice` without verifying **reciprocal support**.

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
| **Group 2** | 122.6 ± 10.7 | 9.5 ± 0.9 | 73.8 ± 13.9 | 222.3 ± 13.0 | 113.9 ± 8.5 | 60.1 ± 2.1 | **100.3** | 5.93 |
| **Envoys** | 169.0 ± 11.2 | 10.4 ± 0.4 | 98.8 ± 20.6 | 228.1 ± 5.4 | 165.4 ± 9.2 | 80.3 ± 4.6 | **125.3** | 4.33 |
| **Barons** | 175.7 ± 18.0 | 11.2 ± 0.5 | 104.3 ± 15.5 | 254.9 ± 32.6 | 168.0 ± 12.2 | 91.0 ± 12.4 | **134.2** | 3.03 |
| **Locusts** | 180.8 ± 20.6 | 11.7 ± 0.6 | 103.5 ± 23.5 | 262.7 ± 23.4 | 177.9 ± 28.3 | 91.9 ± 15.3 | **138.1** | 2.60 |
| **Tinkerers** | 171.6 ± 13.5 | 11.4 ± 0.5 | 103.6 ± 18.5 | 239.2 ± 10.8 | 167.5 ± 10.8 | 84.2 ± 2.9 | **129.6** | 3.33 |
| **Stockpilers** | 188.0 ± 12.4 | 28.3 ± 0.6 | 114.4 ± 21.2 | 236.0 ± 4.5 | 188.5 ± 6.1 | 92.9 ± 2.8 | **141.4** | 1.77 |

![Suite A: Group 2 vs Default Presets](figures/01_scenarios_presets_scores.png)

### Suite B: All 6 Coursework Groups (Average Monthly Score, mean ± SD)
| Team | Default | Food Scarcity | Frequent Disasters | Abundance | Expensive Gov. | Mind Scarcity | Overall Mean | Avg Rank |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Group 2** | 134.9 ± 19.5 | 9.5 ± 0.2 | 71.9 ± 4.3 | 225.8 ± 12.2 | 134.2 ± 7.4 | 65.9 ± 10.5 | **107.0** | 5.70 |
| **G1: Self Org Friends** | 217.7 ± 3.8 | 11.7 ± 0.2 | 126.8 ± 9.8 | 319.5 ± 8.8 | 196.7 ± 15.5 | 112.2 ± 4.3 | **164.1** | 1.50 |
| **G3: 8 Agents** | 182.3 ± 12.6 | 12.5 ± 0.8 | 103.7 ± 8.2 | 271.3 ± 10.5 | 185.4 ± 14.6 | 93.2 ± 3.5 | **141.4** | 2.90 |
| **G4: The Organisation** | 169.1 ± 7.9 | 10.0 ± 0.3 | 93.7 ± 5.0 | 223.4 ± 6.3 | 165.1 ± 12.2 | 75.6 ± 3.6 | **122.8** | 5.07 |
| **G5: Team F.R.E.D** | 198.2 ± 6.2 | 19.3 ± 1.0 | 117.7 ± 2.4 | 233.7 ± 6.6 | 184.6 ± 6.0 | 87.5 ± 8.6 | **140.2** | 2.63 |
| **G6: TBD** | 193.5 ± 6.5 | 10.0 ± 0.5 | 114.1 ± 3.9 | 305.2 ± 9.9 | 180.2 ± 8.3 | 84.3 ± 4.4 | **147.9** | 3.20 |

![Suite B: All 6 Coursework Groups](figures/02_scenarios_groups_scores.png)

![Survival Rate Across Stress Scenarios](figures/03_exclusions_and_survival.png)

**Observations:**
- Under extreme **Food Scarcity**, nearly every team collapses to `9.5–12.5/mo` except stockpiling strategies (`Stockpilers`: `28.3`, `G5: Team F.R.E.D`: `19.3`).
- Under **Abundance**, Group 2 reaches `222.3–225.8/mo` (outscoring `G4: The Organisation` at `223.4`), showing its consumption/blight-reserve logic scales well when field stock is plentiful.
- Across all 6 scenarios, Group 2's active-day survival (`51.5%` in Suite A, `56.7%` in Suite B) trails the field (`61.6%–73.5%`), which directly explains much of its cumulative score gap.

---

## 4. 2D Parameter Grid Search (`DailyGrowthPercent × BlightChance`)

![2D Grid Heatmaps](figures/04_grid_heatmap_score_and_rank.png)

![Monthly Adaptation Trajectories](figures/05_monthly_adaptation_curves.png)

- **Growth vs. Blight sensitivity:** Group 2's average monthly score peaks at **`167.9/mo`** (`40%` growth, `0%` blight in Suite B) and **`153.7/mo`** (`60%` growth, `0%` blight in Suite A), falling sharply as `BlightChance` rises to `10%–16%` (`59.0–72.3/mo`).
- **Relative standing:** Group 2's score delta vs. field average is tightest at `20%` growth (`-8.9` to `-18.5`, improving to `5.33` average rank in Suite B at `10%–16%` blight), and widest at `60%` growth (`-45.9` to `-108.6`), where aggressive surplus-harvesting strategies (`G1`, `G6`, `Locusts`, `Barons`) convert extra carrots into `OvereatingReward` faster.

---

## 5. Power Accumulation & Political Influence Verification

### Suite A: Power Metrics (Averaged Across All 6 Scenarios)
| Team | Survival % | Office Ratio (×1/6) | Trade Days | Justice Days | Avg Tokens | Props Passed (Rate) | Sanctions | Relief Gifted | Pol. Mind |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Group 2** | 51.5% | 0.82× | 172 | 249 | 3.62 | **166.9 (84%)** | 0.0 | 978 | 100.4 |
| **Envoys** | 62.2% | 0.99× | 351 | 193 | 5.83 | 81.2 (97%) | 10.0 | 3079 | 87.3 |
| **Barons** | 61.6% | 0.89× | 263 | 196 | 6.02 | 138.9 (97%) | 14.5 | 108 | 101.5 |
| **Locusts** | 63.2% | 0.51× | 173 | 107 | 5.98 | 0.0 (0%) | 6.6 | 85 | 77.0 |
| **Tinkerers** | 62.4% | 0.45× | 92 | 149 | 5.99 | 52.0 (96%) | 14.6 | 1339 | 66.5 |
| **Stockpilers** | 66.1% | 0.49× | 128 | 128 | 6.33 | 0.0 (0%) | 0.0 | 0 | 0.0 |

### Suite B: Power Metrics (Averaged Across All 6 Scenarios)
| Team | Survival % | Office Ratio (×1/6) | Trade Days | Justice Days | Avg Tokens | Props Passed (Rate) | Sanctions | Relief Gifted | Pol. Mind |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Group 2** | 56.7% | 0.17× | 34 | 72 | 1.66 | 69.2 (**71%**) | 2.1 | 1065 | 233.0 |
| **G1: Self Org Friends** | 67.3% | **2.08×** | **619** | **597** | 1.68 | 347.2 (48%) | **199.2** | 716 | 280.7 |
| **G3: 8 Agents** | 67.7% | 0.21× | 56 | 60 | 2.32 | 180.4 (32%) | 17.3 | 1705 | 313.9 |
| **G4: The Organisation** | 65.3% | 0.42× | 127 | 115 | **5.12** | 99.7 (39%) | 38.4 | **3791** | 269.8 |
| **G5: Team F.R.E.D** | **73.5%** | 0.50× | 111 | 191 | 2.69 | **433.0** (43%) | 119.0 | 1466 | 434.9 |
| **G6: TBD** | 70.7% | 1.06× | 410 | 171 | 1.92 | 280.1 (57%) | 0.0 | 1964 | 370.7 |

![Power Accumulation Dashboard](figures/06_governance_and_power_accumulation.png)

![Power vs Score Trade-off](figures/07_power_vs_score_tradeoff.png)

---

## 6. Deep Dive: The "King-Maker" Failure Mode Against Strategic Peer Agents

Comparing the two panels of [`07_power_vs_score_tradeoff.png`](figures/07_power_vs_score_tradeoff.png) reveals a sharp structural shift:
- Against **default presets (Suite A)**, there is a classic free-rider trade-off: passive teams (`Stockpilers`, `Locusts`) score highest by spending zero Mind on governance, while `Group 2` holds near-population-share offices (`0.82×` overall; `1.12×` in `Default`, `1.03×` in `Frequent Disasters` and `Mind Scarcity`) and passes the most motions (`166.9` at `84%`).
- Against **strategic peer agents (Suite B)**, the trade-off **reverses into a positive correlation**. `G1: Self Org Friends` (`2.08×` office ratio, `164.1` score) and `G6: TBD` (`1.06×`, `147.9`) sit in the top-right, demonstrating that capturing `Trade` and `Justice` *amplifies* both survival (`67–71%`) and satisfaction when facing active political opponents.

Meanwhile, **Group 2 collapses from `0.82×` to `0.17×` office capture** (`34` Trade days, `72` Justice days) despite spending **`233.0` Political Mind per agent**. Three interacting mechanisms in `agent_main.go` cause Group 2 to fall into a **"king-maker" role**:

1. **Conflating ideological alignment with true alliance (`isLikeMindedProposal` → `AllySupport++`):**
   - `updateSocialAndEnv` increments `AllySupport` for any agent who authors or co-sponsors `found`, `harvestOrder: ranked`, `quota: limited`, or `tokenAllocation: participation`.
   - Because strategic peers like `G1` and `G6` also favour founding governments and ranked/quota rules, Group 2 classifies rival team members as "allies" even when they never support Group 2's own candidates.
2. **Unilateral deference in nominations and voting (`openAllyNominee` & `decideVoting`):**
   - Guided by the PDF's *"willing to support competent existing leadership"* principle, `openAllyNominee` defers self-nomination whenever an open `elect` proposal exists for a trustworthy "ally" (`trust >= 0.45`), and `decideVoting` pours Group 2's voting tokens (`100%` apportioned via largest-remainder) and Mind into electing that nominee.
   - Because `G1` and `G6` do **not** defer in return, Group 2 subsidises their campaigns—paying Mind and tokens to install `G1` (`619` Trade days, `597` Justice days) and `G6` (`410` Trade days) into office while holding almost none itself.
3. **Proposal-throttling asymmetry:**
   - `isDesignatedProposer` throttles Group 2 to one proposer per day and `decideProposals` submits only one motion per turn (`~97` total proposals/run, `69.2` passed at `71%`). Aggressive groups submit `5×–10×` more motions (`G1`: `347.2` passed, `G5`: `433.0` passed, `G6`: `280.1` passed), capturing open `Trade` and `Justice` ballots first so Group 2's deference logic immediately locks behind them.

---

## 7. Future Improvements: Guarding Against Non-Reciprocal Exploitation

All of the following improvements stay strictly within the PDF's **Conditional Cooperation & Reciprocity (L8)** and **Instrumental Authority (L6, L10)** pillars:

1. **Separate *Ideological Alignment* from *Reciprocal Support* in `AgentProfile`:**
   - Track two distinct counters per known agent:
     - `PolicyAlignment`: agrees on general rules (`found`, `ranked`, `quota`, `participation`).
     - `ReciprocalSupport`: voted `Yes` on ballots **authored/targeted at us or our confirmed allies** (especially `elect` ballots), vs. `AsymmetricDefection` (we voted `Yes` to elect them, yet they voted `No` or abstained on our nominations).
2. **Gate `openAllyNominee` deference on verified reciprocity:**
   - Only defer a `Trade` or `Justice` nomination to another resident if they have **positive reciprocal support** (`ReciprocalSupport > AsymmetricDefection`) or clearly superior competence/existing vote lead—never simply because they proposed a standard `found`/`ranked` rule.
3. **Reciprocity-aware voting & sanctioning:**
   - In `evaluateProposalInput`, discount `allyInfl` for agents who have repeatedly received our election support without reciprocating, preventing Group 2 from spending `233` Mind/agent king-making for rival coalitions.
   - Preserve a small `VotingTokens` / Mind reserve for contested elections where a Group 2 or reciprocal-ally nominee is on the ballot.
4. **Prevent nomination lockout on vacant offices:**
   - Allow `decideProposals` to submit an `elect` proposal for a vacant `Trade`/`Justice` office **without** being blocked by non-urgent policy proposals on the same turn, and avoid deferring `isDesignatedProposer` to unverified "ideological" allies.
5. **Add Gini Inequality Tracking to Future Benchmarks:**
   - Extend `bench_template.go` to compute `world_gini` and `team_gini` from `w.Months[m].Scores` so future runs directly quantify distributive fairness (Rescher's Legitimate Claims) alongside score and power capture.
