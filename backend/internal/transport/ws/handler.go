package ws

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service"
)

// Handler is the WebSocket API. Methods use h.validator.Validate and h.service.
type Handler struct {
	validator *validation.Validator
	service   *service.Service
}

func NewHandler(v *validation.Validator, svc *service.Service) *Handler {
	return &Handler{validator: v, service: svc}
}

// Register is where socket methods are mounted. The process calls it with the handler.
func Register(h *Handler) {}
