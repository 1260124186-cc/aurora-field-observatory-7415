package domain

// HandoffRecord is a transport-ready record used when scientists exchange observation context.
type HandoffRecord struct {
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
	Notes        []string
}

// HandoffRecordView keeps a stable API shape for listing HandoffRecord records.
type HandoffRecordView struct {
	Items         []HandoffRecord
	Total         int
	Window        string
	GeneratedUnix int64
}

// HandoffRecordFilter describes client-side selection inputs for this observation concept.
type HandoffRecordFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
