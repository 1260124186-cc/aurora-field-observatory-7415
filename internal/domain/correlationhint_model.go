package domain

// CorrelationHint is a transport-ready record used when scientists exchange observation context.
type CorrelationHint struct {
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

// CorrelationHintView keeps a stable API shape for listing CorrelationHint records.
type CorrelationHintView struct {
	Items         []CorrelationHint
	Total         int
	Window        string
	GeneratedUnix int64
}

// CorrelationHintFilter describes client-side selection inputs for this observation concept.
type CorrelationHintFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
