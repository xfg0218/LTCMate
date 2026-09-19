package handler

import (
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log"
	"ltcmate/internal/repository"
	"ltcmate/pkg/response"
	"net/http"
)

func paymentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrPaymentAccess):
		response.Fail(c, http.StatusForbidden, "无权操作该合同的回款")
	case errors.Is(err, repository.ErrPaymentInvalid):
		response.Fail(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, gorm.ErrRecordNotFound):
		response.NotFound(c, "合同或回款记录不存在")
	default:
		log.Printf("[payment] transaction failed: %v", err)
		response.Fail(c, http.StatusInternalServerError, "回款操作失败，未保存任何变更")
	}
}
