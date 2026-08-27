package cost

import (
	"fmt"
	"strings"
)

// Prices are illustrative USD per 1M tokens. Keep this table as the single
// source of truth for known models.
var catalog = map[string]ModelPrice{
	"gpt-4o": {
		InputPerMillion:      2.50,
		OutputPerMillion:     10.00,
		CacheReadPerMillion:  1.25,
		CacheWritePerMillion: 2.50,
	},
	"claude-sonnet-4": {
		InputPerMillion:      3.00,
		OutputPerMillion:     15.00,
		CacheReadPerMillion:  0.30,
		CacheWritePerMillion: 3.75,
	},
	"gemini-2.5-flash": {
		InputPerMillion:      0.15,
		OutputPerMillion:     0.60,
		CacheReadPerMillion:  0.0375,
		CacheWritePerMillion: 1.00,
	},
}

// ModelPrice is USD per million input/output/cache tokens.
type ModelPrice struct {
	InputPerMillion      float64
	OutputPerMillion     float64
	CacheReadPerMillion  float64
	CacheWritePerMillion float64
}

// Estimate is the cost of a single request in USD.
type Estimate struct {
	Model            string
	InputTokens      int
	OutputTokens     int
	CacheReadTokens  int
	CacheWriteTokens int
	InputUSD         float64
	OutputUSD        float64
	CacheReadUSD     float64
	CacheWriteUSD    float64
	TotalUSD         float64
}

// KnownModels returns catalog keys in a stable order.
func KnownModels() []string {
	return []string{"gpt-4o", "claude-sonnet-4", "gemini-2.5-flash"}
}

// EstimateCost computes USD cost for a model and token counts.
func EstimateCost(model string, inputTokens, outputTokens, cacheReadTokens, cacheWriteTokens int) (Estimate, error) {
	if inputTokens < 0 || outputTokens < 0 || cacheReadTokens < 0 || cacheWriteTokens < 0 {
		return Estimate{}, fmt.Errorf("token counts must be >= 0")
	}
	key := strings.ToLower(strings.TrimSpace(model))
	price, ok := catalog[key]
	if !ok {
		return Estimate{}, fmt.Errorf("unknown model %q (known: %s)", model, strings.Join(KnownModels(), ", "))
	}
	in := float64(inputTokens) / 1_000_000 * price.InputPerMillion
	out := float64(outputTokens) / 1_000_000 * price.OutputPerMillion
	cr := float64(cacheReadTokens) / 1_000_000 * price.CacheReadPerMillion
	cw := float64(cacheWriteTokens) / 1_000_000 * price.CacheWritePerMillion
	return Estimate{
		Model:            key,
		InputTokens:      inputTokens,
		OutputTokens:     outputTokens,
		CacheReadTokens:  cacheReadTokens,
		CacheWriteTokens: cacheWriteTokens,
		InputUSD:         in,
		OutputUSD:        out,
		CacheReadUSD:     cr,
		CacheWriteUSD:    cw,
		TotalUSD:         in + out + cr + cw,
	}, nil
}

// EstimateAllModels computes costs for all known models with the given token counts.
func EstimateAllModels(inputTokens, outputTokens, cacheReadTokens, cacheWriteTokens int) ([]Estimate, error) {
	models := KnownModels()
	estimates := make([]Estimate, 0, len(models))
	for _, m := range models {
		est, err := EstimateCost(m, inputTokens, outputTokens, cacheReadTokens, cacheWriteTokens)
		if err != nil {
			return nil, err
		}
		estimates = append(estimates, est)
	}
	return estimates, nil
}
