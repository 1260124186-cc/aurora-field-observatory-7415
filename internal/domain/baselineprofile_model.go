package domain

// BaselineProfile is a transport-ready record used when scientists exchange observation context.
type BaselineProfile struct {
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

// BaselineProfileView keeps a stable API shape for listing BaselineProfile records.
type BaselineProfileView struct {
	Items         []BaselineProfile
	Total         int
	Window        string
	GeneratedUnix int64
}

// BaselineProfileFilter describes client-side selection inputs for this observation concept.
type BaselineProfileFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
