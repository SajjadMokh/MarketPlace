package handler

import (
	"MarketPlace/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetListingsHandler نمایش همه آگهی‌ها بدون فیلتر
func GetListingsHandler(c *gin.Context) {
	listings, err := services.GetAllListings()
	if err != nil {

		HandleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, listings)
}
