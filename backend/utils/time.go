package utils

import "time"

const DateTimeLayout = "2006-01-02 15:04:05"

func ParseLocalTime(raw string) (time.Time, error) {
	return time.ParseInLocation(DateTimeLayout, raw, time.Local)
}
