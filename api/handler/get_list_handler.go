package handler

import (
	"MarketPlace/pkg/metrics"
	"MarketPlace/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetListingsHandler نمایش همه آگهی‌ها بدون فیلتر
func GetListingsHandler(c *gin.Context) {
	listings, err := services.GetAllListings()
	if err != nil {
		metrics.DbCall.WithLabelValues("find_listings", "fail").Inc()
		HandleServiceError(c, err)
		return
	}

	metrics.DbCall.WithLabelValues("find_listings", "success").Inc()
	c.JSON(http.StatusOK, listings)
}
