package api

import (
	"net/http"
	"strconv"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/metrics"
	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

func (s *Server) registerInspectRoutes() {
	s.mux.HandleFunc("GET /api/v1/bundles/{id}/steps", s.handleSteps)
	s.mux.HandleFunc("GET /api/v1/bundles/{id}/spans", s.handleSpans)
	s.mux.HandleFunc("GET /api/v1/bundles/{id}/exec", s.handleExec)
	s.mux.HandleFunc("GET /api/v1/bundles/{id}/fs-diff", s.handleFSDiff)
	s.mux.HandleFunc("GET /api/v1/bundles/{id}/telemetry", s.handleTelemetry)
}

func (s *Server) handleSteps(w http.ResponseWriter, r *http.Request) {
	br, ok := s.registry.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "bundle not found")
		return
	}
	from, _ := strconv.Atoi(r.URL.Query().Get("from"))
	to, _ := strconv.Atoi(r.URL.Query().Get("to"))
	steps, err := br.Steps(from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "steps_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"steps": steps, "count": len(steps)})
}

func (s *Server) handleSpans(w http.ResponseWriter, r *http.Request) {
	br, ok := s.registry.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "bundle not found")
		return
	}
	var filter bundle.SpanFilter
	if stepStr := r.URL.Query().Get("step"); stepStr != "" {
		if idx, err := strconv.Atoi(stepStr); err == nil {
			filter.StepIndex = idx
			filter.HasStepIndex = true
		}
	}
	filter.OperationName = r.URL.Query().Get("operation")
	filter.StatusCode = r.URL.Query().Get("status")
	filter.ToolName = r.URL.Query().Get("tool")

	spans, err := br.Spans(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "spans_error", err.Error())
		return
	}
	tree := otel.NormalizeSpans(spans)
	loop := metrics.AnalyzeAgentSpans(spans)
	exceptions := otel.ExtractToolExceptions(spans)
	transfers := otel.ExtractAgentTransfers(spans)
	writeJSON(w, http.StatusOK, map[string]any{
		"spans":      spans,
		"tree":       tree,
		"loop":       loop,
		"exceptions": exceptions,
		"transfers":  transfers,
	})
}

func (s *Server) handleExec(w http.ResponseWriter, r *http.Request) {
	br, ok := s.registry.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "bundle not found")
		return
	}
	stepIdx, _ := strconv.Atoi(r.URL.Query().Get("step"))
	records, err := br.ExecRecords(stepIdx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "exec_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"exec": records, "count": len(records)})
}

func (s *Server) handleFSDiff(w http.ResponseWriter, r *http.Request) {
	br, ok := s.registry.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "bundle not found")
		return
	}
	stepIdx, _ := strconv.Atoi(r.URL.Query().Get("step"))
	diffs, err := br.FileDiffs(stepIdx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "diff_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"diffs": diffs, "count": len(diffs)})
}

func (s *Server) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	br, ok := s.registry.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "bundle not found")
		return
	}
	samples, err := br.Telemetry()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "telemetry_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"samples": samples, "count": len(samples)})
}
