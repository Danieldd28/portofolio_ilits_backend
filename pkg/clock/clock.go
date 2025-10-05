package clock

import "time"


type Clock interface {
	Now() time.Time
	Since(t time.Time) time.Duration
}


func System() Clock {
	return systemClock{}
}

type systemClock struct{}

func (systemClock) Now() time.Time {
	return time.Now().UTC()
}

func (systemClock) Since(t time.Time) time.Duration {
	return time.Since(t)
}
