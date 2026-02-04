# Visblaze Linux Agent

A lightweight Linux agent written in Go that collects system information, installed packages, and performs CIS benchmark security checks.

## Features

- **Package Collection**: Detects and lists installed packages (dpkg/rpm/apk).
- **CIS Checks**: Performs 10 security configuration checks (SSH root login, Firewall, Password policies, etc.).
- **Cloud Reporting**: Sends collected data to a configured cloud endpoint (JSON).
- **Local API**: Exposes a REST API (`/api/v1/...`) to query agent status locally.
- **Dashboard**: Includes a simple web dashboard (`http://localhost:8080`) to visualize results.

## Build Instructions

### Prerequisites
- Go 1.21+

### Build for Linux
```bash
# On Linux/macOS
make build

# On Windows (PowerShell)
$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o bin/visblaze-agent ./cmd/agent
```

### Run
1. Transfer `visblaze-agent` and the `web/` folder to your Linux machine.
2. Run the agent:
   ```bash
   sudo ./visblaze-agent
   ```
3. Open `http://localhost:8080` in your browser.

## Configuration
Configuration is handled via Environment Variables or Flags:

- `AGENT_ID`: Unique ID (default: local-agent-001)
- `CLOUD_URL`: URL to POST JSON reports to (default: https://api.example.com/ingest)
- `API_PORT`: Port for local API/Dashboard (default: 8080)
- `COLLECTION_INTERVAL`: Time between checks (default: 1h)

## Project Structure
- `cmd/agent`: Main entry point.
- `internal/collector`: Package and Host info collection.
- `internal/cis`: Security checks implementation.
- `internal/api`: Local HTTP server.
- `internal/transport`: Cloud communication.
- `web/`: Frontend dashboard assets.
