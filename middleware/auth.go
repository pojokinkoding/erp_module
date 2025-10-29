package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"erp-ku/config"
	"erp-ku/controller"
	globalvar "erp-ku/global"
	"erp-ku/model/payload"
	"erp-ku/model/response"
	"erp-ku/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	authorizationTypeBearer = "bearer"
	authorizationHeaderKey  = "authorization"
)

var (
	// inits database
	db *gorm.DB = config.SetupDatabaseConnection()
)

type AuthMiddleware struct {
	userRepo *repository.UserRepository

	authCont *controller.AuthController
}

func NewAuthMiddleware(userRepo *repository.UserRepository, authCont *controller.AuthController) *AuthMiddleware {
	return &AuthMiddleware{
		userRepo: userRepo,
		authCont: authCont,
	}
}

func (am AuthMiddleware) RequiredAuthentication() gin.HandlerFunc {
	return func(context *gin.Context) {
		authorizationHeader := context.GetHeader(authorizationHeaderKey)
		if len(authorizationHeader) == 0 {
			err := errors.New("authorization header is not provided")
			context.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusUnauthorized}))
			return
		}

		fields := strings.Fields(authorizationHeader)
		if len(fields) < 2 {
			err := errors.New("invalid authorization header format")
			context.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusUnauthorized}))
			return
		}

		authorizationType := strings.ToLower(fields[0])
		if authorizationType != authorizationTypeBearer {
			err := fmt.Errorf("unsupported authorization type %s", authorizationType)
			context.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusUnauthorized}))
			return
		}

		accessToken := fields[1]
		TOKEN_SYMMETRIC_KEY := os.Getenv(config.KEY_PASETO_TOKEN)
		tokenPayload, err := payload.NewTokenPayloadFromToken(TOKEN_SYMMETRIC_KEY, accessToken)
		if err != nil {
			context.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrData{StatusCode: http.StatusUnauthorized})
			return
		}

		// digunakan untuk compare data di database dan di payload
		user, err := am.userRepo.GetUserByID(tokenPayload.UserId) //TODO : tambah validasi cllient dan clientlocation
		if err != nil {
			context.AbortWithStatusJSON(http.StatusInternalServerError, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusInternalServerError}))
			return
		}
		if user.Id == 0 {
			err := errors.New("user not found")
			context.AbortWithStatusJSON(http.StatusUnauthorized, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusUnauthorized}))
			return
		}

		context.Set(globalvar.USER_ID, tokenPayload.UserId)
		context.Next()
	}
}
