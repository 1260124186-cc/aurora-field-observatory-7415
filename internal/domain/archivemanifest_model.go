package domain

// ArchiveManifest is a transport-ready record used when scientists exchange observation context.
type ArchiveManifest struct {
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

// ArchiveManifestView keeps a stable API shape for listing ArchiveManifest records.
type ArchiveManifestView struct {
	Items         []ArchiveManifest
	Total         int
	Window        string
	GeneratedUnix int64
}

// ArchiveManifestFilter describes client-side selection inputs for this observation concept.
type ArchiveManifestFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
