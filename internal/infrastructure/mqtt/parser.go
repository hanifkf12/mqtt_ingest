package mqtt

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"mqtt_ingest/internal/domain/entities"
	"mqtt_ingest/internal/domain/repositories"
	"github.com/google/uuid"
)

type sensorDataParser struct{}

func NewSensorDataParser() repositories.SensorDataParser {
	return &sensorDataParser{}
}

func (p *sensorDataParser) Parse(topic string, payload []byte) (*entities.SensorData, error) {
	// Extract device ID from topic pattern: sensors/{device_id}/data
	deviceID, err := p.extractDeviceID(topic)
	if err != nil {
		return nil, fmt.Errorf("failed to extract device ID from topic: %w", err)
	}

	// Parse payload
	var rawData map[string]interface{}
	if err := json.Unmarshal(payload, &rawData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	// Extract sensor data
	sensorData := &entities.SensorData{
		ID:        uuid.New(),
		DeviceID:  deviceID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Extract sensor type
	if sensorType, ok := rawData["sensor_type"].(string); ok {
		sensorData.SensorType = sensorType
	} else {
		sensorData.SensorType = "unknown"
	}

	// Extract value
	if value, ok := rawData["value"]; ok {
		switch v := value.(type) {
		case float64:
			sensorData.Value = v
		case int:
			sensorData.Value = float64(v)
		case string:
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				sensorData.Value = f
			} else {
				return nil, fmt.Errorf("invalid value format: %s", v)
			}
		default:
			return nil, fmt.Errorf("unsupported value type: %T", value)
		}
	} else {
		return nil, fmt.Errorf("missing required field: value")
	}

	// Extract unit
	if unit, ok := rawData["unit"].(string); ok {
		sensorData.Unit = unit
	}

	// Extract timestamp
	if timestamp, ok := rawData["timestamp"]; ok {
		switch v := timestamp.(type) {
		case string:
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				sensorData.Timestamp = t
			} else if t, err := time.Parse("2006-01-02T15:04:05Z", v); err == nil {
				sensorData.Timestamp = t
			} else {
				sensorData.Timestamp = time.Now()
			}
		case float64:
			// Unix timestamp
			sensorData.Timestamp = time.Unix(int64(v), 0)
		default:
			sensorData.Timestamp = time.Now()
		}
	} else {
		sensorData.Timestamp = time.Now()
	}

	// Extract location
	if location, ok := rawData["location"].(map[string]interface{}); ok {
		loc := &entities.Location{}
		if lat, ok := location["latitude"].(float64); ok {
			loc.Latitude = lat
		}
		if lon, ok := location["longitude"].(float64); ok {
			loc.Longitude = lon
		}
		if alt, ok := location["altitude"].(float64); ok {
			loc.Altitude = &alt
		}
		sensorData.Location = loc
	}

	// Extract metadata
	if metadata, ok := rawData["metadata"].(map[string]interface{}); ok {
		sensorData.Metadata = metadata
	}

	return sensorData, nil
}

func (p *sensorDataParser) Validate(data *entities.SensorData) error {
	if data.DeviceID == "" {
		return fmt.Errorf("device ID is required")
	}

	if data.SensorType == "" {
		return fmt.Errorf("sensor type is required")
	}

	if data.Value == 0 && data.Value != 0 { // Check for NaN or invalid values
		return fmt.Errorf("invalid sensor value")
	}

	// Validate sensor type
	validSensorTypes := map[string]bool{
		"temperature": true,
		"humidity":    true,
		"pressure":    true,
		"light":       true,
		"motion":      true,
		"co2":         true,
		"voltage":     true,
		"current":     true,
		"custom":      true,
	}

	if !validSensorTypes[data.SensorType] {
		return fmt.Errorf("invalid sensor type: %s", data.SensorType)
	}

	// Validate timestamp
	if data.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}

	// Validate location if provided
	if data.Location != nil {
		if data.Location.Latitude < -90 || data.Location.Latitude > 90 {
			return fmt.Errorf("invalid latitude: %f", data.Location.Latitude)
		}
		if data.Location.Longitude < -180 || data.Location.Longitude > 180 {
			return fmt.Errorf("invalid longitude: %f", data.Location.Longitude)
		}
		if data.Location.Altitude != nil {
			// No specific altitude validation needed
		}
	}

	return nil
}

func (p *sensorDataParser) extractDeviceID(topic string) (string, error) {
	// Pattern: sensors/{device_id}/data
	re := regexp.MustCompile(`^sensors/([^/]+)/data$`)
	matches := re.FindStringSubmatch(topic)
	if len(matches) != 2 {
		return "", fmt.Errorf("invalid topic format: %s", topic)
	}
	return matches[1], nil
}

// Alternative parser for different payload formats
type JSONSensorDataParser struct {
	*sensorDataParser
}

func NewJSONSensorDataParser() repositories.SensorDataParser {
	return &JSONSensorDataParser{
		sensorDataParser: &sensorDataParser{},
	}
}

func (p *JSONSensorDataParser) Parse(topic string, payload []byte) (*entities.SensorData, error) {
	deviceID, err := p.extractDeviceID(topic)
	if err != nil {
		return nil, fmt.Errorf("failed to extract device ID from topic: %w", err)
	}

	// Try different JSON formats
	var data map[string]interface{}
	if err := json.Unmarshal(payload, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON payload: %w", err)
	}

	sensorData := &entities.SensorData{
		ID:        uuid.New(),
		DeviceID:  deviceID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Handle different field naming conventions
	if val, ok := data["sensorType"].(string); ok {
		sensorData.SensorType = val
	} else if val, ok := data["sensor_type"].(string); ok {
		sensorData.SensorType = val
	} else {
		sensorData.SensorType = "unknown"
	}

	if val, ok := data["sensorValue"]; ok {
		sensorData.Value = p.parseFloat(val)
	} else if val, ok := data["sensor_value"]; ok {
		sensorData.Value = p.parseFloat(val)
	} else if val, ok := data["value"]; ok {
		sensorData.Value = p.parseFloat(val)
	} else {
		return nil, fmt.Errorf("missing required field: value")
	}

	if val, ok := data["unit"].(string); ok {
		sensorData.Unit = val
	}

	if val, ok := data["timestamp"]; ok {
		sensorData.Timestamp = p.parseTimestamp(val)
	} else {
		sensorData.Timestamp = time.Now()
	}

	if loc, ok := data["location"].(map[string]interface{}); ok {
		sensorData.Location = p.parseLocation(loc)
	}

	if meta, ok := data["metadata"].(map[string]interface{}); ok {
		sensorData.Metadata = meta
	}

	return sensorData, nil
}

func (p *JSONSensorDataParser) parseFloat(value interface{}) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return 0
}

func (p *JSONSensorDataParser) parseTimestamp(value interface{}) time.Time {
	switch v := value.(type) {
	case string:
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t
		}
		if t, err := time.Parse("2006-01-02T15:04:05Z", v); err == nil {
			return t
		}
	case float64:
		return time.Unix(int64(v), 0)
	}
	return time.Now()
}

func (p *JSONSensorDataParser) parseLocation(loc map[string]interface{}) *entities.Location {
	location := &entities.Location{}
	if lat, ok := loc["latitude"].(float64); ok {
		location.Latitude = lat
	}
	if lon, ok := loc["longitude"].(float64); ok {
		location.Longitude = lon
	}
	if alt, ok := loc["altitude"].(float64); ok {
		location.Altitude = &alt
	}
	return location
}
