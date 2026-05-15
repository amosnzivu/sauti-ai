package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

func NewID(prefix string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(b[:])
}

func NewPublicCaseID(now time.Time) string {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("SA-%d-%06d", now.Year(), now.UnixNano()%1000000)
	}
	return fmt.Sprintf("SA-%d-%s", now.Year(), strings.ToUpper(hex.EncodeToString(b[:])))
}
