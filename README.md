# QuantDesk

A research backend for futures and options analysis. Built in Go with a PostgreSQL database and a scheduler for automated data pipelines.

## What it does

QuantDesk is a personal trading research platform with two main modules:

### Options & GEX Analysis

Fetches live options chains for futures contracts (ES, NQ, YM, GC, RTY, DXY) and computes:

- **Gamma Exposure (GEX)** — aggregate dealer gamma by strike, total GEX, and positive/negative levels
- **Delta Exposure (DEX)** — call/put DEX, totals, and directional bias
- **Zero Gamma level** — the price where dealer gamma flips from positive to negative
- **Charm & Vanna** — time decay and vol-sensitivity exposures
- **OI clusters** — support/resistance levels derived from open interest concentration
- **Put/Call ratios** — OI-based and volume-based
- **DD Ratio** — real-time breadth indicator tracking the proportion of symbols trading above their session open

All calculations are done internally using Black-Scholes greeks derived from the options chain.

### Backtest Journal

A structured trade logging system to record and analyze discretionary trades:

- Snapshots of GEX state at trade entry
- Trade lifecycle (open → close / cancel) with P&L tracking
- Per-trade notes, screenshots, and key price levels
- News associations per trade
- Session open context recording
- Stats: equity curve, zone performance, summary metrics

### Macro Research Pipeline

A scheduled data collection pipeline that pulls and stores macro data into a separate database:

| Data | Schedule |
|------|----------|
| Economic indicators (rates, inflation, growth, credit, FX, commodities) | Daily |
| Labor statistics | Daily |
| Global indicators | Daily |
| FX rates (8 pairs, USD base) | Daily |
| News headlines (4 categories) | Daily |
| COT reports | Weekly |
| Central bank speeches & press releases (Fed, ECB, IMF) | Monthly |

### AI Analysis

A `/api/analyze` endpoint that sends the current snapshot to an LLM for a market briefing. History of past briefings is stored and queryable.

---

## Tech stack

- **Go** — Gin HTTP framework, pgx/v5 for Postgres, goose for migrations, sqlc for type-safe queries
- **PostgreSQL** — two databases: `market_analytics` (trading) and `macro_research` (macro data)
- **Docker Compose** — Postgres + pgAdmin + backend in one stack
- **Python** — utility scripts for automation

---

## Setup

### Prerequisites

- Go 1.22+
- PostgreSQL 15+
- Docker & Docker Compose (optional)

### Environment variables

Copy `.env.example` to `.env` and fill in the required values:

```env
# Options data provider credentials
TOKEN=
COOKIE=

# Market data API keys
FINNHUB_API_KEY=
NEWSDATA_API_KEY=
FREDS_API_KEY=

# LLM
OLLAMA_API_KEY=
OLLAMA_MODEL=

# AI reasoning (optional)
NVIDIA_API_KEY=

# Postgres
POSTGRES_USER=
POSTGRES_PASSWORD=
POSTGRES_DB=
DATABASE_URL=
MACRO_DATABASE_URL=

PORT=8081
```

### Run with Docker

```bash
docker-compose up --build
```

### Run locally

```bash
go run ./cmd/server
```

Migrations run automatically on startup.

---

## API overview

### GEX / Options

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/compute` | Compute full GEX/DEX snapshot for a symbol |
| POST | `/api/monthly` | Compute monthly expiry GEX |
| POST | `/api/barchart` | Raw options data fetch |
| POST | `/api/contracts` | Fetch active contracts |
| POST | `/api/getOptionsData` | Raw options price data |
| POST | `/api/getOptionsGreeks` | Raw options greeks |

### Backtest journal

| Method | Path | Description |
|--------|------|-------------|
| GET/POST | `/api/backtest/snapshots` | Market snapshots |
| GET/POST | `/api/backtest/trades` | Trades |
| PUT | `/api/backtest/trades/:id/close` | Close a trade |
| GET/POST | `/api/backtest/trades/:id/notes` | Trade notes |
| GET/POST | `/api/backtest/trades/:id/screenshots` | Trade screenshots |
| GET/POST | `/api/backtest/trades/:id/levels` | Key price levels |
| GET | `/api/backtest/stats` | P&L summary |
| GET | `/api/backtest/stats/equity` | Equity curve |
| GET | `/api/backtest/stats/zones` | Zone performance |

### Market data

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/finnhub/ddratio` | Live DD Ratio |
| GET | `/api/session-open/records` | Session open history |
| GET | `/api/session-open/weekly` | Weekly open stats |

### AI

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/analyze` | GEX snapshot analysis |
| GET | `/api/analyze/history` | Past briefings |

### Macro

| Method | Path | Description |
|--------|------|-------------|
| GET/POST | `/api/macro/indicators` | Economic indicators |
| GET/POST | `/api/macro/fx` | FX rates |
| GET/POST | `/api/macro/news` | News headlines |
| GET/POST | `/api/macro/bls` | Labor stats |
| GET/POST | `/api/macro/world-bank` | World Bank data |
| GET | `/api/macro/cot/files` | COT reports |

---

## Project structure

```
quantdesk/
├── cmd/server/          # Entry point
├── config/              # Futures contract config (gitignored — contains API endpoints)
├── database/
│   ├── migrations/      # goose SQL migrations
│   ├── queries/         # sqlc input queries
│   └── schema/          # SQL schema files
├── internal/
│   ├── barchart/        # Options data helpers and filters
│   ├── db/              # sqlc-generated DB code
│   ├── finnhub/         # Real-time quote poller and DD Ratio engine
│   ├── gex/             # GEX/DEX calculator
│   ├── handler/         # Gin HTTP handlers
│   ├── options/         # Options types and quote mapping
│   ├── repository/      # DB access layer
│   ├── scheduler/       # Background job scheduler
│   └── services/        # Business logic and external API clients
├── macro-research/      # Self-contained macro data module
├── middleware/          # Auth middleware
├── utils/               # Shared utilities
├── docker-compose.yml
├── Dockerfile
└── sqlc.yaml
```

---

## Notes

- `config/futures.json` is gitignored because it contains provider-specific API endpoint configuration. You will need to supply your own based on your data source.
- `scripts/` is gitignored — contains personal automation scripts.
- The frontend (dashboard) lives in a separate repository.

---

## config/futures.json skeleton

Create `config/futures.json` with this structure in the config folder. Add one entry per instrument you want to support.

```json
{
  "futures": {
    "ES": {
      "name": "S&P 500 E-mini",
      "exchange": "CME",
      "tick_size": 0.25,
      "tick_value": 12.5,
      "contract_size": 50,
      "months": ["H", "M", "U", "Z"],
      "margin_requirements": {
        "MaintenanceLong": 0,
        "MaintenanceShort": 0,
        "Multiplier": 50
      },
      "api": {
        "base_url": "https://your-data-provider.com",
        "endpoints": {
          "options_data": {
            "referer": "/your/referer/path",
            "url": "/your/options-price/endpoint",
            "path": "/your/options-price/endpoint"
          },
          "options_greeks": {
            "referer": "/your/referer/path",
            "url": "/your/options-greeks/endpoint",
            "path": "/your/options-greeks/endpoint"
          },
          "contracts_data": {
            "referer": "/your/referer/path",
            "url": "/your/contracts/endpoint",
            "path": "/your/contracts/endpoint"
          }
        }
      }
    }
  }
}
```

Supported symbols out of the box: `ES`, `NQ`, `YM`, `GC`, `RTY`, `DXY`. Add more by following the same shape.
