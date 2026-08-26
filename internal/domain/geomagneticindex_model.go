package domain

// GeomagneticIndex is a transport-ready record used when scientists exchange observation context.
type GeomagneticIndex struct {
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
	Priority     int
}

// GeomagneticIndexView keeps a stable API shape for listing GeomagneticIndex records.
type GeomagneticIndexView struct {
	Items         []GeomagneticIndex
	Total         int
	Window        string
	GeneratedUnix int64
}

// GeomagneticIndexFilter describes client-side selection inputs for this observation concept.
type GeomagneticIndexFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
