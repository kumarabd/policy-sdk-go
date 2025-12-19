package runtime

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// NewUUID generates a new RFC4122 UUID v4 string.
// Uses crypto/rand for randomness. If rand fails, falls back to time-based random.
func NewUUID() string {
	// UUID v4 format: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
	// where x is any hexadecimal digit and y is one of 8, 9, A, or B
	
	b := make([]byte, 16)
	n, err := rand.Read(b)
	if err != nil || n != 16 {
		// Fallback: use time-based randomness
		now := time.Now().UnixNano()
		b[0] = byte(now)
		b[1] = byte(now >> 8)
		b[2] = byte(now >> 16)
		b[3] = byte(now >> 24)
		b[4] = byte(now >> 32)
		b[5] = byte(now >> 40)
		b[6] = byte(now >> 48)
		b[7] = byte(now >> 56)
		// Fill rest with time-based values
		for i := 8; i < 16; i++ {
			b[i] = byte(now >> (i * 8))
		}
	}
	
	// Set version (4) and variant bits
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4
	b[8] = (b[8] & 0x3f) | 0x80 // Variant 10
	
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	)
}

