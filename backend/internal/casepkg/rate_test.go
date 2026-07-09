package casepkg

import "testing"

func TestParseAgencyFeeRate(t *testing.T) {
	tests := []struct {
		input string
		want  float64
	}{
		{"5%", 0.05},
		{"5.5%", 0.055},
		{"5", 0.05},
		{"0.05", 0.05},
		{" 10% ", 0.1},
	}
	for _, tt := range tests {
		got, err := parseAgencyFeeRate(tt.input)
		if err != nil {
			t.Fatalf("parseAgencyFeeRate(%q) error: %v", tt.input, err)
		}
		if got != tt.want {
			t.Fatalf("parseAgencyFeeRate(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
