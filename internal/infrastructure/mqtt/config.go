package mqtt

type MQTTConfig struct {
	Broker   string `json:"broker"`
	ClientID string `json:"client_id"`
	Username string `json:"username"`
	Password string `json:"password"`
	QoS      int    `json:"qos"`
	Retained bool   `json:"retained"`
	Topics   []string `json:"topics"`
}
