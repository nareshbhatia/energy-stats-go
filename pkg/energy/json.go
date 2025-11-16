package energy

import (
	"encoding/json"
	"os"
	"time"
)

// ReadUsageDataFromFile reads daily usage data from a JSON file
func ReadUsageDataFromFile(filename string) (*UsageData, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var usageData UsageData
	if err := json.Unmarshal(data, &usageData); err != nil {
		return nil, err
	}

	return &usageData, nil
}

// WriteStatsToFile writes statistics to a JSON file
func WriteStatsToFile(filename string, stats StatsResult) error {
	data, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// DailyUsageJSON is a helper struct for JSON unmarshaling with custom date format
type DailyUsageJSON struct {
	Appliance string  `json:"appliance"`
	Date      string  `json:"date"` // ISO 8601 format: "2006-01-02"
	Usage     float64 `json:"usage"`
}

// UsageDataJSON represents the JSON structure for input data
type UsageDataJSON struct {
	DailyUsage []DailyUsageJSON `json:"daily_usage"`
}

// UnmarshalJSON implements custom JSON unmarshaling for UsageData
func (u *UsageData) UnmarshalJSON(data []byte) error {
	var jsonData UsageDataJSON
	if err := json.Unmarshal(data, &jsonData); err != nil {
		return err
	}

	u.DailyUsage = make([]DailyUsage, len(jsonData.DailyUsage))
	for i, item := range jsonData.DailyUsage {
		date, err := time.Parse("2006-01-02", item.Date)
		if err != nil {
			return err
		}
		u.DailyUsage[i] = DailyUsage{
			Appliance: item.Appliance,
			Date:      date,
			Usage:     item.Usage,
		}
	}

	return nil
}

// MarshalJSON implements custom JSON marshaling for UsageData
func (u UsageData) MarshalJSON() ([]byte, error) {
	jsonData := UsageDataJSON{
		DailyUsage: make([]DailyUsageJSON, len(u.DailyUsage)),
	}
	for i, item := range u.DailyUsage {
		jsonData.DailyUsage[i] = DailyUsageJSON{
			Appliance: item.Appliance,
			Date:      item.Date.Format("2006-01-02"),
			Usage:     item.Usage,
		}
	}
	return json.Marshal(jsonData)
}

// MarshalJSON implements custom JSON marshaling for StatsResult
func (s StatsResult) MarshalJSON() ([]byte, error) {
	type StatsResultJSON struct {
		PeriodStart string           `json:"period_start"`
		PeriodEnd   string           `json:"period_end"`
		Stats       []ApplianceStats `json:"stats"`
	}

	jsonData := StatsResultJSON{
		PeriodStart: s.PeriodStart.Format("2006-01-02"),
		PeriodEnd:   s.PeriodEnd.Format("2006-01-02"),
		Stats:       s.Stats,
	}

	return json.Marshal(jsonData)
}
