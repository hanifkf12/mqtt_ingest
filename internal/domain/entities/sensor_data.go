package entities

import (
	"time"

	"github.com/google/uuid"
)

type SensorData struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	DeviceID    string     `json:"device_id" db:"device_id"`
	SensorType  string     `json:"sensor_type" db:"sensor_type"`
	Value       float64    `json:"value" db:"value"`
	Unit        string     `json:"unit" db:"unit"`
	Timestamp   time.Time  `json:"timestamp" db:"timestamp"`
	Location    *Location  `json:"location,omitempty" db:"location"`
	Metadata    map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type Location struct {
	Latitude  float64 `json:"latitude" db:"latitude"`
	Longitude float64 `json:"longitude" db:"longitude"`
	Altitude  *float64 `json:"altitude,omitempty" db:"altitude"`
}

type Device struct {
	ID          string                 `json:"id" db:"id"`
	Name        string                 `json:"name" db:"name"`
	Type        string                 `json:"type" db:"type"`
	Location    *Location              `json:"location,omitempty" db:"location"`
	Status      DeviceStatus           `json:"status" db:"status"`
	LastSeen    time.Time              `json:"last_seen" db:"last_seen"`
	Metadata    map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at" db:"updated_at"`
}

type DeviceStatus string

const (
	DeviceStatusActive   DeviceStatus = "active"
	DeviceStatusInactive DeviceStatus = "inactive"
	DeviceStatusError    DeviceStatus = "error"
)

type SensorType string

const (
	SensorTypeTemperature SensorType = "temperature"
	SensorTypeHumidity    SensorType = "humidity"
	SensorTypePressure    SensorType = "pressure"
	SensorTypeLight       SensorType = "light"
	SensorTypeMotion      SensorType = "motion"
	SensorTypeCO2         SensorType = "co2"
	SensorTypeVoltage     SensorType = "voltage"
	SensorTypeCurrent     SensorType = "current"
	SensorTypeCustom      SensorType = "custom"
)
