package handler

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

// Handler is the WebSocket API. Methods use h.validator.Validate, h.service, and h.response.
type Handler struct {
	validator *validation.Validator
	service   *service.Service
	response  *response.Builder
}

func NewHandler(v *validation.Validator, svc *service.Service, b *response.Builder) *Handler {
	return &Handler{validator: v, service: svc, response: b}
}
