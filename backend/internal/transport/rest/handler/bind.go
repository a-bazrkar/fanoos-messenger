package handler

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/gin-gonic/gin"
)

// BindJSON decodes a JSON body. Invalid or missing required public IDs are InvalidInput.
func (h *Handler) BindJSON(c *gin.Context, dst any) error {
	return bindInput(c, dst, c.ShouldBindJSON)
}

// BindQuery decodes query parameters. Invalid or missing required public IDs are InvalidInput.
func (h *Handler) BindQuery(c *gin.Context, dst any) error {
	return bindInput(c, dst, c.ShouldBindQuery)
}

// BindURI decodes path parameters. Invalid or missing required public IDs are InvalidInput.
func (h *Handler) BindURI(c *gin.Context, dst any) error {
	return bindInput(c, dst, c.ShouldBindUri)
}

func bindInput(c *gin.Context, dst any, bind func(any) error) error {
	ctx := c.Request.Context()
	if err := bind(dst); err != nil {
		if hashid.IsInvalid(err) {
			return errcore.New(ctx, errs.ValidationInvalidInputKey)
		}
		return errcore.Wrap(ctx, errs.ValidationInvalidInputKey, err)
	}
	if err := hashid.RejectZero(dst); err != nil {
		return errcore.New(ctx, errs.ValidationInvalidInputKey)
	}
	return nil
}
