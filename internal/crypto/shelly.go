package crypto

import (
	"crypto/aes"
	"encoding/hex"
	"fmt"
	"log"
)

// DecryptShellyBLU decrypts a Shelly BLU encrypted payload
func DecryptShellyBLU(encryptedData []byte, bindKey string) ([]byte, error) {
	// Convert bind key from hex string to bytes
	key, err := hex.DecodeString(bindKey)
	if err != nil {
		return nil, fmt.Errorf("invalid bind key format: %w", err)
	}

	if len(key) != 16 {
		return nil, fmt.Errorf("bind key must be 16 bytes (32 hex characters), got %d bytes", len(key))
	}

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create AES cipher: %w", err)
	}

	// Use ECB mode (as per Shelly BLU specification)
	decrypted := make([]byte, len(encryptedData))
	for i := 0; i < len(encryptedData); i += 16 {
		block.Decrypt(decrypted[i:i+16], encryptedData[i:i+16])
	}

	return decrypted, nil
}

// ParseShellyBLUEvent parses a decrypted Shelly BLU event payload
func ParseShellyBLUEvent(data []byte) (map[string]interface{}, error) {
	// This is a simplified parser - you'll need to implement the actual
	// Shelly BLU protocol parsing based on the device documentation

	if len(data) < 4 {
		return nil, fmt.Errorf("payload too short: %d bytes", len(data))
	}

	// Basic structure validation
	// You'll need to implement proper parsing based on Shelly BLU protocol
	result := make(map[string]interface{})

	// Placeholder - implement actual parsing logic
	log.Printf("Parsing Shelly BLU event: %x", data)

	return result, nil
}

// IsShellyBLUEncrypted checks if the payload appears to be encrypted
func IsShellyBLUEncrypted(data []byte) bool {
	// Shelly BLU encrypted payloads typically start with specific patterns
	// This is a heuristic - you may need to adjust based on actual data
	return len(data) >= 16 && len(data)%16 == 0
}
