package services

import (
	"context"
	"fmt"
	"time"

	"mqtt_ingest/internal/domain/entities"
	"mqtt_ingest/internal/domain/repositories"
	"go.opentelemetry.io/otel/trace"
)

type SensorDataService struct {
	sensorRepo repositories.SensorDataRepository
	deviceRepo repositories.DeviceRepository
	parser     repositories.SensorDataParser
	tracer     trace.Tracer
}

func NewSensorDataService(
	sensorRepo repositories.SensorDataRepository,
	deviceRepo repositories.DeviceRepository,
	parser repositories.SensorDataParser,
	tracer trace.Tracer,
) *SensorDataService {
	return &SensorDataService{
		sensorRepo: sensorRepo,
		deviceRepo: deviceRepo,
		parser:     parser,
		tracer:     tracer,
	}
}

func (s *SensorDataService) ProcessSensorData(ctx context.Context, topic string, payload []byte) error {
	ctx, span := s.tracer.Start(ctx, "SensorDataService.ProcessSensorData")
	defer span.End()

	// Parse the incoming MQTT message
	sensorData, err := s.parser.Parse(topic, payload)
	if err != nil {
		return fmt.Errorf("failed to parse sensor data: %w", err)
	}

	// Validate the sensor data
	if err := s.parser.Validate(sensorData); err != nil {
		return fmt.Errorf("invalid sensor data: %w", err)
	}

	// Ensure device exists or create it
	if err := s.ensureDevice(ctx, sensorData.DeviceID); err != nil {
		return fmt.Errorf("failed to ensure device: %w", err)
	}

	// Store sensor data
	if err := s.sensorRepo.Store(ctx, sensorData); err != nil {
		return fmt.Errorf("failed to store sensor data: %w", err)
	}

	// Update device last seen
	if err := s.deviceRepo.UpdateLastSeen(ctx, sensorData.DeviceID, time.Now()); err != nil {
		return fmt.Errorf("failed to update device last seen: %w", err)
	}

	return nil
}

func (s *SensorDataService) GetSensorData(ctx context.Context, deviceID string, limit, offset int) ([]*entities.SensorData, error) {
	ctx, span := s.tracer.Start(ctx, "SensorDataService.GetSensorData")
	defer span.End()

	return s.sensorRepo.FindByDeviceID(ctx, deviceID, limit, offset)
}

func (s *SensorDataService) GetSensorDataByTimeRange(ctx context.Context, deviceID string, startTime, endTime time.Time) ([]*entities.SensorData, error) {
	ctx, span := s.tracer.Start(ctx, "SensorDataService.GetSensorDataByTimeRange")
	defer span.End()

	return s.sensorRepo.FindByTimeRange(ctx, deviceID, startTime, endTime)
}

func (s *SensorDataService) GetLatestSensorData(ctx context.Context, deviceID string) (*entities.SensorData, error) {
	ctx, span := s.tracer.Start(ctx, "SensorDataService.GetLatestSensorData")
	defer span.End()

	return s.sensorRepo.FindLatest(ctx, deviceID)
}

func (s *SensorDataService) GetAggregatedData(ctx context.Context, deviceID, sensorType, interval string, startTime, endTime time.Time) ([]*repositories.AggregatedSensorData, error) {
	ctx, span := s.tracer.Start(ctx, "SensorDataService.GetAggregatedData")
	defer span.End()

	return s.sensorRepo.GetAggregatedData(ctx, deviceID, sensorType, interval, startTime, endTime)
}

func (s *SensorDataService) ensureDevice(ctx context.Context, deviceID string) error {
	ctx, span := s.tracer.Start(ctx, "SensorDataService.ensureDevice")
	defer span.End()

	device, err := s.deviceRepo.FindByID(ctx, deviceID)
	if err != nil {
		return err
	}

	if device == nil {
		// Create new device
		newDevice := &entities.Device{
			ID:        deviceID,
			Name:      fmt.Sprintf("Device %s", deviceID),
			Type:      "unknown",
			Status:    entities.DeviceStatusActive,
			LastSeen:  time.Now(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		return s.deviceRepo.Store(ctx, newDevice)
	}

	return nil
}
