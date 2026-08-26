package domain

import (
	"testing"
	"time"
)

func TestOfflineStationCannotReceiveOrContributeToDigest(t *testing.T) {
	station := Station{Code: "station-east", Name: "Aurora East", Region: "Kalaallit Nunaat", Capabilities: []string{"hf"}, Enabled: false}
	if station.CanReceive() {
		t.Fatal("offline station accepted capture intake")
	}
	capture := Capture{ID: "capture-east", StationCode: station.Code, Window: "night-42", State: CaptureAccepted, Signals: []Signal{{ID: "signal-east", Band: "hf", Strength: 90, Quality: .9, ObservedAt: time.Now()}}}
	digest := BuildDigest("night-42", []Station{station}, []Capture{capture}, []ReviewCase{{ID: "review-east", CaptureID: capture.ID, State: ReviewQueued}})
	if digest.StationCount != 0 || digest.CaptureCount != 0 || digest.SignalCount != 0 || digest.OpenReviews != 0 {
		t.Fatalf("offline station leaked into digest: %#v", digest)
	}
}
