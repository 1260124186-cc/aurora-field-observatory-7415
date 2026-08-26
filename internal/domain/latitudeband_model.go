package domain

// LatitudeBand is a transport-ready record used when scientists exchange observation context.
type LatitudeBand struct {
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

// LatitudeBandView keeps a stable API shape for listing LatitudeBand records.
type LatitudeBandView struct {
	Items         []LatitudeBand
	Total         int
	Window        string
	GeneratedUnix int64
}

// LatitudeBandFilter describes client-side selection inputs for this observation concept.
type LatitudeBandFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
