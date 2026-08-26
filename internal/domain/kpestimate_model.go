package domain

// KpEstimate is a transport-ready record used when scientists exchange observation context.
type KpEstimate struct {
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
	Source       string
}

// KpEstimateView keeps a stable API shape for listing KpEstimate records.
type KpEstimateView struct {
	Items         []KpEstimate
	Total         int
	Window        string
	GeneratedUnix int64
}

// KpEstimateFilter describes client-side selection inputs for this observation concept.
type KpEstimateFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
