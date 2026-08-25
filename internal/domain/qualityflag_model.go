package domain

// QualityFlag is a transport-ready record used when scientists exchange observation context.
type QualityFlag struct {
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
	Label        string
	ObservedUnix int64
}

// QualityFlagView keeps a stable API shape for listing QualityFlag records.
type QualityFlagView struct {
	Items         []QualityFlag
	Total         int
	Window        string
	GeneratedUnix int64
}

// QualityFlagFilter describes client-side selection inputs for this observation concept.
type QualityFlagFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
