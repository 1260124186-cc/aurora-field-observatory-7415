package domain

// YieldEstimate is a transport-ready record used when scientists exchange observation context.
type YieldEstimate struct {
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
	Revision     int
	ID           string
}

// YieldEstimateView keeps a stable API shape for listing YieldEstimate records.
type YieldEstimateView struct {
	Items         []YieldEstimate
	Total         int
	Window        string
	GeneratedUnix int64
}

// YieldEstimateFilter describes client-side selection inputs for this observation concept.
type YieldEstimateFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
