package request

type PostVerifyRefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
