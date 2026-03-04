package service

import (
	"encoding/hex"

	"github.com/google/uuid"
)

func GenerateUUIDHex() string {
	return hex.EncodeToString([]byte(uuid.New().String()))
}
