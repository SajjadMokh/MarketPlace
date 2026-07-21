package handler

import (
	"MarketPlace/logging"
	"MarketPlace/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SearchListingsHandler جستجو در آگهی‌ها بر اساس شهر و دسته‌بندی
func SearchListingsHandler(c *gin.Context) {
	cityQuery := c.Query("city")
	categoryQuery := c.Query("category")

	results, err := services.SearchListings(cityQuery, categoryQuery)
	if err != nil {
		logging.GetLogger().Errorw("failed to search listings", "error", err)
		c.JSON(http.StatusOK, []gin.H{})
		return
	}

	c.JSON(http.StatusOK, results)
}
