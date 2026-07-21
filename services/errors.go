package services

import "errors"

var (
	ErrPhoneBlocked    = errors.New("phone_blocked")
	ErrOTPTooSoon      = errors.New("otp_too_soon")
	ErrOTPLimitReached = errors.New("otp_limit_reached")
	ErrOTPGenerate     = errors.New("otp_generate_failed")
	ErrOTPSave         = errors.New("otp_save_failed")

	ErrOTPExpired   = errors.New("otp_expired_or_not_found")
	ErrOTPInvalid   = errors.New("otp_invalid")
	ErrOTPBlocked   = errors.New("otp_blocked_after_failed_attempts")
	ErrUserSave     = errors.New("user_save_failed")
	ErrUserFetch    = errors.New("user_fetch_failed")
	ErrAccessToken  = errors.New("access_token_generate_failed")
	ErrRefreshToken = errors.New("refresh_token_generate_failed")

	ErrDataFetch  = errors.New("data_fetch_failed")
	ErrCacheFetch = errors.New("cache_fetch_failed")
	ErrCacheStore = errors.New("cache_store_failed")

	ErrCityNotFound       = errors.New("city_not_found")
	ErrCategoryNotFound   = errors.New("category_not_found")
	ErrListingCreate      = errors.New("listing_create_failed")
	ErrListingSearchStore = errors.New("listing_search_store_failed")
	ErrListingPublish     = errors.New("listing_publish_failed")
	ErrTokenInvalid       = errors.New("token_invalid")
	ErrTokenBlacklist     = errors.New("token_blacklist_failed")
)
