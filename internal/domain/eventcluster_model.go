package domain

// EventCluster is a transport-ready record used when scientists exchange observation context.
type EventCluster struct {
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
	ObservedUnix int64
}

// EventClusterView keeps a stable API shape for listing EventCluster records.
type EventClusterView struct {
	Items         []EventCluster
	Total         int
	Window        string
	GeneratedUnix int64
}

// EventClusterFilter describes client-side selection inputs for this observation concept.
type EventClusterFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
