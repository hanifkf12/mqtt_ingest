package repositories

import (
	"context"
	"time"

	"mqtt_ingest/internal/domain/entities"
)

type SensorDataRepository interface {
	Store(ctx context.Context, data *entities.SensorData) error
	FindByDeviceID(ctx context.Context, deviceID string, limit, offset int) ([]*entities.SensorData, error)
	FindByTimeRange(ctx context.Context, deviceID string, startTime, endTime time.Time) ([]*entities.SensorData, error)
	FindLatest(ctx context.Context, deviceID string) (*entities.SensorData, error)
	GetAggregatedData(ctx context.Context, deviceID, sensorType string, interval string, startTime, endTime time.Time) ([]*AggregatedSensorData, error)
}

type DeviceRepository interface {
	Store(ctx context.Context, device *entities.Device) error
	FindByID(ctx context.Context, id string) (*entities.Device, error)
	FindAll(ctx context.Context, limit, offset int) ([]*entities.Device, error)
	UpdateStatus(ctx context.Context, id string, status entities.DeviceStatus) error
	UpdateLastSeen(ctx context.Context, id string, lastSeen time.Time) error
}

type AggregatedSensorData struct {
	DeviceID   string    `json:"device_id" db:"device_id"`
	SensorType string    `json:"sensor_type" db:"sensor_type"`
	Interval   string    `json:"interval" db:"interval"`
	TimeBucket time.Time `json:"time_bucket" db:"time_bucket"`
	Avg        float64   `json:"avg" db:"avg"`
	Min        float64   `json:"min" db:"min"`
	Max        float64   `json:"max" db:"max"`
	Count      int64     `json:"count" db:"count"`
}
