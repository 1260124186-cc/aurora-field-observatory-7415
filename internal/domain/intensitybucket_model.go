package domain

// IntensityBucket is a transport-ready record used when scientists exchange observation context.
type IntensityBucket struct {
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
	Source       string
}

// IntensityBucketView keeps a stable API shape for listing IntensityBucket records.
type IntensityBucketView struct {
	Items         []IntensityBucket
	Total         int
	Window        string
	GeneratedUnix int64
}

// IntensityBucketFilter describes client-side selection inputs for this observation concept.
type IntensityBucketFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
