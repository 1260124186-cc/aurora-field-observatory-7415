package domain

// JitterBudget is a transport-ready record used when scientists exchange observation context.
type JitterBudget struct {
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

// JitterBudgetView keeps a stable API shape for listing JitterBudget records.
type JitterBudgetView struct {
	Items         []JitterBudget
	Total         int
	Window        string
	GeneratedUnix int64
}

// JitterBudgetFilter describes client-side selection inputs for this observation concept.
type JitterBudgetFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
