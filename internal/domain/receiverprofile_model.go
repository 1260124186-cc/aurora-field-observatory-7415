package domain

// ReceiverProfile is a transport-ready record used when scientists exchange observation context.
type ReceiverProfile struct {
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
	Confidence   float64
}

// ReceiverProfileView keeps a stable API shape for listing ReceiverProfile records.
type ReceiverProfileView struct {
	Items         []ReceiverProfile
	Total         int
	Window        string
	GeneratedUnix int64
}

// ReceiverProfileFilter describes client-side selection inputs for this observation concept.
type ReceiverProfileFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
