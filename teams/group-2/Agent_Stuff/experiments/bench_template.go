package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"sync"
	"time"

	"selforg-garden/pkg/society"
	g1 "somasgrid/g1"
	g2 "somasgrid/g2"
	g3 "somasgrid/g3"
	g4 "somasgrid/g4"
	g5 "somasgrid/g5"
	g6 "somasgrid/g6"
)

type scenarioSpec struct {
	ExpType      string
	Name         string
	GrowthPct    int
	BlightChance float64
	Configure    func(*society.Settings)
}

type teamSpec struct {
	Name    string
	Policy  string
	Decider society.Decider
}

type runRow struct {
	Suite             string  `json:"suite"`
	ExpType           string  `json:"experimentType"`
	Scenario          string  `json:"scenario"`
	GrowthPct         int     `json:"growthPct"`
	BlightChance      float64 `json:"blightChance"`
	Seed              int64   `json:"seed"`
	Team              string  `json:"team"`
	TotalMeanScore    float64 `json:"totalMeanScore"`
	AvgMonthlyScore   float64 `json:"avgMonthlyScore"`
	TotalExclusions   int     `json:"totalExclusions"`
	SurvivalRate      float64 `json:"survivalRate"`
	Rank              int     `json:"rank"`
	Win               int     `json:"win"`
	GovPlotDays       int     `json:"govPlotDays"`
	TradeDays         int     `json:"tradeDays"`
	JusticeDays       int     `json:"justiceDays"`
	OfficeShareRatio  float64 `json:"officeShareRatio"`
	AvgVotingTokens   float64 `json:"avgVotingTokens"`
	TokenShare        float64 `json:"tokenShare"`
	ProposalsAuthored int     `json:"proposalsAuthored"`
	ProposalsPassed   int     `json:"proposalsPassed"`
	ProposalPassRate  float64 `json:"proposalPassRate"`
	RankedDays        int     `json:"rankedDays"`
	QuotaDays         int     `json:"quotaDays"`
	ParticipationDays int     `json:"participationDays"`
	SanctionsIssued   int     `json:"sanctionsIssued"`
	ReliefCarrots     int     `json:"reliefCarrotsGifted"`
	PoliticalMind     float64 `json:"politicalMindSpent"`
	AvgWorldGini      float64 `json:"avgWorldGini"`
	AvgTeamGini       float64 `json:"avgTeamGini"`
	Panics            int     `json:"panics"`
}

type monthlyRow struct {
	Suite      string  `json:"suite"`
	ExpType    string  `json:"experimentType"`
	Scenario   string  `json:"scenario"`
	Seed       int64   `json:"seed"`
	Month      int     `json:"month"`
	Team       string  `json:"team"`
	MeanScore  float64 `json:"meanScore"`
	Exclusions int     `json:"exclusions"`
	WorldGini  float64 `json:"worldGini"`
	TeamGini   float64 `json:"teamGini"`
}

type jobInput struct {
	Suite    string
	Spec     scenarioSpec
	Seed     int64
	Months   int
	Days     int
	Copies   int
	Roster   []teamSpec
}

type jobOutput struct {
	Rows    []runRow
	Monthly []monthlyRow
	Elapsed time.Duration
	Err     error
}

func safeDecider(fn func(society.Observation) society.Decision, panicCounter *int) society.Decider {
	return func(v society.Observation) (a society.Decision) {
		defer func() {
			if recover() != nil {
				*panicCounter++
				a = society.Decision{Error: "strategy panicked"}
			}
		}()
		return fn(v)
	}
}

func buildScenarios() []scenarioSpec {
	scenarios := []scenarioSpec{
		{
			ExpType: "scenario", Name: "default", GrowthPct: 40, BlightChance: 0.04,
			Configure: func(s *society.Settings) {},
		},
		{
			ExpType: "scenario", Name: "food_scarcity", GrowthPct: 20, BlightChance: 0.04,
			Configure: func(s *society.Settings) {
				s.DailyGrowthPercent = 20
				s.StartingStock = 0.5
				s.CapacityPerAgent = 7
				s.BumperChance = 0.01
			},
		},
		{
			ExpType: "scenario", Name: "frequent_disasters", GrowthPct: 40, BlightChance: 0.14,
			Configure: func(s *society.Settings) {
				s.BlightChance = 0.14
				s.BumperChance = 0.02
			},
		},
		{
			ExpType: "scenario", Name: "abundance", GrowthPct: 70, BlightChance: 0.01,
			Configure: func(s *society.Settings) {
				s.DailyGrowthPercent = 70
				s.StartingStock = 1.0
				s.CapacityPerAgent = 14
				s.BumperChance = 0.12
				s.BlightChance = 0.01
			},
		},
		{
			ExpType: "scenario", Name: "expensive_governance", GrowthPct: 40, BlightChance: 0.04,
			Configure: func(s *society.Settings) {
				s.GovernmentCost = 18
				s.ProposalCost = 2
				s.VoteCost = 1.5
			},
		},
		{
			ExpType: "scenario", Name: "mind_scarcity", GrowthPct: 40, BlightChance: 0.04,
			Configure: func(s *society.Settings) {
				s.WeatherRates = []float64{6, 4, 2}
				s.StartingMind = 3
				s.MindCapacity = 8
			},
		},
	}

	growths := []int{20, 40, 60}
	blights := []float64{0.00, 0.04, 0.10, 0.16}
	for _, g := range growths {
		for _, b := range blights {
			gg, bb := g, b
			name := fmt.Sprintf("grid_g%d_b%02d", gg, int(math.Round(bb*100)))
			scenarios = append(scenarios, scenarioSpec{
				ExpType: "grid", Name: name, GrowthPct: gg, BlightChance: bb,
				Configure: func(s *society.Settings) {
					s.DailyGrowthPercent = gg
					s.BlightChance = bb
				},
			})
		}
	}
	return scenarios
}

func runJob(in jobInput) jobOutput {
	start := time.Now()
	s := society.DefaultSettings()
	s.Months = in.Months
	s.Days = in.Days
	s.Copies = in.Copies
	in.Spec.Configure(&s)

	nTeams := len(in.Roster)
	teams := make([]society.Team, nTeams)
	for i, r := range in.Roster {
		teams[i] = society.Team{Name: r.Name, Policy: r.Policy, Copies: in.Copies}
	}

	w, err := society.New(s, teams, in.Seed)
	if err != nil {
		return jobOutput{Err: fmt.Errorf("%s/%s/seed%d: %w", in.Suite, in.Spec.Name, in.Seed, err)}
	}

	panics := make([]int, nTeams)
	agentTeam := make([]int, len(w.Agents))
	for _, a := range w.Agents {
		agentTeam[a.ID] = a.Team
		if fn := in.Roster[a.Team].Decider; fn != nil {
			tIdx := a.Team
			w.Deciders[a.ID] = safeDecider(fn, &panics[tIdx])
		}
	}

	tradeDays := make([]int, nTeams)
	justiceDays := make([]int, nTeams)
	rankedDays := make([]int, nTeams)
	quotaDays := make([]int, nTeams)
	partDays := make([]int, nTeams)
	tokenSum := make([]float64, nTeams)
	tokenSamples := make([]int, nTeams)
	propAuthored := make([]int, nTeams)
	propPassed := make([]int, nTeams)
	sanctions := make([]int, nTeams)
	reliefCarrots := make([]int, nTeams)
	polMindSum := make([]float64, nTeams)
	activeDaysSum := make([]int, nTeams)
	govPlotDays := 0
	lastEventIdx := 0
	countedProps := map[string]bool{}
	prevMonth := 1

	for !w.Done {
		if err := w.Step(); err != nil {
			return jobOutput{Err: fmt.Errorf("%s/%s/seed%d step: %w", in.Suite, in.Spec.Name, in.Seed, err)}
		}
		if w.Month != prevMonth {
			countedProps = map[string]bool{}
			prevMonth = w.Month
		}

		// Scan newly added events (reset index when meteor clears w.Events).
		if len(w.Events) < lastEventIdx {
			lastEventIdx = 0
		}
		for ; lastEventIdx < len(w.Events); lastEventIdx++ {
			ev := w.Events[lastEventIdx]
			switch ev.Kind {
			case "justice_order":
				if ev.Actor >= 0 && ev.Actor < len(agentTeam) {
					sanctions[agentTeam[ev.Actor]]++
				}
			case "received":
				if len(ev.Members) > 0 {
					from := ev.Members[0]
					if from >= 0 && from < len(agentTeam) {
						reliefCarrots[agentTeam[from]] += int(math.Round(ev.Amount))
					}
				}
			}
		}

		switch w.Phase {
		case "voting":
			for _, a := range w.Agents {
				if a.Alive {
					tokenSum[a.Team] += float64(a.VotingTokens)
					tokenSamples[a.Team]++
				}
			}
		case "close":
			for _, a := range w.Agents {
				if a.Alive {
					activeDaysSum[a.Team]++
				}
			}
			if w.Day == s.Days {
				for _, a := range w.Agents {
					polMindSum[a.Team] += a.PoliticalMind
				}
			}
			for _, p := range w.Proposals {
				if p.Status == "open" || countedProps[p.ID] {
					continue
				}
				countedProps[p.ID] = true
				seenTeam := make([]bool, nTeams)
				if len(p.Sponsors) > 0 {
					for _, sid := range p.Sponsors {
						if sid >= 0 && sid < len(agentTeam) {
							seenTeam[agentTeam[sid]] = true
						}
					}
				} else if p.Author >= 0 && p.Author < len(agentTeam) {
					seenTeam[agentTeam[p.Author]] = true
				}
				for t := 0; t < nTeams; t++ {
					if seenTeam[t] {
						propAuthored[t]++
						if p.Status == "passed" || p.Status == "scheduled" || p.Status == "enacted" || p.Status == "active" {
							propPassed[t]++
						}
					}
				}
			}
			for _, pl := range w.Plots {
				if pl.Government {
					govPlotDays++
				}
				if id, ok := pl.Roles["trade"]; ok && id >= 0 && id < len(agentTeam) {
					tradeDays[agentTeam[id]]++
				}
				if id, ok := pl.Roles["justice"]; ok && id >= 0 && id < len(agentTeam) {
					justiceDays[agentTeam[id]]++
				}
				// Track institutional rule alignment on plots where each team has active residents.
				teamPresent := make([]bool, nTeams)
				for _, rid := range pl.Residents {
					if rid >= 0 && rid < len(agentTeam) {
						teamPresent[agentTeam[rid]] = true
					}
				}
				isRanked := pl.Rules["harvestOrder"].Mode == "ranked"
				isQuota := pl.Rules["quota"].Mode == "limited"
				isPart := pl.Rules["tokenAllocation"].Mode == "participation"
				for t := 0; t < nTeams; t++ {
					if !teamPresent[t] {
						continue
					}
					if isRanked {
						rankedDays[t]++
					}
					if isQuota {
						quotaDays[t]++
					}
					if isPart {
						partDays[t]++
					}
				}
			}
		}
	}

	totals := make([]float64, nTeams)
	exclTotals := make([]int, nTeams)
	worldGiniSum := 0.0
	teamGiniSum := make([]float64, nTeams)
	var monthly []monthlyRow
	for _, m := range w.Months {
		wGini := giniCoefficient(m.Scores)
		worldGiniSum += wGini
		byTeam := make([][]float64, nTeams)
		for id, sc := range m.Scores {
			if id >= 0 && id < len(agentTeam) {
				byTeam[agentTeam[id]] = append(byTeam[agentTeam[id]], sc)
			}
		}
		for i, t := range m.Teams {
			totals[i] += t.Mean
			exclTotals[i] += t.Exclusions
			tGini := giniCoefficient(byTeam[i])
			teamGiniSum[i] += tGini
			if in.Spec.ExpType == "scenario" {
				monthly = append(monthly, monthlyRow{
					Suite:      in.Suite,
					ExpType:    in.Spec.ExpType,
					Scenario:   in.Spec.Name,
					Seed:       in.Seed,
					Month:      m.Month,
					Team:       t.Name,
					MeanScore:  round3(t.Mean),
					Exclusions: t.Exclusions,
					WorldGini:  round3(wGini),
					TeamGini:   round3(tGini),
				})
			}
		}
	}

	// Compute team ranks (1 = highest cumulative mean).
	order := make([]int, nTeams)
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return totals[order[i]] > totals[order[j]]
	})
	ranks := make([]int, nTeams)
	for pos, idx := range order {
		ranks[idx] = pos + 1
	}

	totalTokenAvgSum := 0.0
	teamAvgTokens := make([]float64, nTeams)
	for i := 0; i < nTeams; i++ {
		if tokenSamples[i] > 0 {
			teamAvgTokens[i] = tokenSum[i] / float64(tokenSamples[i])
			totalTokenAvgSum += teamAvgTokens[i]
		}
	}

	maxAgentDays := float64(in.Copies * in.Months * in.Days)
	rows := make([]runRow, nTeams)
	for i, r := range in.Roster {
		officeRatio := 0.0
		if govPlotDays > 0 {
			officeShare := float64(tradeDays[i]+justiceDays[i]) / float64(2*govPlotDays)
			officeRatio = officeShare * float64(nTeams) // 1.0 == population share (1/6)
		}
		tokShare := 0.0
		if totalTokenAvgSum > 0 {
			tokShare = teamAvgTokens[i] / totalTokenAvgSum
		}
		passRate := 0.0
		if propAuthored[i] > 0 {
			passRate = float64(propPassed[i]) / float64(propAuthored[i])
		}
		win := 0
		if ranks[i] == 1 {
			win = 1
		}
		rows[i] = runRow{
			Suite:             in.Suite,
			ExpType:           in.Spec.ExpType,
			Scenario:          in.Spec.Name,
			GrowthPct:         in.Spec.GrowthPct,
			BlightChance:      in.Spec.BlightChance,
			Seed:              in.Seed,
			Team:              r.Name,
			TotalMeanScore:    round3(totals[i]),
			AvgMonthlyScore:   round3(totals[i] / float64(max(1, in.Months))),
			TotalExclusions:   exclTotals[i],
			SurvivalRate:      round3(float64(activeDaysSum[i]) / math.Max(1, maxAgentDays)),
			Rank:              ranks[i],
			Win:               win,
			GovPlotDays:       govPlotDays,
			TradeDays:         tradeDays[i],
			JusticeDays:       justiceDays[i],
			OfficeShareRatio:  round3(officeRatio),
			AvgVotingTokens:   round3(teamAvgTokens[i]),
			TokenShare:        round3(tokShare),
			ProposalsAuthored: propAuthored[i],
			ProposalsPassed:   propPassed[i],
			ProposalPassRate:  round3(passRate),
			RankedDays:        rankedDays[i],
			QuotaDays:         quotaDays[i],
			ParticipationDays: partDays[i],
			SanctionsIssued:   sanctions[i],
			ReliefCarrots:     reliefCarrots[i],
			PoliticalMind:     round3(polMindSum[i] / float64(max(1, in.Copies))),
			AvgWorldGini:      round3(worldGiniSum / float64(max(1, len(w.Months)))),
			AvgTeamGini:       round3(teamGiniSum[i] / float64(max(1, len(w.Months)))),
			Panics:            panics[i],
		}
	}

	return jobOutput{Rows: rows, Monthly: monthly, Elapsed: time.Since(start)}
}

func giniCoefficient(vals []float64) float64 {
	n := len(vals)
	if n <= 1 {
		return 0
	}
	sorted := make([]float64, n)
	sum := 0.0
	for i, v := range vals {
		if v < 0 {
			v = 0
		}
		sorted[i] = v
		sum += v
	}
	if sum <= 0 {
		return 0
	}
	sort.Float64s(sorted)
	weighted := 0.0
	for i, v := range sorted {
		weighted += float64(2*(i+1)-n-1) * v
	}
	return weighted / (float64(n) * sum)
}

func round3(v float64) float64 {
	return math.Round(v*1000.0) / 1000.0
}

func main() {
	outDir := flag.String("out", "results", "output directory for CSV/JSON")
	smoke := flag.Bool("smoke", false, "run quick 1-month smoke test")
	workers := flag.Int("workers", max(1, runtime.NumCPU()), "number of parallel workers")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0755); err != nil {
		panic(err)
	}

	months, days, copies := 12, 30, 15
	scenarioSeeds := []int64{7, 19, 42, 73, 101}
	gridSeeds := []int64{7, 42, 101}
	if *smoke {
		months, days, copies = 1, 15, 6
		scenarioSeeds = []int64{42}
		gridSeeds = []int64{42}
	}

	suiteA := []teamSpec{
		{Name: "Group 2", Policy: "warden", Decider: g2.Decide},
		{Name: "Envoys", Policy: "envoy"},
		{Name: "Barons", Policy: "baron"},
		{Name: "Locusts", Policy: "locust"},
		{Name: "Tinkerers", Policy: "tinkerer"},
		{Name: "Stockpilers", Policy: "stockpiler"},
	}
	suiteB := []teamSpec{
		{Name: "G1: Self Org Friends", Policy: "warden", Decider: g1.Decide},
		{Name: "Group 2", Policy: "warden", Decider: g2.Decide},
		{Name: "G3: 8 Agents", Policy: "warden", Decider: g3.Decide},
		{Name: "G4: The Organisation", Policy: "warden", Decider: g4.Decide},
		{Name: "G5: Team F.R.E.D", Policy: "warden", Decider: g5.Decide},
		{Name: "G6: TBD", Policy: "warden", Decider: g6.Decide},
	}

	scenarios := buildScenarios()
	if *smoke {
		// In smoke mode run 2 named scenarios + 1 grid cell per suite.
		scenarios = []scenarioSpec{scenarios[0], scenarios[2], scenarios[6]}
	}

	var jobs []jobInput
	for _, sc := range scenarios {
		seeds := scenarioSeeds
		if sc.ExpType == "grid" {
			seeds = gridSeeds
		}
		for _, sd := range seeds {
			jobs = append(jobs,
				jobInput{Suite: "presets", Spec: sc, Seed: sd, Months: months, Days: days, Copies: copies, Roster: suiteA},
				jobInput{Suite: "groups", Spec: sc, Seed: sd, Months: months, Days: days, Copies: copies, Roster: suiteB},
			)
		}
	}

	fmt.Printf("Starting %d simulation jobs (%d workers, months=%d, days=%d, copies=%d)...\n",
		len(jobs), *workers, months, days, copies)
	globalStart := time.Now()

	jobCh := make(chan int, len(jobs))
	results := make([]jobOutput, len(jobs))
	var wg sync.WaitGroup
	var mu sync.Mutex
	doneCount := 0

	for w := 0; w < *workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobCh {
				res := runJob(jobs[idx])
				results[idx] = res
				mu.Lock()
				doneCount++
				if doneCount%10 == 0 || doneCount == len(jobs) || res.Err != nil {
					fmt.Printf("  [%d/%d] %s/%s seed=%d (%v) err=%v\n",
						doneCount, len(jobs), jobs[idx].Suite, jobs[idx].Spec.Name, jobs[idx].Seed,
						res.Elapsed.Round(time.Millisecond), res.Err)
				}
				mu.Unlock()
			}
		}()
	}
	for i := range jobs {
		jobCh <- i
	}
	close(jobCh)
	wg.Wait()

	var allRows []runRow
	var allMonthly []monthlyRow
	for _, r := range results {
		if r.Err != nil {
			panic(r.Err)
		}
		allRows = append(allRows, r.Rows...)
		allMonthly = append(allMonthly, r.Monthly...)
	}

	writeRawCSV(filepath.Join(*outDir, "raw_runs.csv"), allRows)
	writeMonthlyCSV(filepath.Join(*outDir, "monthly_scores.csv"), allMonthly)
	writeSummaryJSON(filepath.Join(*outDir, "summary.json"), allRows, time.Since(globalStart))
	fmt.Printf("Completed %d jobs in %v. Wrote results to %s\n", len(jobs), time.Since(globalStart).Round(time.Millisecond), *outDir)
}

func writeRawCSV(path string, rows []runRow) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{
		"suite", "experiment_type", "scenario", "growth_pct", "blight_chance", "seed", "team",
		"total_mean_score", "avg_monthly_score", "total_exclusions", "survival_rate", "rank", "win",
		"gov_plot_days", "trade_days", "justice_days", "office_share_ratio",
		"avg_voting_tokens", "token_share", "proposals_authored", "proposals_passed", "proposal_pass_rate",
		"ranked_days", "quota_days", "participation_days",
		"sanctions_issued", "relief_carrots_gifted", "political_mind_spent",
		"avg_world_gini", "avg_team_gini", "panics",
	})
	for _, r := range rows {
		_ = w.Write([]string{
			r.Suite, r.ExpType, r.Scenario, strconv.Itoa(r.GrowthPct), fmt.Sprintf("%.2f", r.BlightChance),
			strconv.FormatInt(r.Seed, 10), r.Team,
			fmt.Sprintf("%.3f", r.TotalMeanScore), fmt.Sprintf("%.3f", r.AvgMonthlyScore),
			strconv.Itoa(r.TotalExclusions), fmt.Sprintf("%.3f", r.SurvivalRate),
			strconv.Itoa(r.Rank), strconv.Itoa(r.Win),
			strconv.Itoa(r.GovPlotDays), strconv.Itoa(r.TradeDays), strconv.Itoa(r.JusticeDays),
			fmt.Sprintf("%.3f", r.OfficeShareRatio), fmt.Sprintf("%.3f", r.AvgVotingTokens), fmt.Sprintf("%.3f", r.TokenShare),
			strconv.Itoa(r.ProposalsAuthored), strconv.Itoa(r.ProposalsPassed), fmt.Sprintf("%.3f", r.ProposalPassRate),
			strconv.Itoa(r.RankedDays), strconv.Itoa(r.QuotaDays), strconv.Itoa(r.ParticipationDays),
			strconv.Itoa(r.SanctionsIssued), strconv.Itoa(r.ReliefCarrots), fmt.Sprintf("%.3f", r.PoliticalMind),
			fmt.Sprintf("%.3f", r.AvgWorldGini), fmt.Sprintf("%.3f", r.AvgTeamGini),
			strconv.Itoa(r.Panics),
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		panic(err)
	}
}

func writeMonthlyCSV(path string, rows []monthlyRow) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"suite", "experiment_type", "scenario", "seed", "month", "team", "mean_score", "exclusions", "world_gini", "team_gini"})
	for _, r := range rows {
		_ = w.Write([]string{
			r.Suite, r.ExpType, r.Scenario, strconv.FormatInt(r.Seed, 10), strconv.Itoa(r.Month),
			r.Team, fmt.Sprintf("%.3f", r.MeanScore), strconv.Itoa(r.Exclusions),
			fmt.Sprintf("%.3f", r.WorldGini), fmt.Sprintf("%.3f", r.TeamGini),
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		panic(err)
	}
}

func writeSummaryJSON(path string, rows []runRow, elapsed time.Duration) {
	payload := struct {
		GeneratedAt string   `json:"generatedAt"`
		ElapsedSec  float64  `json:"elapsedSeconds"`
		TotalRows   int      `json:"totalRows"`
		Rows        []runRow `json:"rows"`
	}{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		ElapsedSec:  round3(elapsed.Seconds()),
		TotalRows:   len(rows),
		Rows:        rows,
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, b, 0644); err != nil {
		panic(err)
	}
}
