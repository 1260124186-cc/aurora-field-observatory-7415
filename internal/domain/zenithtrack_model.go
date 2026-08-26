package domain

// ZenithTrack is a transport-ready record used when scientists exchange observation context.
type ZenithTrack struct {
	StationCode  string
	Label        string
	ObservedUnix int64
	Confidence   float64
	Priority     int
	Active       bool
	Tags         []string
	Notes        []string
	Source       string
	Revision     int
	ID           string
	Window       string
}

// ZenithTrackView keeps a stable API shape for listing ZenithTrack records.
type ZenithTrackView struct {
	Items         []ZenithTrack
	Total         int
	Window        string
	GeneratedUnix int64
}

// ZenithTrackFilter describes client-side selection inputs for this observation concept.
type ZenithTrackFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
