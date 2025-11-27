package database

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"mqtt_ingest/internal/domain/entities"
	"mqtt_ingest/internal/domain/repositories"
	"github.com/jackc/pgx/v5"
)

type sensorDataRepository struct {
	db *TimescaleDB
}

func NewSensorDataRepository(db *TimescaleDB) repositories.SensorDataRepository {
	return &sensorDataRepository{db: db}
}

func (r *sensorDataRepository) Store(ctx context.Context, data *entities.SensorData) error {
	query := `
		INSERT INTO sensor_data (id, device_id, sensor_type, value, unit, timestamp, location, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO UPDATE SET
			device_id = EXCLUDED.device_id,
			sensor_type = EXCLUDED.sensor_type,
			value = EXCLUDED.value,
			unit = EXCLUDED.unit,
			timestamp = EXCLUDED.timestamp,
			location = EXCLUDED.location,
			metadata = EXCLUDED.metadata,
			updated_at = EXCLUDED.updated_at
	`

	var location interface{} = nil
	if data.Location != nil {
		location = fmt.Sprintf("POINT(%f %f)", data.Location.Longitude, data.Location.Latitude)
		if data.Location.Altitude != nil {
			location = fmt.Sprintf("POINT(%f %f %f)", data.Location.Longitude, data.Location.Latitude, *data.Location.Altitude)
		}
	}

	var metadataJSON []byte
	var err error
	if data.Metadata != nil {
		metadataJSON, err = json.Marshal(data.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}

	_, err = r.db.Pool.Exec(ctx, query,
		data.ID,
		data.DeviceID,
		data.SensorType,
		data.Value,
		data.Unit,
		data.Timestamp,
		location,
		metadataJSON,
		data.CreatedAt,
		data.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to store sensor data: %w", err)
	}

	return nil
}

func (r *sensorDataRepository) FindByDeviceID(ctx context.Context, deviceID string, limit, offset int) ([]*entities.SensorData, error) {
	query := `
		SELECT id, device_id, sensor_type, value, unit, timestamp, 
			   CASE 
				   WHEN location IS NOT NULL THEN 
					   CASE 
						   WHEN ST_Z(location) IS NOT NULL THEN 
							   json_build_object('latitude', ST_Y(location), 'longitude', ST_X(location), 'altitude', ST_Z(location))
						   ELSE 
							   json_build_object('latitude', ST_Y(location), 'longitude', ST_X(location))
					   END
				   ELSE NULL
			   END as location,
			   metadata, created_at, updated_at
		FROM sensor_data 
		WHERE device_id = $1 
		ORDER BY timestamp DESC 
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool.Query(ctx, query, deviceID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query sensor data: %w", err)
	}
	defer rows.Close()

	var sensorData []*entities.SensorData
	for rows.Next() {
		data, err := r.scanSensorDataRows(rows)
		if err != nil {
			return nil, err
		}
		sensorData = append(sensorData, data)
	}

	return sensorData, nil
}

func (r *sensorDataRepository) FindByTimeRange(ctx context.Context, deviceID string, startTime, endTime time.Time) ([]*entities.SensorData, error) {
	query := `
		SELECT id, device_id, sensor_type, value, unit, timestamp, 
			   CASE 
				   WHEN location IS NOT NULL THEN 
					   CASE 
						   WHEN ST_Z(location) IS NOT NULL THEN 
							   json_build_object('latitude', ST_Y(location), 'longitude', ST_X(location), 'altitude', ST_Z(location))
						   ELSE 
							   json_build_object('latitude', ST_Y(location), 'longitude', ST_X(location))
					   END
				   ELSE NULL
			   END as location,
			   metadata, created_at, updated_at
		FROM sensor_data 
		WHERE device_id = $1 AND timestamp BETWEEN $2 AND $3
		ORDER BY timestamp DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, deviceID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query sensor data by time range: %w", err)
	}
	defer rows.Close()

	var sensorData []*entities.SensorData
	for rows.Next() {
		data, err := r.scanSensorDataRows(rows)
		if err != nil {
			return nil, err
		}
		sensorData = append(sensorData, data)
	}

	return sensorData, nil
}

func (r *sensorDataRepository) FindLatest(ctx context.Context, deviceID string) (*entities.SensorData, error) {
	query := `
		SELECT id, device_id, sensor_type, value, unit, timestamp, 
			   CASE 
				   WHEN location IS NOT NULL THEN 
					   CASE 
						   WHEN ST_Z(location) IS NOT NULL THEN 
							   json_build_object('latitude', ST_Y(location), 'longitude', ST_X(location), 'altitude', ST_Z(location))
						   ELSE 
							   json_build_object('latitude', ST_Y(location), 'longitude', ST_X(location))
					   END
				   ELSE NULL
			   END as location,
			   metadata, created_at, updated_at
		FROM sensor_data 
		WHERE device_id = $1 
		ORDER BY timestamp DESC 
		LIMIT 1
	`

	row := r.db.Pool.QueryRow(ctx, query, deviceID)
	data, err := r.scanSensorDataRow(row)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (r *sensorDataRepository) GetAggregatedData(ctx context.Context, deviceID, sensorType, interval string, startTime, endTime time.Time) ([]*repositories.AggregatedSensorData, error) {
	var timeBucket string
	switch interval {
	case "hour", "1h":
		timeBucket = "time_bucket('1 hour', timestamp)"
	case "day", "1d":
		timeBucket = "time_bucket('1 day', timestamp)"
	case "minute", "1m":
		timeBucket = "time_bucket('1 minute', timestamp)"
	default:
		timeBucket = "time_bucket('1 hour', timestamp)"
	}

	query := fmt.Sprintf(`
		SELECT 
			device_id,
			sensor_type,
			'%s' as interval,
			%s as time_bucket,
			AVG(value) as avg,
			MIN(value) as min,
			MAX(value) as max,
			COUNT(*) as count
		FROM sensor_data 
		WHERE device_id = $1 AND sensor_type = $2 AND timestamp BETWEEN $3 AND $4
		GROUP BY device_id, sensor_type, %s
		ORDER BY time_bucket DESC
	`, interval, timeBucket, timeBucket)

	rows, err := r.db.Pool.Query(ctx, query, deviceID, sensorType, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query aggregated data: %w", err)
	}
	defer rows.Close()

	var aggregatedData []*repositories.AggregatedSensorData
	for rows.Next() {
		var data repositories.AggregatedSensorData
		err := rows.Scan(
			&data.DeviceID,
			&data.SensorType,
			&data.Interval,
			&data.TimeBucket,
			&data.Avg,
			&data.Min,
			&data.Max,
			&data.Count,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan aggregated data: %w", err)
		}
		aggregatedData = append(aggregatedData, &data)
	}

	return aggregatedData, nil
}

func (r *sensorDataRepository) scanSensorDataRow(row interface{}) (*entities.SensorData, error) {
	var data entities.SensorData
	var locationJSON []byte
	var metadataJSON []byte

	switch r := row.(type) {
	case pgx.Row:
		err := r.Scan(
			&data.ID,
			&data.DeviceID,
			&data.SensorType,
			&data.Value,
			&data.Unit,
			&data.Timestamp,
			&locationJSON,
			&metadataJSON,
			&data.CreatedAt,
			&data.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan sensor data row: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported row type")
	}

	// Parse location JSON
	if locationJSON != nil {
		if err := json.Unmarshal(locationJSON, &data.Location); err != nil {
			return nil, fmt.Errorf("failed to unmarshal location: %w", err)
		}
	}

	// Parse metadata JSON
	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &data.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return &data, nil
}

func (r *sensorDataRepository) scanSensorDataRows(rows pgx.Rows) (*entities.SensorData, error) {
	var data entities.SensorData
	var locationJSON []byte
	var metadataJSON []byte

	err := rows.Scan(
		&data.ID,
		&data.DeviceID,
		&data.SensorType,
		&data.Value,
		&data.Unit,
		&data.Timestamp,
		&locationJSON,
		&metadataJSON,
		&data.CreatedAt,
		&data.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan sensor data row: %w", err)
	}

	// Parse location JSON
	if locationJSON != nil {
		if err := json.Unmarshal(locationJSON, &data.Location); err != nil {
			return nil, fmt.Errorf("failed to unmarshal location: %w", err)
		}
	}

	// Parse metadata JSON
	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &data.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return &data, nil
}
