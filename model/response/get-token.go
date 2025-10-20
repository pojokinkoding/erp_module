package response

import (
	"time"

	"erp-ku/model"
	"erp-ku/model/payload"
)

type GetTokenUserResponse struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}

type GetTokenResponse struct {
	Token                 string               `json:"access_token"`
	AccessTokenExpiresAt  time.Time            `json:"access_token_expires_at"`
	RefreshToken          string               `json:"refresh_token"`
	RefreshTokenExpiresAt time.Time            `json:"refresh_token_expires_at"`
	User                  GetTokenUserResponse `json:"user"`
}

func NewGetTokenResponseFromGetToken(accessToken string, accessPayload *payload.TokenPayload, refreshToken string, refreshTokenPayload *payload.TokenPayload, user model.User) GetTokenResponse {

	getTokenUserResponse := GetTokenUserResponse{
		Id:       user.Id,
		Username: user.Username,
	}

	return GetTokenResponse{
		Token:                 accessToken,
		AccessTokenExpiresAt:  accessPayload.ExpiredAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshTokenPayload.ExpiredAt,
		User:                  getTokenUserResponse,
	}
}
