package utils

import (
	"fmt"
	"time"
)

// GenerateNomor builds a transaction number like BM-20240101-0042
func GenerateNomor(prefix string, seq int) string {
	today := time.Now().Format("20060102")
	return fmt.Sprintf("%s-%s-%04d", prefix, today, seq)
}
