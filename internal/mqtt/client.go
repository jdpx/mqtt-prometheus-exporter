package mqtt

import (
	"context"
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/jdpx/mqtt-prometheus-exporter/internal/config"
	log "github.com/sirupsen/logrus"
)

// MessageHandler is a function that handles incoming MQTT messages
type MessageHandler func(topic string, payload []byte)

// Client wraps the MQTT client with device configuration
type Client struct {
	client         mqtt.Client
	cfg            config.Config
	deviceConfig   *config.DeviceConfig
	shellyBindKeys *config.ShellyBindKeys
	handlers       map[string]MessageHandler
}

// NewClient creates a new MQTT client
func NewClient(cfg config.Config, deviceConfig *config.DeviceConfig, shellyBindKeys *config.ShellyBindKeys) (*Client, error) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(cfg.MQTTBroker)
	opts.SetClientID(cfg.MQTTClientID)
	opts.SetUsername(cfg.MQTTUsername)
	opts.SetPassword(cfg.MQTTPassword)
	opts.SetKeepAlive(cfg.MQTTKeepAlive)
	opts.SetConnectTimeout(cfg.MQTTConnectTimeout)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(cfg.MQTTMaxReconnectDelay)
	opts.SetCleanSession(false)

	// Set connection lost handler
	opts.SetConnectionLostHandler(func(client mqtt.Client, err error) {
		log.WithError(err).Error("MQTT connection lost")
	})

	// Set reconnect handler
	opts.SetOnConnectHandler(func(client mqtt.Client) {
		log.Info("MQTT connected")
	})

	// Set reconnecting handler
	opts.SetReconnectingHandler(func(client mqtt.Client, options *mqtt.ClientOptions) {
		log.Info("MQTT reconnecting...")
	})

	client := mqtt.NewClient(opts)

	return &Client{
		client:         client,
		cfg:            cfg,
		deviceConfig:   deviceConfig,
		shellyBindKeys: shellyBindKeys,
		handlers:       make(map[string]MessageHandler),
	}, nil
}

// Connect connects to the MQTT broker
func (c *Client) Connect(ctx context.Context) error {
	if token := c.client.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %w", token.Error())
	}

	// Wait for connection to be established
	for !c.client.IsConnected() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}

	return nil
}

// Subscribe subscribes to a topic with a message handler
func (c *Client) Subscribe(topic string, handler MessageHandler) error {
	if !c.client.IsConnected() {
		return fmt.Errorf("MQTT client not connected")
	}

	// Store handler
	c.handlers[topic] = handler

	// Subscribe to topic
	token := c.client.Subscribe(topic, 1, c.messageHandler)
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", topic, token.Error())
	}

	log.WithField("topic", topic).Info("subscribed to MQTT topic")
	return nil
}

// messageHandler is the internal MQTT message handler
func (c *Client) messageHandler(client mqtt.Client, msg mqtt.Message) {
	topic := msg.Topic()
	payload := msg.Payload()

	log.WithFields(log.Fields{
		"topic":   topic,
		"payload": string(payload),
	}).Debug("received MQTT message")

	// Find handler for this topic
	handler, exists := c.handlers[topic]
	if !exists {
		log.WithField("topic", topic).Warn("no handler found for topic")
		return
	}

	// Call the handler
	handler(topic, payload)
}

// Disconnect disconnects from the MQTT broker
func (c *Client) Disconnect() {
	if c.client.IsConnected() {
		c.client.Disconnect(250)
		log.Info("MQTT disconnected")
	}
}

// IsConnected returns whether the client is connected
func (c *Client) IsConnected() bool {
	return c.client.IsConnected()
}
