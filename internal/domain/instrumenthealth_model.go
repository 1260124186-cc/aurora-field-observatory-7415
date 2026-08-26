package domain

// InstrumentHealth is a transport-ready record used when scientists exchange observation context.
type InstrumentHealth struct {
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
	Active       bool
	Tags         []string
}

// InstrumentHealthView keeps a stable API shape for listing InstrumentHealth records.
type InstrumentHealthView struct {
	Items         []InstrumentHealth
	Total         int
	Window        string
	GeneratedUnix int64
}

// InstrumentHealthFilter describes client-side selection inputs for this observation concept.
type InstrumentHealthFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
