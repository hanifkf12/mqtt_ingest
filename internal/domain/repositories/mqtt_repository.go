package repositories

import (
	"context"

	"mqtt_ingest/internal/domain/entities"
)

type MQTTRepository interface {
	Connect(ctx context.Context) error
	Subscribe(ctx context.Context, topicHandlers map[string]MessageHandler) error
	SubscribeWithDefaultHandler(ctx context.Context, topics []string, handler MessageHandler) error
	SubscribeToTopic(ctx context.Context, topic string, handler MessageHandler) error
	Publish(ctx context.Context, topic string, payload interface{}) error
	Disconnect() error
	IsConnected() bool
}

type SensorDataParser interface {
	Parse(topic string, payload []byte) (*entities.SensorData, error)
	Validate(data *entities.SensorData) error
}

type MessageHandler func(ctx context.Context, topic string, payload []byte) error

type MQTTMessage struct {
	Topic   string                 `json:"topic"`
	Payload []byte                 `json:"payload"`
	QoS     int                    `json:"qos"`
	Retained bool                  `json:"retained"`
	Headers map[string]interface{} `json:"headers,omitempty"`
}
