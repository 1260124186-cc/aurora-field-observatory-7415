package domain

// ChannelSample is a transport-ready record used when scientists exchange observation context.
type ChannelSample struct {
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

// ChannelSampleView keeps a stable API shape for listing ChannelSample records.
type ChannelSampleView struct {
	Items         []ChannelSample
	Total         int
	Window        string
	GeneratedUnix int64
}

// ChannelSampleFilter describes client-side selection inputs for this observation concept.
type ChannelSampleFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
