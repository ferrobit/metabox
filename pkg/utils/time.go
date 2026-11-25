package utils

import "time"

func MakeUnixTime(seconds, nanoseconds uint64) time.Time {
	return time.Unix(int64(seconds), int64(nanoseconds)).UTC()
}
