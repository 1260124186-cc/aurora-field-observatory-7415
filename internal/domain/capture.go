package domain

import (
	"errors"
	"sort"
	"strings"
	"time"
)

type CaptureState string

const (
	CaptureReceived CaptureState = "received"
	CaptureAccepted CaptureState = "accepted"
	CaptureRejected CaptureState = "rejected"
)

type Capture struct {
	ID          string       `json:"id"`
	StationCode string       `json:"station_code"`
	Window      string       `json:"window"`
	State       CaptureState `json:"state"`
	Signals     []Signal     `json:"signals"`
	AcceptedAt  time.Time    `json:"accepted_at"`
	Notes       []string     `json:"notes"`
}
type CaptureInput struct {
	ID          string        `json:"id"`
	StationCode string        `json:"station_code"`
	Window      string        `json:"window"`
	Signals     []SignalInput `json:"signals"`
}

func NewCapture(input CaptureInput, station Station, now time.Time) (Capture, error) {
	id := strings.TrimSpace(input.ID)
	window := strings.TrimSpace(input.Window)
	if id == "" {
		return Capture{}, errors.New("capture id is required")
	}
	if window == "" {
		return Capture{}, errors.New("observation window is required")
	}
	if !station.CanReceive() {
		return Capture{}, errors.New("station is not available for capture intake")
	}
	signals := make([]Signal, 0, len(input.Signals))
	seen := map[string]bool{}
	for _, raw := range input.Signals {
		s, err := NormalizeSignal(raw, now)
		if err != nil {
			return Capture{}, err
		}
		if seen[s.ID] {
			return Capture{}, errors.New("capture contains duplicate signal id")
		}
		if !station.Supports(s.Band) {
			return Capture{}, errors.New("station does not support signal band")
		}
		seen[s.ID] = true
		signals = append(signals, s)
	}
	if len(signals) == 0 {
		return Capture{}, errors.New("capture requires signals")
	}
	sort.Slice(signals, func(i, j int) bool { return signals[i].ObservedAt.Before(signals[j].ObservedAt) })
	return Capture{ID: id, StationCode: station.Code, Window: window, State: CaptureAccepted, Signals: signals, AcceptedAt: now.UTC(), Notes: []string{"normalized", "accepted"}}, nil
}
func (c Capture) ReviewableSignals() []Signal {
	out := []Signal{}
	for _, s := range c.Signals {
		if s.NeedsReview() {
			out = append(out, s.Copy())
		}
	}
	return out
}
func (c Capture) SignalCount() int { return len(c.Signals) }
func (c Capture) Copy() Capture {
	c.Signals = append([]Signal(nil), c.Signals...)
	for i := range c.Signals {
		c.Signals[i] = c.Signals[i].Copy()
	}
	c.Notes = append([]string(nil), c.Notes...)
	return c
}
