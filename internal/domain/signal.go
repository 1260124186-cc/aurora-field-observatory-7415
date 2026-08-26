package domain

import (
	"errors"
	"math"
	"strings"
	"time"
)

type Signal struct {
	ID         string    `json:"id"`
	Band       string    `json:"band"`
	Strength   float64   `json:"strength"`
	ObservedAt time.Time `json:"observed_at"`
	Quality    float64   `json:"quality"`
	Labels     []string  `json:"labels"`
}
type SignalInput struct {
	ID         string    `json:"id"`
	Band       string    `json:"band"`
	Strength   float64   `json:"strength"`
	ObservedAt time.Time `json:"observed_at"`
}

func NormalizeSignal(input SignalInput, now time.Time) (Signal, error) {
	id := strings.TrimSpace(input.ID)
	band := strings.ToLower(strings.TrimSpace(input.Band))
	if id == "" {
		return Signal{}, errors.New("signal id is required")
	}
	if band == "" {
		return Signal{}, errors.New("signal band is required")
	}
	if math.IsNaN(input.Strength) || math.IsInf(input.Strength, 0) || input.Strength < 0 {
		return Signal{}, errors.New("signal strength must be finite and non-negative")
	}
	at := input.ObservedAt
	if at.IsZero() {
		at = now
	}
	if at.After(now.Add(10 * time.Minute)) {
		return Signal{}, errors.New("signal timestamp is too far in the future")
	}
	q := qualityFor(input.Strength, band)
	return Signal{ID: id, Band: band, Strength: input.Strength, ObservedAt: at.UTC(), Quality: q, Labels: labelsFor(q, input.Strength)}, nil
}
func (s Signal) NeedsReview() bool { return s.Quality >= 0.65 || s.Strength >= 80 }
func (s Signal) Copy() Signal      { s.Labels = append([]string(nil), s.Labels...); return s }
func qualityFor(strength float64, band string) float64 {
	base := strength / 120
	if band == "hf" {
		base += 0.08
	}
	if band == "vlf" {
		base += 0.03
	}
	if base > 1 {
		return 1
	}
	return math.Round(base*100) / 100
}
func labelsFor(q, strength float64) []string {
	labels := []string{"candidate"}
	if q >= .8 {
		labels = append(labels, "high-confidence")
	}
	if strength >= 80 {
		labels = append(labels, "bright")
	}
	return labels
}
