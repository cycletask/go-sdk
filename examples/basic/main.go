// Package main demonstrates basic usage of the CycleTask Go SDK.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	cycletask "github.com/cycletask/go-sdk"
)

func main() {
	apiKey := os.Getenv("CYCLETASK_API_KEY")
	if apiKey == "" {
		log.Fatal("CYCLETASK_API_KEY environment variable is required")
	}

	// Create client with options.
	client := cycletask.New(apiKey,
		cycletask.WithTimeout(15*time.Second),
		cycletask.WithMaxRetries(3),
	)

	ctx := context.Background()

	// --- Public status (no auth required) ---
	fmt.Println("=== Service Status ===")
	status, err := client.Status.Get(ctx)
	if err != nil {
		log.Printf("Failed to get status: %v", err)
	} else {
		fmt.Printf("Status: %s\n", status.Status)
	}

	uptime, err := client.Status.Uptime(ctx)
	if err != nil {
		log.Printf("Failed to get uptime: %v", err)
	} else {
		fmt.Printf("Uptime: %.2f%%\n", uptime.Uptime)
	}

	incidents, err := client.Status.Incidents(ctx)
	if err != nil {
		log.Printf("Failed to get incidents: %v", err)
	} else {
		fmt.Printf("Incidents: %d\n\n", len(incidents))
	}

	// --- Domains ---
	fmt.Println("=== Domains ===")
	domains, err := client.Domains.List(ctx)
	if err != nil {
		log.Fatalf("Failed to list domains: %v", err)
	}
	for _, d := range domains {
		fmt.Printf("  %s (verified=%t, aliases=%d)\n", d.Domain, d.IsVerified, d.AliasCount)
	}

	// Create a new domain (uncomment to run).
	// domain, err := client.Domains.Create(ctx, &cycletask.CreateDomainParams{
	// 	Domain: "example.com",
	// })
	// if err != nil {
	// 	log.Fatalf("Failed to create domain: %v", err)
	// }
	// fmt.Printf("Created domain: %s (ID: %s)\n", domain.Domain, domain.ID)

	// Get DNS records for a domain.
	if len(domains) > 0 {
		records, err := client.Domains.GetDNSRecords(ctx, domains[0].ID)
		if err != nil {
			log.Printf("Failed to get DNS records: %v", err)
		} else {
			fmt.Printf("\nDNS records for %s:\n", domains[0].Domain)
			for _, r := range records {
				fmt.Printf("  %s %s -> %s\n", r.Type, r.Name, r.Value)
			}
		}
	}

	// --- Aliases ---
	fmt.Println("\n=== Aliases ===")
	aliasResp, err := client.Aliases.List(ctx, &cycletask.ListAliasesParams{
		Page:  1,
		Limit: 5,
	})
	if err != nil {
		log.Fatalf("Failed to list aliases: %v", err)
	}
	fmt.Printf("Total aliases: %d (showing page %d of %d)\n",
		aliasResp.Pagination.Total,
		aliasResp.Pagination.Page,
		aliasResp.Pagination.Pages,
	)
	for _, a := range aliasResp.Data {
		fmt.Printf("  %s -> %v (active=%t, forwarded=%d)\n",
			a.FullAddress, a.Destinations, a.IsActive, a.EmailsForwarded)
	}

	// Create an alias (uncomment to run).
	// alias, err := client.Aliases.Create(ctx, &cycletask.CreateAliasParams{
	// 	Alias:        "hello",
	// 	DomainID:     domains[0].ID,
	// 	Destinations: []string{"me@gmail.com"},
	// 	Description:  "My test alias",
	// })
	// if err != nil {
	// 	log.Fatalf("Failed to create alias: %v", err)
	// }
	// fmt.Printf("Created alias: %s\n", alias.FullAddress)

	// Update an alias (uncomment to run).
	// updated, err := client.Aliases.Update(ctx, alias.ID, &cycletask.UpdateAliasParams{
	// 	IsActive:    cycletask.Bool(false),
	// 	Description: cycletask.String("Disabled alias"),
	// })

	// --- Stats ---
	fmt.Println("\n=== Stats ===")
	overview, err := client.Stats.Overview(ctx)
	if err != nil {
		log.Fatalf("Failed to get stats overview: %v", err)
	}
	fmt.Printf("Forwarded: %d | Failed: %d | Aliases: %d | Domains: %d\n",
		overview.TotalForwarded, overview.TotalFailed,
		overview.TotalAliases, overview.TotalDomains)

	chart, err := client.Stats.Chart(ctx, &cycletask.ChartParams{Days: 7})
	if err != nil {
		log.Printf("Failed to get chart data: %v", err)
	} else {
		fmt.Printf("Chart data points (last 7 days): %d\n", len(chart))
		for _, dp := range chart {
			fmt.Printf("  %s: forwarded=%d, failed=%d\n", dp.Date, dp.Forwarded, dp.Failed)
		}
	}

	// --- Error handling example ---
	fmt.Println("\n=== Error Handling ===")
	_, err = client.Domains.Get(ctx, "nonexistent_id")
	if err != nil {
		if cycletask.IsNotFound(err) {
			fmt.Println("Domain not found (expected)")
		} else if cycletask.IsUnauthorized(err) {
			fmt.Println("Unauthorized - check your API key")
		} else if apiErr, ok := err.(*cycletask.Error); ok {
			fmt.Printf("API error %d: %s\n", apiErr.StatusCode, apiErr.Message)
		} else {
			fmt.Printf("Unexpected error: %v\n", err)
		}
	}
}
