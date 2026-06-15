package config

import (
	"encoding/json"
	"fmt"
	"time"
)

// Config holds exporter configuration; fields are annotated for envconfig.
type Config struct {
	// General
	ListenAddr string `envconfig:"LISTEN_ADDR" default:":9000"`
	LogLevel   string `envconfig:"LOG_LEVEL" default:"info"`
	LogFormat  string `envconfig:"LOG_FORMAT" default:"json"`

	DeviceConfigJSON string `envconfig:"DEVICE_CONFIG_JSON"`

	// MQTT
	MQTTBroker   string `envconfig:"MQTT_BROKER" default:"tcp://localhost:1883"`
	MQTTUsername string `envconfig:"MQTT_USERNAME"`
	MQTTPassword string `envconfig:"MQTT_PASSWORD"`
	MQTTClientID string `envconfig:"MQTT_CLIENT_ID" default:"mqtt_exporter"`
	// MQTT settings
	MQTTKeepAlive         time.Duration `envconfig:"MQTT_KEEP_ALIVE" default:"60s"`
	MQTTConnectTimeout    time.Duration `envconfig:"MQTT_CONNECT_TIMEOUT" default:"30s"`
	MQTTReconnectDelay    time.Duration `envconfig:"MQTT_RECONNECT_DELAY" default:"5s"`
	MQTTMaxReconnectDelay time.Duration `envconfig:"MQTT_MAX_RECONNECT_DELAY" default:"5m"`
}

// LoadDeviceConfig loads device configuration from JSON environment variable
func LoadDeviceConfig(cfg Config) (*DeviceConfig, error) {
	if cfg.DeviceConfigJSON == "" {
		return nil, fmt.Errorf("DEVICE_CONFIG_JSON environment variable is required")
	}

	var config DeviceConfig
	if err := json.Unmarshal([]byte(cfg.DeviceConfigJSON), &config); err != nil {
		return nil, fmt.Errorf("failed to parse device config JSON: %w", err)
	}

	return &config, nil
}

// ExtractShellyBindKeys extracts Shelly bind keys from device configurations
func ExtractShellyBindKeys(deviceConfig *DeviceConfig) *ShellyBindKeys {
	bindKeys := make(map[string]string)

	for _, device := range deviceConfig.Devices {
		if device.BindKey != "" {
			bindKeys[device.MACAddress] = device.BindKey
		}
	}

	return &ShellyBindKeys{BindKeys: bindKeys}
}
