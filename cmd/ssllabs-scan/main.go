package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"ssllabs-scan-go/internal/report"
	"ssllabs-scan-go/internal/ssllabs"
)

func main() {
	domain := flag.String("domain", "", "Domain to scan (e.g. google.com)")
	timeout := flag.Duration("timeout", 5*time.Minute, "Max total time (e.g. 8m)")
	poll := flag.Duration("poll", 15*time.Second, "Polling interval (e.g. 15s)")
	flag.Parse()

	if *domain == "" {
		fmt.Fprintln(os.Stderr, "ERROR: -domain is required")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client := ssllabs.NewClient()

	// PRIMERA PETICIÓN: iniciar análisis
	_, parsed, err := client.AnalyzeRaw(ctx, *domain, ssllabs.AnalyzeOptions{
		StartNew:   true,
		PublishOff: true,
	})
	fmt.Print("[*] START NEW SCAN - ")

	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR calling API (startNew):", err)
		os.Exit(1)
	}

	fmt.Printf("STATUS: %s | host=%s | endpoints=%d\n", parsed.Status, parsed.Host, len(parsed.Endpoints))

	// 2) POLLING
	count := 1
	ticker := time.NewTicker(*poll)
	defer ticker.Stop()

	for {
		if parsed.Status == "READY" || parsed.Status == "ERROR" {
			fmt.Println("Finished with status:", parsed.Status)

			if parsed.Status == "READY" {
				fullRaw, _, fullErr := client.AnalyzeRaw(ctx, *domain, ssllabs.AnalyzeOptions{
					All:        true,
					FromCache:  true,
					PublishOff: true,
				})

				if fullErr != nil {
					fmt.Fprintln(os.Stderr, "ERROR fetching full report:", fullErr)
					return
				}

				rep, repErr := report.FromSSLLabsFullJSON(fullRaw)
				if repErr != nil {
					fmt.Fprintln(os.Stderr, "ERROR building report:", repErr)
				} else {
					fmt.Print(rep.String())
				}
			}

			return
		}

		select {
		case <-ctx.Done():
			fmt.Fprintln(os.Stderr, "ERROR: global timeout reached:", ctx.Err())
			os.Exit(1)

		case <-ticker.C:
			_, parsed, err = client.AnalyzeRaw(ctx, *domain, ssllabs.AnalyzeOptions{
				PublishOff: true,
			})
			fmt.Printf("[%d] POLL SCAN - ", count)
			count += 1

			if err != nil {
				fmt.Fprintln(os.Stderr, "ERROR polling API:", err)
				continue
			}

			fmt.Printf("STATUS: %s | host=%s | endpoints=%d\n", parsed.Status, parsed.Host, len(parsed.Endpoints))
		}
	}
}
