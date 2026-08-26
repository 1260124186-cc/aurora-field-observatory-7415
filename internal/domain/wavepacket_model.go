package domain

// WavePacket is a transport-ready record used when scientists exchange observation context.
type WavePacket struct {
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

// WavePacketView keeps a stable API shape for listing WavePacket records.
type WavePacketView struct {
	Items         []WavePacket
	Total         int
	Window        string
	GeneratedUnix int64
}

// WavePacketFilter describes client-side selection inputs for this observation concept.
type WavePacketFilter struct {
	StationCode       string
	Window            string
	MinimumConfidence float64
	OnlyActive        bool
	Labels            []string
}
