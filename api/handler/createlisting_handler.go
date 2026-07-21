package handler

import (
	"MarketPlace/pkg/metrics"
	"MarketPlace/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ListingResponse struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	ImagePath string `json:"image_path"`
	Phone     string `json:"phone"`
	Message   string `json:"message"`
}

func CreateListingHandler(c *gin.Context) {
	phoneVal, exists := c.Get("userPhone")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "شماره کاربر یافت نشد"})
		return
	}
	phone, ok := phoneVal.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "اطلاعات کاربر نامعتبر است"})
		return
	}

	userIDVal, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "شناسه کاربر یافت نشد"})
		return
	}
	userID, ok := userIDVal.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "شناسه کاربر نامعتبر است"})
		return
	}

	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "فرم ارسالی نامعتبر است"})
		return
	}

	title := c.PostForm("title")
	priceStr := c.PostForm("price")
	cityName := c.PostForm("city")
	categoryName := c.PostForm("category")
	description := c.PostForm("description")

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "قیمت نامعتبر است"})
		return
	}

	file, fileHeader, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "تصویر آگهی الزامی است"})
		return
	}
	defer file.Close()

	imagePath, err := services.SaveUploadedFile(file, fileHeader.Filename, "uploads")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "خطا در ذخیره تصویر"})
		return
	}

	listing, err := services.CreateListing(services.CreateListingInput{
		Title:        title,
		Price:        price,
		CityName:     cityName,
		CategoryName: categoryName,
		Description:  description,
		ImagePath:    imagePath,
		Phone:        phone,
		UserID:       userID,
	})
	if err != nil {
		metrics.DbCall.WithLabelValues("create_listing", "fail").Inc()
		HandleServiceError(c, err)
		return
	}

	metrics.DbCall.WithLabelValues("create_listing", "success").Inc()

	c.JSON(http.StatusCreated, ListingResponse{
		ID:        listing.ID,
		Title:     listing.Title,
		ImagePath: listing.ImagePath,
		Phone:     listing.Phone,
		Message:   "آگهی با موفقیت ثبت شد!",
	})
}
