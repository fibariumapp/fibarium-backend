package utils

import (
	"time"
)

const daySeconds = 86400

func CalculateNextExecutionUnix(jobUpdatedAt, now time.Time) time.Time {
	jobUpdatedUnix := jobUpdatedAt.Unix()
	nowUnix := now.Unix()

	dayDiff := (nowUnix - jobUpdatedUnix) / daySeconds

	if dayDiff > 0 {
		jobUpdatedUnix += (dayDiff + 1) * daySeconds
	} else {
		jobUpdatedUnix += daySeconds
	}

	return time.Unix(jobUpdatedUnix, 0).In(jobUpdatedAt.Location())
}
