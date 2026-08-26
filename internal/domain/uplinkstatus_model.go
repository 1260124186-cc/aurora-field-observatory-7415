package domain

// UplinkStatus is a transport-ready record used when scientists exchange observation context.
type UplinkStatus struct {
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
	Tags         []string
}

// UplinkStatusView keeps a stable API shape for listing UplinkStatus records.
type UplinkStatusView struct {
	Items         []UplinkStatus
	Total         int
	Window        string
	GeneratedUnix int64
}

// UplinkStatusFilter describes client-side selection inputs for this observation concept.
type UplinkStatusFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
