package domain

// DriftEstimate is a transport-ready record used when scientists exchange observation context.
type DriftEstimate struct {
	Priority     int
	Active       bool
	Tags         []string
	Notes        []string
	Source       string
	Revision     int
	ID           string
	Window       string
	StationCode  string
	Label        string
	ObservedUnix int64
	Confidence   float64
}

// DriftEstimateView keeps a stable API shape for listing DriftEstimate records.
type DriftEstimateView struct {
	Items         []DriftEstimate
	Total         int
	Window        string
	GeneratedUnix int64
}

// DriftEstimateFilter describes client-side selection inputs for this observation concept.
type DriftEstimateFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
