package controller

import (
	"erp-ku/config"
	"erp-ku/lib"
	"erp-ku/model/payload"
	"erp-ku/model/request"
	"erp-ku/model/response"
	"erp-ku/repository"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	userRepo *repository.UserRepository
}

func NewAuthController(userRepo *repository.UserRepository) *AuthController {
	return &AuthController{
		userRepo: userRepo,
	}
}

func (ac *AuthController) GenerateToken(context *gin.Context) {
	var req request.PostGenerateTokenRequest
	if err := context.ShouldBind(&req); err != nil {
		context.JSON(http.StatusBadRequest, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusBadRequest}))
		return
	}

	user, err := ac.userRepo.GetUserByUsername(req.Username)
	if err != nil || user.Id == 0 {
		context.JSON(http.StatusUnauthorized, response.ErrorResponse(errors.New("invalid credential"), response.ErrData{StatusCode: http.StatusUnauthorized}))
		return
	}

	if !lib.CheckPasswordHash(req.Password, user.Password) {
		context.JSON(http.StatusUnauthorized, response.ErrorResponse(errors.New("invalid credential"), response.ErrData{StatusCode: http.StatusUnauthorized}))
		return
	}

	tokenAccessDuration, _ := time.ParseDuration(config.TOKEN_DURATION)
	tokenAccessPayload, err := payload.NewtokenPayload(
		user.Id, user.Username,
		tokenAccessDuration,
		req.Remember,
	)
	if err != nil {
		context.JSON(http.StatusInternalServerError, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusInternalServerError}))
		return
	}

	tokenAccess, err := tokenAccessPayload.GenerateToken(os.Getenv(config.KEY_PASETO_TOKEN))
	if err != nil {
		context.JSON(http.StatusInternalServerError, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusInternalServerError}))
		return
	}

	var tokenRefreshDuration time.Duration
	today := time.Now()
	if req.Remember == 1 {
		tokenRefreshDuration, _ = time.ParseDuration(config.TOKEN_REFRESH_DURATION_REMEMBER)
	} else if lib.IsWeekend(today) {
		tokenRefreshDuration, _ = time.ParseDuration(config.TOKEN_REFRESH_WEEKEND_DURATION)
	} else {
		tokenRefreshDuration, _ = time.ParseDuration(config.TOKEN_REFRESH_WEEKDAYS_DURATION)
	}
	tokenRefreshPayload, err := payload.NewtokenPayload(
		user.Id,
		user.Username,
		tokenRefreshDuration,
		req.Remember,
	)
	if err != nil {
		context.JSON(http.StatusInternalServerError, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusInternalServerError}))
		return
	}

	tokenRefreshAccess, err := tokenRefreshPayload.GenerateToken(os.Getenv(config.KEY_PASETO_TOKEN_REFRESH))
	if err != nil {
		context.JSON(http.StatusInternalServerError, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusInternalServerError}))
		return
	}

	data := response.NewGetTokenResponseFromGetToken(tokenAccess, tokenAccessPayload, tokenRefreshAccess, tokenRefreshPayload, user)
	context.JSON(http.StatusOK, response.SuccessResponse(data))
}
