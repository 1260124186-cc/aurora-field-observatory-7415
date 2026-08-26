package domain

// BeamProfile is a transport-ready record used when scientists exchange observation context.
type BeamProfile struct {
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
	Window       string
}

// BeamProfileView keeps a stable API shape for listing BeamProfile records.
type BeamProfileView struct {
	Items         []BeamProfile
	Total         int
	Window        string
	GeneratedUnix int64
}

// BeamProfileFilter describes client-side selection inputs for this observation concept.
type BeamProfileFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
