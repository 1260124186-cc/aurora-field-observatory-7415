package domain

// ExposurePlan is a transport-ready record used when scientists exchange observation context.
type ExposurePlan struct {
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
	Priority     int
}

// ExposurePlanView keeps a stable API shape for listing ExposurePlan records.
type ExposurePlanView struct {
	Items         []ExposurePlan
	Total         int
	Window        string
	GeneratedUnix int64
}

// ExposurePlanFilter describes client-side selection inputs for this observation concept.
type ExposurePlanFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
