package catalog

import (
	"context"
	"example.com/aurora-field-observatory/internal/domain"
	"testing"
	"time"
)

func TestOfflineStationStateIsPersisted(t *testing.T) {
	repo := NewRepository()
	station, err := domain.NewStation(domain.StationInput{Code: "station-east", Name: "Aurora East", Region: "Kalaallit Nunaat", Capabilities: []string{"hf"}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Add(context.Background(), station); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetEnabled(context.Background(), station.Code, false); err != nil {
		t.Fatal(err)
	}
	stored, err := repo.Get(context.Background(), station.Code)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Enabled {
		t.Fatal("offline station was persisted as enabled")
	}
}
