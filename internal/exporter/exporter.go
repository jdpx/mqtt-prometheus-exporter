package exporter

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/jdpx/mqtt-prometheus-exporter/internal/config"
	"github.com/jdpx/mqtt-prometheus-exporter/internal/mqtt"
	"github.com/jdpx/mqtt-prometheus-exporter/internal/transformers"
	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
)

// Config holds exporter configuration
type Config = config.Config

// Exporter handles MQTT messages and exposes Prometheus metrics
type Exporter struct {
	cfg      Config
	mqtt     *mqtt.Client
	registry *prometheus.Registry

	// Device configuration
	deviceConfig   *config.DeviceConfig
	shellyBindKeys *config.ShellyBindKeys

	// Metrics
	temperatureGauge *prometheus.GaugeVec
	humidityGauge    *prometheus.GaugeVec
	batteryGauge     *prometheus.GaugeVec
	pressureGauge    *prometheus.GaugeVec
	doorOpenGauge    *prometheus.GaugeVec

	// Exporter metrics
	mqttMessagesTotal    *prometheus.CounterVec
	mqttParseErrorsTotal *prometheus.CounterVec
	lastEventTimestamp   *prometheus.GaugeVec

	mu sync.RWMutex
}

// New creates a new MQTT exporter
func New(cfg Config) (*Exporter, error) {
	// Load device configuration
	deviceConfig, err := config.LoadDeviceConfig(cfg.DeviceConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load device config: %w", err)
	}

	// Load Shelly bind keys
	shellyBindKeys, err := config.LoadShellyBindKeys(cfg.ShellyBindKeysPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load Shelly bind keys: %w", err)
	}

	// Create MQTT client
	mqttClient, err := mqtt.NewClient(cfg, deviceConfig, shellyBindKeys)
	if err != nil {
		return nil, fmt.Errorf("failed to create MQTT client: %w", err)
	}

	reg := prometheus.NewRegistry()
	e := &Exporter{
		cfg:            cfg,
		mqtt:           mqttClient,
		registry:       reg,
		deviceConfig:   deviceConfig,
		shellyBindKeys: shellyBindKeys,
	}

	// Initialize metrics
	e.initMetrics()

	// Register metrics
	reg.MustRegister(
		e.temperatureGauge, e.humidityGauge, e.batteryGauge,
		e.pressureGauge, e.doorOpenGauge,
		e.mqttMessagesTotal, e.mqttParseErrorsTotal, e.lastEventTimestamp,
	)

	// Also expose on default registry
	prometheus.MustRegister(
		e.temperatureGauge, e.humidityGauge, e.batteryGauge,
		e.pressureGauge, e.doorOpenGauge,
		e.mqttMessagesTotal, e.mqttParseErrorsTotal, e.lastEventTimestamp,
	)

	return e, nil
}

// initMetrics initializes all Prometheus metrics
func (e *Exporter) initMetrics() {
	e.temperatureGauge = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "jdpx_temperature_celsius",
		Help: "Temperature in Celsius",
	}, []string{"device_name", "friendly_name", "device_type", "location", "mac_address"})

	e.humidityGauge = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "jdpx_humidity_percent",
		Help: "Humidity percentage",
	}, []string{"device_name", "friendly_name", "device_type", "location", "mac_address"})

	e.batteryGauge = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "jdpx_battery_percent",
		Help: "Battery percentage",
	}, []string{"device_name", "friendly_name", "device_type", "location", "mac_address"})

	e.pressureGauge = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "jdpx_pressure_hpa",
		Help: "Atmospheric pressure in hPa",
	}, []string{"device_name", "friendly_name", "device_type", "location", "mac_address"})

	e.doorOpenGauge = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "jdpx_door_open",
		Help: "Door open status (1=open, 0=closed)",
	}, []string{"device_name", "friendly_name", "device_type", "location", "mac_address"})

	e.mqttMessagesTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "jdpx_mqtt_messages_total",
		Help: "Total number of MQTT messages processed",
	}, []string{"device_type", "topic"})

	e.mqttParseErrorsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "jdpx_mqtt_parse_errors_total",
		Help: "Total number of MQTT message parse errors",
	}, []string{"device_type", "topic", "error_type"})

	e.lastEventTimestamp = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "jdpx_last_event_timestamp_seconds",
		Help: "Unix timestamp of last event received",
	}, []string{"device_name", "mac_address"})
}

// Run starts the MQTT client and message processing
func (e *Exporter) Run(ctx context.Context) {
	if err := e.mqtt.Connect(ctx); err != nil {
		log.WithError(err).Fatal("failed to connect to MQTT broker")
	}

	// Subscribe to all device topics
	for _, device := range e.deviceConfig.Devices {
		for _, topic := range device.Topics {
			if err := e.mqtt.Subscribe(topic, e.handleMessage); err != nil {
				log.WithError(err).WithField("topic", topic).Error("failed to subscribe to topic")
			}
		}
	}

	// Keep running until context is cancelled
	<-ctx.Done()
	e.mqtt.Disconnect()
}

// handleMessage processes incoming MQTT messages
func (e *Exporter) handleMessage(topic string, payload []byte) {
	// Find device for this topic
	device := e.findDeviceByTopic(topic)
	if device == nil {
		log.WithField("topic", topic).Warn("no device found for topic")
		return
	}

	// Increment message counter
	e.mqttMessagesTotal.WithLabelValues(device.DeviceType, topic).Inc()

	// Parse message based on device type
	sensorData, err := e.parseMessage(device, topic, payload)
	if err != nil {
		log.WithError(err).WithFields(log.Fields{
			"topic":       topic,
			"device_type": device.DeviceType,
			"device_name": device.DeviceName,
		}).Error("failed to parse message")
		e.mqttParseErrorsTotal.WithLabelValues(device.DeviceType, topic, "parse_error").Inc()
		return
	}

	// Update metrics
	e.updateMetrics(device, sensorData)
}

// findDeviceByTopic finds a device configuration by MQTT topic
func (e *Exporter) findDeviceByTopic(topic string) *config.Device {
	for _, device := range e.deviceConfig.Devices {
		for _, deviceTopic := range device.Topics {
			if deviceTopic == topic {
				return &device
			}
		}
	}
	return nil
}

// parseMessage parses MQTT message based on device type
func (e *Exporter) parseMessage(device *config.Device, topic string, payload []byte) (*config.SensorData, error) {
	// Route to appropriate transformer based on device type
	switch {
	case strings.Contains(device.DeviceType, "shelly"):
		return transformers.ParseShellyMessage(device, topic, payload, e.shellyBindKeys.BindKeys)
	case strings.Contains(device.DeviceType, "tado"):
		return transformers.ParseTadoMessage(device, topic, payload)
	default:
		return transformers.ParseGenericMessage(device, topic, payload)
	}
}

// updateMetrics updates Prometheus metrics with sensor data
func (e *Exporter) updateMetrics(device *config.Device, data *config.SensorData) {
	labels := prometheus.Labels{
		"device_name":   device.DeviceName,
		"friendly_name": device.FriendlyName,
		"device_type":   device.DeviceType,
		"location":      device.Location,
		"mac_address":   device.MACAddress,
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	// Update temperature
	if data.Temperature != nil {
		e.temperatureGauge.With(labels).Set(*data.Temperature)
	}

	// Update humidity
	if data.Humidity != nil {
		e.humidityGauge.With(labels).Set(*data.Humidity)
	}

	// Update battery
	if data.Battery != nil {
		e.batteryGauge.With(labels).Set(*data.Battery)
	}

	// Update pressure
	if data.Pressure != nil {
		e.pressureGauge.With(labels).Set(*data.Pressure)
	}

	// Update door status
	if data.DoorOpen != nil {
		if *data.DoorOpen {
			e.doorOpenGauge.With(labels).Set(1)
		} else {
			e.doorOpenGauge.With(labels).Set(0)
		}
	}

	// Update last event timestamp
	e.lastEventTimestamp.WithLabelValues(device.DeviceName, device.MACAddress).Set(float64(data.Timestamp))
}
