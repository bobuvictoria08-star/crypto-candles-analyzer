package analyzer

import (
	"errors"
	"math"
	"testing"
)

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name      string
		candles   []Candle
		wantErr   error
		wantCount int
		wantMin   float64
		wantMax   float64
		wantAvg   float64
		wantBull  int
		wantBear  int
		wantDoji  int
	}{
		{
			name:    "empty slice",
			candles: nil,
			wantErr: ErrEmptyCandles,
		},
		{
			name: "invalid candle range",
			candles: []Candle{
				{Open: 100, High: 95, Low: 90, Close: 92},
			},
			wantErr: ErrInvalidCandle,
		},
		{
			name: "mixed candles with doji and duplicate close",
			candles: []Candle{
				{Open: 100, High: 110, Low: 98, Close: 105},
				{Open: 105, High: 112, Low: 102, Close: 105},
				{Open: 105, High: 108, Low: 99, Close: 101},
			},
			wantCount: 3,
			wantMin:   98,
			wantMax:   112,
			wantAvg:   103.66666666666667,
			wantBull:  1,
			wantBear:  1,
			wantDoji:  1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Analyze(tc.candles)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Count != tc.wantCount || got.BullishCount != tc.wantBull || got.BearishCount != tc.wantBear || got.DojiCount != tc.wantDoji {
				t.Fatalf("unexpected counts: %+v", got)
			}
			if math.Abs(got.MinLow-tc.wantMin) > 1e-9 || math.Abs(got.MaxHigh-tc.wantMax) > 1e-9 || math.Abs(got.AvgClose-tc.wantAvg) > 1e-9 {
				t.Fatalf("unexpected metrics: %+v", got)
			}
		})
	}
}
