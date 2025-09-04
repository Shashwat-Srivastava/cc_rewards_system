# Rewards Engine

A high-performance, event-driven rewards processing system built with Go.

## Features

- **Real-time Transaction Processing**: Process transactions with <50ms latency
- **Points Calculation**: Category and tier-based multipliers
- **Tier Management**: Automatic tier progression based on spending
- **Event-Driven Architecture**: Async processing with in-memory event store
- **Admin Interface**: Category and tier management
- **Demo UI**: Interactive web interface for testing

## Quick Start

### Prerequisites
- Go 1.21+

### Running the Application

1. **Start the server:**
   ```bash
   cd cmd/server
   go run main.go
   ```

2. **Access the demo UI:**
   - Open http://localhost:8081 in your browser
   - Use the interactive interface to process transactions and check balances

3. **Run the demo script:**
   ```bash
   cd scripts
   go run demo.go
   ```

### API Endpoints

#### Transaction Processing
- `POST /api/v1/transactions` - Process a new transaction
- `GET /api/v1/transactions/{id}` - Get transaction details

#### Points Management
- `GET /api/v1/customers/{id}/points` - Get customer points balance
- `GET /api/v1/customers/{id}/points/history` - Get points history

#### Admin Functions
- `GET /api/v1/admin/categories` - List all categories
- `GET /api/v1/admin/tiers` - List all tiers
- `PUT /api/v1/admin/categories/{id}` - Update category

#### Health Checks
- `GET /health` - Health check
- `GET /ready` - Readiness check

## Testing

### Run Unit Tests
```bash
go test ./tests/...
```

### Run Benchmarks
```bash
go test -bench=. ./tests/...
```

### Performance Benchmarks (Separate Commands)
```bash
# Benchmark points calculation
go test -bench=BenchmarkPointsCalculation ./tests/

# Load test with multiple goroutines
go test -bench=. -cpu=1,2,4,8 ./tests/
```

## Architecture

### Components
- **Transaction Processor**: Core transaction processing logic
- **Points Calculator**: Strategy-based points calculation
- **Tier Manager**: Customer tier progression
- **Points Ledger**: Balance and history management
- **Event Publisher**: Async event processing

### Design Patterns
- **Repository Pattern**: Data access abstraction
- **Strategy Pattern**: Pluggable points calculation
- **Observer Pattern**: Event-driven processing
- **Dependency Injection**: Clean architecture

### Data Models
- **Transaction**: Customer purchase data
- **Category**: Spending categories with multipliers
- **Tier**: Customer tiers with benefits
- **Points**: Calculation and ledger entries

## Configuration

Environment variables:
- `PORT`: Server port (default: 8081)
- `BASE_POINTS_RATE`: Base points per dollar (default: 1.0)
- `POINTS_EXPIRY_MONTHS`: Points expiration (default: 24)

## Sample Data

The system initializes with:
- **Categories**: Dining (2x), Groceries (1.5x, bonus 3x), Gas (1.5x), Travel (3x), General (1x)
- **Tiers**: Bronze (1x), Silver (1.25x), Gold (1.5x), Platinum (2x)
- **Sample Customers**: Pre-seeded with different tier levels

## Demo Scenarios

The demo script includes:
1. Dining transaction (Bronze tier)
2. Groceries transaction (Bonus category)
3. Travel transaction (High multiplier)
4. Gas station transaction
5. Large purchase (Tier upgrade trigger)

## Performance Targets

- **Transaction Processing**: <50ms P95 latency, 50K TPS
- **Points Calculation**: <10ms P95 latency, 100K calculations/sec
- **Memory Usage**: <100MB per service instance
- **API Queries**: <100ms P95 latency

## Development

### Project Structure
```
├── cmd/server/          # Application entry point
├── internal/
│   ├── models/          # Domain models
│   ├── repositories/    # Data access layer
│   ├── services/        # Business logic
│   ├── handlers/        # HTTP handlers
│   ├── mocks/           # Mock implementations
│   └── config/          # Configuration
├── static/              # Demo UI
├── scripts/             # Demo scripts
└── tests/               # Unit tests
```

### Adding New Features
1. Define models in `internal/models/`
2. Create repository interfaces in `internal/repositories/interfaces/`
3. Implement in-memory repositories in `internal/repositories/memory/`
4. Add business logic in `internal/services/`
5. Create HTTP handlers in `internal/handlers/`
6. Update router in `internal/server/router.go`

## Docker Support

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o rewards-engine ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/rewards-engine .
COPY --from=builder /app/static ./static
EXPOSE 8081
CMD ["./rewards-engine"]
```

Build and run:
```bash
docker build -t rewards-engine .
docker run -p 8081:8081 rewards-engine
```