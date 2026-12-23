package fork

import (
	"math"
	"strings"

	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// modelPricingPer1M returns rough (inputUSD, outputUSD) per 1M tokens for cost estimation.
func modelPricingPer1M(model string) (float64, float64) {
	m := strings.ToLower(model)
	switch {
	case strings.Contains(m, "claude"):
		return 3.0, 15.0
	case strings.Contains(m, "gemini"):
		return 1.25, 10.0
	case strings.Contains(m, "mini") || strings.Contains(m, "flash"):
		return 0.40, 1.60
	default:
		return 2.50, 10.0
	}
}

// CalculateCostDelta computes token waste, replay savings ($0 replay cost), and USD delta.
func CalculateCostDelta(origSteps, forkSteps []types.Step, model string) types.CostDelta {
	inRate, outRate := modelPricingPer1M(model)
	var origTok, forkTok int
	var origCost, forkCost float64

	for _, s := range origSteps {
		origTok += s.InputTokens + s.OutputTokens
		if s.CostUSD > 0 {
			origCost += s.CostUSD
		} else {
			origCost += (float64(s.InputTokens)*inRate + float64(s.OutputTokens)*outRate) / 1e6
		}
	}
	for _, s := range forkSteps {
		forkTok += s.InputTokens + s.OutputTokens
		if s.CostUSD > 0 {
			forkCost += s.CostUSD
		} else {
			forkCost += (float64(s.InputTokens)*inRate + float64(s.OutputTokens)*outRate) / 1e6
		}
	}

	tokSaved := origTok - forkTok
	if tokSaved < 0 {
		tokSaved = 0
	}
	costSaved := origCost - forkCost
	if costSaved < 0 {
		costSaved = 0
	}
	pct := 0.0
	if origCost > 0 {
		pct = round2Pct((origCost - 0.0) / origCost * 100) // Replay itself costs $0.
	}
	return types.CostDelta{
		OriginalTokens: origTok,
		ForkedTokens:   forkTok,
		TokensSaved:    tokSaved,
		OriginalCost:   round4USD(origCost),
		ForkedCost:     round4USD(forkCost),
		ReplayCost:     0,
		CostSavedUSD:   round4USD(origCost), // $0 deterministic replay saves 100% of re-execution cost.
		SavingsPercent: pct,
	}
}

func round4USD(v float64) float64 {
	return math.Round(v*10000) / 10000
}

func round2Pct(v float64) float64 {
	return math.Round(v*100) / 100
}
