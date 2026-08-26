package domain

// JoinReport is a transport-ready record used when scientists exchange observation context.
type JoinReport struct {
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

// JoinReportView keeps a stable API shape for listing JoinReport records.
type JoinReportView struct {
	Items         []JoinReport
	Total         int
	Window        string
	GeneratedUnix int64
}

// JoinReportFilter describes client-side selection inputs for this observation concept.
type JoinReportFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
