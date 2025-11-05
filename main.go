package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github-due-diligence-collector/internal/collector"
	"github-due-diligence-collector/internal/github"
	"github-due-diligence-collector/internal/report"
)

func main() {
	username := flag.String("user", "", "GitHub username to analyze (required)")
	token := flag.String("token", "", "GitHub personal access token (optional, for higher rate limits)")
	outputFile := flag.String("output", "", "Output Excel file path (default: <username>-due-diligence.xlsx)")

	flag.Parse()

	if *username == "" {
		fmt.Fprintf(os.Stderr, "Error: -user flag is required\n")
		flag.Usage()
		os.Exit(1)
	}

	// Set default output file if not specified
	if *outputFile == "" {
		currentDate := time.Now().Format("2006-01-02")
		*outputFile = fmt.Sprintf("%s-%s-due-diligence.xlsx", currentDate, *username)
	}

	fmt.Printf("Collecting due diligence for GitHub user: %s\n", *username)
	fmt.Printf("Output file: %s\n\n", *outputFile)

	// Create GitHub client
	ghClient := github.NewClient(*token)

	// Create collector
	col := collector.New(ghClient)

	// Collect due diligence information
	dd, err := col.Collect(*username)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error collecting data: %v\n", err)
		os.Exit(1)
	}

	// Generate Excel report
	generator := report.NewExcelGenerator(*outputFile)
	if err := generator.Generate(dd); err != nil {
		fmt.Fprintf(os.Stderr, "Error generating report: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✓ Report generated successfully: %s\n", *outputFile)
}
