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

type deviceRepository struct {
	db *TimescaleDB
}

func NewDeviceRepository(db *TimescaleDB) repositories.DeviceRepository {
	return &deviceRepository{db: db}
}

func (r *deviceRepository) Store(ctx context.Context, device *entities.Device) error {
	query := `
		INSERT INTO devices (id, name, type, location, status, last_seen, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			type = EXCLUDED.type,
			location = EXCLUDED.location,
			status = EXCLUDED.status,
			last_seen = EXCLUDED.last_seen,
			metadata = EXCLUDED.metadata,
			updated_at = EXCLUDED.updated_at
	`

	var location interface{} = nil
	if device.Location != nil {
		location = fmt.Sprintf("POINT(%f %f)", device.Location.Longitude, device.Location.Latitude)
		if device.Location.Altitude != nil {
			location = fmt.Sprintf("POINT(%f %f %f)", device.Location.Longitude, device.Location.Latitude, *device.Location.Altitude)
		}
	}

	var metadataJSON []byte
	var err error
	if device.Metadata != nil {
		metadataJSON, err = json.Marshal(device.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}

	_, err = r.db.Pool.Exec(ctx, query,
		device.ID,
		device.Name,
		device.Type,
		location,
		device.Status,
		device.LastSeen,
		metadataJSON,
		device.CreatedAt,
		device.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to store device: %w", err)
	}

	return nil
}

func (r *deviceRepository) FindByID(ctx context.Context, id string) (*entities.Device, error) {
	query := `
		SELECT id, name, type, 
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
			   status, last_seen, metadata, created_at, updated_at
		FROM devices 
		WHERE id = $1
	`

	row := r.db.Pool.QueryRow(ctx, query, id)
	device, err := r.scanDeviceRow(row)
	if err != nil {
		if err.Error() == "failed to scan device row: no rows in result set" {
			return nil, nil
		}
		return nil, err
	}

	return device, nil
}

func (r *deviceRepository) FindAll(ctx context.Context, limit, offset int) ([]*entities.Device, error) {
	query := `
		SELECT id, name, type, 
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
			   status, last_seen, metadata, created_at, updated_at
		FROM devices 
		ORDER BY last_seen DESC 
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query devices: %w", err)
	}
	defer rows.Close()

	var devices []*entities.Device
	for rows.Next() {
		device, err := r.scanDeviceRows(rows)
		if err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}

	return devices, nil
}

func (r *deviceRepository) UpdateStatus(ctx context.Context, id string, status entities.DeviceStatus) error {
	query := `
		UPDATE devices 
		SET status = $1, updated_at = $2
		WHERE id = $3
	`

	_, err := r.db.Pool.Exec(ctx, query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update device status: %w", err)
	}

	return nil
}

func (r *deviceRepository) UpdateLastSeen(ctx context.Context, id string, lastSeen time.Time) error {
	query := `
		UPDATE devices 
		SET last_seen = $1, updated_at = $2
		WHERE id = $3
	`

	_, err := r.db.Pool.Exec(ctx, query, lastSeen, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update device last seen: %w", err)
	}

	return nil
}

func (r *deviceRepository) scanDeviceRow(row interface{}) (*entities.Device, error) {
	var device entities.Device
	var locationJSON []byte
	var metadataJSON []byte

	switch r := row.(type) {
	case pgx.Row:
		err := r.Scan(
			&device.ID,
			&device.Name,
			&device.Type,
			&locationJSON,
			&device.Status,
			&device.LastSeen,
			&metadataJSON,
			&device.CreatedAt,
			&device.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan device row: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported row type")
	}

	// Parse location JSON
	if locationJSON != nil {
		if err := json.Unmarshal(locationJSON, &device.Location); err != nil {
			return nil, fmt.Errorf("failed to unmarshal location: %w", err)
		}
	}

	// Parse metadata JSON
	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &device.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return &device, nil
}

func (r *deviceRepository) scanDeviceRows(rows pgx.Rows) (*entities.Device, error) {
	var device entities.Device
	var locationJSON []byte
	var metadataJSON []byte

	err := rows.Scan(
		&device.ID,
		&device.Name,
		&device.Type,
		&locationJSON,
		&device.Status,
		&device.LastSeen,
		&metadataJSON,
		&device.CreatedAt,
		&device.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan device row: %w", err)
	}

	// Parse location JSON
	if locationJSON != nil {
		if err := json.Unmarshal(locationJSON, &device.Location); err != nil {
			return nil, fmt.Errorf("failed to unmarshal location: %w", err)
		}
	}

	// Parse metadata JSON
	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &device.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return &device, nil
}
