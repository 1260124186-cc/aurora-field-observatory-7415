package domain

// FrequencySlice is a transport-ready record used when scientists exchange observation context.
type FrequencySlice struct {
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

// FrequencySliceView keeps a stable API shape for listing FrequencySlice records.
type FrequencySliceView struct {
	Items         []FrequencySlice
	Total         int
	Window        string
	GeneratedUnix int64
}

// FrequencySliceFilter describes client-side selection inputs for this observation concept.
type FrequencySliceFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
