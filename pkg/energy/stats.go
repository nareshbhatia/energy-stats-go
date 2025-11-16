package energy

import (
	"math"
	"sort"
	"time"
)

// DailyUsage represents electricity usage for a single appliance on a single day
type DailyUsage struct {
	Appliance string    `json:"appliance"`
	Date      time.Time `json:"date"`
	Usage     float64   `json:"usage"` // kWh
}

// UsageData represents the input data structure containing daily usage records
type UsageData struct {
	DailyUsage []DailyUsage `json:"daily_usage"`
}

// ApplianceStats represents statistics for a single appliance over the covered period
type ApplianceStats struct {
	Appliance    string  `json:"appliance"`
	TotalUsage   float64 `json:"total_usage"`   // Total kWh over the period
	AverageUsage float64 `json:"average_usage"` // Average daily kWh
	MinUsage     float64 `json:"min_usage"`     // Minimum daily kWh
	MaxUsage     float64 `json:"max_usage"`     // Maximum daily kWh
	DaysCount    int     `json:"days_count"`    // Number of days with data
}

// StatsResult represents the output containing statistics for all appliances
type StatsResult struct {
	PeriodStart time.Time        `json:"period_start"`
	PeriodEnd   time.Time        `json:"period_end"`
	Stats       []ApplianceStats `json:"stats"`
}

// GetUsageStats calculates statistics for energy usage by appliance over the covered period
func GetUsageStats(data UsageData) StatsResult {
	if len(data.DailyUsage) == 0 {
		return StatsResult{
			Stats: []ApplianceStats{},
		}
	}

	// Group usage by appliance
	applianceMap := make(map[string][]float64)
	var minDate, maxDate time.Time
	first := true

	for _, usage := range data.DailyUsage {
		if first {
			minDate = usage.Date
			maxDate = usage.Date
			first = false
		} else {
			if usage.Date.Before(minDate) {
				minDate = usage.Date
			}
			if usage.Date.After(maxDate) {
				maxDate = usage.Date
			}
		}
		applianceMap[usage.Appliance] = append(applianceMap[usage.Appliance], usage.Usage)
	}

	// Calculate statistics for each appliance
	stats := make([]ApplianceStats, 0, len(applianceMap))
	for appliance, usages := range applianceMap {
		stat := calculateApplianceStats(appliance, usages)
		stats = append(stats, stat)
	}

	// Sort stats by appliance name for deterministic output
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Appliance < stats[j].Appliance
	})

	return StatsResult{
		PeriodStart: minDate,
		PeriodEnd:   maxDate,
		Stats:       stats,
	}
}

// calculateApplianceStats calculates statistics for a single appliance
func calculateApplianceStats(appliance string, usages []float64) ApplianceStats {
	if len(usages) == 0 {
		return ApplianceStats{
			Appliance: appliance,
		}
	}

	var total float64
	minUsage := math.MaxFloat64
	maxUsage := -math.MaxFloat64

	for _, usage := range usages {
		total += usage
		if usage < minUsage {
			minUsage = usage
		}
		if usage > maxUsage {
			maxUsage = usage
		}
	}

	avgUsage := total / float64(len(usages))

	return ApplianceStats{
		Appliance:    appliance,
		TotalUsage:   roundToTwoDecimals(total),
		AverageUsage: roundToTwoDecimals(avgUsage),
		MinUsage:     roundToTwoDecimals(minUsage),
		MaxUsage:     roundToTwoDecimals(maxUsage),
		DaysCount:    len(usages),
	}
}

// roundToTwoDecimals rounds a float64 to 2 decimal places
func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}
