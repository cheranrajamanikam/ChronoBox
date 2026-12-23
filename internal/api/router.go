package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/fork"
	"github.com/cheranrajamanikam/ChronoBox/internal/replay"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// BundleRegistry manages opened .cbox bundle readers indexed by bundle ID.
type BundleRegistry struct {
	mu      sync.RWMutex
	readers map[string]*bundle.Reader
	dataDir string
}

// NewBundleRegistry creates a registry backed by dataDir for uploaded .cbox bundles.
func NewBundleRegistry(dataDir string) *BundleRegistry {
	return &BundleRegistry{
		readers: make(map[string]*bundle.Reader),
		dataDir: dataDir,
	}
}

// Register adds an open bundle Reader under its metadata ID.
func (reg *BundleRegistry) Register(r *bundle.Reader) error {
	meta, err := r.Meta()
	if err != nil {
		return err
	}
	reg.mu.Lock()
	if old, ok := reg.readers[meta.ID]; ok && old != r {
		_ = old.Close()
	}
	reg.readers[meta.ID] = r
	reg.mu.Unlock()
	return nil
}

// Get returns the Reader for id.
func (reg *BundleRegistry) Get(id string) (*bundle.Reader, bool) {
	reg.mu.RLock()
	defer reg.mu.RUnlock()
	r, ok := reg.readers[id]
	return r, ok
}

// ListMeta returns sorted metadata for all registered bundles.
func (reg *BundleRegistry) ListMeta() []types.BundleMeta {
	reg.mu.RLock()
	readers := make([]*bundle.Reader, 0, len(reg.readers))
	for _, r := range reg.readers {
		readers = append(readers, r)
	}
	reg.mu.RUnlock()

	metas := make([]types.BundleMeta, 0, len(readers))
	for _, r := range readers {
		if m, err := r.Meta(); err == nil {
			metas = append(metas, m)
		}
	}
	sort.Slice(metas, func(i, j int) bool {
		return metas[i].ID < metas[j].ID
	})
	return metas
}

// SaveAndOpen persists raw .cbox bytes to dataDir, opens and registers the bundle.
func (reg *BundleRegistry) SaveAndOpen(filename string, raw []byte) (types.BundleMeta, error) {
	dir := reg.dataDir
	if dir == "" {
		dir = os.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return types.BundleMeta{}, err
	}
	safe := filepath.Base(filename)
	if !strings.HasSuffix(strings.ToLower(safe), ".cbox") {
		safe += ".cbox"
	}
	dest := filepath.Join(dir, safe)
	if err := os.WriteFile(dest, raw, 0o644); err != nil {
		return types.BundleMeta{}, err
	}
	r, err := bundle.Open(dest)
	if err != nil {
		return types.BundleMeta{}, err
	}
	meta, err := r.Meta()
	if err != nil {
		_ = r.Close()
		return types.BundleMeta{}, err
	}
	if err := reg.Register(r); err != nil {
		_ = r.Close()
		return types.BundleMeta{}, err
	}
	return meta, nil
}

// Close closes every open bundle reader in the registry.
func (reg *BundleRegistry) Close() {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	for id, r := range reg.readers {
		_ = r.Close()
		delete(reg.readers, id)
	}
}

// Server serves ChronoBox's REST API, WebSocket hub, and optional embedded SPA.
type Server struct {
	registry   *BundleRegistry
	mux        *http.ServeMux
	replayOrch *replay.Orchestrator
	forkEngine *fork.Engine
	lastForks  sync.Map // bundleID -> *types.ForkResult
	wsHub      *WSHub
	broadcast  func(eventType string, payload any)
	spaHandler http.Handler
}

// ServerOption configures optional Server integrations.
type ServerOption func(*Server)

// WithSPAHandler mounts a fallback static/SPA handler on non-API routes.
func WithSPAHandler(h http.Handler) ServerOption {
	return func(s *Server) { s.spaHandler = h }
}

// NewServer constructs the ChronoBox HTTP API server with CORS and health probes.
func NewServer(reg *BundleRegistry, opts ...ServerOption) *Server {
	hub := NewWSHub()
	s := &Server{
		registry:   reg,
		mux:        http.NewServeMux(),
		replayOrch: replay.NewOrchestrator(),
		forkEngine: fork.NewEngine(),
		wsHub:      hub,
		broadcast:  hub.Broadcast,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/ready", s.handleHealth)
	s.mux.HandleFunc("GET /ws/live", s.wsHub.HandleWS)
	s.registerBundleRoutes()
	s.registerInspectRoutes()
	s.registerActionRoutes()
	s.registerPostmortemRoutes()
}

// ServeHTTP applies CORS headers and routes requests to the mux or SPA fallback.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-ChronoBox-Tool-Call-ID")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if s.spaHandler != nil && !strings.HasPrefix(r.URL.Path, "/api/") && !strings.HasPrefix(r.URL.Path, "/ws/") {
		s.spaHandler.ServeHTTP(w, r)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "chronobox",
		"bundles": len(s.registry.ListMeta()),
		"mode":    "zero-api-key",
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, errCode, msg string) {
	writeJSON(w, code, map[string]any{
		"error": map[string]any{
			"code":    errCode,
			"message": msg,
		},
	})
}
