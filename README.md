# MQTT Prometheus Exporter

A lightweight Prometheus exporter that subscribes to MQTT topics from IoT devices and exposes unified metrics. Designed for homelab environments with devices like Tado TRVs, Shelly BLU H&T sensors, and Airthings sensors.

## Features

- **Unified Metrics**: All devices expose consistent `jdpx_*` metrics with standard labels
- **Shelly BLU Encryption**: Handles encrypted Shelly BLU H&T and door/window sensors
- **Device Mapping**: Maps MQTT topics to friendly device names and metadata
- **Multiple Device Types**: Supports Tado, Shelly, Airthings, and generic devices
- **Real-time Processing**: Processes MQTT messages in real-time, caches latest values
- **Lightweight**: Single binary, minimal dependencies, follows established patterns

## Metrics

All metrics use the `jdpx_` prefix and include consistent labels:

- `jdpx_temperature_celsius{device_name, friendly_name, device_type, location, mac_address}`
- `jdpx_humidity_percent{device_name, friendly_name, device_type, location, mac_address}`
- `jdpx_battery_percent{device_name, friendly_name, device_type, location, mac_address}`
- `jdpx_pressure_hpa{device_name, friendly_name, device_type, location, mac_address}`
- `jdpx_door_open{device_name, friendly_name, device_type, location, mac_address}`

Exporter metrics:
- `jdpx_mqtt_messages_total{device_type, topic}`
- `jdpx_mqtt_parse_errors_total{device_type, topic, error_type}`
- `jdpx_last_event_timestamp_seconds{device_name, mac_address}`

## Configuration

### Environment Variables

```bash
# General
LISTEN_ADDR=:9000
LOG_LEVEL=info
LOG_FORMAT=json

# MQTT
MQTT_BROKER=tcp://192.168.60.10:1883
MQTT_USERNAME=homeassistant
MQTT_PASSWORD=your_password
MQTT_CLIENT_ID=mqtt_exporter

# Configuration files
DEVICE_CONFIG_PATH=/config/devices.json
SHELLY_BIND_KEYS_PATH=/config/shelly_bind_keys.json
```

### Device Configuration (`/config/devices.json`)

```json
{
  "devices": [
    {
      "mac_address": "AA:BB:CC:DD:EE:FF",
      "device_name": "Living Room H&T",
      "friendly_name": "Living Room",
      "device_type": "shelly_blu_ht",
      "location": "living_room",
      "topics": [
        "shellyblut/AA:BB:CC:DD:EE:FF/events",
        "shellyblut/AA:BB:CC:DD:EE:FF/sensors/#"
      ]
    },
    {
      "mac_address": "11:22:33:44:55:66",
      "device_name": "Bedroom TRV",
      "friendly_name": "Bedroom TRV",
      "device_type": "tado_trv",
      "location": "bedroom",
      "topics": ["tado/11:22:33:44:55:66/#"]
    }
  ]
}
```

### Shelly Bind Keys (`/config/shelly_bind_keys.json`)

```json
{
  "bind_keys": {
    "AA:BB:CC:DD:EE:FF": "0123456789abcdef0123456789abcdef",
    "33:44:55:66:77:88": "fedcba9876543210fedcba9876543210"
  }
}
```

## Running

### Docker Compose

```yaml
version: "3.9"
services:
  mqtt-exporter:
    image: ghcr.io/jdpx/mqtt_prometheus_exporter:latest
    container_name: mqtt-exporter
    restart: unless-stopped
    environment:
      - MQTT_BROKER=tcp://192.168.60.10:1883
      - MQTT_USERNAME=${MQTT_USERNAME}
      - MQTT_PASSWORD=${MQTT_PASSWORD}
      - DEVICE_CONFIG_PATH=/config/devices.json
      - SHELLY_BIND_KEYS_PATH=/config/shelly_bind_keys.json
    volumes:
      - ./config:/config:ro
    ports:
      - "9000:9000"
```

### Local Build

```bash
go mod tidy
go build ./cmd/mqtt_exporter
./mqtt_exporter
```

## Prometheus Configuration

```yaml
scrape_configs:
  - job_name: 'jdpx-mqtt-iot'
    scrape_interval: 30s
    static_configs:
      - targets: ['mqtt-exporter:9000']
```

## Device Types

### Shelly BLU H&T
- **Device Type**: `shelly_blu_ht`
- **Topics**: `shellyblut/<mac>/events`, `shellyblut/<mac>/sensors/#`
- **Encryption**: AES-128-ECB with bind key
- **Metrics**: Temperature, Humidity, Battery

### Shelly BLU Door/Window
- **Device Type**: `shelly_blu_door` or `shelly_blu_window`
- **Topics**: `shellyblut/<mac>/events`
- **Encryption**: AES-128-ECB with bind key
- **Metrics**: Door Open, Battery

### Tado TRV
- **Device Type**: `tado_trv`
- **Topics**: `tado/<device_id>/#`
- **Encryption**: None
- **Metrics**: Temperature, Battery, Valve Position

### Generic Devices
- **Device Type**: Any other type
- **Topics**: Any MQTT topic
- **Encryption**: None
- **Metrics**: Temperature, Humidity, Battery, Pressure, Door Open (auto-detected)

## Development

```bash
# Install dependencies
go mod tidy

# Run tests
go test ./...

# Build
go build ./cmd/mqtt_exporter

# Run with debug logging
LOG_LEVEL=debug ./mqtt_exporter
```

## License

Apache 2.0. See `LICENSE`.
