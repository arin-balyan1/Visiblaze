package main

import (
	"log"
	"time"

	"visblaze/internal/api"
	"visblaze/internal/cis"
	"visblaze/internal/collector"
	"visblaze/internal/config"
	"visblaze/internal/transport"
)

type ReportPayload struct {
	Hostname   string              `json:"hostname"`
	OS         string              `json:"os"`
	Packages   []collector.Package `json:"packages"`
	CISResults []cis.CheckResult   `json:"cis_results"`
}

func main() {
	cfg := config.Load()
	log.Printf("Starting Visblaze Agent ID=%s", cfg.AgentID)

	cloudClient := transport.NewClient(cfg.CloudURL)

	// Start API Server
	api.StartServer(cfg.APIPort)
	log.Printf("Local API server running on port %s", cfg.APIPort)

	// Collect loop
	ticker := time.NewTicker(cfg.CollectionPeriod)
	defer ticker.Stop()

	// Run once immediately
	collectAndReport(cfg, cloudClient)

	for range ticker.C {
		collectAndReport(cfg, cloudClient)
	}
}

func collectAndReport(cfg *config.Config, client *transport.Client) {
	log.Println("Starting collection cycle...")

	// 1. Host Info
	hostInfo, err := collector.GetHostInfo()
	if err != nil {
		log.Printf("Error collecting host info: %v", err)
	}

	// 2. Packages
	pkgs, err := collector.CollectPackages()
	if err != nil {
		log.Printf("Error collecting packages: %v", err)
	}
	log.Printf("Collected %d packages", len(pkgs))

	// 3. CIS Checks
	cisResults := cis.RunChecks()
	log.Printf("Ran %d CIS checks", len(cisResults))

	// Update Local API Store
	api.UpdateStore(hostInfo, pkgs, cisResults)

	// 4. Report to Cloud
	// Map internal HostInfo to flat JSON structure as requested
	payload := ReportPayload{
		Hostname:   hostInfo.Hostname,
		OS:         hostInfo.OS + " " + hostInfo.Arch, // Combining to match "Ubuntu 22.04" style roughly, or just OS
		Packages:   pkgs,
		CISResults: cisResults,
	}

	if cfg.CloudURL != "" {
		err := client.SendReport(payload)
		if err != nil {
			log.Printf("Failed to send report to cloud: %v", err)
		} else {
			log.Println("Successfully sent report to cloud")
		}
	}
}
