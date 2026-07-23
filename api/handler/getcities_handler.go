package handler

import (
	"MarketPlace/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCities(c *gin.Context) {
	categories, err := services.GetCity()
	if err != nil {

		HandleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, categories)
}
