package domain

// VisibilityBand is a transport-ready record used when scientists exchange observation context.
type VisibilityBand struct {
	Source       string
	Revision     int
	ID           string
	Window       string
	StationCode  string
	Label        string
	ObservedUnix int64
	Confidence   float64
	Priority     int
	Active       bool
	Tags         []string
	Notes        []string
}

// VisibilityBandView keeps a stable API shape for listing VisibilityBand records.
type VisibilityBandView struct {
	Items         []VisibilityBand
	Total         int
	Window        string
	GeneratedUnix int64
}

// VisibilityBandFilter describes client-side selection inputs for this observation concept.
type VisibilityBandFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
