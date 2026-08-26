package domain

// PolarMap is a transport-ready record used when scientists exchange observation context.
type PolarMap struct {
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

// PolarMapView keeps a stable API shape for listing PolarMap records.
type PolarMapView struct {
	Items         []PolarMap
	Total         int
	Window        string
	GeneratedUnix int64
}

// PolarMapFilter describes client-side selection inputs for this observation concept.
type PolarMapFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
