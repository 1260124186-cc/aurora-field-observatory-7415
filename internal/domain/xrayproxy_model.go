package domain

// XRayProxy is a transport-ready record used when scientists exchange observation context.
type XRayProxy struct {
	ID           string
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
}

// XRayProxyView keeps a stable API shape for listing XRayProxy records.
type XRayProxyView struct {
	Items         []XRayProxy
	Total         int
	Window        string
	GeneratedUnix int64
}

// XRayProxyFilter describes client-side selection inputs for this observation concept.
type XRayProxyFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
