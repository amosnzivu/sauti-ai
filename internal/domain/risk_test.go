package domain

import "testing"

func TestRiskLevel(t *testing.T) {
	tests := []struct {
		score int
		want  string
	}{
		{0, "low"},
		{30, "low"},
		{31, "medium"},
		{60, "medium"},
		{61, "high"},
		{80, "high"},
		{81, "critical"},
		{100, "critical"},
	}

	for _, tt := range tests {
		if got := RiskLevel(tt.score); got != tt.want {
			t.Fatalf("RiskLevel(%d) = %q, want %q", tt.score, got, tt.want)
		}
	}
}
