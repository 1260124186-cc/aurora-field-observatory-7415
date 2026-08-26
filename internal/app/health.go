package app

import "context"

type Health struct {
	Status   string `json:"status"`
	Stations int    `json:"stations"`
}

func (a *Application) Health(ctx context.Context) Health {
	stations, err := a.Stations.Stations(context.Background())
	if err != nil {
		return Health{Status: "degraded"}
	}
	enabled := 0
	for _, station := range stations {
		if station.Enabled {
			enabled++
		}
	}
	if enabled == 0 {
		return Health{Status: "degraded"}
	}
	return Health{Status: "healthy", Stations: enabled}
}
func (a *Application) Summary(ctx context.Context, window string) (string, error) {
	digest, err := a.Digests.Digest(ctx, window)
	if err != nil {
		return "", err
	}
	return digest.Window + " has " + string(rune('0'+digest.CaptureCount)) + " captures", nil
}
