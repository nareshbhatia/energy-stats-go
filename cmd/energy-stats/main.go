package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/nareshbhatia/energy-usage-go/pkg/energy"
)

func main() {
	inputFile := flag.String("input", "data/usage.json", "Path to input JSON file with daily usage data")
	outputFile := flag.String("output", "data/stats.json", "Path to output JSON file for statistics")
	flag.Parse()

	// Read usage data from file
	usageData, err := energy.ReadUsageDataFromFile(*inputFile)
	if err != nil {
		log.Fatalf("Error reading input file: %v", err)
	}

	// Calculate statistics
	stats := energy.GetUsageStats(*usageData)

	// Write statistics to file
	if err := energy.WriteStatsToFile(*outputFile, stats); err != nil {
		log.Fatalf("Error writing output file: %v", err)
	}

	fmt.Printf("Successfully processed %d usage records\n", len(usageData.DailyUsage))
	fmt.Printf("Generated statistics for %d appliances\n", len(stats.Stats))
	fmt.Printf("Period: %s to %s\n", stats.PeriodStart.Format("2006-01-02"), stats.PeriodEnd.Format("2006-01-02"))
	fmt.Printf("Statistics written to: %s\n", *outputFile)
}
