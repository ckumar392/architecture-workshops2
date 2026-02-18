package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/infobloxopen/architecture-workshops2/pkg/driver"
	"github.com/infobloxopen/architecture-workshops2/pkg/report"
)

func main() {
	if len(os.Args) < 3 || os.Args[1] != "run" {
		fmt.Fprintln(os.Stderr, "usage: driver run <scenario>")
		fmt.Fprintln(os.Stderr, "scenarios: timeouts, tx, bulkheads, autoscale")
		os.Exit(1)
	}
	scenarioName := os.Args[2]
	scenario, ok := driver.Registry[scenarioName]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown scenario: %s\n", scenarioName)
		fmt.Fprintln(os.Stderr, "available: timeouts, tx, bulkheads, autoscale")
		os.Exit(1)
	}

	fmt.Printf("==> Running scenario: %s\n", scenario.Name)
	fmt.Printf("    %s\n", scenario.Description)
	fmt.Printf("    Target: %s\n", scenario.TargetURL)
	fmt.Printf("    RPS: %d, Duration: %s\n", scenario.RPS, scenario.Duration)
	fmt.Println()

	runner := driver.NewRunner(driver.RunConfig{
		TargetURL:   scenario.TargetURL,
		Method:      scenario.Method,
		Body:        scenario.Body,
		RPS:         scenario.RPS,
		Duration:    scenario.Duration,
		Concurrency: scenario.Concurrency,
	})

	ctx := context.Background()
	runData := runner.Run(ctx)

	// Score the run
	score, scoreLine := driver.Score(runData, scenario)
	runData.Score = score
	runData.ScoreLine = scoreLine

	// Generate report
	reportsDir := "reports"
	reportPath, err := report.Generate(runData, reportsDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error generating report: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Printf("SCORE: %d/100\n", score)
	fmt.Printf("Report: %s\n", reportPath)

	// Auto-open on Mac
	if runtime.GOOS == "darwin" {
		exec.Command("open", reportPath).Start()
	}
}
