package service

import (
	"fmt"
	"time"
)

func generateID(prefix string, t time.Time) string {
	return fmt.Sprintf("%s-%d", prefix, t.UnixNano())
}
