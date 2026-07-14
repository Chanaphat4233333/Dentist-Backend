package util

import "time"

func ParseDuration(t string) time.Duration {
	d, _ := time.ParseDuration(t)
	return d
}
