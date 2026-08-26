package domain

// SkyCondition is a transport-ready record used when scientists exchange observation context.
type SkyCondition struct {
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

// SkyConditionView keeps a stable API shape for listing SkyCondition records.
type SkyConditionView struct {
	Items         []SkyCondition
	Total         int
	Window        string
	GeneratedUnix int64
}

// SkyConditionFilter describes client-side selection inputs for this observation concept.
type SkyConditionFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
