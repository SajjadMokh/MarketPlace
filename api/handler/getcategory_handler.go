package handler

import (
	"MarketPlace/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCategories(c *gin.Context) {
	categories, err := services.GetCategories()
	if err != nil {

		HandleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, categories)
}
