# MQTT IoT Sensor Data Ingestion Service

A clean architecture Go service for ingesting IoT sensor data via MQTT and storing it in TimescaleDB with proper logging and tracing.

## Features

- **Clean Architecture**: Separated concerns with domain, application, and infrastructure layers
- **TimescaleDB Integration**: Optimized for time-series sensor data with hypertables and continuous aggregates
- **MQTT Client**: Reliable message ingestion with auto-reconnection and error handling
- **Logging**: Structured logging with logrus, supporting JSON and text formats
- **Tracing**: OpenTelemetry integration with Jaeger for distributed tracing
- **Configuration**: Environment-based configuration with Viper
- **CLI Interface**: Cobra-based command-line interface
- **Docker Support**: Containerized deployment with multi-stage builds
- **Graceful Shutdown**: Proper handling of signals and resource cleanup

## Architecture

```
mqtt_ingest/
├── cmd/                    # Application entry points
│   └── api/
│       └── root.go        # CLI commands and main application
├── internal/              # Private application code
│   ├── config/           # Configuration management
│   ├── domain/           # Domain layer (entities and interfaces)
│   │   ├── entities/     # Business entities
│   │   └── repositories/ # Repository interfaces
│   ├── application/      # Application layer (services)
│   │   └── services/     # Business logic
│   └── infrastructure/   # Infrastructure layer
│       ├── database/     # Database implementations
│       ├── mqtt/         # MQTT client and parsers
│       ├── logging/      # Logging setup
│       └── tracing/      # Tracing setup
├── pkg/                  # Public library code
├── .env.example          # Environment configuration template
├── Dockerfile           # Container configuration
├── Makefile            # Build and development commands
└── go.mod              # Go module definition
```

## Quick Start

### Prerequisites

- Go 1.21 or later
- TimescaleDB (PostgreSQL extension)
- MQTT Broker (Mosquitto, EMQX, etc.)
- Docker (optional)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd mqtt_ingest
```

2. Install dependencies:
```bash
make deps
```

3. Copy and configure environment:
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. Build the application:
```bash
make build
```

5. Run the service:
```bash
make run
```

### Docker Deployment

1. Build Docker image:
```bash
make docker-build
```

2. Run with Docker:
```bash
make docker-run
```

## Configuration

The service uses environment variables for configuration. See `.env.example` for all available options:

### Database Configuration
```bash
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=your_password
DATABASE_DBNAME=mqtt_ingest
```

### MQTT Configuration
```bash
MQTT_BROKER=tcp://localhost:1883
MQTT_CLIENT_ID=mqtt_ingest_service
MQTT_USERNAME=your_username
MQTT_PASSWORD=your_password
MQTT_TOPICS=sensors/+/data
```

### Logging Configuration
```bash
LOGGING_LEVEL=info        # debug, info, warn, error
LOGGING_FORMAT=json       # json, text
LOGGING_OUTPUT=stdout     # stdout, stderr, or file path
```

### Tracing Configuration
```bash
TRACING_ENABLED=true
TRACING_SERVICE_NAME=mqtt-ingest-service
TRACING_JAEGER_URL=http://localhost:14268/api/traces
```

## API Usage

### MQTT Message Format

Expected MQTT topic pattern: `sensors/{device_id}/data`

Expected JSON payload format:
```json
{
  "sensor_type": "temperature",
  "value": 23.5,
  "unit": "celsius",
  "timestamp": "2023-12-01T10:30:00Z",
  "location": {
    "latitude": 40.7128,
    "longitude": -74.0060,
    "altitude": 10.0
  },
  "metadata": {
    "battery_level": 85,
    "signal_strength": -45
  }
}
```

### Supported Sensor Types

- `temperature` - Temperature sensors
- `humidity` - Humidity sensors  
- `pressure` - Pressure sensors
- `light` - Light sensors
- `motion` - Motion sensors
- `co2` - CO2 sensors
- `voltage` - Voltage sensors
- `current` - Current sensors
- `custom` - Custom sensor types

## CLI Commands

### Start the Service
```bash
./mqtt-ingest start
```

Options:
- `--config, -c`: Path to config file (default: .env)
- `--verbose, -v`: Enable verbose logging

### Show Version
```bash
./mqtt-ingest version
```

### Show Help
```bash
./mqtt-ingest help
```

## Development

### Makefile Commands

```bash
# Build and run
make build          # Build the application
make run            # Build and run
make dev            # Run in development mode

# Testing
make test           # Run tests
make test-coverage  # Run tests with coverage
make bench          # Run benchmarks

# Code quality
make fmt            # Format code
make vet            # Run go vet
make lint           # Run static analysis
make security       # Run security scan

# Docker
make docker-build   # Build Docker image
make docker-run     # Run Docker container

# Database
make migrate-up     # Run database migrations
make migrate-down   # Rollback migrations
make migrate-create # Create new migration

# Development setup
make setup-dev      # Setup development environment
make mocks          # Generate test mocks
```

### Database Schema

The service automatically creates the following tables:

#### Devices Table
```sql
CREATE TABLE devices (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(100) NOT NULL,
    location POINT,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    last_seen TIMESTAMP WITH TIME ZONE NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
```

#### Sensor Data Table (Hypertable)
```sql
CREATE TABLE sensor_data (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id VARCHAR(255) NOT NULL,
    sensor_type VARCHAR(100) NOT NULL,
    value DOUBLE PRECISION NOT NULL,
    unit VARCHAR(50),
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    location POINT,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
```

#### Continuous Aggregates
- `sensor_data_hourly_avg` - Hourly averages
- `sensor_data_daily_avg` - Daily averages

## Monitoring

### Health Check

The service provides a health check endpoint (when HTTP server is enabled):
```
GET /health
```

### Metrics

The service integrates with OpenTelemetry for metrics and tracing. Configure Jaeger endpoint in environment variables to enable distributed tracing.

### Logging

Structured logs are output in JSON format by default and include:
- Timestamp
- Log level
- Component/service
- Request ID (when applicable)
- Error details (when applicable)

## Production Deployment

### Environment Variables

Set the following environment variables for production:

```bash
# Security
DATABASE_PASSWORD=secure_password
MQTT_PASSWORD=secure_mqtt_password

# Performance
DATABASE_MAX_OPEN_CONNS=50
DATABASE_MAX_IDLE_CONNS=10
SERVER_READ_TIMEOUT=30
SERVER_WRITE_TIMEOUT=30

# Observability
LOGGING_LEVEL=info
TRACING_ENABLED=true
TRACING_JAEGER_URL=https://your-jaeger-collector/api/traces
```

### Docker Compose

Example `docker-compose.yml`:

```yaml
version: '3.8'
services:
  mqtt-ingest:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DATABASE_HOST=timescaledb
      - MQTT_BROKER=tcp://mosquitto:1883
      - TRACING_ENABLED=true
    depends_on:
      - timescaledb
      - mosquitto

  timescaledb:
    image: timescale/timescaledb:latest-pg15
    environment:
      - POSTGRES_DB=mqtt_ingest
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=password
    ports:
      - "5432:5432"

  mosquitto:
    image: eclipse-mosquitto:latest
    ports:
      - "1883:1883"
      - "9001:9001"

  jaeger:
    image: jaegertracing/all-in-one:latest
    ports:
      - "16686:16686"
      - "14268:14268"
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run the test suite: `make test`
6. Run code quality checks: `make ci`
7. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For questions and support:
- Create an issue in the repository
- Check the documentation
- Review the example configurations
