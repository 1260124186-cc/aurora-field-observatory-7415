package httpapi

import (
	"example.com/aurora-field-observatory/internal/domain"
	"example.com/aurora-field-observatory/internal/export"
	"net/http"
	"strings"
)

type claimInput struct {
	Analyst string `json:"analyst"`
}
type resolveInput struct {
	Decision domain.ReviewDecision `json:"decision"`
	Reason   string                `json:"reason"`
}

func (s *Server) handleReviewAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/reviews/"), "/")
	if len(parts) != 2 || r.Method != http.MethodPost {
		writeError(w, 404, errRoute)
		return
	}
	id, action := parts[0], parts[1]
	switch action {
	case "claim":
		var input claimInput
		if err := readJSON(r, &input); err != nil {
			writeError(w, 400, err)
			return
		}
		if strings.TrimSpace(input.Analyst) == "" {
			input.Analyst = "unassigned"
		}
		item, err := s.app.Reviews.Claim(r.Context(), id, input.Analyst)
		if err != nil {
			writeError(w, 400, err)
			return
		}
		writeJSON(w, 200, item)
	case "resolve":
		var input resolveInput
		if err := readJSON(r, &input); err != nil {
			writeError(w, 400, err)
			return
		}
		item, err := s.app.Reviews.Resolve(r.Context(), id, input.Decision, input.Reason)
		if err != nil {
			writeError(w, 400, err)
			return
		}
		writeJSON(w, 200, item)
	default:
		writeError(w, 404, errRoute)
	}
}
func (s *Server) handleDigest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, errMethod)
		return
	}
	window := strings.TrimPrefix(r.URL.Path, "/digests/")
	digest, err := s.app.Digests.Digest(r.Context(), window)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 200, map[string]any{"digest": digest, "brief": export.Markdown(digest)})
}
