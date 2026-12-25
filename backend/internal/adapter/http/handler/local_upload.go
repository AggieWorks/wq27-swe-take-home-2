package handler

import (
	"net/http"
	"strings"

	"github.com/aggieworks/dibs/internal/adapter/store/localupload"
	"github.com/aggieworks/dibs/internal/core/model"
	"github.com/gin-gonic/gin"
)

type LocalUploadHandler struct {
	uploadDir string
}

func NewLocalUploadHandler(uploadDir string) *LocalUploadHandler {
	return &LocalUploadHandler{uploadDir: uploadDir}
}

func (h *LocalUploadHandler) Upload(ctx *gin.Context) {
	user, _ := ctx.MustGet("user").(*model.User)
	if user == nil {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	key := strings.TrimPrefix(ctx.Param("objectKey"), "/")
	ctx.Status(localupload.StoreImage(h.uploadDir, user.Id.String(), key, ctx.Request.Body))
}
