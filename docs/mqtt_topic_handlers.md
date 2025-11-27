# MQTT Topic-Handler Pairing Guide

## Overview

The MQTT ingestion service now supports **topic-specific handler pairing**, allowing you to assign different handlers to different MQTT topics. This provides more granular control over message processing and enables specialized business logic for each topic type.

## Features

### ✅ Multiple Subscription Methods

1. **`Subscribe(ctx, topicHandlers)`** - Subscribe to multiple topics with specific handlers
2. **`SubscribeWithDefaultHandler(ctx, topics, handler)`** - Subscribe to multiple topics with a default handler
3. **`SubscribeToTopic(ctx, topic, handler)`** - Subscribe to a single topic with a specific handler

### ✅ Flexible Topic Patterns

- **Single topic**: `"sensors/device123/data"`
- **Wildcard topics**: `"sensors/+/data"`, `"devices/+/status"`
- **Multi-level wildcards**: `"sensors/#"`

### ✅ Handler Management

- Each topic can have its own dedicated handler function
- Handlers are stored in a map for efficient lookup
- Automatic fallback to warn if no handler is found

## Usage Examples

### 1. Basic Topic-Handler Pairing

```go
// Create topic handlers map
topicHandlers := map[string]repositories.MessageHandler{
    "sensors/+/temperature": handleTemperatureData,
    "sensors/+/humidity":    handleHumidityData,
    "devices/+/status":      handleDeviceStatus,
    "alerts/+/critical":     handleCriticalAlerts,
}

// Subscribe with specific handlers
err := mqttClient.Subscribe(ctx, topicHandlers)
```

### 2. Default Handler for Multiple Topics

```go
// Use one handler for multiple topics
topics := []string{"sensors/+/data", "devices/+/events"}
defaultHandler := handleGenericSensorData

err := mqttClient.SubscribeWithDefaultHandler(ctx, topics, defaultHandler)
```

### 3. Single Topic Subscription

```go
// Subscribe to one specific topic
err := mqttClient.SubscribeToTopic(ctx, "system/health", handleSystemHealth)
```

### 4. Using MQTT Service

```go
// With MQTT service
mqttService := services.NewMQTTService(mqttClient, sensorService, tracer, logger)

// Method 1: Subscribe with specific handlers
topicHandlers := map[string]repositories.MessageHandler{
    "sensors/+/data":    sensorDataHandler,
    "devices/+/status":  deviceStatusHandler,
}
err := mqttService.SubscribeWithHandlers(ctx, topicHandlers)

// Method 2: Subscribe with default handler
topics := []string{"sensors/+/data", "devices/+/status"}
err := mqttService.SubscribeToTopics(ctx, topics, defaultHandler)

// Method 3: Single topic subscription
err := mqttService.SubscribeToTopic(ctx, "alerts/critical", alertHandler)
```

## Handler Function Signature

All handler functions must follow this signature:

```go
func handler(ctx context.Context, topic string, payload []byte) error {
    // Process the message
    // topic: The actual topic that received the message
    // payload: The message payload as bytes
    return nil // or error if processing fails
}
```

## Advanced Examples

### 1. Dynamic Topic Subscription

```go
func setupDynamicSubscriptions(mqttClient repositories.MQTTRepository) {
    deviceTypes := []string{"temperature", "humidity", "pressure"}
    locations := []string{"factory1", "factory2", "warehouse"}
    
    topicHandlers := make(map[string]repositories.MessageHandler)
    
    for _, deviceType := range deviceTypes {
        for _, location := range locations {
            topic := fmt.Sprintf("sensors/%s/%s", location, deviceType)
            
            switch deviceType {
            case "temperature":
                topicHandlers[topic] = handleTemperatureData
            case "humidity":
                topicHandlers[topic] = handleHumidityData
            case "pressure":
                topicHandlers[topic] = handlePressureData
            }
        }
    }
    
    mqttClient.Subscribe(ctx, topicHandlers)
}
```

### 2. Handler with Business Logic

```go
func handleTemperatureData(ctx context.Context, topic string, payload []byte) error {
    // Extract device ID from topic
    deviceID := extractDeviceIDFromTopic(topic)
    
    // Parse temperature data
    var tempData struct {
        Value     float64   `json:"value"`
        Unit      string    `json:"unit"`
        Timestamp time.Time `json:"timestamp"`
    }
    
    if err := json.Unmarshal(payload, &tempData); err != nil {
        return fmt.Errorf("failed to parse temperature data: %w", err)
    }
    
    // Business logic
    if tempData.Value > 80.0 {
        // Send high temperature alert
        sendAlert(ctx, deviceID, "HIGH_TEMPERATURE", tempData.Value)
    }
    
    // Store in database
    if err := storeSensorData(ctx, deviceID, "temperature", tempData.Value); err != nil {
        return fmt.Errorf("failed to store temperature data: %w", err)
    }
    
    return nil
}
```

### 3. Error Handling in Handlers

```go
func handleDeviceStatus(ctx context.Context, topic string, payload []byte) error {
    deviceID := extractDeviceIDFromTopic(topic)
    
    var status struct {
        Status string `json:"status"`
    }
    
    if err := json.Unmarshal(payload, &status); err != nil {
        // Log error but don't fail the subscription
        log.Printf("Failed to parse device status for %s: %v", deviceID, err)
        return nil
    }
    
    // Update device status in database
    if err := updateDeviceStatus(ctx, deviceID, status.Status); err != nil {
        log.Printf("Failed to update device status for %s: %v", deviceID, err)
        return err
    }
    
    // Send notification if device went offline
    if status.Status == "offline" {
        notifyDeviceOffline(ctx, deviceID)
    }
    
    return nil
}
```

## Best Practices

### 1. **Topic Naming Convention**

```
sensors/{location}/{device_type}/{device_id}/data
devices/{device_id}/status
alerts/{severity}/{type}
system/{component}/health
```

### 2. **Handler Organization**

```go
// Group related handlers
var SensorDataHandlers = map[string]repositories.MessageHandler{
    "sensors/+/temperature": handleTemperatureData,
    "sensors/+/humidity":    handleHumidityData,
    "sensors/+/pressure":    handlePressureData,
}

var DeviceHandlers = map[string]repositories.MessageHandler{
    "devices/+/status":      handleDeviceStatus,
    "devices/+/heartbeat":   handleDeviceHeartbeat,
}

var AlertHandlers = map[string]repositories.MessageHandler{
    "alerts/+/critical":     handleCriticalAlerts,
    "alerts/+/warning":      handleWarningAlerts,
}
```

### 3. **Error Handling**

- Always handle JSON parsing errors gracefully
- Log errors but don't necessarily fail the handler
- Use context for cancellation and timeouts
- Return errors only when the subscription should fail

### 4. **Performance Considerations**

- Keep handlers lightweight and fast
- Use goroutines for long-running operations
- Implement proper rate limiting if needed
- Consider message batching for high-volume topics

### 5. **Testing Handlers**

```go
func TestTemperatureHandler(t *testing.T) {
    ctx := context.Background()
    topic := "sensors/room1/temperature/device123"
    payload := []byte(`{"value": 25.5, "unit": "celsius", "timestamp": "2023-01-01T12:00:00Z"}`)
    
    err := handleTemperatureData(ctx, topic, payload)
    
    assert.NoError(t, err)
    // Add assertions for database calls, alerts, etc.
}
```

## Configuration

### Environment Variables

```bash
# MQTT Configuration
MQTT_BROKER=tcp://localhost:1883
MQTT_CLIENT_ID=mqtt-ingest
MQTT_QoS=1

# Topic Configuration
MQTT_TOPICS=sensors/+/data,devices/+/status,alerts/+/critical
```

### Programmatic Configuration

```go
mqttConfig := mqtt.MQTTConfig{
    Broker:   "tcp://localhost:1883",
    ClientID: "mqtt-ingest",
    QoS:      1,
    Topics:   []string{"sensors/+/data", "devices/+/status"},
}
```

## Monitoring and Debugging

### Logging

Each subscription and message handling is logged:

```
INFO: Subscribed to MQTT topic: sensors/+/temperature with specific handler
INFO: Processing message from topic: sensors/room1/temperature/device123
ERROR: Error handling MQTT message from topic sensors/room1/temperature/device123: JSON parse error
WARN: No handler found for topic: unknown/topic
```

### Metrics

The service tracks metrics for:
- Message count per topic
- Handler execution time
- Error rates per topic
- Subscription status

## Migration from Old API

### Before (Single Handler)
```go
topics := []string{"sensors/+/data", "devices/+/status"}
handler := func(ctx context.Context, topic string, payload []byte) error {
    // Handle all topics with same logic
    return processMessage(ctx, topic, payload)
}
mqttClient.Subscribe(ctx, topics, handler)
```

### After (Topic-Specific Handlers)
```go
topicHandlers := map[string]repositories.MessageHandler{
    "sensors/+/data":   handleSensorData,
    "devices/+/status": handleDeviceStatus,
}
mqttClient.Subscribe(ctx, topicHandlers)
```

## Troubleshooting

### Common Issues

1. **Handler Not Found**
   - Check topic pattern matching
   - Ensure handler is properly registered

2. **Subscription Fails**
   - Verify MQTT broker connection
   - Check topic syntax and permissions

3. **Handler Errors**
   - Review handler implementation
   - Check payload format and validation

### Debug Mode

Enable verbose logging to debug issues:

```bash
./mqtt-ingest start --verbose
```

This will show detailed logs for:
- Topic subscription attempts
- Message routing
- Handler execution
- Error details

---

## 📚 Additional Resources

- [MQTT Specification](https://mqtt.org/)
- [Eclipse Paho MQTT Client](https://www.eclipse.org/paho/)
- [Go Context Package](https://golang.org/pkg/context/)
- [Clean Architecture Guide](../README.md)
