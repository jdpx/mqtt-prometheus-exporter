package transformers

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jdpx/mqtt-prometheus-exporter/internal/config"
	"github.com/jdpx/mqtt-prometheus-exporter/internal/crypto"
	log "github.com/sirupsen/logrus"
)

// ParseShellyMessage parses Shelly MQTT messages
func ParseShellyMessage(device *config.Device, topic string, payload []byte, bindKeys map[string]string) (*config.SensorData, error) {
	// Check if this is a Shelly BLU device with encrypted payload
	if strings.Contains(device.DeviceType, "shelly_blu") {
		return parseShellyBLU(device, topic, payload, bindKeys)
	}

	// Parse regular Shelly MQTT messages
	return parseShellyRegular(device, topic, payload)
}

// parseShellyBLU handles encrypted Shelly BLU messages
func parseShellyBLU(device *config.Device, topic string, payload []byte, bindKeys map[string]string) (*config.SensorData, error) {
	// Get bind key for this device
	bindKey, exists := bindKeys[device.MACAddress]
	if !exists {
		return nil, fmt.Errorf("no bind key found for device %s", device.MACAddress)
	}

	// Check if payload is encrypted
	if !crypto.IsShellyBLUEncrypted(payload) {
		log.WithField("topic", topic).Debug("payload appears to be unencrypted")
		return parseShellyRegular(device, topic, payload)
	}

	// Decrypt payload
	decrypted, err := crypto.DecryptShellyBLU(payload, bindKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt Shelly BLU payload: %w", err)
	}

	log.WithFields(log.Fields{
		"topic":     topic,
		"device":    device.DeviceName,
		"original":  len(payload),
		"decrypted": len(decrypted),
	}).Debug("decrypted Shelly BLU payload")

	// Parse decrypted data
	return parseShellyBLUEvent(device, topic, decrypted)
}

// parseShellyBLUEvent parses decrypted Shelly BLU event data
func parseShellyBLUEvent(device *config.Device, topic string, data []byte) (*config.SensorData, error) {
	// Parse the decrypted event data
	event, err := crypto.ParseShellyBLUEvent(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Shelly BLU event: %w", err)
	}

	result := &config.SensorData{
		Timestamp: time.Now().Unix(),
	}

	// Extract sensor data based on device type and event content
	// This is a simplified implementation - you'll need to implement
	// the actual Shelly BLU protocol parsing based on documentation

	// For Shelly BLU H&T (temperature and humidity)
	if strings.Contains(device.DeviceType, "ht") {
		if temp, ok := event["temperature"]; ok {
			if tempFloat, err := parseFloat(temp); err == nil {
				result.Temperature = &tempFloat
			}
		}
		if hum, ok := event["humidity"]; ok {
			if humFloat, err := parseFloat(hum); err == nil {
				result.Humidity = &humFloat
			}
		}
	}

	// For Shelly BLU Door/Window
	if strings.Contains(device.DeviceType, "door") || strings.Contains(device.DeviceType, "window") {
		if open, ok := event["open"]; ok {
			if openBool, err := parseBool(open); err == nil {
				result.DoorOpen = &openBool
			}
		}
	}

	// Battery level (common to all Shelly BLU devices)
	if battery, ok := event["battery"]; ok {
		if batteryFloat, err := parseFloat(battery); err == nil {
			result.Battery = &batteryFloat
		}
	}

	return result, nil
}

// parseShellyRegular handles regular Shelly MQTT messages (non-encrypted)
func parseShellyRegular(device *config.Device, topic string, payload []byte) (*config.SensorData, error) {
	var data map[string]interface{}
	if err := json.Unmarshal(payload, &data); err != nil {
		return nil, fmt.Errorf("failed to parse JSON payload: %w", err)
	}

	result := &config.SensorData{
		Timestamp: time.Now().Unix(),
	}

	// Parse based on topic structure
	// Shelly devices typically use topics like:
	// shellies/shellyht-<mac>/sensor/temperature
	// shellies/shellyht-<mac>/sensor/humidity
	// shellies/shellyht-<mac>/sensor/battery

	if strings.Contains(topic, "/sensor/temperature") {
		if temp, ok := data["tC"].(float64); ok {
			result.Temperature = &temp
		}
	}

	if strings.Contains(topic, "/sensor/humidity") {
		if hum, ok := data["hum"].(float64); ok {
			result.Humidity = &hum
		}
	}

	if strings.Contains(topic, "/sensor/battery") {
		if battery, ok := data["bat"].(float64); ok {
			result.Battery = &battery
		}
	}

	// Handle door/window sensors
	if strings.Contains(topic, "/sensor/state") {
		if state, ok := data["state"].(bool); ok {
			result.DoorOpen = &state
		}
	}

	return result, nil
}
