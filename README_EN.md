# HIS Order Tracer - Git-Diff Style Provenance Tool

Read HIS operation logs, model order changes as a version graph, and display "who changed which order of whom, at what time, and why" using a git-diff-like text visualization. Supports querying by patient/doctor/time range, output operation chain reports, significantly reducing dispute traceability time.

## Features

- **Log Parsing**: Supports Neusoft HIS, Weining HIS and other log formats, easily extensible via adapter mechanism
- **Version Graph Modeling**: Models order changes as a directed graph, supporting version branching and merging
- **Git-Diff Style Display**: Text visualization similar to git diff, with tree view and field-level differences
- **Multi-dimensional Query**: Supports querying operation records by patient ID, doctor ID, order ID, and time range
- **Patient Order Chain**: Generates complete order operation chain during patient's hospital stay
- **CLI Interaction**: Provides command-line tool with interactive browsing, pagination, and filtering
- **REST API**: Provides HTTP API interface for integration into existing systems

## Tech Stack

- **Language**: Golang
- **Database**: SQLite
- **CLI Framework**: Cobra / urfave/cli
- **API Framework**: Gin / Chi

## Project Structure

```
his-order-tracer/
├── cmd/
│   ├── cli/          # CLI entry point
│   └── api/          # API entry point
├── internal/
│   ├── adapter/      # Log adapters
│   ├── engine/       # Version graph engine
│   ├── diff/         # Diff visualization
│   ├── storage/      # SQLite storage
│   └── api/          # API handlers
├── pkg/
│   ├── models/       # Data models
│   └── utils/        # Utility functions
├── README.md
└── .gitignore
```

## Installation

### Method 1: go install

```bash
go install github.com/your-name/his-order-tracer@latest
```

### Method 2: Build from source

```bash
git clone https://github.com/your-name/his-order-tracer.git
cd his-order-tracer
go build -o his-order-tracer ./cmd/cli
```

## Usage

### Import HIS Logs

```bash
his-order-tracer import --source-type neusoft --file-path ./logs/his.log
```

### Query Operation Records

```bash
# Query by patient ID
his-order-tracer query --patient-id P12345

# Query by doctor ID with time range
his-order-tracer query --doctor-id D001 --from 2026-01-01 --to 2026-12-31

# Query by order ID
his-order-tracer query --order-id ORD20260506001
```

### Interactive Browsing

```bash
his-order-tracer browse
```

### Export Results

```bash
his-order-tracer export --query-result-id QR001 --format markdown --output-file report.md
```

## API Endpoints

| Endpoint | Method | Description |
|------|------|------|
| /api/v1/query | GET | Query operation records |
| /api/v1/orders/:id/diff | GET | Get order version comparison |
| /api/v1/export | GET | Export query results |
| /api/v1/health | GET | Health check |

## Development

### Adding a New HIS Adapter

1. Implement the `Parser` interface in `internal/adapter/parser.go`
2. Register in `internal/adapter/registry.go`
3. Add sample test data to `internal/adapter/testdata/`

### Running Tests

```bash
go test ./...
```

## License

MIT

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
