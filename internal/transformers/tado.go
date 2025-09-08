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

// ParseTadoMessage parses Tado MQTT messages
func ParseTadoMessage(device *config.Device, topic string, payload []byte) (*config.SensorData, error) {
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
	}).Debug("parsing Tado message")

	// Parse based on topic structure
	// Tado devices typically use topics like:
	// tado/<device_id>/temperature
	// tado/<device_id>/battery
	// tado/<device_id>/humidity

	if strings.Contains(topic, "/temperature") {
		if temp, ok := data["value"].(float64); ok {
			result.Temperature = &temp
		} else if tempStr, ok := data["value"].(string); ok {
			if temp, err := strconv.ParseFloat(tempStr, 64); err == nil {
				result.Temperature = &temp
			}
		}
	}

	if strings.Contains(topic, "/humidity") {
		if hum, ok := data["value"].(float64); ok {
			result.Humidity = &hum
		} else if humStr, ok := data["value"].(string); ok {
			if hum, err := strconv.ParseFloat(humStr, 64); err == nil {
				result.Humidity = &hum
			}
		}
	}

	if strings.Contains(topic, "/battery") {
		if battery, ok := data["value"].(float64); ok {
			result.Battery = &battery
		} else if batteryStr, ok := data["value"].(string); ok {
			if battery, err := strconv.ParseFloat(batteryStr, 64); err == nil {
				result.Battery = &battery
			}
		}
	}

	// Handle TRV specific data
	if strings.Contains(topic, "/trv") {
		// Temperature from TRV
		if temp, ok := data["temperature"].(float64); ok {
			result.Temperature = &temp
		}

		// Battery from TRV
		if battery, ok := data["battery"].(float64); ok {
			result.Battery = &battery
		}

		// Valve position (could be useful as a metric)
		if valve, ok := data["valve_position"].(float64); ok {
			// You might want to add a valve_position metric
			log.WithField("valve_position", valve).Debug("TRV valve position")
		}
	}

	return result, nil
}
