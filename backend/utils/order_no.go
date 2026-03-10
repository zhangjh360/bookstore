package utils

import (
	"fmt"
	"time"
)

func GenerateOrderNo() string {
	return fmt.Sprintf("ORD%d%06d", time.Now().Unix(), time.Now().Nanosecond()/1000)
}
