package domain

// ObservationPlan is a transport-ready record used when scientists exchange observation context.
type ObservationPlan struct {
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
	StationCode  string
}

// ObservationPlanView keeps a stable API shape for listing ObservationPlan records.
type ObservationPlanView struct {
	Items         []ObservationPlan
	Total         int
	Window        string
	GeneratedUnix int64
}

// ObservationPlanFilter describes client-side selection inputs for this observation concept.
type ObservationPlanFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
