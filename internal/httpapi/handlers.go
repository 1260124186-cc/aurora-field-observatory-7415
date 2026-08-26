package httpapi

import (
	"context"
	"example.com/aurora-field-observatory/internal/domain"
	"net/http"
	"strings"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, errMethod)
		return
	}
	writeJSON(w, 200, s.app.Health(context.Background()))
}
func (s *Server) handleStations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := s.app.Stations.Stations(r.Context())
		if err != nil {
			writeError(w, 500, err)
			return
		}
		writeJSON(w, 200, items)
	case http.MethodPost:
		var input domain.StationInput
		if err := readJSON(r, &input); err != nil {
			writeError(w, 400, err)
			return
		}
		item, err := s.app.Stations.Register(r.Context(), input)
		if err != nil {
			writeError(w, 400, err)
			return
		}
		writeJSON(w, 201, item)
	default:
		writeError(w, 405, errMethod)
	}
}
func (s *Server) handleStation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, errMethod)
		return
	}
	code := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/stations/"))
	if code == "" {
		writeError(w, 404, errRoute)
		return
	}
	station, err := s.app.Stations.Station(r.Context(), code)
	if err != nil {
		writeError(w, 404, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"station": station, "available": station.CanReceive()})
}
func (s *Server) handleCaptures(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := s.app.Captures.Captures(r.Context())
		if err != nil {
			writeError(w, 500, err)
			return
		}
		writeJSON(w, 200, items)
	case http.MethodPost:
		var input domain.CaptureInput
		if err := readJSON(r, &input); err != nil {
			writeError(w, 400, err)
			return
		}
		item, err := s.app.Captures.Accept(r.Context(), input)
		if err != nil {
			writeError(w, 400, err)
			return
		}
		writeJSON(w, 201, item)
	default:
		writeError(w, 405, errMethod)
	}
}
func (s *Server) handleReviews(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, errMethod)
		return
	}
	items, err := s.app.Reviews.List(r.Context())
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, items)
}
