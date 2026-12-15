package files

import (
	"errors"
	"nas-go/api/pkg/i18n"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func (handler *Handler) UploadChunkHandler(c *gin.Context) {
	chunk, err := c.FormFile("chunk")
	if err != nil {
		logTransferRefusal(c, "UploadChunk", http.StatusBadRequest, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_UPLOAD_CHUNK_REQUIRED")})
		return
	}
	offset, err := strconv.ParseInt(strings.TrimSpace(c.PostForm("offset")), 10, 64)
	if err != nil || offset < 0 {
		if err == nil {
			err = errTransferRequestInvalid
		}
		logTransferRefusal(c, "UploadChunk", http.StatusBadRequest, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_UPLOAD_OFFSET_INVALID")})
		return
	}

	receivedSize, err := handler.service.UploadChunk(strings.TrimSpace(c.PostForm("upload_id")), offset, chunk)
	var offsetMismatch *UploadOffsetMismatchError
	if errors.As(err, &offsetMismatch) {
		logTransferRefusal(c, "UploadChunk", http.StatusConflict, err)
		c.JSON(http.StatusConflict, gin.H{
			"error":         i18n.GetMessage("ERROR_UPLOAD_OFFSET_MISMATCH"),
			"received_size": offsetMismatch.ReceivedSize,
		})
		return
	}
	if err != nil {
		respondTransferServiceError(c, "UploadChunk", err, "ERROR_UPLOAD_FAILED")
		return
	}

	c.JSON(http.StatusOK, gin.H{"received_size": receivedSize})
}
