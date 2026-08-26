package domain

// TelemetryFrame is a transport-ready record used when scientists exchange observation context.
type TelemetryFrame struct {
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

// TelemetryFrameView keeps a stable API shape for listing TelemetryFrame records.
type TelemetryFrameView struct {
	Items         []TelemetryFrame
	Total         int
	Window        string
	GeneratedUnix int64
}

// TelemetryFrameFilter describes client-side selection inputs for this observation concept.
type TelemetryFrameFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
