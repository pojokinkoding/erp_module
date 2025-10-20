package request

type PostGenerateTokenRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Remember int    `json:"remember" `
}
