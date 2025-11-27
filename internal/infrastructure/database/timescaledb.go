package database

import (
	"context"
	"fmt"
	"time"
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/sirupsen/logrus"
)

type TimescaleDB struct {
	Pool   *pgxpool.Pool
	logger *logrus.Logger
}

func NewTimescaleDB(connString string, logger interface{}) (*TimescaleDB, error) {
	logrusLogger, ok := logger.(*logrus.Logger)
	if !ok {
		// Try to get the underlying logrus.Logger from our logging wrapper
		if loggerWithMethods, hasLogger := logger.(interface{ GetLogger() *logrus.Logger }); hasLogger {
			logrusLogger = loggerWithMethods.GetLogger()
		} else {
			return nil, fmt.Errorf("logger must be of type *logrus.Logger")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test the connection
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logrusLogger.Info("Successfully connected to TimescaleDB")

	return &TimescaleDB{
		Pool:   pool,
		logger: logrusLogger,
	}, nil
}

func (db *TimescaleDB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
		db.logger.Info("TimescaleDB connection closed")
	}
}

func (db *TimescaleDB) GetSQLDB() *sql.DB {
	return stdlib.OpenDBFromPool(db.Pool)
}

func (db *TimescaleDB) HealthCheck(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}

func (db *TimescaleDB) CreateTables(ctx context.Context) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS devices (
			id VARCHAR(255) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			type VARCHAR(100) NOT NULL,
			location POINT,
			status VARCHAR(50) NOT NULL DEFAULT 'active',
			last_seen TIMESTAMP WITH TIME ZONE NOT NULL,
			metadata JSONB,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		
		`CREATE TABLE IF NOT EXISTS sensor_data (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			device_id VARCHAR(255) NOT NULL,
			sensor_type VARCHAR(100) NOT NULL,
			value DOUBLE PRECISION NOT NULL,
			unit VARCHAR(50),
			timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
			location POINT,
			metadata JSONB,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			FOREIGN KEY (device_id) REFERENCES devices(id) ON DELETE CASCADE
		)`,
		
		// Convert sensor_data table to hypertable
		`DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM timescaledb_information.hypertables 
				WHERE hypertable_name = 'sensor_data'
			) THEN
				PERFORM create_hypertable('sensor_data', 'timestamp', 
					chunk_time_interval => INTERVAL '1 day');
			END IF;
		END $$;`,
		
		// Create indexes for better performance
		`CREATE INDEX IF NOT EXISTS idx_sensor_data_device_id ON sensor_data(device_id)`,
		`CREATE INDEX IF NOT EXISTS idx_sensor_data_timestamp ON sensor_data(timestamp DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_sensor_data_device_timestamp ON sensor_data(device_id, timestamp DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_sensor_data_type_timestamp ON sensor_data(sensor_type, timestamp DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_devices_status ON devices(status)`,
		`CREATE INDEX IF NOT EXISTS idx_devices_last_seen ON devices(last_seen DESC)`,
		
		// Create continuous aggregates for common queries
		`CREATE MATERIALIZED VIEW IF NOT EXISTS sensor_data_hourly_avg
		WITH (timescaledb.continuous) AS
		SELECT 
			device_id,
			sensor_type,
			time_bucket('1 hour', timestamp) AS hour,
			AVG(value) AS avg_value,
			MIN(value) AS min_value,
			MAX(value) AS max_value,
			COUNT(*) AS count
		FROM sensor_data
		GROUP BY device_id, sensor_type, hour;`,
		
		`CREATE MATERIALIZED VIEW IF NOT EXISTS sensor_data_daily_avg
		WITH (timescaledb.continuous) AS
		SELECT 
			device_id,
			sensor_type,
			time_bucket('1 day', timestamp) AS day,
			AVG(value) AS avg_value,
			MIN(value) AS min_value,
			MAX(value) AS max_value,
			COUNT(*) AS count
		FROM sensor_data
		GROUP BY device_id, sensor_type, day;`,
		
		// Add refresh policies for continuous aggregates
		`DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM timescaledb_information.jobs 
				WHERE proc_name = 'refresh_continuous_aggregate' AND args = ARRAY['sensor_data_hourly_avg']
			) THEN
				PERFORM add_continuous_aggregate_policy('sensor_data_hourly_avg',
					start_offset => INTERVAL '1 hour',
					end_offset => INTERVAL '1 minute',
					schedule_interval => INTERVAL '5 minutes');
			END IF;
		END $$;`,
		
		`DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM timescaledb_information.jobs 
				WHERE proc_name = 'refresh_continuous_aggregate' AND args = ARRAY['sensor_data_daily_avg']
			) THEN
				PERFORM add_continuous_aggregate_policy('sensor_data_daily_avg',
					start_offset => INTERVAL '1 day',
					end_offset => INTERVAL '1 hour',
					schedule_interval => INTERVAL '1 hour');
			END IF;
		END $$;`,
	}

	for _, query := range queries {
		if _, err := db.Pool.Exec(ctx, query); err != nil {
			return fmt.Errorf("failed to execute query: %s, error: %w", query, err)
		}
	}

	db.logger.Info("Database tables and indexes created successfully")
	return nil
}
