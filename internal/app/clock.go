package app

import "time"

type Clock struct{}

func (Clock) Now() time.Time { return time.Now().UTC() }

type FixedClock struct{ Value time.Time }

func (f FixedClock) Now() time.Time { return f.Value.UTC() }
