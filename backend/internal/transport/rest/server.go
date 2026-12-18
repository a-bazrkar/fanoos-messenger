package rest

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
)

type Server struct {
	engine *gin.Engine
	log    logger.Logger
}

// New creates an engine with no middleware. The process mounts handlers with Use.
// trustedProxies is the list passed to gin.Engine.SetTrustedProxies.
// A nil list trusts no proxies, so ClientIP ignores X-Forwarded-For.
func New(log logger.Logger, trustedProxies []string) (*Server, error) {
	if log == nil {
		log = logger.Nop()
	}
	engine := gin.New()
	if err := engine.SetTrustedProxies(trustedProxies); err != nil {
		return nil, err
	}
	return &Server{log: log, engine: engine}, nil
}

// Use mounts Gin middleware. The first handler is the outermost.
func (s *Server) Use(handlers ...gin.HandlerFunc) {
	s.engine.Use(handlers...)
}

// MountMetrics registers the Prometheus collectors, the Gin and route middleware, and GET /metrics.
// Call it once, before SetupRoutes, and only when metrics are enabled.
func (s *Server) MountMetrics() {
	metrics.Mount(s.engine)
}

// Run serves until ctx is canceled.
func (s *Server) Run(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.engine,
		ReadHeaderTimeout: constant.ReadHeaderTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), constant.ShutdownTimeout)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
