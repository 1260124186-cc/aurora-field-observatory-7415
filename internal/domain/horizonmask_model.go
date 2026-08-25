package domain

// HorizonMask is a transport-ready record used when scientists exchange observation context.
type HorizonMask struct {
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
	Active       bool
}

// HorizonMaskView keeps a stable API shape for listing HorizonMask records.
type HorizonMaskView struct {
	Items         []HorizonMask
	Total         int
	Window        string
	GeneratedUnix int64
}

// HorizonMaskFilter describes client-side selection inputs for this observation concept.
type HorizonMaskFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
