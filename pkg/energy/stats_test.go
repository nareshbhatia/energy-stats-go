package energy

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUsageStats(t *testing.T) {
	// Create test data
	testData := UsageData{
		DailyUsage: []DailyUsage{
			{Appliance: "Refrigerator", Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Usage: 1.5},
			{Appliance: "Refrigerator", Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Usage: 1.6},
			{Appliance: "Refrigerator", Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), Usage: 1.4},
			{Appliance: "Washing Machine", Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Usage: 2.1},
			{Appliance: "Washing Machine", Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Usage: 0.0},
		},
	}

	// Calculate stats
	stats := GetUsageStats(testData)

	// Verify period
	expectedStart := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	expectedEnd := time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC)
	assert.True(t, stats.PeriodStart.Equal(expectedStart), "Period start should match")
	assert.True(t, stats.PeriodEnd.Equal(expectedEnd), "Period end should match")

	// Verify number of appliances
	assert.Len(t, stats.Stats, 2, "Should have 2 appliances")

	// Verify Refrigerator stats
	var fridgeStats *ApplianceStats
	for i := range stats.Stats {
		if stats.Stats[i].Appliance == "Refrigerator" {
			fridgeStats = &stats.Stats[i]
			break
		}
	}
	require.NotNil(t, fridgeStats, "Refrigerator stats should be found")
	assert.Equal(t, 4.5, fridgeStats.TotalUsage, "Total usage should match")
	assert.Equal(t, 1.5, fridgeStats.AverageUsage, "Average usage should match")
	assert.Equal(t, 1.4, fridgeStats.MinUsage, "Min usage should match")
	assert.Equal(t, 1.6, fridgeStats.MaxUsage, "Max usage should match")
	assert.Equal(t, 3, fridgeStats.DaysCount, "Days count should match")

	// Verify Washing Machine stats
	var washerStats *ApplianceStats
	for i := range stats.Stats {
		if stats.Stats[i].Appliance == "Washing Machine" {
			washerStats = &stats.Stats[i]
			break
		}
	}
	require.NotNil(t, washerStats, "Washing Machine stats should be found")
	assert.Equal(t, 0.0, washerStats.MinUsage, "Min usage should be 0.0")
}

func TestGetUsageStatsEmpty(t *testing.T) {
	emptyData := UsageData{
		DailyUsage: []DailyUsage{},
	}

	stats := GetUsageStats(emptyData)

	assert.Empty(t, stats.Stats, "Stats should be empty for empty data")
}
