package domain

import "sort"

type Digest struct {
	Window           string   `json:"window"`
	StationCount     int      `json:"station_count"`
	CaptureCount     int      `json:"capture_count"`
	SignalCount      int      `json:"signal_count"`
	OpenReviews      int      `json:"open_reviews"`
	KeptSignals      int      `json:"kept_signals"`
	PriorityStations []string `json:"priority_stations"`
}

func BuildDigest(window string, stations []Station, captures []Capture, reviews []ReviewCase) Digest {
	priority := map[string]int{}
	d := Digest{Window: window}
	enabled := map[string]bool{}
	for _, s := range stations {
		if s.Enabled {
			enabled[s.Code] = true
			d.StationCount++
		}
	}
	captureIndex := map[string]Capture{}
	for _, c := range captures {
		if c.Window != window || c.State != CaptureAccepted || !enabled[c.StationCode] {
			continue
		}
		d.CaptureCount++
		d.SignalCount += len(c.Signals)
		captureIndex[c.ID] = c
		for _, signal := range c.Signals {
			if signal.NeedsReview() {
				priority[c.StationCode]++
			}
		}
	}
	for _, r := range reviews {
		if _, ok := captureIndex[r.CaptureID]; !ok {
			continue
		}
		if r.IsOpen() {
			d.OpenReviews++
		}
		if r.State == ReviewResolved && r.Decision == DecisionKeep {
			d.KeptSignals++
		}
	}
	d.PriorityStations = rankStations(priority)
	return d
}
func rankStations(scores map[string]int) []string {
	type pair struct {
		code  string
		score int
	}
	pairs := make([]pair, 0, len(scores))
	for c, s := range scores {
		pairs = append(pairs, pair{c, s})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].score == pairs[j].score {
			return pairs[i].code < pairs[j].code
		}
		return pairs[i].score > pairs[j].score
	})
	out := make([]string, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, p.code)
	}
	return out
}
