package api

import (
	"net/http"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/fork"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func (s *Server) registerPostmortemRoutes() {
	s.mux.HandleFunc("GET /api/v1/bundles/{id}/postmortem", s.handlePostmortem)
}

func (s *Server) handlePostmortem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	br, ok := s.registry.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "bundle not found: "+id)
		return
	}
	meta, err := br.Meta()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "meta_error", err.Error())
		return
	}
	steps, err := br.Steps(0, 0)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "steps_error", err.Error())
		return
	}
	ver, _ := bundle.VerifyChain(br)

	var lastFork *types.ForkResult
	if v, ok := s.lastForks.Load(id); ok {
		if fr, ok := v.(*types.ForkResult); ok {
			lastFork = fr
		}
	}

	md := fork.GeneratePostmortem(meta, steps, ver, lastFork)
	if r.URL.Query().Get("format") == "json" {
		writeJSON(w, http.StatusOK, map[string]any{
			"bundle_id": id,
			"markdown":  md,
		})
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+id+"-postmortem.md\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(md))
}
