package analyzer

import (
	"math"
	"testing"
)

func TestNewPopulationSeries_Validation(t *testing.T) {
	tests := []struct {
		name    string
		subject string
		values  []int
		wantErr bool
	}{
		{
			name:    "valid minimum count and boundary values",
			subject: "Ukraine",
			values:  []int{500, 5000, 25000, 60000, 100000},
			wantErr: false,
		},
		{
			name:    "valid maximum count",
			subject: "Test Region",
			values:  make([]int, MaxCount),
			wantErr: false,
		},
		{
			name:    "empty subject",
			subject: "   ",
			values:  []int{1000, 2000, 3000, 4000, 5000},
			wantErr: true,
		},
		{
			name:    "count below minimum",
			subject: "Ukraine",
			values:  []int{1000, 2000, 3000, 4000},
			wantErr: true,
		},
		{
			name:    "count above maximum",
			subject: "Ukraine",
			values:  make([]int, MaxCount+1),
			wantErr: true,
		},
		{
			name:    "value below min population",
			subject: "Ukraine",
			values:  []int{499, 1000, 2000, 3000, 4000},
			wantErr: true,
		},
		{
			name:    "value above max population",
			subject: "Ukraine",
			values:  []int{100001, 1000, 2000, 3000, 4000},
			wantErr: true,
		},
	}

	for i := range tests {
		if tests[i].name == "valid maximum count" {
			for j := range tests[i].values {
				tests[i].values[j] = 10000
			}
		}
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewPopulationSeries(tc.subject, tc.values)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if series.Subject() == "" {
				t.Fatalf("expected non-empty subject")
			}
		})
	}
}

func TestPopulationSeries_Analyze(t *testing.T) {
	tests := []struct {
		name           string
		subject        string
		values         []int
		wantMin        PopulationSample
		wantMax        PopulationSample
		wantSum        int
		wantAvg        float64
		wantCategories []int
		wantDuplicates []DuplicateStat
	}{
		{
			name:           "mixed categories and ordered duplicates",
			subject:        "Country A",
			values:         []int{5000, 12000, 5000, 70000, 30000, 12000},
			wantMin:        5000,
			wantMax:        70000,
			wantSum:        134000,
			wantAvg:        134000.0 / 6.0,
			wantCategories: []int{2, 2, 1, 1},
			wantDuplicates: []DuplicateStat{
				{Value: 5000, Count: 2},
				{Value: 12000, Count: 2},
			},
		},
		{
			name:           "boundary thresholds across all four categories",
			subject:        "Country B",
			values:         []int{500, 5000, 5001, 25000, 25001, 60000, 60001},
			wantMin:        500,
			wantMax:        60001,
			wantSum:        180503,
			wantAvg:        180503.0 / 7.0,
			wantCategories: []int{2, 2, 2, 1},
			wantDuplicates: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewPopulationSeries(tc.subject, tc.values)
			if err != nil {
				t.Fatalf("unexpected error creating series: %v", err)
			}

			report := series.Analyze()
			if report.Count != len(tc.values) {
				t.Fatalf("got count %d, want %d", report.Count, len(tc.values))
			}
			if report.Min != tc.wantMin {
				t.Fatalf("got min %d, want %d", report.Min, tc.wantMin)
			}
			if report.Max != tc.wantMax {
				t.Fatalf("got max %d, want %d", report.Max, tc.wantMax)
			}
			if report.Sum != tc.wantSum {
				t.Fatalf("got sum %d, want %d", report.Sum, tc.wantSum)
			}
			if math.Abs(report.Average-tc.wantAvg) > 1e-6 {
				t.Fatalf("got avg %f, want %f", report.Average, tc.wantAvg)
			}
			if len(report.Categories) != 4 {
				t.Fatalf("got %d categories, want 4", len(report.Categories))
			}
			for i, wantC := range tc.wantCategories {
				if report.Categories[i].Count != wantC {
					t.Fatalf("category %d (%s): got %d, want %d", i, report.Categories[i].Name, report.Categories[i].Count, wantC)
				}
			}
			if len(report.Duplicates) != len(tc.wantDuplicates) {
				t.Fatalf("got %d duplicates, want %d", len(report.Duplicates), len(tc.wantDuplicates))
			}
			for i, wantD := range tc.wantDuplicates {
				if report.Duplicates[i] != wantD {
					t.Fatalf("duplicate %d: got %+v, want %+v", i, report.Duplicates[i], wantD)
				}
			}
		})
	}
}
