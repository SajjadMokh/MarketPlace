package kafka


type ListingCreatedEvent struct {

	Event string `json:"event"`

	ListingID uint `json:"listing_id"`

	Title string `json:"title"`

	Price float64 `json:"price"`

	Description string `json:"description"`

	ImagePath string `json:"image_path"`

	Phone string `json:"phone"`

	City string `json:"city"`

	Category string `json:"category"`

	UserID uint `json:"user_id"`
}