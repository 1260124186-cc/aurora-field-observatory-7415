package domain

// FieldNotebook is a transport-ready record used when scientists exchange observation context.
type FieldNotebook struct {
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

// FieldNotebookView keeps a stable API shape for listing FieldNotebook records.
type FieldNotebookView struct {
	Items         []FieldNotebook
	Total         int
	Window        string
	GeneratedUnix int64
}

// FieldNotebookFilter describes client-side selection inputs for this observation concept.
type FieldNotebookFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
