package transformers

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jdpx/mqtt-prometheus-exporter/internal/config"
	log "github.com/sirupsen/logrus"
)

// ParseGenericMessage parses generic MQTT messages (fallback)
func ParseGenericMessage(device *config.Device, topic string, payload []byte) (*config.SensorData, error) {
	var data map[string]interface{}
	if err := json.Unmarshal(payload, &data); err != nil {
		return nil, fmt.Errorf("failed to parse JSON payload: %w", err)
	}

	result := &config.SensorData{
		Timestamp: time.Now().Unix(),
	}

	log.WithFields(log.Fields{
		"topic":  topic,
		"device": device.DeviceName,
		"data":   data,
	}).Debug("parsing generic message")

	// Try to extract common sensor values
	// This is a generic parser that looks for common field names

	// Temperature fields
	for _, field := range []string{"temperature", "temp", "tC", "t", "value"} {
		if val, ok := data[field]; ok {
			if temp, err := parseFloat(val); err == nil {
				result.Temperature = &temp
				break
			}
		}
	}

	// Humidity fields
	for _, field := range []string{"humidity", "hum", "rh", "h"} {
		if val, ok := data[field]; ok {
			if hum, err := parseFloat(val); err == nil {
				result.Humidity = &hum
				break
			}
		}
	}

	// Battery fields
	for _, field := range []string{"battery", "bat", "batt", "battery_level"} {
		if val, ok := data[field]; ok {
			if battery, err := parseFloat(val); err == nil {
				result.Battery = &battery
				break
			}
		}
	}

	// Pressure fields
	for _, field := range []string{"pressure", "pres", "p", "barometric_pressure"} {
		if val, ok := data[field]; ok {
			if pressure, err := parseFloat(val); err == nil {
				result.Pressure = &pressure
				break
			}
		}
	}

	// Door/window status
	for _, field := range []string{"open", "state", "status", "door", "window"} {
		if val, ok := data[field]; ok {
			if open, err := parseBool(val); err == nil {
				result.DoorOpen = &open
				break
			}
		}
	}

	// Handle string values that might be numeric
	if result.Temperature == nil {
		if val, ok := data["value"].(string); ok {
			if strings.Contains(strings.ToLower(topic), "temperature") || strings.Contains(strings.ToLower(topic), "temp") {
				if temp, err := strconv.ParseFloat(val, 64); err == nil {
					result.Temperature = &temp
				}
			}
		}
	}

	if result.Humidity == nil {
		if val, ok := data["value"].(string); ok {
			if strings.Contains(strings.ToLower(topic), "humidity") || strings.Contains(strings.ToLower(topic), "hum") {
				if hum, err := strconv.ParseFloat(val, 64); err == nil {
					result.Humidity = &hum
				}
			}
		}
	}

	return result, nil
}
