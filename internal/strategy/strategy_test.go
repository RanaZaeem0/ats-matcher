package strategy

import (
	"errors"
	"math"
	"testing"

	"ats-matcher/internal/model"
)

func TestWeightStrategies_Parameterized(t *testing.T) {
	tests := []struct {
		name        string
		role        model.RoleProfile
		wantErr     error
		wantWeights map[string]float64
	}{
		{
			name: "SoftwareEngineering weights",
			role: model.RoleSoftwareEngineering,
			wantWeights: map[string]float64{
				model.CategoryHardSkills:  0.40,
				model.CategoryKeywords:    0.30,
				model.CategoryActionVerbs: 0.20,
				model.CategoryFormatting:  0.10,
			},
		},
		{
			name: "DataScience weights",
			role: model.RoleDataScience,
			wantWeights: map[string]float64{
				model.CategoryKeywords:    0.40,
				model.CategoryHardSkills:  0.35,
				model.CategoryActionVerbs: 0.15,
				model.CategoryFormatting:  0.10,
			},
		},
		{
			name: "ProductManagement weights",
			role: model.RoleProductManagement,
			wantWeights: map[string]float64{
				model.CategoryActionVerbs: 0.40,
				model.CategoryKeywords:    0.30,
				model.CategoryFormatting:  0.15,
				model.CategoryHardSkills:  0.15,
			},
		},
		{
			name:    "Unknown role rejected",
			role:    model.RoleProfile("DevRel"),
			wantErr: model.ErrInvalidRole,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			strat, err := GetStrategy(tc.role)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error wrapping %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if strat.RoleName() != string(tc.role) {
				t.Fatalf("RoleName() = %q, want %q", strat.RoleName(), tc.role)
			}

			got := strat.Weights()
			if len(got) != len(tc.wantWeights) {
				t.Fatalf("weights count = %d, want %d", len(got), len(tc.wantWeights))
			}

			sum := 0.0
			for cat, expectedW := range tc.wantWeights {
				w, ok := got[cat]
				if !ok {
					t.Fatalf("missing category %q in strategy weights", cat)
				}
				if math.Abs(w-expectedW) > 1e-9 {
					t.Fatalf("weight[%s] = %.2f, want %.2f", cat, w, expectedW)
				}
				sum += w
			}

			if math.Abs(sum-1.0) > 1e-9 {
				t.Fatalf("weights sum = %.4f, want 1.0", sum)
			}
		})
	}
}
