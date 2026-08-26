package domain

// MissionPhase is a transport-ready record used when scientists exchange observation context.
type MissionPhase struct {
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
	StationCode  string
}

// MissionPhaseView keeps a stable API shape for listing MissionPhase records.
type MissionPhaseView struct {
	Items         []MissionPhase
	Total         int
	Window        string
	GeneratedUnix int64
}

// MissionPhaseFilter describes client-side selection inputs for this observation concept.
type MissionPhaseFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
