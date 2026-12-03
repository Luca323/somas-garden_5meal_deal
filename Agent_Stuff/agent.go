//go:build agent

// somas:api=9
// Import through Team behaviours. Each individual keeps its own memory.
package main

import (
	"encoding/json"
	"math"
	"sort"
)

func Decide(v View) Action {
	mem := loadMemory(v)
	id := coreIdentity(mem.IdentityDrift)
	updateSocialAndEnv(v, mem, id)
	state := evaluateInternalState(v, mem, id)

	a := Action{}
	switch v.Phase {
	case "placement":
		a = decidePlacement(v, state)
	case "harvest_order":
		a = decideHarvestOrder(v, state)
	case "harvest":
		a = decideHarvest(v, state)
	case "pledges":
		a = decidePledges(v, state)
	case "proposals":
		a = decideProposals(v, state)
	case "voting":
		a = decideVoting(v, state)
	case "transfers":
		a = decideTransfers(v, state)
	case "eating":
		a = decideConsumption(v, state)
	case "month_end":
		evaluateAndAdaptMonthEnd(v, mem, id)
	}

	if encoded := saveMemory(v, mem); encoded != nil {
		a.Memory = encoded
	}
	return a
}

const (
	memoryVersion         = 1
	maxToleratedOffences  = 2
	failedMotionCooldown  = 10
	offenceHistoryMaxDays = 30
	maxSatisfactionLogs   = 12
	maxTrackedAgents      = 150
	minSurvivalMind       = 2.0
)

// --- Identity ---

type Identity struct {
	SelfPreservation        float64
	PersonalProsperity      float64
	CollectiveProsperity    float64
	TeamProsperity          float64
	PoliticalAmbition       float64
	LeadershipResp          float64
	InstitutionalPreference float64
	Meritocracy             float64
	Cooperation             float64
	Reciprocity             float64
	Fairness                float64
	Intolerance             float64
	Forgiveness             float64
	LongTerm                float64
	RiskTolerance           float64
	Adaptability            float64
	Curiosity               float64
}

func coreIdentity(drift map[string]float64) Identity {
	d := func(k string, base float64) float64 {
		v := base + clamp(drift[k], -0.1, 0.1)
		return clamp(v, 0.0, 1.0)
	}
	return Identity{
		SelfPreservation:        d("self_preservation", 0.85),
		PersonalProsperity:      d("personal_prosperity", 0.70),
		CollectiveProsperity:    d("collective_prosperity", 0.80),
		TeamProsperity:          d("team_prosperity", 0.65),
		PoliticalAmbition:       d("political_ambition", 0.75),
		LeadershipResp:          d("leadership_resp", 0.80),
		InstitutionalPreference: d("institutional_pref", 0.85),
		Meritocracy:             d("meritocracy", 0.80),
		Cooperation:             d("cooperation", 0.80),
		Reciprocity:             d("reciprocity", 0.75),
		Fairness:                d("fairness", 0.80),
		Intolerance:             d("intolerance", 0.65),
		Forgiveness:             d("forgiveness", 0.55),
		LongTerm:                d("long_term", 0.80),
		RiskTolerance:           d("risk_tolerance", 0.45),
		Adaptability:            d("adaptability", 0.50),
		Curiosity:               d("curiosity", 0.30),
	}
}

// --- Memory ---

type SatisfactionRecord struct {
	Month        int     `json:"month"`
	Score        float64 `json:"score"`
	ActiveDays   int     `json:"activeDays"`
	Excluded     bool    `json:"excluded"`
	PlotID       int     `json:"plotId"`
	StockRatio   float64 `json:"stockRatio"`
	PoliticalMnd float64 `json:"politicalMind"`
}

type PersonalHistory struct {
	PreviousSatisfaction  []SatisfactionRecord `json:"previousSatisfaction,omitempty"`
	PreviousRoles         map[string]int       `json:"previousRoles,omitempty"`
	SuccessfulStrategies  map[string]int       `json:"successfulStrategies,omitempty"`
	FailedStrategies      map[string]int       `json:"failedStrategies,omitempty"`
	LeadershipPerformance float64              `json:"leadershipPerformance"`
	OfficeDays            int                  `json:"officeDays"`
	NonOfficeDays         int                  `json:"nonOfficeDays"`
	OfficeScoreSum        float64              `json:"officeScoreSum"`
	NonOfficeScoreSum     float64              `json:"nonOfficeScoreSum"`
}

type AgentProfile struct {
	Trustworthiness    float64 `json:"trust"`
	Competence         float64 `json:"comp"`
	Cooperativeness    float64 `json:"coop"`
	Confidence         float64 `json:"conf"`
	OffenceFrequency   float64 `json:"offFreq"`
	OffenceLog         []int   `json:"offLog,omitempty"`
	PeerRecommendation float64 `json:"peerRec"`
	Observations       int     `json:"obs"`
	LastSeenDay        int     `json:"lastSeen"`
	AllySupport        int     `json:"allySupport"`
	OppCount           int     `json:"oppCount"`
}

type PlotStats struct {
	Samples    int     `json:"samples"`
	AvgStock   float64 `json:"avgStock"`
	Blights    int     `json:"blights"`
	Rescues    int     `json:"rescues"`
	Exclusions int     `json:"exclusions"`
}

type DayPlan struct {
	Day                int             `json:"day"`
	LastEventID        int             `json:"lastEventId"`
	ActionTags         []string        `json:"actionTags,omitempty"`
	ProcessedProposals map[string]bool `json:"processedProposals,omitempty"`
}

type AdaptableParams struct {
	HarvestLeeway   float64 `json:"harvestLeeway"`
	AllyReliability float64 `json:"allyReliability"`
	AmbitionMargin  float64 `json:"ambitionMargin"`
	RevokeThreshold float64 `json:"revokeThreshold"`
	BufferDays      float64 `json:"bufferDays"`
	MindReserve     float64 `json:"mindReserve"`
}

type Memory struct {
	Version         int                   `json:"version"`
	LastDay         int                   `json:"lastDay"`
	PersonalHistory PersonalHistory       `json:"personal"`
	SocialHistory   map[int]*AgentProfile `json:"social,omitempty"`
	EnvHistory      map[int]*PlotStats    `json:"env,omitempty"`
	FailedMotions   map[string]int        `json:"failedMotions,omitempty"`
	Params          AdaptableParams       `json:"params"`
	IdentityDrift   map[string]float64    `json:"drift,omitempty"`
	DayPlan         DayPlan               `json:"dayPlan"`
	Changed         bool                  `json:"-"`
}

func defaultParams() AdaptableParams {
	return AdaptableParams{
		HarvestLeeway:   1.0,
		AllyReliability: 0.65,
		AmbitionMargin:  0.10,
		RevokeThreshold: 0.55,
		BufferDays:      1.0,
		MindReserve:     minSurvivalMind,
	}
}

func newEmptyMemory() *Memory {
	return &Memory{
		Version: memoryVersion,
		PersonalHistory: PersonalHistory{
			PreviousRoles:        map[string]int{},
			SuccessfulStrategies: map[string]int{},
			FailedStrategies:     map[string]int{},
		},
		SocialHistory: map[int]*AgentProfile{},
		EnvHistory:    map[int]*PlotStats{},
		FailedMotions: map[string]int{},
		Params:        defaultParams(),
		IdentityDrift: map[string]float64{},
		DayPlan:       DayPlan{ProcessedProposals: map[string]bool{}},
	}
}

func initMissingTables(m *Memory) {
	if m.PersonalHistory.PreviousRoles == nil {
		m.PersonalHistory.PreviousRoles = map[string]int{}
	}
	if m.PersonalHistory.SuccessfulStrategies == nil {
		m.PersonalHistory.SuccessfulStrategies = map[string]int{}
	}
	if m.PersonalHistory.FailedStrategies == nil {
		m.PersonalHistory.FailedStrategies = map[string]int{}
	}
	if m.SocialHistory == nil {
		m.SocialHistory = map[int]*AgentProfile{}
	}
	if m.EnvHistory == nil {
		m.EnvHistory = map[int]*PlotStats{}
	}
	if m.FailedMotions == nil {
		m.FailedMotions = map[string]int{}
	}
	if m.IdentityDrift == nil {
		m.IdentityDrift = map[string]float64{}
	}
	if m.DayPlan.ProcessedProposals == nil {
		m.DayPlan.ProcessedProposals = map[string]bool{}
	}
	if m.Params.AllyReliability <= 0 {
		m.Params.AllyReliability = 0.65
	}
	if m.Params.MindReserve <= 0 {
		m.Params.MindReserve = minSurvivalMind
	}
}

func loadMemory(v View) *Memory {
	m := newEmptyMemory()
	if len(v.Memory) > 0 && string(v.Memory) != "null" && string(v.Memory) != "{}" {
		var parsed Memory
		if err := json.Unmarshal(v.Memory, &parsed); err == nil && parsed.Version == memoryVersion {
			m = &parsed
			initMissingTables(m)
		} else {
			m.Changed = true
		}
	}
	// Detect new world: AbsoluteDay restarts and agent IDs are reshuffled.
	if m.LastDay > 0 && v.AbsoluteDay < m.LastDay {
		m.SocialHistory = map[int]*AgentProfile{}
		m.FailedMotions = map[string]int{}
		m.PersonalHistory.PreviousRoles = map[string]int{}
		m.DayPlan = DayPlan{Day: v.AbsoluteDay, ProcessedProposals: map[string]bool{}}
		m.Changed = true
	}
	if m.DayPlan.Day != v.AbsoluteDay {
		m.DayPlan = DayPlan{Day: v.AbsoluteDay, ProcessedProposals: map[string]bool{}}
		m.Changed = true
	}
	return m
}

func pruneMemory(v View, m *Memory) {
	if n := len(m.PersonalHistory.PreviousSatisfaction); n > maxSatisfactionLogs {
		m.PersonalHistory.PreviousSatisfaction = m.PersonalHistory.PreviousSatisfaction[n-maxSatisfactionLogs:]
	}
	for k, day := range m.FailedMotions {
		if v.AbsoluteDay-day > failedMotionCooldown {
			delete(m.FailedMotions, k)
		}
	}
	for id, prof := range m.SocialHistory {
		if prof == nil {
			delete(m.SocialHistory, id)
			continue
		}
		kept := prof.OffenceLog[:0]
		for _, d := range prof.OffenceLog {
			if v.AbsoluteDay-d <= offenceHistoryMaxDays {
				kept = append(kept, d)
			}
		}
		prof.OffenceLog = kept
		prof.Trustworthiness = round3(sanitize(prof.Trustworthiness, 0.5))
		prof.Competence = round3(sanitize(prof.Competence, 0.5))
		prof.Cooperativeness = round3(sanitize(prof.Cooperativeness, 0.5))
		prof.Confidence = round3(sanitize(prof.Confidence, 0.0))
		prof.OffenceFrequency = round3(sanitize(prof.OffenceFrequency, 0.0))
		prof.PeerRecommendation = round3(sanitize(prof.PeerRecommendation, 0.5))
	}
	for k, val := range m.IdentityDrift {
		m.IdentityDrift[k] = round3(clamp(sanitize(val, 0.0), -0.1, 0.1))
	}
}

func saveMemory(v View, m *Memory) json.RawMessage {
	if !m.Changed {
		return nil
	}
	m.Version = memoryVersion
	m.LastDay = v.AbsoluteDay
	pruneMemory(v, m)

	limit := v.Settings.MemoryBytes
	if limit <= 0 {
		limit = 1 << 20
	}
	target := int(0.25 * float64(limit))
	hard := int(0.90 * float64(limit))

	data, err := json.Marshal(m)
	if err != nil {
		return nil
	}

	// Progressive compaction if memory exceeds target size.
	for level := 1; level <= 3 && len(data) > target; level++ {
		switch level {
		case 1:
			for _, prof := range m.SocialHistory {
				if len(prof.OffenceLog) > 5 {
					prof.OffenceLog = prof.OffenceLog[len(prof.OffenceLog)-5:]
				}
			}
		case 2:
			for id, prof := range m.SocialHistory {
				if prof.Observations < 3 && v.AbsoluteDay-prof.LastSeenDay > offenceHistoryMaxDays {
					delete(m.SocialHistory, id)
				}
			}
		case 3:
			if len(m.SocialHistory) > maxTrackedAgents {
				type entry struct {
					id  int
					obs int
				}
				all := make([]entry, 0, len(m.SocialHistory))
				for id, prof := range m.SocialHistory {
					all = append(all, entry{id: id, obs: prof.Observations})
				}
				sort.Slice(all, func(i, j int) bool {
					if all[i].obs != all[j].obs {
						return all[i].obs > all[j].obs
					}
					return all[i].id < all[j].id
				})
				keep := make(map[int]bool, maxTrackedAgents)
				for i := 0; i < maxTrackedAgents; i++ {
					keep[all[i].id] = true
				}
				for id := range m.SocialHistory {
					if !keep[id] {
						delete(m.SocialHistory, id)
					}
				}
			}
		}
		if next, err := json.Marshal(m); err == nil {
			data = next
		}
	}

	if len(data) > hard {
		minimal := struct {
			Version         int                `json:"version"`
			LastDay         int                `json:"lastDay"`
			PersonalHistory PersonalHistory    `json:"personal"`
			IdentityDrift   map[string]float64 `json:"drift,omitempty"`
			DayPlan         DayPlan            `json:"dayPlan"`
		}{
			Version:         m.Version,
			LastDay:         m.LastDay,
			PersonalHistory: m.PersonalHistory,
			IdentityDrift:   m.IdentityDrift,
			DayPlan:         m.DayPlan,
		}
		minData, err := json.Marshal(minimal)
		if err != nil || len(minData) > hard {
			return nil
		}
		data = minData
	}

	m.Changed = false
	return data
}

// --- Perception & Knowledge Updates ---

func ensureAgent(m *Memory, id int) *AgentProfile {
	p, ok := m.SocialHistory[id]
	if !ok || p == nil {
		p = &AgentProfile{
			Trustworthiness:    0.5,
			Competence:         0.5,
			Cooperativeness:    0.5,
			PeerRecommendation: 0.5,
		}
		m.SocialHistory[id] = p
	}
	return p
}

func ensurePlotStats(m *Memory, plotID int) *PlotStats {
	ps, ok := m.EnvHistory[plotID]
	if !ok || ps == nil {
		ps = &PlotStats{AvgStock: 0.5}
		m.EnvHistory[plotID] = ps
	}
	return ps
}

func updateSocialAndEnv(v View, m *Memory, id Identity) {
	for _, ev := range v.Actions {
		if ev.ID <= m.DayPlan.LastEventID {
			continue
		}
		m.DayPlan.LastEventID = ev.ID
		m.Changed = true

		switch ev.Kind {
		case "harvest":
			if ev.Actor >= 0 && ev.Actor != v.Self.ID {
				p := ensureAgent(m, ev.Actor)
				p.Observations++
				p.LastSeenDay = v.AbsoluteDay
				p.Competence = clamp(p.Competence+0.03, 0, 1)
				if !ev.Breach {
					// Compliant harvesting gently restores trust.
					p.Trustworthiness = clamp(p.Trustworthiness+0.02*id.Forgiveness, 0, 1)
				}
			}
		case "ration_breach":
			if ev.Actor >= 0 && ev.Actor != v.Self.ID {
				p := ensureAgent(m, ev.Actor)
				p.Observations++
				p.LastSeenDay = v.AbsoluteDay
				p.OffenceFrequency += 1.0
				p.OffenceLog = append(p.OffenceLog, v.AbsoluteDay)
				p.Trustworthiness = clamp(p.Trustworthiness-0.18, 0, 1)
				p.Cooperativeness = clamp(p.Cooperativeness-0.12, 0, 1)
				p.Confidence = clamp(float64(p.Observations)/10.0, 0, 1)
			}
		case "received", "relief_planted", "relief_used":
			if ev.Actor >= 0 && ev.Actor != v.Self.ID {
				p := ensureAgent(m, ev.Actor)
				p.Observations++
				p.LastSeenDay = v.AbsoluteDay
				// Pro-social repair via Forgiveness.
				p.Trustworthiness = clamp(p.Trustworthiness+0.15*id.Forgiveness, 0, 1)
				p.Cooperativeness = clamp(p.Cooperativeness+0.15, 0, 1)
				p.Confidence = clamp(float64(p.Observations)/10.0, 0, 1)
			}
			if ev.Kind == "relief_planted" || ev.Kind == "relief_used" {
				ps := ensurePlotStats(m, ev.Plot)
				ps.Rescues++
			}
		case "sanction_applied":
			if ev.Target >= 0 && ev.Target != v.Self.ID {
				p := ensureAgent(m, ev.Target)
				p.Observations++
				p.LastSeenDay = v.AbsoluteDay
				p.OffenceFrequency += 0.5
				p.OffenceLog = append(p.OffenceLog, v.AbsoluteDay)
			}
		case "excluded":
			if ev.Actor >= 0 && ev.Actor != v.Self.ID {
				p := ensureAgent(m, ev.Actor)
				p.Competence = clamp(p.Competence-0.20, 0, 1)
				p.LastSeenDay = v.AbsoluteDay
			}
			ps := ensurePlotStats(m, ev.Plot)
			ps.Exclusions++
		case "blight":
			ps := ensurePlotStats(m, ev.Plot)
			ps.Blights++
		case "blight_rescued":
			ps := ensurePlotStats(m, ev.Plot)
			ps.Rescues++
		}
	}

	// Update political allies/opponents and failed-motion cooldowns from closed proposals.
	for _, prop := range v.Proposals {
		if prop.Status == "open" || m.DayPlan.ProcessedProposals[prop.ID] {
			continue
		}
		m.DayPlan.ProcessedProposals[prop.ID] = true
		m.Changed = true

		if prop.Status == "failed" || prop.Status == "rejected" {
			key := motionSignature(prop.Input)
			m.FailedMotions[key] = v.AbsoluteDay
		}

		myVote := prop.Votes[v.Self.ID]
		for voterID, choice := range prop.Votes {
			if voterID == v.Self.ID || choice == "abstain" {
				continue
			}
			p := ensureAgent(m, voterID)
			p.Observations++
			p.LastSeenDay = v.AbsoluteDay
			if myVote == "yes" || myVote == "no" {
				if choice == myVote {
					p.AllySupport++
					p.Cooperativeness = clamp(p.Cooperativeness+0.08, 0, 1)
					// Ally's sponsorship/support acts as indirect peer recommendation.
					if prop.Author >= 0 && prop.Author != v.Self.ID && choice == "yes" {
						author := ensureAgent(m, prop.Author)
						author.PeerRecommendation = clamp(author.PeerRecommendation+0.05*p.Trustworthiness, 0, 1)
					}
				} else {
					p.OppCount++
					p.Cooperativeness = clamp(p.Cooperativeness-0.06, 0, 1)
				}
			}
			p.Confidence = clamp(float64(p.Observations)/10.0, 0, 1)
		}
	}

	// Sample local plot stock health.
	if v.Self.Plot >= 0 && v.Self.Plot < len(v.Plots) {
		pl := v.Plots[v.Self.Plot]
		if pl.Stock != nil && pl.Capacity > 0 {
			ps := ensurePlotStats(m, pl.ID)
			ratio := clamp(float64(*pl.Stock)/float64(pl.Capacity), 0, 1)
			ps.Samples++
			ps.AvgStock = ((ps.AvgStock * float64(ps.Samples-1)) + ratio) / float64(ps.Samples)
			m.Changed = true
		}
	}
}

// --- Internal State ---

type InternalState struct {
	Identity             Identity
	Memory               *Memory
	RemainingLifetime    float64
	TotalGenerationDays  float64
	ResourceScarcity     float64
	EnvironmentalRisk    float64
	SocialTrust          float64
	SocialCooperation    float64
	GovEffectiveness     float64
	CliqueBiasDetected   float64
	CurrentInfluence     float64
	AuthorityOpportunity float64
}

func evaluateInternalState(v View, m *Memory, id Identity) InternalState {
	totalDays := float64(max(1, v.Settings.Days))
	remDays := float64(max(1, v.Settings.Days-v.Day+1))

	scarcity := 0.5
	envRisk := clamp(v.Settings.BlightChance*2.0, 0.1, 0.9)
	socialTrust := 0.5
	socialCoop := 0.5
	govEff := 0.0
	cliqueBias := 0.0
	influence := 0.0

	if v.Self.Plot >= 0 && v.Self.Plot < len(v.Plots) {
		pl := v.Plots[v.Self.Plot]
		if pl.Stock != nil && pl.Capacity > 0 {
			stockRatio := float64(*pl.Stock) / float64(pl.Capacity)
			scarcity = clamp(1.0-stockRatio, 0, 1)
		}
		if pl.AidNeeded > 0 {
			envRisk = clamp(envRisk+0.35, 0, 1)
		}

		// Average local social trust & cooperation.
		if len(pl.Residents) > 0 {
			sumT, sumC := 0.0, 0.0
			count := 0
			for _, rid := range pl.Residents {
				if rid == v.Self.ID {
					continue
				}
				sumT += agentTrust(rid, m)
				if prof, ok := m.SocialHistory[rid]; ok {
					sumC += prof.Cooperativeness
				} else {
					sumC += 0.5
				}
				count++
			}
			if count > 0 {
				socialTrust = sumT / float64(count)
				socialCoop = sumC / float64(count)
			}
		}

		if pl.Government {
			govEff = 0.65
			if pl.Rules["harvestOrder"].Mode == "ranked" {
				govEff += 0.15
			}
			if _, ok := pl.Roles["trade"]; ok {
				govEff += 0.10
			}
			if _, ok := pl.Roles["justice"]; ok {
				govEff += 0.10
			}
			govEff = clamp(govEff, 0, 1)
		}

		// Clique detection: check if a representative or top-ranked subset dominates repeatedly.
		if len(pl.HarvestOrder) > 3 {
			first := pl.HarvestOrder[0]
			if prof, ok := m.SocialHistory[first]; ok && prof.OffenceFrequency > 1 {
				cliqueBias += 0.35
			}
		}
		for _, rid := range pl.Roles {
			if rid != v.Self.ID {
				if prof, ok := m.SocialHistory[rid]; ok && prof.OffenceFrequency > maxToleratedOffences {
					cliqueBias += 0.45
				}
			}
			if rid == v.Self.ID {
				influence += 0.45
			}
		}
		cliqueBias = clamp(cliqueBias, 0, 1)
	}

	if v.Settings.VotingTokens > 0 {
		influence += 0.3 * clamp(float64(v.Self.VotingTokens)/float64(max(1, v.Settings.VotingTokens*2)), 0, 1)
	}

	return InternalState{
		Identity:             id,
		Memory:               m,
		RemainingLifetime:    remDays,
		TotalGenerationDays:  totalDays,
		ResourceScarcity:     scarcity,
		EnvironmentalRisk:    envRisk,
		SocialTrust:          socialTrust,
		SocialCooperation:    socialCoop,
		GovEffectiveness:     govEff,
		CliqueBiasDetected:   cliqueBias,
		CurrentInfluence:     clamp(influence, 0, 1),
		AuthorityOpportunity: clamp(socialCoop*(1.0-govEff+cliqueBias), 0, 1),
	}
}

// --- Phase: Placement ---

type placementEval struct {
	ResourceSecurity    float64
	SocialCompatibility float64
	MindPotential       float64
	AuthorityPotential  float64
	EnvironmentalRisk   float64
}

func evaluatePlacement(v View, st InternalState, plotIdx int) placementEval {
	pl := v.Plots[plotIdx]
	totalCap := 0
	settled := 0
	for _, p := range v.Plots {
		totalCap += p.Capacity
		settled += len(p.Residents)
	}
	capPerAgent := max(1, v.Settings.CapacityPerAgent)
	totalPop := float64(totalCap) / float64(capPerAgent)
	unsettled := math.Max(0, totalPop-float64(settled)-1.0)
	expectedNew := unsettled * (float64(pl.Capacity) / math.Max(1.0, float64(totalCap)))
	predictedPop := float64(len(pl.Residents)) + 1.0 + expectedNew

	growthRate := float64(v.Settings.DailyGrowthPercent) / 100.0
	stock := float64(pl.Capacity)
	if pl.Stock != nil {
		stock = float64(*pl.Stock)
	}
	effectiveStock := math.Min(float64(pl.Capacity), stock)
	sustainable := (growthRate * effectiveStock) / (1.0 + growthRate)
	demand := predictedPop * float64(max(1, v.Settings.DailyFood))
	resourceSec := 1.0
	if demand > 0 {
		resourceSec = math.Min(1.0, sustainable/demand)
	}

	// Social compatibility using direct history, peer recommendations, or 0.5 neutral.
	totalCompat := 0.0
	for _, rid := range pl.Residents {
		compat := 0.5
		if prof, ok := st.Memory.SocialHistory[rid]; ok && prof.Observations > 0 {
			raw := 0.4*prof.Trustworthiness + 0.4*prof.Cooperativeness + 0.2*prof.Competence
			compat = prof.Confidence*raw + (1.0-prof.Confidence)*0.5
		} else if prof, ok := st.Memory.SocialHistory[rid]; ok && prof.PeerRecommendation > 0 {
			compat = prof.PeerRecommendation
		}
		totalCompat += compat
	}
	socialCompat := (totalCompat + 0.5*expectedNew) / math.Max(1.0, float64(len(pl.Residents))+expectedNew)

	// Mind potential from weather persistence and regeneration.
	avgRegen := 0.0
	for _, r := range v.Settings.WeatherRates {
		avgRegen += r
	}
	if len(v.Settings.WeatherRates) > 0 {
		avgRegen /= float64(len(v.Settings.WeatherRates))
	}
	expectedRegen := v.Settings.WeatherPersistence*pl.Regeneration + (1.0-v.Settings.WeatherPersistence)*avgRegen
	mindPot := 0.0
	if v.Settings.MindCapacity > 0 {
		mindPot = math.Min(1.0, expectedRegen/v.Settings.MindCapacity)
	}

	// Instrumental authority potential.
	effectiveGov := 0.0
	if pl.Government {
		effectiveGov = 0.75 * (1.0 - st.CliqueBiasDetected)
	}
	govImprovement := resourceSec * (1.0 - effectiveGov)
	authPot := st.Identity.PoliticalAmbition * socialCompat * govImprovement * (st.RemainingLifetime / st.TotalGenerationDays)

	envRisk := v.Settings.BlightChance
	if ps, ok := st.Memory.EnvHistory[pl.ID]; ok && ps.Samples > 0 {
		envRisk = clamp(envRisk+0.05*float64(ps.Blights-ps.Rescues), 0, 1)
	}

	return placementEval{
		ResourceSecurity:    resourceSec,
		SocialCompatibility: socialCompat,
		MindPotential:       mindPot,
		AuthorityPotential:  authPot,
		EnvironmentalRisk:   envRisk,
	}
}

func decidePlacement(v View, st InternalState) Action {
	if len(v.Plots) == 0 {
		return Action{}
	}
	rng := NewRandom(v.RandomSeed)
	start := rng.Intn(len(v.Plots))
	bestIdx := start
	bestPotential := -math.MaxFloat64

	for offset := 0; offset < len(v.Plots); offset++ {
		idx := (start + offset) % len(v.Plots)
		ev := evaluatePlacement(v, st, idx)
		successProb := clamp(0.5*ev.ResourceSecurity+0.5*ev.SocialCompatibility, 0.1, 0.99)
		successBenefit := st.Identity.SelfPreservation*ev.ResourceSecurity +
			st.Identity.CollectiveProsperity*ev.SocialCompatibility +
			0.4*ev.MindPotential +
			0.5*ev.AuthorityPotential
		failureBenefit := 0.2 * ev.MindPotential
		riskPenalty := (1.0 - st.Identity.RiskTolerance) * ev.EnvironmentalRisk
		potential := successProb*successBenefit + (1.0-successProb)*failureBenefit - riskPenalty

		if potential > bestPotential {
			bestPotential = potential
			bestIdx = idx
		}
	}
	chosenID := v.Plots[bestIdx].ID
	return Action{PlotChoice: &chosenID}
}

// --- Phase: Harvest Order ---

func decideHarvestOrder(v View, st InternalState) Action {
	if v.Self.Plot < 0 || v.Self.Plot >= len(v.Plots) {
		return Action{}
	}
	residents := v.Plots[v.Self.Plot].Residents
	if len(residents) == 0 {
		return Action{}
	}
	ranked := make([]int, len(residents))
	copy(ranked, residents)

	sort.SliceStable(ranked, func(i, j int) bool {
		si := residentPriorityScore(ranked[i], v, st)
		sj := residentPriorityScore(ranked[j], v, st)
		if math.Abs(si-sj) > 1e-6 {
			return si > sj
		}
		return ranked[i] < ranked[j]
	})
	return Action{HarvestRanking: ranked}
}

func residentPriorityScore(id int, v View, st InternalState) float64 {
	if id == v.Self.ID {
		return 0.65 + 0.20*st.Identity.PersonalProsperity
	}
	prof, ok := st.Memory.SocialHistory[id]
	if !ok || prof.Observations == 0 {
		return 0.50
	}
	if prof.OffenceFrequency > maxToleratedOffences && prof.Trustworthiness < 0.3 {
		return -1.0 // Demote chronic defectors to the end of the queue.
	}
	return 0.45*prof.Trustworthiness + 0.35*prof.Cooperativeness + 0.20*prof.Competence
}

// --- Phase: Harvest ---

func decideHarvest(v View, st InternalState) Action {
	if v.Self.Plot < 0 || v.Self.Plot >= len(v.Plots) {
		return Action{}
	}
	pl := v.Plots[v.Self.Plot]
	stock := pl.Capacity
	if pl.Stock != nil {
		stock = *pl.Stock
	}
	if stock <= 0 {
		return Action{Harvest: 0}
	}

	growthRate := float64(v.Settings.DailyGrowthPercent) / 100.0
	effectiveStock := math.Min(float64(pl.Capacity), float64(stock))
	sustainablePool := (growthRate * effectiveStock) / (1.0 + growthRate)
	fairShare := sustainablePool / math.Max(1.0, float64(len(pl.Residents)))

	policyCap := math.MaxFloat64
	if q, ok := pl.Rules["quota"]; ok && q.Mode == "limited" && q.Amount > 0 {
		policyCap = q.Amount
	}

	maxStore := max(0, v.Settings.PersonalCapacity-v.Self.Food)
	dailyNeed := v.Settings.DailyFood
	candidates := []int{
		0,
		min(int(math.Floor(math.Min(fairShare, policyCap))), maxStore),
		min(min(dailyNeed, int(math.Floor(policyCap))), maxStore),
		min(dailyNeed, maxStore),
		min(int(math.Floor(fairShare*st.Memory.Params.HarvestLeeway)), maxStore),
		min(stock, maxStore),
	}

	bestAmount := 0
	bestPotential := -math.MaxFloat64
	seen := map[int]bool{}

	for _, amt := range candidates {
		if amt < 0 || amt > stock || amt > maxStore || seen[amt] {
			continue
		}
		seen[amt] = true

		foodGain := estimateFoodUtility(v.Self.Food+amt, v)
		remStock := float64(stock - amt)
		collapseRisk := 0.0
		if pl.Capacity > 0 {
			ratio := remStock / float64(pl.Capacity)
			if ratio < 0.35 {
				collapseRisk = (0.35 - ratio) / 0.35
			}
		}
		depletionPenalty := collapseRisk * (st.RemainingLifetime / st.TotalGenerationDays)

		sanctionCost := 0.0
		if float64(amt) > policyCap {
			if _, hasJustice := pl.Roles["justice"]; hasJustice {
				sanctionCost = 0.65
			} else {
				sanctionCost = 0.15
			}
		}
		repCost := math.Max(0, float64(amt)-fairShare) / math.Max(1.0, float64(dailyNeed)) * st.Identity.Fairness * 0.4

		potential := st.Identity.SelfPreservation*foodGain -
			st.Identity.CollectiveProsperity*depletionPenalty -
			sanctionCost - repCost

		if potential > bestPotential {
			bestPotential = potential
			bestAmount = amt
		}
	}

	if bestAmount > int(math.Ceil(fairShare)) {
		recordTag(st.Memory, "greedy_harvest")
	} else {
		recordTag(st.Memory, "compliant_harvest")
	}
	return Action{Harvest: bestAmount}
}

func estimateFoodUtility(totalFood int, v View) float64 {
	need := math.Max(1.0, float64(v.Settings.DailyFood))
	if totalFood <= 0 {
		return -1.0
	}
	if totalFood < v.Settings.DailyFood {
		return 0.5 * (float64(totalFood) / need)
	}
	surplus := float64(totalFood - v.Settings.DailyFood)
	return 1.0 + 0.25*math.Log1p(surplus/need)
}

// --- Phase: Pledges ---

func decidePledges(v View, st InternalState) Action {
	if v.Self.Plot < 0 || v.Self.Plot >= len(v.Plots) {
		return Action{}
	}
	pl := v.Plots[v.Self.Plot]
	if pl.Government {
		return Action{}
	}

	mindBudget := math.Max(0, v.Self.Mind-st.Memory.Params.MindReserve)
	if mindBudget <= 0 || v.Settings.GovernmentCost <= 0 {
		return Action{}
	}

	// Each founding Yes vote already contributes VoteCost; estimate shortfall.
	expectedVoters := math.Max(1.0, float64(len(pl.Residents))*0.5)
	expectedVoteMind := expectedVoters * v.Settings.VoteCost
	deficit := math.Max(0, v.Settings.GovernmentCost-expectedVoteMind)
	if deficit <= 0 {
		return Action{}
	}

	expectedAllyPledge := st.Memory.Params.AllyReliability * 0.5 * deficit
	effectiveDeficit := math.Max(0, deficit-expectedAllyPledge)
	fairShare := effectiveDeficit / math.Max(1.0, float64(len(pl.Residents)))

	candidates := []float64{0, fairShare, math.Min(effectiveDeficit, mindBudget)}
	bestAmt := 0.0
	bestPotential := 0.0

	for _, amt := range candidates {
		if amt > mindBudget || amt < 0 {
			continue
		}
		deltaSuccess := 0.0
		if amt > 0 && deficit > 0 {
			deltaSuccess = math.Min(1.0, amt/deficit) * 0.6
		}
		collectiveGain := st.Identity.InstitutionalPreference * (st.RemainingLifetime / st.TotalGenerationDays)
		esteemGain := (amt / math.Max(1.0, v.Settings.GovernmentCost)) * st.Identity.Reciprocity
		mindCost := normalisedMindCost(amt, mindBudget)
		potential := deltaSuccess*collectiveGain + esteemGain - mindCost

		if potential > bestPotential {
			bestPotential = potential
			bestAmt = amt
		}
	}

	if bestAmt <= 0 {
		return Action{}
	}
	return Action{Pledge: map[string]float64{"local": round3(bestAmt)}}
}

// --- Phase: Proposals ---

func motionSignature(in Proposal) string {
	return in.Kind + ":" + in.Key + ":" + in.Rule.Mode
}

func decideProposals(v View, st InternalState) Action {
	if v.Self.Plot < 0 || v.Self.Plot >= len(v.Plots) {
		return Action{}
	}
	mindLeft := math.Max(0, v.Self.Mind-v.Self.Pledges["local"]-st.Memory.Params.MindReserve)
	if mindLeft < v.Settings.ProposalCost {
		return Action{}
	}

	pl := v.Plots[v.Self.Plot]
	var candidates []Proposal

	if !pl.Government {
		candidates = append(candidates, Proposal{Kind: "found", Plot: pl.ID})
	} else {
		// Elect or replace Trade / Justice offices.
		if curTrade, ok := pl.Roles["trade"]; !ok {
			candidates = append(candidates, Proposal{Kind: "elect", Plot: pl.ID, Key: "trade", Target: v.Self.ID})
		} else if curTrade != v.Self.ID && st.CliqueBiasDetected > st.Memory.Params.RevokeThreshold {
			candidates = append(candidates, Proposal{Kind: "revoke", Plot: pl.ID, Key: "trade", Target: curTrade})
		}

		if curJustice, ok := pl.Roles["justice"]; !ok {
			candidates = append(candidates, Proposal{Kind: "elect", Plot: pl.ID, Key: "justice", Target: v.Self.ID})
		} else if curJustice != v.Self.ID && st.CliqueBiasDetected > st.Memory.Params.RevokeThreshold {
			candidates = append(candidates, Proposal{Kind: "revoke", Plot: pl.ID, Key: "justice", Target: curJustice})
		}

		// Operational rules when CPR is under stress or unranked.
		if pl.Rules["harvestOrder"].Mode != "ranked" {
			candidates = append(candidates, Proposal{
				Kind: "policy", Plot: pl.ID, Key: "harvestOrder",
				Rule: Rule{Mode: "ranked"},
			})
		}
		if st.ResourceScarcity > 0.6 && pl.Rules["quota"].Mode != "limited" {
			fairCap := max(1, v.Settings.DailyFood)
			candidates = append(candidates, Proposal{
				Kind: "policy", Plot: pl.ID, Key: "quota",
				Rule: Rule{Mode: "limited", Amount: float64(fairCap)},
			})
		}
	}

	var bestProp *Proposal
	bestPotential := 0.0

	for i := range candidates {
		cand := candidates[i]
		if failDay, failed := st.Memory.FailedMotions[motionSignature(cand)]; failed && v.AbsoluteDay-failDay <= failedMotionCooldown {
			continue
		}
		motionVal := evaluateProposalInput(cand, v.Self.ID, v, st)
		passProb := clamp(0.45+0.4*st.SocialCooperation, 0.15, 0.90)
		cost := normalisedMindCost(v.Settings.ProposalCost, mindLeft)
		potential := passProb*motionVal - cost

		if potential > bestPotential {
			bestPotential = potential
			c := cand
			bestProp = &c
		}
	}

	if bestProp == nil {
		return Action{}
	}
	if bestProp.Kind == "found" {
		recordTag(st.Memory, "founded_gov")
	} else if bestProp.Kind == "elect" && bestProp.Target == v.Self.ID {
		recordTag(st.Memory, "self_nominated")
	} else if bestProp.Kind == "policy" {
		recordTag(st.Memory, "proposed_policy")
	}
	return Action{Proposals: []Proposal{*bestProp}}
}

// --- Phase: Voting ---

func evaluateProposalInput(in Proposal, author int, v View, st InternalState) float64 {
	// Sponsor reputation (neutral 0.5 if unknown).
	sponsorScore := 0.5
	if author >= 0 && author != v.Self.ID {
		if prof, ok := st.Memory.SocialHistory[author]; ok {
			trust := 0.4*prof.Trustworthiness + 0.3*prof.Cooperativeness + 0.3*prof.Competence
			sponsorScore = prof.Confidence*trust + (1.0-prof.Confidence)*0.5
		}
	} else if author == v.Self.ID {
		sponsorScore = 0.85
	}

	foodSec, survival, coop, fairness := 0.0, 0.0, 0.0, 0.0
	ownInfl, allyInfl, oppInfl := 0.0, 0.0, 0.0
	protocolWeight := 1.0
	constRisk := 0.0

	switch in.Kind {
	case "found":
		protocolWeight = 1.25
		foodSec, survival, coop, fairness = 0.35, 0.45, 0.55, 0.40
		ownInfl = 0.30
	case "dissolve":
		protocolWeight = 1.15
		if st.CliqueBiasDetected > 0.6 {
			fairness, coop = 0.40, 0.20
		} else {
			foodSec, survival, coop, fairness = -0.35, -0.45, -0.50, -0.30
		}
	case "elect":
		protocolWeight = 1.05
		if in.Target == v.Self.ID {
			ownInfl = 0.80
			foodSec, survival, coop, fairness = 0.40, 0.45, 0.50, 0.55
		} else {
			t := agentTrust(in.Target, st.Memory)
			coop = (t - 0.35) * 0.9
			fairness = (t - 0.35) * 0.8
			survival = 0.25
			if prof, ok := st.Memory.SocialHistory[in.Target]; ok && prof.AllySupport > prof.OppCount {
				allyInfl = 0.40
			} else if ok && prof.OppCount > prof.AllySupport {
				oppInfl = 0.50
				constRisk += 0.15
			}
		}
	case "revoke":
		protocolWeight = 1.05
		t := agentTrust(in.Target, st.Memory)
		if t < 0.35 || st.CliqueBiasDetected > 0.5 {
			fairness, coop = 0.55, 0.40
		} else {
			fairness, coop = -0.50, -0.45
		}
	case "policy":
		switch in.Key {
		case "harvestOrder":
			if in.Rule.Mode == "ranked" {
				foodSec, fairness, coop = 0.45, 0.60, 0.45
			} else {
				fairness = -0.25
			}
		case "quota":
			if in.Rule.Mode == "limited" {
				foodSec, survival, fairness = 0.55*st.ResourceScarcity+0.15, 0.45, 0.50
			} else {
				foodSec, survival = -0.35, -0.30
			}
		case "tokenAllocation":
			if in.Rule.Mode == "restraint" || in.Rule.Mode == "participation" {
				coop, fairness = 0.40, 0.45
				ownInfl = 0.25
			} else {
				coop = 0.20
			}
		case "threshold":
			if in.Rule.Amount >= 0.5 && in.Rule.Amount <= 0.75 {
				fairness = 0.35
			} else if in.Rule.Amount > 0.85 {
				constRisk += 0.35 // Entrenchment violation penalty.
				fairness = -0.30
			}
		}
	case "repeal":
		fairness, coop = -0.20, -0.20
	}

	welfare := 0.30*foodSec + 0.25*survival + 0.25*coop + 0.20*fairness
	sponsorMult := 1.0 - 0.5*sponsorScore
	if welfare >= 0 {
		sponsorMult = 0.5 + 0.5*sponsorScore
	}

	politicalGain := 0.5*ownInfl + 0.3*allyInfl - 0.2*oppInfl
	baseValue := sponsorMult*welfare + 0.4*st.Identity.PoliticalAmbition*politicalGain*math.Max(0, welfare)
	return (protocolWeight * baseValue) - constRisk
}

func decideVoting(v View, st InternalState) Action {
	tokensLeft := v.Self.VotingTokens
	mindLeft := math.Max(0, v.Self.Mind-v.Self.Pledges["local"]-st.Memory.Params.MindReserve)
	if tokensLeft <= 0 || mindLeft < v.Settings.VoteCost {
		return Action{}
	}

	type voteCand struct {
		proposalID string
		choice     string
		tokens     int
		potential  float64
		efficiency float64
	}

	used := map[string]bool{}
	var votes []VoteChoice

	for tokensLeft > 0 && mindLeft >= v.Settings.VoteCost {
		var best *voteCand
		for _, p := range v.Proposals {
			if p.Status != "open" || p.Plot != v.Self.Plot || used[p.ID] {
				continue
			}
			motionVal := evaluateProposalInput(p.Input, p.Author, v, st)
			if math.Abs(motionVal) < 0.05 {
				continue
			}

			expectedAllyYes, expectedAllyNo := estimateAllyVotes(v, st)
			for _, choice := range []string{"yes", "no"} {
				// Only consider votes aligned with sign of motionVal.
				signedVal := motionVal
				if choice == "no" {
					signedVal = -motionVal
				}
				if signedVal <= 0 {
					continue
				}
				for k := 1; k <= tokensLeft; k++ {
					deltaP := changeInPassProb(p.Yes, p.No, p.Fraction, choice, k, expectedAllyYes, expectedAllyNo)
					mindPenalty := normalisedMindCost(v.Settings.VoteCost, mindLeft)
					tokenPenalty := 0.04 * float64(k)
					pot := deltaP*signedVal - mindPenalty - tokenPenalty
					if pot <= 0 {
						continue
					}
					eff := pot / (float64(k) + 1.0)
					if best == nil || eff > best.efficiency {
						best = &voteCand{
							proposalID: p.ID,
							choice:     choice,
							tokens:     k,
							potential:  pot,
							efficiency: eff,
						}
					}
				}
			}
		}

		if best == nil {
			break
		}
		votes = append(votes, VoteChoice{
			Proposal: best.proposalID,
			Choice:   best.choice,
			Tokens:   best.tokens,
		})
		used[best.proposalID] = true
		tokensLeft -= best.tokens
		mindLeft -= v.Settings.VoteCost
	}

	if len(votes) == 0 {
		return Action{}
	}
	return Action{OrderedVotes: votes}
}

func estimateAllyVotes(v View, st InternalState) (float64, float64) {
	if v.Self.Plot < 0 || v.Self.Plot >= len(v.Plots) {
		return 0, 0
	}
	allies := 0.0
	for _, rid := range v.Plots[v.Self.Plot].Residents {
		if rid == v.Self.ID {
			continue
		}
		if prof, ok := st.Memory.SocialHistory[rid]; ok && prof.AllySupport > prof.OppCount {
			allies += 1.0
		}
	}
	return allies * st.Memory.Params.AllyReliability, 0
}

func changeInPassProb(curYes, curNo int, frac float64, choice string, k int, allyYes, allyNo float64) float64 {
	if frac <= 0 {
		frac = 0.5
	}
	yesBefore := float64(curYes) + allyYes
	noBefore := float64(curNo) + allyNo
	pBefore := logisticPassProb(yesBefore, noBefore, frac)

	yesAfter, noAfter := yesBefore, noBefore
	if choice == "yes" {
		yesAfter += float64(k)
	} else {
		noAfter += float64(k)
	}
	pAfter := logisticPassProb(yesAfter, noAfter, frac)
	return math.Abs(pAfter - pBefore)
}

func logisticPassProb(yes, no, frac float64) float64 {
	total := yes + no
	if total <= 0 {
		return 0.5
	}
	margin := (yes / total) - frac
	return 1.0 / (1.0 + math.Exp(-6.0*margin))
}

// --- Phase: Transfers & Justice Orders ---

func decideTransfers(v View, st InternalState) Action {
	if v.Self.Plot < 0 || v.Self.Plot >= len(v.Plots) {
		return Action{}
	}
	a := Action{}
	pl := v.Plots[v.Self.Plot]

	// Justice: review SanctionCases if holding office.
	if justiceID, ok := pl.Roles["justice"]; ok && justiceID == v.Self.ID && len(v.SanctionCases) > 0 {
		c := v.SanctionCases[0]
		sanction := "warning"
		if prof, exists := st.Memory.SocialHistory[c.Target]; exists {
			if prof.OffenceFrequency > maxToleratedOffences && prof.Trustworthiness < 0.35 {
				sanction = "last_place"
			} else if c.Amount > v.Settings.DailyFood {
				sanction = "fine"
			}
		}
		a.Orders = []Order{{
			Kind:     "sanction",
			Plot:     pl.ID,
			Target:   c.Target,
			Evidence: c.Evidence,
			Sanction: sanction,
		}}
	}

	// Trade / Donations.
	tradeID, hasTrade := pl.Roles["trade"]
	if !hasTrade {
		return a
	}

	buffer := float64(v.Settings.DailyFood) * (1.0 + st.EnvironmentalRisk*st.Memory.Params.BufferDays)
	surplus := max(0, v.Self.Food-int(math.Ceil(buffer)))
	if surplus <= 0 {
		return a
	}

	if tradeID == v.Self.ID {
		// Prioritize blighted plots with an elected Trade representative.
		for _, other := range v.Plots {
			if other.ID == pl.ID || other.AidNeeded <= 0 {
				continue
			}
			if recipient, ok := other.Roles["trade"]; ok {
				amt := min(surplus, other.AidNeeded)
				if amt > 0 {
					a.Gift = &Offer{To: recipient, Amount: amt}
					recordTag(st.Memory, "relief_given")
					return a
				}
			}
		}
	} else {
		// Donate surplus to local Trade representative when any plot needs aid or trust in rep is healthy.
		anyBlight := false
		for _, other := range v.Plots {
			if other.AidNeeded > 0 {
				anyBlight = true
				break
			}
		}
		repTrust := agentTrust(tradeID, st.Memory)
		if anyBlight && repTrust >= 0.3 {
			capGap := max(0, v.Settings.RepresentativeCapacity)
			amt := surplus
			if capGap > 0 {
				amt = min(amt, capGap)
			}
			socialGain := repTrust*st.Identity.Reciprocity + st.Identity.CollectiveProsperity*0.5
			transferCost := float64(amt) / math.Max(1.0, float64(v.Self.Food))
			if socialGain-transferCost > 0 && amt > 0 {
				a.Donate = amt
				recordTag(st.Memory, "relief_given")
			}
		}
	}
	return a
}

// --- Phase: Eating & Thinking ---

func decideConsumption(v View, st InternalState) Action {
	foodAvail := v.Self.Food
	bestEat := 0
	if foodAvail > 0 {
		candidates := []int{
			0,
			min(foodAvail, v.Settings.DailyFood),
			min(foodAvail, int(math.Round(float64(v.Settings.DailyFood)*1.5))),
			foodAvail,
		}
		bestPotential := -math.MaxFloat64
		for _, amt := range candidates {
			immUtil := estimateFoodUtility(amt, v)
			saved := foodAvail - amt
			bufferVal := math.Min(1.0, float64(saved)/math.Max(1.0, float64(v.Settings.DailyFood*2))) *
				st.EnvironmentalRisk * (st.RemainingLifetime / st.TotalGenerationDays)
			potential := st.Identity.SelfPreservation*immUtil + st.Identity.LongTerm*bufferVal
			if potential > bestPotential {
				bestPotential = potential
				bestEat = amt
			}
		}
	}

	reserve := st.Memory.Params.MindReserve
	if v.Day >= v.Settings.Days {
		reserve = 0 // Spend remaining mind on the final day before meteor reset.
	}
	thinkAmt := math.Max(0, v.Self.Mind-v.Self.Pledges["local"]-reserve)
	return Action{Eat: bestEat, Think: round3(thinkAmt)}
}

// --- Phase: Month End (MAPE-K Analyse & Plan) ---

func evaluateAndAdaptMonthEnd(v View, m *Memory, id Identity) {
	stockRatio := 0.0
	if v.Self.Plot >= 0 && v.Self.Plot < len(v.Plots) {
		pl := v.Plots[v.Self.Plot]
		if pl.Stock != nil && pl.Capacity > 0 {
			stockRatio = clamp(float64(*pl.Stock)/float64(pl.Capacity), 0, 1)
		}
	}

	rec := SatisfactionRecord{
		Month:        v.Month,
		Score:        round3(v.Self.Score),
		ActiveDays:   v.Self.ActiveDays,
		Excluded:     !v.Self.Alive,
		PlotID:       v.Self.Plot,
		StockRatio:   round3(stockRatio),
		PoliticalMnd: round3(v.Self.PoliticalMind),
	}

	// Compute 3-month moving baseline before appending current month.
	history := m.PersonalHistory.PreviousSatisfaction
	baseline := 0.0
	hasBaseline := len(history) > 0
	if hasBaseline {
		start := max(0, len(history)-3)
		for i := start; i < len(history); i++ {
			baseline += history[i].Score
		}
		baseline /= float64(len(history) - start)
	}

	m.PersonalHistory.PreviousSatisfaction = append(m.PersonalHistory.PreviousSatisfaction, rec)

	if hasBaseline {
		for _, tag := range m.DayPlan.ActionTags {
			if rec.Score >= baseline {
				m.PersonalHistory.SuccessfulStrategies[tag]++
			} else {
				m.PersonalHistory.FailedStrategies[tag]++
			}
		}
	}

	// Adapt parameters slightly based on strategy outcomes.
	step := id.Adaptability * 0.05
	succGreedy := m.PersonalHistory.SuccessfulStrategies["greedy_harvest"]
	failGreedy := m.PersonalHistory.FailedStrategies["greedy_harvest"]
	if failGreedy > succGreedy {
		m.Params.HarvestLeeway = clamp(m.Params.HarvestLeeway-step, 0.85, 1.35)
	} else if succGreedy > failGreedy {
		m.Params.HarvestLeeway = clamp(m.Params.HarvestLeeway+step, 0.85, 1.35)
	}

	if !v.Self.Alive {
		m.Params.BufferDays = clamp(m.Params.BufferDays+0.15, 0.5, 2.5)
		m.IdentityDrift["self_preservation"] = clamp(m.IdentityDrift["self_preservation"]+0.02, -0.1, 0.1)
	} else if len(history) > 0 && rec.Score >= baseline {
		m.IdentityDrift["collective_prosperity"] = clamp(m.IdentityDrift["collective_prosperity"]+0.01, -0.1, 0.1)
	}

	m.Changed = true
}

// --- Helpers ---

func agentTrust(id int, m *Memory) float64 {
	if prof, ok := m.SocialHistory[id]; ok {
		return prof.Confidence*prof.Trustworthiness + (1.0-prof.Confidence)*0.5
	}
	return 0.5
}

func normalisedMindCost(cost, mindBudget float64) float64 {
	if mindBudget <= 0 {
		return 1.0
	}
	return clamp(cost/mindBudget, 0, 1) * 0.5
}

func recordTag(m *Memory, tag string) {
	for _, existing := range m.DayPlan.ActionTags {
		if existing == tag {
			return
		}
	}
	m.DayPlan.ActionTags = append(m.DayPlan.ActionTags, tag)
	m.Changed = true
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func sanitize(v, fallback float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	return v
}

func round3(v float64) float64 {
	return math.Round(v*1000.0) / 1000.0
}
