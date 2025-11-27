package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"mqtt_ingest/internal/domain/repositories"
	"go.opentelemetry.io/otel/trace"
	"github.com/sirupsen/logrus"
)

type MQTTService struct {
	mqttRepo       repositories.MQTTRepository
	sensorService  *SensorDataService
	tracer         trace.Tracer
	logger         *logrus.Logger
}

func NewMQTTService(
	mqttRepo repositories.MQTTRepository,
	sensorService *SensorDataService,
	tracer trace.Tracer,
	logger *logrus.Logger,
) *MQTTService {
	return &MQTTService{
		mqttRepo:       mqttRepo,
		sensorService:  sensorService,
		tracer:         tracer,
		logger:         logger,
	}
}

func (m *MQTTService) Start(ctx context.Context) error {
	ctx, span := m.tracer.Start(ctx, "MQTTService.Start")
	defer span.End()

	// Create sensor data handler
	sensorDataHandler := func(ctx context.Context, topic string, payload []byte) error {
		return m.sensorService.ProcessSensorData(ctx, topic, payload)
	}

	// Create device status handler
	deviceStatusHandler := func(ctx context.Context, topic string, payload []byte) error {
		return m.handleDeviceStatus(ctx, topic, payload)
	}

	// Subscribe to topics with specific handlers
	topicHandlers := map[string]repositories.MessageHandler{
		"sensors/+/data":    sensorDataHandler,
		"devices/+/status":  deviceStatusHandler,
	}

	if err := m.mqttRepo.Subscribe(ctx, topicHandlers); err != nil {
		return fmt.Errorf("failed to subscribe to MQTT topics: %w", err)
	}

	return nil
}

func (m *MQTTService) Stop(ctx context.Context) error {
	ctx, span := m.tracer.Start(ctx, "MQTTService.Stop")
	defer span.End()

	if err := m.mqttRepo.Disconnect(); err != nil {
		return fmt.Errorf("failed to disconnect from MQTT broker: %w", err)
	}

	return nil
}

func (m *MQTTService) IsConnected() bool {
	return m.mqttRepo.IsConnected()
}

func (m *MQTTService) Publish(ctx context.Context, topic string, payload interface{}) error {
	ctx, span := m.tracer.Start(ctx, "MQTTService.Publish")
	defer span.End()

	return m.mqttRepo.Publish(ctx, topic, payload)
}

// handleDeviceStatus processes device status messages
func (m *MQTTService) handleDeviceStatus(ctx context.Context, topic string, payload []byte) error {
	ctx, span := m.tracer.Start(ctx, "MQTTService.handleDeviceStatus")
	defer span.End()

	// Extract device ID from topic
	deviceID := extractDeviceIDFromTopic(topic)
	if deviceID == "" {
		return fmt.Errorf("failed to extract device ID from topic: %s", topic)
	}

	// Parse device status
	var status struct {
		Status    string                 `json:"status"`
		Timestamp time.Time              `json:"timestamp"`
		Metadata  map[string]interface{} `json:"metadata,omitempty"`
	}

	if err := json.Unmarshal(payload, &status); err != nil {
		return fmt.Errorf("failed to parse device status: %w", err)
	}

	// Log device status update
	m.logger.Infof("Device %s status updated to: %s", deviceID, status.Status)

	// Here you can add business logic for device status changes
	// For example: send alerts, update device state, trigger actions, etc.

	return nil
}

// SubscribeToTopics subscribes to multiple topics with a default handler
func (m *MQTTService) SubscribeToTopics(ctx context.Context, topics []string, handler repositories.MessageHandler) error {
	ctx, span := m.tracer.Start(ctx, "MQTTService.SubscribeToTopics")
	defer span.End()

	return m.mqttRepo.SubscribeWithDefaultHandler(ctx, topics, handler)
}

// SubscribeToTopic subscribes to a single topic with a specific handler
func (m *MQTTService) SubscribeToTopic(ctx context.Context, topic string, handler repositories.MessageHandler) error {
	ctx, span := m.tracer.Start(ctx, "MQTTService.SubscribeToTopic")
	defer span.End()

	return m.mqttRepo.SubscribeToTopic(ctx, topic, handler)
}

// SubscribeWithHandlers subscribes to multiple topics with specific handlers
func (m *MQTTService) SubscribeWithHandlers(ctx context.Context, topicHandlers map[string]repositories.MessageHandler) error {
	ctx, span := m.tracer.Start(ctx, "MQTTService.SubscribeWithHandlers")
	defer span.End()

	return m.mqttRepo.Subscribe(ctx, topicHandlers)
}

// Helper function to extract device ID from MQTT topic
func extractDeviceIDFromTopic(topic string) string {
	// Example topics: "sensors/device123/data", "devices/device123/status"
	parts := strings.Split(topic, "/")
	if len(parts) >= 2 {
		return parts[1]
	}
	return ""
}
