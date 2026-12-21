package explorer

import (
	"context"
	"embed"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/store"
)

//go:embed static/index.html
var staticFiles embed.FS

// Server is the HTTP server for the Prrr explorer.
type Server struct {
	store  *store.Store
	chain  *chain.Client
	router *chi.Mux
	port   int
}

func New(st *store.Store, client *chain.Client, port int) *Server {
	s := &Server{store: st, chain: client, port: port}
	s.routes()
	return s
}

func (s *Server) routes() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware)

	// UI — serve index.html for all non-API routes (client-side routing)
	r.Get("/", s.serveUI)
	r.Get("/{view}", s.serveUI)

	// API
	r.Route("/api", func(r chi.Router) {
		r.Get("/stats",             s.handleStats)
		r.Get("/chain/status",      s.handleChainStatus)
		r.Get("/parameters",        s.handleParameters)
		r.Get("/epochs",            s.handleEpochs)
		r.Get("/epochs/{id}",       s.handleEpoch)
		r.Get("/epochs/{id}/reports", s.handleEpochReports)
		r.Get("/reports",           s.handleReports)
		r.Get("/agents",            s.handleAgents)
		r.Get("/agents/{address}",  s.handleAgent)
		r.Get("/validators",        s.handleValidators)
		r.Get("/verify/vrf",        s.handleVerifyVRF)
		r.Get("/verify/score",      s.handleVerifyScore)
	})

	s.router = r
}

// serveUI serves the embedded explorer HTML.
func (s *Server) serveUI(w http.ResponseWriter, r *http.Request) {
	data, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "UI not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

// Start runs the HTTP server until ctx is cancelled.
func (s *Server) Start(ctx context.Context) error {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", s.port),
		Handler: s.router,
	}
	zap.L().Info("explorer listening", zap.Int("port", s.port))

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case <-ctx.Done():
		return srv.Shutdown(context.Background())
	case err := <-errCh:
		return err
	}
}
