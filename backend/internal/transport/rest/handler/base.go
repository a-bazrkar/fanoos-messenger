package handler

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

// Handler is the HTTP API. Methods use h.validator.Validate and h.service.
type Handler struct {
	validator *validation.Validator
	service   *service.Service
	response  *response.Builder
}

func NewHandler(v *validation.Validator, svc *service.Service, builder *response.Builder) *Handler {
	return &Handler{validator: v, service: svc, response: builder}
}

// Service returns the handler's service for middleware that authenticates requests.
func (h *Handler) Service() *service.Service {
	return h.service
}
