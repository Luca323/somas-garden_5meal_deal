import csv
import math
import os
import sys
from collections import defaultdict

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt


SCENARIO_ORDER = [
    "default",
    "food_scarcity",
    "frequent_disasters",
    "abundance",
    "expensive_governance",
    "mind_scarcity",
]

SCENARIO_LABELS = {
    "default": "Default",
    "food_scarcity": "Food\nScarcity",
    "frequent_disasters": "Frequent\nDisasters",
    "abundance": "Abundance",
    "expensive_governance": "Expensive\nGovernance",
    "mind_scarcity": "Mind\nScarcity",
}

PALETTE = {
    "Group 2": "#1f77b4",
    "Envoys": "#2ca02c",
    "Barons": "#d62728",
    "Locusts": "#ff7f0e",
    "Tinkerers": "#9467bd",
    "Stockpilers": "#8c564b",
    "G1: Self Org Friends": "#2ca02c",
    "G3: 8 Agents": "#ff7f0e",
    "G4: The Organisation": "#d62728",
    "G5: Team F.R.E.D": "#9467bd",
    "G6: TBD": "#8c564b",
}


def mean_sd(vals):
    if not vals:
        return 0.0, 0.0
    m = sum(vals) / len(vals)
    if len(vals) == 1:
        return m, 0.0
    var = sum((x - m) ** 2 for x in vals) / (len(vals) - 1)
    return m, math.sqrt(var)


def load_raw(path):
    rows = []
    with open(path, newline="", encoding="utf-8") as f:
        for r in csv.DictReader(f):
            rows.append({
                "suite": r["suite"],
                "experiment_type": r["experiment_type"],
                "scenario": r["scenario"],
                "growth_pct": int(r["growth_pct"]),
                "blight_chance": float(r["blight_chance"]),
                "seed": int(r["seed"]),
                "team": r["team"],
                "total_mean_score": float(r["total_mean_score"]),
                "avg_monthly_score": float(r["avg_monthly_score"]),
                "total_exclusions": int(r["total_exclusions"]),
                "survival_rate": float(r["survival_rate"]),
                "rank": int(r["rank"]),
                "win": int(r["win"]),
                "gov_plot_days": int(r["gov_plot_days"]),
                "trade_days": int(r["trade_days"]),
                "justice_days": int(r["justice_days"]),
                "office_share_ratio": float(r["office_share_ratio"]),
                "avg_voting_tokens": float(r["avg_voting_tokens"]),
                "token_share": float(r["token_share"]),
                "proposals_authored": int(r["proposals_authored"]),
                "proposals_passed": int(r["proposals_passed"]),
                "proposal_pass_rate": float(r["proposal_pass_rate"]),
                "ranked_days": int(r["ranked_days"]),
                "quota_days": int(r["quota_days"]),
                "participation_days": int(r["participation_days"]),
                "sanctions_issued": int(r["sanctions_issued"]),
                "relief_carrots_gifted": int(r["relief_carrots_gifted"]),
                "political_mind_spent": float(r["political_mind_spent"]),
                "avg_world_gini": float(r.get("avg_world_gini", 0.0)),
                "avg_team_gini": float(r.get("avg_team_gini", 0.0)),
                "panics": int(r["panics"]),
            })
    return rows


def load_monthly(path):
    rows = []
    with open(path, newline="", encoding="utf-8") as f:
        for r in csv.DictReader(f):
            rows.append({
                "suite": r["suite"],
                "scenario": r["scenario"],
                "seed": int(r["seed"]),
                "month": int(r["month"]),
                "team": r["team"],
                "mean_score": float(r["mean_score"]),
                "exclusions": int(r["exclusions"]),
                "world_gini": float(r.get("world_gini", 0.0)),
                "team_gini": float(r.get("team_gini", 0.0)),
            })
    return rows


def ordered_teams(rows, suite):
    seen = []
    for r in rows:
        if r["suite"] == suite and r["team"] not in seen:
            seen.append(r["team"])
    if "Group 2" in seen:
        seen.remove("Group 2")
        seen.insert(0, "Group 2")
    return seen


def plot_scenario_bars(rows, suite, title, out_path):
    sc_rows = [r for r in rows if r["suite"] == suite and r["experiment_type"] == "scenario"]
    scenarios = [s for s in SCENARIO_ORDER if any(r["scenario"] == s for r in sc_rows)]
    teams = ordered_teams(sc_rows, suite)
    if not scenarios or not teams:
        return

    fig, ax = plt.subplots(figsize=(12, 5.5), dpi=150)
    n_teams = len(teams)
    width = 0.80 / n_teams
    x_base = list(range(len(scenarios)))

    for ti, team in enumerate(teams):
        means, sds = [], []
        for sc in scenarios:
            vals = [r["avg_monthly_score"] for r in sc_rows if r["scenario"] == sc and r["team"] == team]
            m, s = mean_sd(vals)
            means.append(m)
            sds.append(s)
        xs = [x + (ti - (n_teams - 1) / 2.0) * width for x in x_base]
        edge = "#000000" if team == "Group 2" else "none"
        lw = 1.4 if team == "Group 2" else 0.0
        ax.bar(
            xs, means, width=width * 0.94, yerr=sds, capsize=2.5,
            label=team, color=PALETTE.get(team, "#7f7f7f"),
            edgecolor=edge, linewidth=lw, alpha=0.92,
        )

    ax.set_xticks(x_base)
    ax.set_xticklabels([SCENARIO_LABELS.get(s, s) for s in scenarios], fontsize=10)
    ax.set_ylabel("Average Monthly Score (mean ± SD)")
    ax.set_title(title, fontsize=13, fontweight="bold")
    ax.grid(axis="y", linestyle="--", alpha=0.35)
    ax.legend(ncol=3, frameon=True, fontsize=9, loc="upper right")
    fig.tight_layout()
    fig.savefig(out_path)
    plt.close(fig)


def plot_survival_comparison(rows, out_path):
    fig, axes = plt.subplots(1, 2, figsize=(14, 5.2), dpi=150, sharey=True)
    for ax, (suite, subtitle) in zip(axes, [("presets", "Suite A: Group 2 vs Default Presets"), ("groups", "Suite B: All 6 Coursework Groups")]):
        sc_rows = [r for r in rows if r["suite"] == suite and r["experiment_type"] == "scenario"]
        scenarios = [s for s in SCENARIO_ORDER if any(r["scenario"] == s for r in sc_rows)]
        teams = ordered_teams(sc_rows, suite)
        if not scenarios or not teams:
            continue
        width = 0.80 / len(teams)
        x_base = list(range(len(scenarios)))
        for ti, team in enumerate(teams):
            means = []
            for sc in scenarios:
                vals = [r["survival_rate"] * 100.0 for r in sc_rows if r["scenario"] == sc and r["team"] == team]
                m, _ = mean_sd(vals)
                means.append(m)
            xs = [x + (ti - (len(teams) - 1) / 2.0) * width for x in x_base]
            ax.bar(
                xs, means, width=width * 0.92, label=team,
                color=PALETTE.get(team, "#7f7f7f"),
                edgecolor="#000000" if team == "Group 2" else "none",
                linewidth=1.2 if team == "Group 2" else 0.0,
            )
        ax.set_xticks(x_base)
        ax.set_xticklabels([SCENARIO_LABELS.get(s, s) for s in scenarios], fontsize=9)
        ax.set_title(subtitle, fontsize=11, fontweight="bold")
        ax.grid(axis="y", linestyle="--", alpha=0.35)
        ax.set_ylim(0, 105)
        ax.legend(ncol=2, fontsize=8, loc="lower left")
    axes[0].set_ylabel("Active Agent-Day Survival Rate (%)")
    fig.suptitle("Survival Rate Across Stress Scenarios", fontsize=13, fontweight="bold")
    fig.tight_layout()
    fig.savefig(out_path)
    plt.close(fig)


def plot_grid_heatmaps(rows, out_path):
    grid_rows = [r for r in rows if r["experiment_type"] == "grid"]
    if not grid_rows:
        return
    growths = sorted({r["growth_pct"] for r in grid_rows})
    blights = sorted({r["blight_chance"] for r in grid_rows})

    fig, axes = plt.subplots(2, 3, figsize=(15, 8.5), dpi=150)
    suites = [("presets", "Suite A (vs Presets)"), ("groups", "Suite B (vs Groups)")]

    for row_i, (suite, s_label) in enumerate(suites):
        s_rows = [r for r in grid_rows if r["suite"] == suite]
        mat_score = [[0.0 for _ in blights] for _ in growths]
        mat_rank = [[0.0 for _ in blights] for _ in growths]
        mat_delta = [[0.0 for _ in blights] for _ in growths]

        for gi, g in enumerate(growths):
            for bi, b in enumerate(blights):
                cell = [r for r in s_rows if r["growth_pct"] == g and abs(r["blight_chance"] - b) < 1e-6]
                g2_cell = [r for r in cell if r["team"] == "Group 2"]
                other_cell = [r for r in cell if r["team"] != "Group 2"]
                g2_score, _ = mean_sd([r["avg_monthly_score"] for r in g2_cell])
                g2_rank, _ = mean_sd([r["rank"] for r in g2_cell])
                oth_score, _ = mean_sd([r["avg_monthly_score"] for r in other_cell])
                mat_score[gi][bi] = g2_score
                mat_rank[gi][bi] = g2_rank
                mat_delta[gi][bi] = g2_score - oth_score

        specs = [
            (mat_score, f"{s_label}\nGroup 2 Avg Monthly Score", "viridis", "{:.1f}"),
            (mat_rank, f"{s_label}\nGroup 2 Avg Rank (1=Best)", "RdYlGn_r", "{:.2f}"),
            (mat_delta, f"{s_label}\nScore Delta vs Field Avg", "RdBu", "{:+.1f}"),
        ]
        for col_i, (mat, title, cmap, fmt) in enumerate(specs):
            ax = axes[row_i][col_i]
            im = ax.imshow(mat, cmap=cmap, aspect="auto")
            ax.set_xticks(range(len(blights)))
            ax.set_xticklabels([f"{int(round(b*100))}%" for b in blights])
            ax.set_yticks(range(len(growths)))
            ax.set_yticklabels([f"{g}%" for g in growths])
            ax.set_xlabel("Daily Blight Chance")
            ax.set_ylabel("Daily Growth %")
            ax.set_title(title, fontsize=10, fontweight="bold")
            for gi in range(len(growths)):
                for bi in range(len(blights)):
                    ax.text(bi, gi, fmt.format(mat[gi][bi]), ha="center", va="center",
                            color="black", fontsize=9, fontweight="bold",
                            bbox=dict(boxstyle="round,pad=0.18", facecolor="white", alpha=0.65, edgecolor="none"))
            fig.colorbar(im, ax=ax, fraction=0.046, pad=0.04)

    fig.suptitle("2D Grid Search: DailyGrowthPercent × BlightChance", fontsize=14, fontweight="bold")
    fig.tight_layout()
    fig.savefig(out_path)
    plt.close(fig)


def plot_monthly_curves(monthly_rows, out_path):
    target_scenarios = ["default", "food_scarcity", "frequent_disasters"]
    present = [s for s in target_scenarios if any(r["scenario"] == s for r in monthly_rows)]
    if not present:
        return

    fig, axes = plt.subplots(2, len(present), figsize=(5 * len(present), 7.8), dpi=150, squeeze=False)
    for row_i, (suite, s_label) in enumerate([("presets", "Suite A (Presets)"), ("groups", "Suite B (Groups)")]):
        for col_i, sc in enumerate(present):
            ax = axes[row_i][col_i]
            sub = [r for r in monthly_rows if r["suite"] == suite and r["scenario"] == sc]
            teams = ordered_teams(sub, suite)
            months = sorted({r["month"] for r in sub})
            for team in teams:
                ys = []
                for m in months:
                    vals = [r["mean_score"] for r in sub if r["team"] == team and r["month"] == m]
                    avg, _ = mean_sd(vals)
                    ys.append(avg)
                lw = 2.6 if team == "Group 2" else 1.3
                alpha = 1.0 if team == "Group 2" else 0.72
                ax.plot(months, ys, marker="o", markersize=3.5, linewidth=lw, alpha=alpha,
                        label=team, color=PALETTE.get(team, "#7f7f7f"))
            ax.set_title(f"{s_label} — {SCENARIO_LABELS.get(sc, sc).replace(chr(10), ' ')}", fontsize=10, fontweight="bold")
            ax.set_xlabel("Month")
            if col_i == 0:
                ax.set_ylabel("Mean Score")
            ax.grid(True, linestyle="--", alpha=0.35)
            if col_i == len(present) - 1:
                ax.legend(fontsize=7.5, loc="best")
    fig.suptitle("Monthly Adaptation Trajectories (Month 1 → Month 12)", fontsize=13, fontweight="bold")
    fig.tight_layout()
    fig.savefig(out_path)
    plt.close(fig)


def plot_power_accumulation(rows, out_path):
    sc_rows = [r for r in rows if r["experiment_type"] == "scenario"]
    fig, axes = plt.subplots(2, 2, figsize=(14, 9.5), dpi=150)

    # 1. Office Capture Ratio across scenarios (Suite A & Suite B for Group 2 + field averages)
    ax = axes[0][0]
    for suite, label, color, marker in [("presets", "Group 2 (vs Presets)", "#1f77b4", "o"), ("groups", "Group 2 (vs Groups)", "#d62728", "s")]:
        scenarios = [s for s in SCENARIO_ORDER if any(r["suite"] == suite and r["scenario"] == s for r in sc_rows)]
        ys, sds = [], []
        for sc in scenarios:
            vals = [r["office_share_ratio"] for r in sc_rows if r["suite"] == suite and r["scenario"] == sc and r["team"] == "Group 2"]
            m, s = mean_sd(vals)
            ys.append(m)
            sds.append(s)
        ax.errorbar(range(len(scenarios)), ys, yerr=sds, marker=marker, linewidth=2.2, capsize=3, label=label, color=color)
        ax.set_xticks(range(len(scenarios)))
        ax.set_xticklabels([SCENARIO_LABELS.get(s, s) for s in scenarios], fontsize=8.5)
    ax.axhline(1.0, color="#333333", linestyle="--", linewidth=1.2, label="1.0× Population Share (16.7%)")
    ax.set_ylabel("Office Capture Ratio (× Population Share)")
    ax.set_title("Group 2 Office Capture Ratio (Trade + Justice)", fontweight="bold")
    ax.grid(True, linestyle="--", alpha=0.35)
    ax.legend(fontsize=8.5)

    # 2. Average Voting Tokens per Team (Suite B - All Groups)
    ax = axes[0][1]
    g_rows = [r for r in sc_rows if r["suite"] == "groups"]
    teams = ordered_teams(g_rows, "groups")
    tok_means, tok_sds = [], []
    for t in teams:
        vals = [r["avg_voting_tokens"] for r in g_rows if r["team"] == t]
        m, s = mean_sd(vals)
        tok_means.append(m)
        tok_sds.append(s)
    ax.bar(range(len(teams)), tok_means, yerr=tok_sds, capsize=3,
           color=[PALETTE.get(t, "#7f7f7f") for t in teams],
           edgecolor=["#000000" if t == "Group 2" else "none" for t in teams], linewidth=1.3)
    ax.set_xticks(range(len(teams)))
    ax.set_xticklabels(teams, rotation=18, ha="right", fontsize=8.5)
    ax.set_ylabel("Avg Daily Voting Tokens")
    ax.set_title("Voting Power Accumulation (Suite B, All Scenarios)", fontweight="bold")
    ax.grid(axis="y", linestyle="--", alpha=0.35)

    # 3. Agenda Control: Proposals Authored vs Passed (Suite B)
    ax = axes[1][0]
    auth_means, pass_means = [], []
    for t in teams:
        a_m, _ = mean_sd([r["proposals_authored"] for r in g_rows if r["team"] == t])
        p_m, _ = mean_sd([r["proposals_passed"] for r in g_rows if r["team"] == t])
        auth_means.append(a_m)
        pass_means.append(p_m)
    xs = list(range(len(teams)))
    ax.bar([x - 0.18 for x in xs], auth_means, width=0.35, label="Authored / Co-sponsored", color="#aec7e8")
    ax.bar([x + 0.18 for x in xs], pass_means, width=0.35, label="Passed", color="#1f77b4")
    ax.set_xticks(xs)
    ax.set_xticklabels(teams, rotation=18, ha="right", fontsize=8.5)
    ax.set_ylabel("Mean Motions per 12-Month Run")
    ax.set_title("Agenda Control: Proposals Authored vs Passed (Suite B)", fontweight="bold")
    ax.grid(axis="y", linestyle="--", alpha=0.35)
    ax.legend(fontsize=8.5)

    # 4. Instrumental Exercise: Sanctions Issued & Relief Carrots Gifted (Suite B)
    ax = axes[1][1]
    sanc_means, rel_means = [], []
    for t in teams:
        sm, _ = mean_sd([r["sanctions_issued"] for r in g_rows if r["team"] == t])
        rm, _ = mean_sd([r["relief_carrots_gifted"] for r in g_rows if r["team"] == t])
        sanc_means.append(sm)
        rel_means.append(rm)
    ax2 = ax.twinx()
    b1 = ax.bar([x - 0.18 for x in xs], sanc_means, width=0.35, label="Sanctions Issued (Justice)", color="#d62728", alpha=0.85)
    b2 = ax2.bar([x + 0.18 for x in xs], rel_means, width=0.35, label="Relief Carrots Gifted (Trade)", color="#2ca02c", alpha=0.85)
    ax.set_xticks(xs)
    ax.set_xticklabels(teams, rotation=18, ha="right", fontsize=8.5)
    ax.set_ylabel("Sanctions Issued", color="#d62728")
    ax2.set_ylabel("Relief Carrots Gifted", color="#2ca02c")
    ax.set_title("Instrumental Exercise of Authority (Suite B)", fontweight="bold")
    ax.grid(axis="y", linestyle="--", alpha=0.35)
    lines = [b1, b2]
    ax.legend(lines, [l.get_label() for l in lines], fontsize=8.5, loc="upper right")

    fig.suptitle("Power Accumulation & Political Influence Verification", fontsize=14, fontweight="bold")
    fig.tight_layout()
    fig.savefig(out_path)
    plt.close(fig)


def plot_power_vs_score(rows, out_path):
    sc_rows = [r for r in rows if r["experiment_type"] == "scenario"]
    fig, axes = plt.subplots(1, 2, figsize=(13, 5.2), dpi=150)

    for ax, (suite, subtitle) in zip(axes, [("presets", "Suite A: vs Default Presets"), ("groups", "Suite B: All 6 Coursework Groups")]):
        sub = [r for r in sc_rows if r["suite"] == suite]
        teams = ordered_teams(sub, suite)
        for team in teams:
            t_rows = [r for r in sub if r["team"] == team]
            x_m, _ = mean_sd([r["office_share_ratio"] for r in t_rows])
            y_m, _ = mean_sd([r["avg_monthly_score"] for r in t_rows])
            size = 180 if team == "Group 2" else 95
            marker = "*" if team == "Group 2" else "o"
            ax.scatter([x_m], [y_m], s=size, marker=marker, color=PALETTE.get(team, "#7f7f7f"),
                       edgecolor="#000000" if team == "Group 2" else "none", linewidth=1.2, label=team, zorder=4)
            ax.annotate(team, (x_m, y_m), xytext=(6, 4), textcoords="offset points", fontsize=8.5)
        ax.axvline(1.0, color="#666666", linestyle="--", linewidth=1.0)
        ax.set_xlabel("Mean Office Capture Ratio (× Population Share)")
        ax.set_ylabel("Mean Monthly Score (All 6 Scenarios)")
        ax.set_title(subtitle, fontweight="bold")
        ax.grid(True, linestyle="--", alpha=0.35)

    fig.suptitle("Power Accumulation vs. Satisfaction Score Trade-off", fontsize=13, fontweight="bold")
    fig.tight_layout()
    fig.savefig(out_path)
    plt.close(fig)


def plot_gini_inequality(rows, out_path):
    sc_rows = [r for r in rows if r["experiment_type"] == "scenario"]
    fig, axes = plt.subplots(1, 2, figsize=(14, 5.4), dpi=150)

    # Left: Within-Team Gini across all 6 scenarios (Suite B - All Groups)
    ax = axes[0]
    g_rows = [r for r in sc_rows if r["suite"] == "groups"]
    scenarios = [s for s in SCENARIO_ORDER if any(r["scenario"] == s for r in g_rows)]
    teams = ordered_teams(g_rows, "groups")
    if scenarios and teams:
        width = 0.80 / len(teams)
        x_base = list(range(len(scenarios)))
        for ti, team in enumerate(teams):
            means, sds = [], []
            for sc in scenarios:
                m, sd = mean_sd([r["avg_team_gini"] for r in g_rows if r["scenario"] == sc and r["team"] == team])
                means.append(m)
                sds.append(sd)
            xs = [x + (ti - (len(teams) - 1) / 2.0) * width for x in x_base]
            ax.bar(
                xs, means, width=width * 0.92, yerr=sds, capsize=2,
                label=team, color=PALETTE.get(team, "#7f7f7f"),
                edgecolor="#000000" if team == "Group 2" else "none",
                linewidth=1.2 if team == "Group 2" else 0.0,
            )
        ax.set_xticks(x_base)
        ax.set_xticklabels([SCENARIO_LABELS.get(s, s) for s in scenarios], fontsize=9)
    ax.set_ylabel("Within-Team Gini Coefficient (0 = Equal, 1 = Max)")
    ax.set_title("Within-Team Score Inequality (Suite B: All 6 Groups)", fontsize=11, fontweight="bold")
    ax.grid(axis="y", linestyle="--", alpha=0.35)
    ax.legend(ncol=2, fontsize=8, loc="upper right")

    # Right: World-Wide Gini across scenarios (Suite A vs Suite B)
    ax = axes[1]
    for suite, label, color, marker in [("presets", "Suite A (Presets World)", "#1f77b4", "o"), ("groups", "Suite B (All-Groups World)", "#d62728", "s")]:
        s_rows = [r for r in sc_rows if r["suite"] == suite and r["team"] == "Group 2"]
        sc_list = [s for s in SCENARIO_ORDER if any(r["scenario"] == s for r in s_rows)]
        ys, sds = [], []
        for sc in sc_list:
            m, sd = mean_sd([r["avg_world_gini"] for r in s_rows if r["scenario"] == sc])
            ys.append(m)
            sds.append(sd)
        ax.errorbar(range(len(sc_list)), ys, yerr=sds, marker=marker, linewidth=2.2, capsize=3, label=label, color=color)
        ax.set_xticks(range(len(sc_list)))
        ax.set_xticklabels([SCENARIO_LABELS.get(s, s) for s in sc_list], fontsize=9)
    ax.set_ylabel("World-Wide Gini Coefficient")
    ax.set_title("Societal Score Inequality (World Gini Across Scenarios)", fontsize=11, fontweight="bold")
    ax.grid(True, linestyle="--", alpha=0.35)
    ax.legend(fontsize=9)

    fig.suptitle("Distributive Fairness: Gini Inequality Analysis", fontsize=13, fontweight="bold")
    fig.tight_layout()
    fig.savefig(out_path)
    plt.close(fig)


def write_markdown_tables(rows, out_path):
    sc_rows = [r for r in rows if r["experiment_type"] == "scenario"]
    lines = ["# Benchmark Summary Tables\n"]
    for suite, title in [("presets", "Suite A: Group 2 vs Default Presets"), ("groups", "Suite B: All 6 Coursework Groups")]:
        lines.append(f"\n## {title}\n")
        sub = [r for r in sc_rows if r["suite"] == suite]
        teams = ordered_teams(sub, suite)
        scenarios = [s for s in SCENARIO_ORDER if any(r["scenario"] == s for r in sub)]

        lines.append("### Average Monthly Score (mean ± SD)\n")
        header = "| Team | " + " | ".join(SCENARIO_LABELS.get(s, s).replace("\n", " ") for s in scenarios) + " | Overall Mean | Avg Rank |"
        sep = "| --- | " + " | ".join("---" for _ in scenarios) + " | --- | --- |"
        lines.append(header)
        lines.append(sep)
        for t in teams:
            cells = []
            for sc in scenarios:
                m, sd = mean_sd([r["avg_monthly_score"] for r in sub if r["team"] == t and r["scenario"] == sc])
                cells.append(f"{m:.1f} ± {sd:.1f}")
            om, _ = mean_sd([r["avg_monthly_score"] for r in sub if r["team"] == t])
            rk, _ = mean_sd([r["rank"] for r in sub if r["team"] == t])
            lines.append(f"| **{t}** | " + " | ".join(cells) + f" | **{om:.1f}** | {rk:.2f} |")

        lines.append("\n### Power Accumulation, Fairness & Survival (Averaged Across All 6 Scenarios)\n")
        lines.append("| Team | Survival % | Team Gini | World Gini | Office Ratio (×1/6) | Trade Days | Justice Days | Avg Tokens | Props Passed (Rate) | Sanctions | Relief Gifted | Pol. Mind | Panics |")
        lines.append("| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |")
        for t in teams:
            tr = [r for r in sub if r["team"] == t]
            surv, _ = mean_sd([r["survival_rate"] * 100 for r in tr])
            tg, _ = mean_sd([r["avg_team_gini"] for r in tr])
            wg, _ = mean_sd([r["avg_world_gini"] for r in tr])
            off, _ = mean_sd([r["office_share_ratio"] for r in tr])
            td, _ = mean_sd([r["trade_days"] for r in tr])
            jd, _ = mean_sd([r["justice_days"] for r in tr])
            tok, _ = mean_sd([r["avg_voting_tokens"] for r in tr])
            pp, _ = mean_sd([r["proposals_passed"] for r in tr])
            pr, _ = mean_sd([r["proposal_pass_rate"] * 100 for r in tr])
            sanc, _ = mean_sd([r["sanctions_issued"] for r in tr])
            rel, _ = mean_sd([r["relief_carrots_gifted"] for r in tr])
            pm, _ = mean_sd([r["political_mind_spent"] for r in tr])
            pan = sum(r["panics"] for r in tr)
            lines.append(
                f"| **{t}** | {surv:.1f}% | {tg:.3f} | {wg:.3f} | {off:.2f}× | {td:.0f} | {jd:.0f} | {tok:.2f} | {pp:.1f} ({pr:.0f}%) | {sanc:.1f} | {rel:.0f} | {pm:.1f} | {pan} |"
            )

    with open(out_path, "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n")


def main():
    if len(sys.argv) < 3:
        print("Usage: plot_results.py <results_dir> <figures_dir>")
        sys.exit(1)
    res_dir, fig_dir = sys.argv[1], sys.argv[2]
    os.makedirs(fig_dir, exist_ok=True)

    raw_rows = load_raw(os.path.join(res_dir, "raw_runs.csv"))
    monthly_rows = load_monthly(os.path.join(res_dir, "monthly_scores.csv"))

    plot_scenario_bars(raw_rows, "presets", "Suite A: Group 2 vs Default Presets Across Stress Scenarios",
                       os.path.join(fig_dir, "01_scenarios_presets_scores.png"))
    plot_scenario_bars(raw_rows, "groups", "Suite B: All 6 Coursework Groups Across Stress Scenarios",
                       os.path.join(fig_dir, "02_scenarios_groups_scores.png"))
    plot_survival_comparison(raw_rows, os.path.join(fig_dir, "03_exclusions_and_survival.png"))
    plot_grid_heatmaps(raw_rows, os.path.join(fig_dir, "04_grid_heatmap_score_and_rank.png"))
    plot_monthly_curves(monthly_rows, os.path.join(fig_dir, "05_monthly_adaptation_curves.png"))
    plot_power_accumulation(raw_rows, os.path.join(fig_dir, "06_governance_and_power_accumulation.png"))
    plot_power_vs_score(raw_rows, os.path.join(fig_dir, "07_power_vs_score_tradeoff.png"))
    plot_gini_inequality(raw_rows, os.path.join(fig_dir, "08_gini_inequality.png"))
    write_markdown_tables(raw_rows, os.path.join(res_dir, "tables.md"))
    print(f"Generated 8 figures in {fig_dir} and summary tables in {os.path.join(res_dir, 'tables.md')}")


if __name__ == "__main__":
    main()
