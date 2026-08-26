package domain

// NoiseFloor is a transport-ready record used when scientists exchange observation context.
type NoiseFloor struct {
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

// NoiseFloorView keeps a stable API shape for listing NoiseFloor records.
type NoiseFloorView struct {
	Items         []NoiseFloor
	Total         int
	Window        string
	GeneratedUnix int64
}

// NoiseFloorFilter describes client-side selection inputs for this observation concept.
type NoiseFloorFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
