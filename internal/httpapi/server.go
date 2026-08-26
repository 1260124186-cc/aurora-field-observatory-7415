package httpapi

import (
	"example.com/aurora-field-observatory/internal/app"
	"net/http"
)

type Server struct {
	app *app.Application
	mux *http.ServeMux
}

func New(application *app.Application) *Server {
	s := &Server{app: application, mux: http.NewServeMux()}
	s.routes()
	return s
}
func (s *Server) Handler() http.Handler { return s.mux }
func (s *Server) routes() {
	s.mux.HandleFunc("/healthz", s.handleHealth)
	s.mux.HandleFunc("/stations", s.handleStations)
	s.mux.HandleFunc("/stations/", s.handleStation)
	s.mux.HandleFunc("/captures", s.handleCaptures)
	s.mux.HandleFunc("/reviews", s.handleReviews)
	s.mux.HandleFunc("/reviews/", s.handleReviewAction)
	s.mux.HandleFunc("/digests/", s.handleDigest)
}
