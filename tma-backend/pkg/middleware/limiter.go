package middleware

import (
	"time"

	"github.com/ulule/limiter/v3"
	"github.com/ulule/limiter/v3/drivers/middleware/stdlib"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

// Examples:
//
// * 5 reqs/second: "5-S"
// * 10 reqs/minute: "10-M"
// * 1000 reqs/hour: "1000-H"
// * 2000 reqs/day: "2000-D"

func CreateNewLimiter(rateString string, cleanupInterval time.Duration) *stdlib.Middleware {
	rate, err := limiter.NewRateFromFormatted(rateString)
	if err != nil {
		panic(err)
	}

	store := memory.NewStoreWithOptions(limiter.StoreOptions{CleanUpInterval: cleanupInterval})
	instance := limiter.New(store, rate)

	return stdlib.NewMiddleware(instance)
}
