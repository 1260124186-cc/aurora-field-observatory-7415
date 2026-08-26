package domain

// MagnetometerFrame is a transport-ready record used when scientists exchange observation context.
type MagnetometerFrame struct {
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

// MagnetometerFrameView keeps a stable API shape for listing MagnetometerFrame records.
type MagnetometerFrameView struct {
	Items         []MagnetometerFrame
	Total         int
	Window        string
	GeneratedUnix int64
}

// MagnetometerFrameFilter describes client-side selection inputs for this observation concept.
type MagnetometerFrameFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
