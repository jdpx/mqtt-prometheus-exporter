package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

// Config holds exporter configuration; fields are annotated for envconfig.
type Config struct {
	// General
	ListenAddr string `envconfig:"LISTEN_ADDR" default:":9000"`
	LogLevel   string `envconfig:"LOG_LEVEL" default:"info"`
	LogFormat  string `envconfig:"LOG_FORMAT" default:"json"`

	// MQTT
	MQTTBroker   string `envconfig:"MQTT_BROKER" default:"tcp://localhost:1883"`
	MQTTUsername string `envconfig:"MQTT_USERNAME"`
	MQTTPassword string `envconfig:"MQTT_PASSWORD"`
	MQTTClientID string `envconfig:"MQTT_CLIENT_ID" default:"mqtt_exporter"`

	// Configuration files
	DeviceConfigPath   string `envconfig:"DEVICE_CONFIG_PATH" default:"/config/devices.json"`
	ShellyBindKeysPath string `envconfig:"SHELLY_BIND_KEYS_PATH" default:"/config/shelly_bind_keys.json"`

	// MQTT settings
	MQTTKeepAlive         time.Duration `envconfig:"MQTT_KEEP_ALIVE" default:"60s"`
	MQTTConnectTimeout    time.Duration `envconfig:"MQTT_CONNECT_TIMEOUT" default:"30s"`
	MQTTReconnectDelay    time.Duration `envconfig:"MQTT_RECONNECT_DELAY" default:"5s"`
	MQTTMaxReconnectDelay time.Duration `envconfig:"MQTT_MAX_RECONNECT_DELAY" default:"5m"`
}

// LoadDeviceConfig loads device configuration from JSON file
func LoadDeviceConfig(path string) (*DeviceConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open device config file %s: %w", path, err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read device config file: %w", err)
	}

	var config DeviceConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse device config JSON: %w", err)
	}

	return &config, nil
}

// LoadShellyBindKeys loads Shelly bind keys from JSON file
func LoadShellyBindKeys(path string) (*ShellyBindKeys, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open Shelly bind keys file %s: %w", path, err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read Shelly bind keys file: %w", err)
	}

	var keys ShellyBindKeys
	if err := json.Unmarshal(data, &keys); err != nil {
		return nil, fmt.Errorf("failed to parse Shelly bind keys JSON: %w", err)
	}

	return &keys, nil
}
