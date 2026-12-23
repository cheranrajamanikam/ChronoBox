package api

import (
	"encoding/json"
	"net/http"

	"github.com/cheranrajamanikam/ChronoBox/internal/replay"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

func (s *Server) registerActionRoutes() {
	s.mux.HandleFunc("POST /api/v1/bundles/{id}/replay", s.handleReplay)
	s.mux.HandleFunc("POST /api/v1/bundles/{id}/fork", s.handleFork)
}

type replayBody struct {
	Pace     types.ReplayPace `json:"pace"`
	FromStep int              `json:"from_step"`
	ToStep   int              `json:"to_step"`
}

func (s *Server) handleReplay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	br, ok := s.registry.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "bundle not found: "+id)
		return
	}
	var body replayBody
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	if body.Pace == "" {
		body.Pace = types.PaceInstant
	}

	res, err := s.replayOrch.Run(r.Context(), br, replay.ReplayOptions{
		Pace:     body.Pace,
		FromStep: body.FromStep,
		ToStep:   body.ToStep,
		Observe: func(step types.Step, idx, total int) {
			if s.broadcast != nil {
				s.broadcast("replay.step", map[string]any{
					"bundle_id": id,
					"step":      step.Index,
					"progress":  idx,
					"total":     total,
					"status":    step.Status,
					"memory_mb": step.MemoryMB,
				})
			}
		},
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "replay_error", err.Error())
		return
	}
	if s.broadcast != nil {
		s.broadcast("replay.completed", res)
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleFork(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	br, ok := s.registry.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "bundle not found: "+id)
		return
	}
	var req types.ForkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	req.BundleID = id

	res, err := s.forkEngine.ExecuteFork(r.Context(), br, req, func(step types.Step) {
		if s.broadcast != nil {
			s.broadcast("fork.step", map[string]any{
				"bundle_id": id,
				"step":      step.Index,
				"status":    step.Status,
				"memory_mb": step.MemoryMB,
			})
		}
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "fork_error", err.Error())
		return
	}
	s.lastForks.Store(id, res)
	if s.broadcast != nil {
		s.broadcast("fork.completed", res)
	}
	writeJSON(w, http.StatusOK, res)
}
