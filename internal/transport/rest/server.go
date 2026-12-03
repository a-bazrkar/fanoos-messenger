package rest

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/a-bazrkar/love-backend-go/internal/packages/logger"
	"github.com/a-bazrkar/love-backend-go/internal/packages/metrics"
)

type Server struct {
	engine *gin.Engine
	log    logger.Logger
}

// New creates an engine with no middleware. The process mounts handlers with Use.
func New(log logger.Logger) *Server {
	if log == nil {
		log = logger.Nop()
	}
	return &Server{log: log, engine: gin.New()}
}

// Use mounts Gin middleware. The first handler is the outermost.
func (s *Server) Use(handlers ...gin.HandlerFunc) {
	if s == nil || s.engine == nil {
		return
	}
	s.engine.Use(handlers...)
}

// MountMetrics registers the Prometheus collectors, the Gin and route middleware, and GET /metrics.
// Call it once, before SetupRoutes, and only when metrics are enabled.
func (s *Server) MountMetrics() {
	if s == nil {
		return
	}
	metrics.Mount(s.engine)
}

// Run serves until ctx is canceled.
func (s *Server) Run(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
