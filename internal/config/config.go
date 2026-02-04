package config

import (
	"flag"
	"os"
	"time"
)

type Config struct {
	AgentID          string
	CloudURL         string
	APIPort          string
	CollectionPeriod time.Duration
}

func Load() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.AgentID, "agent-id", getEnv("AGENT_ID", "local-agent-001"), "Unique ID for the agent")
	flag.StringVar(&cfg.CloudURL, "cloud-url", getEnv("CLOUD_URL", "https://yay5exs1k1.execute-api.ap-south-1.amazonaws.com/ingest"), "URL to report data to")
	flag.StringVar(&cfg.APIPort, "api-port", getEnv("API_PORT", "8080"), "Local API port")

	// Default collection period 1 hour
	intervalStr := getEnv("COLLECTION_INTERVAL", "1h")
	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		interval = 1 * time.Hour
	}
	cfg.CollectionPeriod = interval

	flag.Parse()

	return cfg
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
