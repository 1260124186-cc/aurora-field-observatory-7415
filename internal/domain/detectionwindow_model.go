package domain

// DetectionWindow is a transport-ready record used when scientists exchange observation context.
type DetectionWindow struct {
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
	Label        string
}

// DetectionWindowView keeps a stable API shape for listing DetectionWindow records.
type DetectionWindowView struct {
	Items         []DetectionWindow
	Total         int
	Window        string
	GeneratedUnix int64
}

// DetectionWindowFilter describes client-side selection inputs for this observation concept.
type DetectionWindowFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
