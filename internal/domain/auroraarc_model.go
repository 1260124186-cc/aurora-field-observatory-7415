package domain

// AuroraArc is a transport-ready record used when scientists exchange observation context.
type AuroraArc struct {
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

// AuroraArcView keeps a stable API shape for listing AuroraArc records.
type AuroraArcView struct {
	Items         []AuroraArc
	Total         int
	Window        string
	GeneratedUnix int64
}

// AuroraArcFilter describes client-side selection inputs for this observation concept.
type AuroraArcFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
