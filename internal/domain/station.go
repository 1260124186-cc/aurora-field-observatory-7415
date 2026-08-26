package domain

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"
)

type Station struct {
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Region       string    `json:"region"`
	Capabilities []string  `json:"capabilities"`
	Enabled      bool      `json:"enabled"`
	RegisteredAt time.Time `json:"registered_at"`
}

type StationInput struct {
	Code         string   `json:"code"`
	Name         string   `json:"name"`
	Region       string   `json:"region"`
	Capabilities []string `json:"capabilities"`
}

func NewStation(ctx context.Context, input StationInput, at time.Time) (Station, error) {
	if err := ctx.Err(); err != nil {
		return Station{}, err
	}
	code := strings.ToLower(strings.TrimSpace(input.Code))
	name := strings.TrimSpace(input.Name)
	region := strings.TrimSpace(input.Region)
	if len(code) < 3 {
		return Station{}, errors.New("station code must contain at least three characters")
	}
	if name == "" {
		return Station{}, errors.New("station name is required")
	}
	if region == "" {
		return Station{}, errors.New("station region is required")
	}
	caps := uniqueCapabilities(input.Capabilities)
	if len(caps) == 0 {
		return Station{}, errors.New("station requires at least one capability")
	}
	if err := ctx.Err(); err != nil {
		return Station{}, err
	}
	return Station{Code: code, Name: name, Region: region, Capabilities: caps, Enabled: true, RegisteredAt: at.UTC()}, nil
}
func (s Station) Supports(band string) bool {
	for _, c := range s.Capabilities {
		if c == band {
			return true
		}
	}
	return false
}
func (s Station) CanReceive() bool { return s.Enabled && s.Code != "" && len(s.Capabilities) > 0 }
func (s Station) Copy() Station    { s.Capabilities = append([]string(nil), s.Capabilities...); return s }
func uniqueCapabilities(values []string) []string {
	set := map[string]struct{}{}
	for _, raw := range values {
		v := strings.ToLower(strings.TrimSpace(raw))
		if v != "" {
			set[v] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}
