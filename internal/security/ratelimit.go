package security

import (
	"golang.org/x/time/rate"
)

type Limiter struct {
	limiter *rate.Limiter
}

func NewLimiter() *Limiter {

	return &Limiter{
		limiter: rate.NewLimiter(100, 200),
	}

}

func (l *Limiter) Allow() bool {

	return l.limiter.Allow()

}
