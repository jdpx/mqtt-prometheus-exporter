package config

// Device represents a configured IoT device
type Device struct {
	MACAddress   string   `json:"mac_address"`
	DeviceName   string   `json:"device_name"`
	FriendlyName string   `json:"friendly_name"`
	DeviceType   string   `json:"device_type"`
	Location     string   `json:"location"`
	Topics       []string `json:"topics"`
	BindKey      string   `json:"bind_key,omitempty"` // Shelly BLU bind key if applicable
}

// DeviceConfig holds the device configuration
type DeviceConfig struct {
	Devices []Device `json:"devices"`
}

// ShellyBindKeys holds the bind keys for Shelly BLU devices (kept for backwards compatibility)
type ShellyBindKeys struct {
	BindKeys map[string]string `json:"bind_keys"`
}

// SensorData represents parsed sensor data
type SensorData struct {
	Temperature *float64 `json:"temperature,omitempty"`
	Humidity    *float64 `json:"humidity,omitempty"`
	Battery     *float64 `json:"battery,omitempty"`
	Pressure    *float64 `json:"pressure,omitempty"`
	DoorOpen    *bool    `json:"door_open,omitempty"`
	Timestamp   int64    `json:"timestamp"`
}
