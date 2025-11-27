package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"mqtt_ingest/internal/domain/repositories"
	"github.com/sirupsen/logrus"
)

type mqttClient struct {
	client   mqtt.Client
	config   MQTTConfig
	logger   *logrus.Logger
	handlers map[string]repositories.MessageHandler
}

func NewMQTTClient(config MQTTConfig, logger interface{}) repositories.MQTTRepository {
	var logrusLogger *logrus.Logger
	
	// Try to get logrus.Logger directly
	if directLogger, ok := logger.(*logrus.Logger); ok {
		logrusLogger = directLogger
	} else if loggerWithMethods, hasLogger := logger.(interface{ GetLogger() *logrus.Logger }); hasLogger {
		// Try to get from our logging wrapper
		logrusLogger = loggerWithMethods.GetLogger()
	} else {
		panic("logger must be of type *logrus.Logger or implement GetLogger() method")
	}
	
	return &mqttClient{
		config:   config,
		logger:   logrusLogger,
		handlers: make(map[string]repositories.MessageHandler),
	}
}

func (m *mqttClient) Connect(ctx context.Context) error {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(m.config.Broker)
	opts.SetClientID(m.config.ClientID)
	opts.SetCleanSession(true)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(10 * time.Second)
	opts.SetKeepAlive(60 * time.Second)

	if m.config.Username != "" {
		opts.SetUsername(m.config.Username)
	}
	if m.config.Password != "" {
		opts.SetPassword(m.config.Password)
	}

	// Set connection handlers
	opts.OnConnect = func(client mqtt.Client) {
		m.logger.Info("Connected to MQTT broker")
	}

	opts.OnConnectionLost = func(client mqtt.Client, err error) {
		m.logger.Errorf("Lost connection to MQTT broker: %v", err)
	}

	opts.OnReconnecting = func(client mqtt.Client, opts *mqtt.ClientOptions) {
		m.logger.Info("Attempting to reconnect to MQTT broker")
	}

	m.client = mqtt.NewClient(opts)
	token := m.client.Connect()
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %w", token.Error())
	}

	m.logger.Info("Successfully connected to MQTT broker")
	return nil
}

// Subscribe subscribes to multiple topics with their specific handlers
func (m *mqttClient) Subscribe(ctx context.Context, topicHandlers map[string]repositories.MessageHandler) error {
	if m.client == nil {
		return fmt.Errorf("MQTT client not connected")
	}

	for topic, handler := range topicHandlers {
		// Store the specific handler for this topic
		m.handlers[topic] = handler
		
		token := m.client.Subscribe(topic, byte(m.config.QoS), func(client mqtt.Client, msg mqtt.Message) {
			// Use the specific handler for this topic
			if specificHandler, exists := m.handlers[msg.Topic()]; exists {
				if err := specificHandler(ctx, msg.Topic(), msg.Payload()); err != nil {
					m.logger.Errorf("Error handling MQTT message from topic %s: %v", msg.Topic(), err)
				}
			} else {
				m.logger.Warnf("No handler found for topic: %s", msg.Topic())
			}
		})

		if token.Wait() && token.Error() != nil {
			return fmt.Errorf("failed to subscribe to topic %s: %w", topic, token.Error())
		}

		m.logger.Infof("Subscribed to MQTT topic: %s with specific handler", topic)
	}

	return nil
}

// SubscribeWithDefaultHandler subscribes to multiple topics using a default handler
func (m *mqttClient) SubscribeWithDefaultHandler(ctx context.Context, topics []string, handler repositories.MessageHandler) error {
	if m.client == nil {
		return fmt.Errorf("MQTT client not connected")
	}

	for _, topic := range topics {
		// Store the default handler for this topic
		m.handlers[topic] = handler
		
		token := m.client.Subscribe(topic, byte(m.config.QoS), func(client mqtt.Client, msg mqtt.Message) {
			// Use the default handler
			if err := handler(ctx, msg.Topic(), msg.Payload()); err != nil {
				m.logger.Errorf("Error handling MQTT message from topic %s: %v", msg.Topic(), err)
			}
		})

		if token.Wait() && token.Error() != nil {
			return fmt.Errorf("failed to subscribe to topic %s: %w", topic, token.Error())
		}

		m.logger.Infof("Subscribed to MQTT topic: %s with default handler", topic)
	}

	return nil
}

// SubscribeToTopic subscribes to a single topic with a specific handler
func (m *mqttClient) SubscribeToTopic(ctx context.Context, topic string, handler repositories.MessageHandler) error {
	topicHandlers := map[string]repositories.MessageHandler{
		topic: handler,
	}
	return m.Subscribe(ctx, topicHandlers)
}

func (m *mqttClient) Publish(ctx context.Context, topic string, payload interface{}) error {
	if m.client == nil {
		return fmt.Errorf("MQTT client not connected")
	}

	var message []byte
	var err error

	switch v := payload.(type) {
	case []byte:
		message = v
	case string:
		message = []byte(v)
	default:
		// Try to marshal to JSON
		if message, err = json.Marshal(payload); err != nil {
			return fmt.Errorf("failed to marshal payload: %w", err)
		}
	}

	token := m.client.Publish(topic, byte(m.config.QoS), m.config.Retained, message)
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to publish message to topic %s: %w", topic, token.Error())
	}

	m.logger.Debugf("Published message to MQTT topic: %s", topic)
	return nil
}

func (m *mqttClient) Disconnect() error {
	if m.client != nil && m.client.IsConnected() {
		m.client.Disconnect(250)
		m.logger.Info("Disconnected from MQTT broker")
	}
	return nil
}

func (m *mqttClient) IsConnected() bool {
	return m.client != nil && m.client.IsConnected()
}
