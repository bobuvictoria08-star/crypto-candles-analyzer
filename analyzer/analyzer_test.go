package analyzer

import (
	"math"
	"testing"
)

func TestNewCandleSeriesTable(t *testing.T) {
	tests := []struct {
		name    string
		subject string
		values  []float64
		wantErr bool
	}{
		{name: "valid set", subject: "BTC-USD", values: []float64{10000, 20000, 40000, 70000, 100000}},
		{name: "category boundaries", subject: "ETH-USD", values: []float64{10000, 39999.99, 40000, 69999.99, 70000, 99999.99, 100000}},
		{name: "no repeats", subject: "BTC-USD", values: []float64{28450.25, 52400.80, 78250.45, 126800.10, 130000}},
		{name: "repeats", subject: "BTC-USD", values: []float64{28450.25, 52400.80, 28450.25, 126800.10, 52400.80}},
		{name: "empty", subject: "BTC-USD", values: []float64{}, wantErr: true},
		{name: "insufficient", subject: "BTC-USD", values: []float64{10000, 20000, 30000, 40000}, wantErr: true},
		{name: "below range", subject: "BTC-USD", values: []float64{9999.99, 20000, 30000, 40000, 50000}, wantErr: true},
		{name: "above range", subject: "BTC-USD", values: []float64{10000, 20000, 30000, 40000, 150000.01}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewCandleSeries(tt.subject, tt.values)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NewCandleSeries(%q, %v): expected error, got nil", tt.subject, tt.values)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewCandleSeries(%q, %v): expected no error, got %v", tt.subject, tt.values, err)
			}
			if got == nil {
				t.Fatalf("NewCandleSeries(%q, %v): expected series, got nil", tt.subject, tt.values)
			}
		})
	}
}

func TestCandleSeriesAnalyze(t *testing.T) {
	tests := []struct {
		name             string
		values           []float64
		wantCategories   []int
		wantRepeated     []float64
		wantFrequency    map[float64]int
		wantSum          float64
		wantMin          float64
		wantMax          float64
		wantAvg          float64
		wantRisesFallsEq [3]int
	}{
		{
			name:             "category boundaries",
			values:           []float64{10000, 39999.99, 40000, 69999.99, 70000, 99999.99, 100000},
			wantCategories:   []int{2, 2, 2, 1},
			wantRepeated:     nil,
			wantFrequency:    map[float64]int{10000: 1, 39999.99: 1, 40000: 1, 69999.99: 1, 70000: 1, 99999.99: 1, 100000: 1},
			wantSum:          429999.97,
			wantMin:          10000,
			wantMax:          100000,
			wantAvg:          61428.56714285714,
			wantRisesFallsEq: [3]int{6, 0, 0},
		},
		{
			name:             "with repeats",
			values:           []float64{28450.25, 52400.80, 28450.25, 52400.80, 52400.80},
			wantCategories:   []int{2, 3, 0, 0},
			wantRepeated:     []float64{28450.25, 52400.80},
			wantFrequency:    map[float64]int{28450.25: 2, 52400.80: 3},
			wantSum:          214102.90,
			wantMin:          28450.25,
			wantMax:          52400.80,
			wantAvg:          42820.58,
			wantRisesFallsEq: [3]int{2, 1, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series, err := NewCandleSeries("BTC-USD", tt.values)
			if err != nil {
				t.Fatalf("NewCandleSeries: expected no error, got %v", err)
			}
			got, err := series.Analyze()
			if err != nil {
				t.Fatalf("Analyze: expected no error, got %v", err)
			}

			if got.Statistics.Count != len(tt.values) {
				t.Errorf("Statistics.Count: expected %d, got %d", len(tt.values), got.Statistics.Count)
			}
			if got.Statistics.Min != tt.wantMin {
				t.Errorf("Statistics.Min: expected %v, got %v", tt.wantMin, got.Statistics.Min)
			}
			if got.Statistics.Max != tt.wantMax {
				t.Errorf("Statistics.Max: expected %v, got %v", tt.wantMax, got.Statistics.Max)
			}
			if math.Abs(got.Statistics.Sum-tt.wantSum) > 1e-9 {
				t.Errorf("Statistics.Sum: expected %v, got %v", tt.wantSum, got.Statistics.Sum)
			}
			if math.Abs(got.Statistics.Avg-tt.wantAvg) > 1e-9 {
				t.Errorf("Statistics.Avg: expected %v, got %v", tt.wantAvg, got.Statistics.Avg)
			}
			for i, want := range tt.wantCategories {
				if got.Categories[i].Count != want {
					t.Errorf("Categories[%d].Count: expected %d, got %d", i, want, got.Categories[i].Count)
				}
			}

			repeated := make([]float64, len(got.Repeated))
			for i, item := range got.Repeated {
				repeated[i] = item.Value
			}
			if len(repeated) != len(tt.wantRepeated) {
				t.Fatalf("Repeated: expected %v, got %v", tt.wantRepeated, repeated)
			}
			for i := range repeated {
				if repeated[i] != tt.wantRepeated[i] {
					t.Errorf("Repeated[%d]: expected %v, got %v", i, tt.wantRepeated[i], repeated[i])
				}
			}
			for _, item := range got.Frequencies {
				want, ok := tt.wantFrequency[item.Value]
				if !ok {
					t.Errorf("Frequency[%v]: unexpected value", item.Value)
					continue
				}
				if item.Count != want {
					t.Errorf("Frequency[%v]: expected %d, got %d", item.Value, want, item.Count)
				}
			}
			if [3]int{got.Rises, got.Falls, got.Equal} != tt.wantRisesFallsEq {
				t.Errorf("Rises/Falls/Equal: expected %v, got %v", tt.wantRisesFallsEq, [3]int{got.Rises, got.Falls, got.Equal})
			}
		})
	}
}
