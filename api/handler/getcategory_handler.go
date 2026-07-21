package handler

import (
	"MarketPlace/pkg/metrics"
	"MarketPlace/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCategories(c *gin.Context) {
	categories, err := services.GetCategories()
	if err != nil {
		metrics.DbCall.WithLabelValues("get_categories", "fail").Inc()
		HandleServiceError(c, err)
		return
	}

	metrics.DbCall.WithLabelValues("get_categories", "success").Inc()
	c.JSON(http.StatusOK, categories)
}
