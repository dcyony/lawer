package casepkg

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// parseAgencyFeeRate converts percentage input to decimal fraction for storage.
// Examples: "5%" -> 0.05, "5.5%" -> 0.055, "5" -> 0.05, "0.05" -> 0.05.
func parseAgencyFeeRate(raw string) (float64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("empty rate")
	}

	hasPercent := strings.HasSuffix(s, "%")
	if hasPercent {
		s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
		if s == "" {
			return 0, fmt.Errorf("invalid rate")
		}
	}

	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid rate")
	}
	if v < 0 {
		return 0, fmt.Errorf("invalid rate")
	}

	if hasPercent || v > 1 {
		return v / 100, nil
	}
	return v, nil
}

// formatAgencyFeeRatePercent renders stored decimal as percentage text.
func formatAgencyFeeRatePercent(rate float64) string {
	pct := rate * 100
	text := strconv.FormatFloat(pct, 'f', -1, 64)
	return text + "%"
}

// AgencyFeeRateInput accepts JSON number or percentage string (e.g. "5%") for API requests.
type AgencyFeeRateInput struct {
	Value *float64
}

func (a *AgencyFeeRateInput) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var num float64
	if err := json.Unmarshal(data, &num); err == nil {
		v := num
		if num > 1 {
			v = num / 100
		}
		a.Value = &v
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("invalid rate")
	}
	v, err := parseAgencyFeeRate(s)
	if err != nil {
		return err
	}
	a.Value = &v
	return nil
}
