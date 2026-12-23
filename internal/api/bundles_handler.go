package api

import (
	"fmt"
	"io"
	"net/http"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
)

func (s *Server) registerBundleRoutes() {
	s.mux.HandleFunc("GET /api/v1/bundles", s.handleListBundles)
	s.mux.HandleFunc("POST /api/v1/bundles/upload", s.handleUploadBundle)
	s.mux.HandleFunc("GET /api/v1/bundles/{id}", s.handleGetBundle)
	s.mux.HandleFunc("GET /api/v1/bundles/{id}/verify", s.handleVerifyBundle)
}

func (s *Server) handleListBundles(w http.ResponseWriter, _ *http.Request) {
	metas := s.registry.ListMeta()
	writeJSON(w, http.StatusOK, map[string]any{
		"bundles": metas,
		"count":   len(metas),
	})
}

func (s *Server) handleUploadBundle(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		// Support raw application/octet-stream uploads as well.
		raw, rerr := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<20))
		if rerr != nil || len(raw) == 0 {
			writeError(w, http.StatusBadRequest, "invalid_upload", "expected multipart file field 'file' or raw .cbox bytes")
			return
		}
		filename := r.URL.Query().Get("name")
		if filename == "" {
			filename = "uploaded.cbox"
		}
		meta, err := s.registry.SaveAndOpen(filename, raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_bundle", fmt.Sprintf("failed to open uploaded .cbox: %v", err))
			return
		}
		writeJSON(w, http.StatusCreated, meta)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing_file", "multipart form field 'file' is required")
		return
	}
	defer file.Close()

	raw, err := io.ReadAll(io.LimitReader(file, 64<<20))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "read_failed", err.Error())
		return
	}
	meta, err := s.registry.SaveAndOpen(header.Filename, raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_bundle", fmt.Sprintf("failed to parse .cbox: %v", err))
		return
	}
	writeJSON(w, http.StatusCreated, meta)
}

func (s *Server) handleGetBundle(w http.ResponseWriter, r *http.Request) {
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
	forks, _ := br.Forks()
	writeJSON(w, http.StatusOK, map[string]any{
		"meta":  meta,
		"forks": forks,
	})
}

func (s *Server) handleVerifyBundle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	br, ok := s.registry.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "bundle not found: "+id)
		return
	}
	audit, err := bundle.AuditBundle(br)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "verify_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, audit)
}
