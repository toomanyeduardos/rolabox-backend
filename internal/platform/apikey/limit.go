package apikey

import (
	"math"
	"sync"
	"time"
)

// limiter allows a number of requests a minute. It works like a bucket of tokens: a request takes one,
// and they come back at a steady rate. A full bucket allows a short burst.
//
// The count is in memory, so each running copy of the service has its own, and a restart clears it. That
// is enough to protect the bill, and needs no database.
type limiter struct {
	mu       sync.Mutex // requests are answered at the same time, and share the fields below
	tokens   float64
	updated  time.Time
	capacity float64
}

func newLimiter(perMinute int) *limiter {
	return &limiter{tokens: float64(perMinute), updated: time.Now(), capacity: float64(perMinute)}
}

// take reports whether a request is allowed now and, if not, how many seconds to wait.
func (l *limiter) take() (allowed bool, waitSeconds int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	perSecond := l.capacity / 60
	now := time.Now()
	l.tokens = min(l.capacity, l.tokens+now.Sub(l.updated).Seconds()*perSecond)
	l.updated = now

	if l.tokens < 1 {
		return false, int(math.Ceil((1 - l.tokens) / perSecond))
	}
	l.tokens--
	return true, 0
}
