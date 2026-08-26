package export

import (
	"example.com/aurora-field-observatory/internal/domain"
	"fmt"
	"strings"
)

func Markdown(d domain.Digest) string {
	priority := "none"
	if len(d.PriorityStations) > 0 {
		priority = strings.Join(d.PriorityStations, ", ")
	}
	return fmt.Sprintf("window=%s stations=%d captures=%d signals=%d open_reviews=%d kept=%d priority=%s", d.Window, d.StationCount, d.CaptureCount, d.SignalCount, d.OpenReviews, d.KeptSignals, priority)
}
