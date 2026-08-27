package cost

import (
	"math"
	"testing"
)

func TestEstimateCost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		model        string
		in           int
		out          int
		cacheRead    int
		cacheWrite   int
		wantTotal    float64
		wantErr      bool
		wantModelKey string
	}{
		{
			name:         "gpt-4o one million in and out",
			model:        "gpt-4o",
			in:           1_000_000,
			out:          1_000_000,
			wantTotal:    12.50,
			wantModelKey: "gpt-4o",
		},
		{
			name:         "normalizes model case",
			model:        "GPT-4O",
			in:           1_000_000,
			out:          0,
			wantTotal:    2.50,
			wantModelKey: "gpt-4o",
		},
		{
			name:         "zero tokens",
			model:        "gemini-2.5-flash",
			in:           0,
			out:          0,
			wantTotal:    0,
			wantModelKey: "gemini-2.5-flash",
		},
		{
			name:    "unknown model",
			model:   "not-a-model",
			in:      10,
			out:     10,
			wantErr: true,
		},
		{
			name:    "negative input",
			model:   "gpt-4o",
			in:      -1,
			out:     0,
			wantErr: true,
		},
		{
			name:    "negative cache read",
			model:   "gpt-4o",
			in:      0,
			out:     0,
			cacheRead: -1,
			wantErr: true,
		},
		{
			name:    "negative cache write",
			model:   "gpt-4o",
			in:      0,
			out:     0,
			cacheWrite: -1,
			wantErr: true,
		},
		{
			name:         "gpt-4o with cache tokens",
			model:        "gpt-4o",
			in:           1_000_000,
			out:          1_000_000,
			cacheRead:    1_000_000,
			cacheWrite:   1_000_000,
			wantTotal:    16.25, // 2.50 + 10.00 + 1.25 + 2.50
			wantModelKey: "gpt-4o",
		},
		{
			name:         "claude-sonnet-4 with cache tokens",
			model:        "claude-sonnet-4",
			in:           1_000_000,
			out:          1_000_000,
			cacheRead:    1_000_000,
			cacheWrite:   1_000_000,
			wantTotal:    22.05, // 3.00 + 15.00 + 0.30 + 3.75
			wantModelKey: "claude-sonnet-4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := EstimateCost(tt.model, tt.in, tt.out, tt.cacheRead, tt.cacheWrite)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Model != tt.wantModelKey {
				t.Errorf("model = %q, want %q", got.Model, tt.wantModelKey)
			}
			if math.Abs(got.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("total = %v, want %v", got.TotalUSD, tt.wantTotal)
			}
		})
	}
}

func TestEstimateCostCacheFields(t *testing.T) {
	t.Parallel()
	est, err := EstimateCost("gpt-4o", 1_000_000, 0, 500_000, 200_000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if est.CacheReadTokens != 500_000 {
		t.Errorf("CacheReadTokens = %d, want 500000", est.CacheReadTokens)
	}
	if est.CacheWriteTokens != 200_000 {
		t.Errorf("CacheWriteTokens = %d, want 200000", est.CacheWriteTokens)
	}
	// cache_read: 500_000 / 1_000_000 * 1.25 = 0.625
	if math.Abs(est.CacheReadUSD-0.625) > 1e-9 {
		t.Errorf("CacheReadUSD = %v, want 0.625", est.CacheReadUSD)
	}
	// cache_write: 200_000 / 1_000_000 * 2.50 = 0.50
	if math.Abs(est.CacheWriteUSD-0.50) > 1e-9 {
		t.Errorf("CacheWriteUSD = %v, want 0.50", est.CacheWriteUSD)
	}
}

func TestEstimateAllModels(t *testing.T) {
	t.Parallel()
	estimates, err := EstimateAllModels(1_000_000, 1_000_000, 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(estimates) != len(KnownModels()) {
		t.Fatalf("got %d estimates, want %d", len(estimates), len(KnownModels()))
	}
	// Verify order matches KnownModels
	models := KnownModels()
	for i, est := range estimates {
		if est.Model != models[i] {
			t.Errorf("estimate[%d].Model = %q, want %q", i, est.Model, models[i])
		}
		if est.TotalUSD <= 0 {
			t.Errorf("estimate[%d].TotalUSD = %v, want > 0", i, est.TotalUSD)
		}
	}
}

func TestEstimateAllModelsNegativeTokens(t *testing.T) {
	t.Parallel()
	_, err := EstimateAllModels(-1, 0, 0, 0)
	if err == nil {
		t.Fatal("expected error for negative tokens, got nil")
	}
}

func TestKnownModelsNotEmpty(t *testing.T) {
	t.Parallel()
	if len(KnownModels()) == 0 {
		t.Fatal("KnownModels() is empty")
	}
}
