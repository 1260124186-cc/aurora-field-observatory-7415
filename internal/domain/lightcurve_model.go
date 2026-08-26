package domain

// LightCurve is a transport-ready record used when scientists exchange observation context.
type LightCurve struct {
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

// LightCurveView keeps a stable API shape for listing LightCurve records.
type LightCurveView struct {
	Items         []LightCurve
	Total         int
	Window        string
	GeneratedUnix int64
}

// LightCurveFilter describes client-side selection inputs for this observation concept.
type LightCurveFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
