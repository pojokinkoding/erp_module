// controller/user-controller.go
package controller

import (
	"erp-ku/model/request"
	"erp-ku/model/response"
	"erp-ku/repository"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserController struct {
	userRepo *repository.UserRepository
}

func NewUserController(userRepo *repository.UserRepository) *UserController {
	return &UserController{userRepo: userRepo}
}

func (c *UserController) GetUser(ctx *gin.Context) {
	var req request.GetUserRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusBadRequest}))
		return
	}

	user, err := c.userRepo.GetUserByID(req.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, response.ErrorResponse(errors.New("user not found"), response.ErrData{StatusCode: http.StatusNotFound}))
		} else {
			ctx.JSON(http.StatusInternalServerError, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusInternalServerError}))
		}
		return
	}

	ctx.JSON(http.StatusOK, response.SuccessResponse(response.NewUserResponse(user)))
}

// Register handles user registration
func (c *UserController) Register(ctx *gin.Context) {
	var req request.RegisterUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.ErrorResponse(err, response.ErrData{StatusCode: http.StatusBadRequest}))
		return
	}

	// Check if username already exists
	existingUser, _ := c.userRepo.GetUserByUsername(req.Username)
	if existingUser.Id != 0 {
		ctx.JSON(http.StatusConflict, response.ErrorResponse(
			errors.New("username already exists"),
			response.ErrData{StatusCode: http.StatusConflict},
		))
		return
	}

	// Create user
	user, err := c.userRepo.CreateUser(
		req.Username,
		req.Password,
		req.Email,
		req.FullName,
	)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.ErrorResponse(
			errors.New("failed to create user"),
			response.ErrData{StatusCode: http.StatusInternalServerError},
		))
		return
	}

	// Return the created user (excluding sensitive data)
	ctx.JSON(http.StatusCreated, response.SuccessResponse(response.NewUserResponse(user)))
}
