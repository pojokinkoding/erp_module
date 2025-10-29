package main

import (
	"erp-ku/config"
	"erp-ku/controller"
	globalvar "erp-ku/global"
	"erp-ku/middleware"
	"erp-ku/model/response"
	"erp-ku/repository"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (

	// inits database
	db *gorm.DB = config.SetupDatabaseConnection()

	userRepo repository.UserRepository = *repository.NewUserRepository(db)
	userCont controller.UserController = *controller.NewUserController(&userRepo)

	authCont       controller.AuthController = *controller.NewAuthController(&userRepo)
	middlewareAuth middleware.AuthMiddleware = *middleware.NewAuthMiddleware(&userRepo, &authCont)
)

func main() {
	defer config.CloseDatabaseConnection(db)
	r := gin.Default()

	v1Routes := r.Group("/v1")
	{
		v1Routes.GET("/version", func(c *gin.Context) {
			c.JSON(http.StatusOK, response.SuccessResponse(response.Version{
				Version:  globalvar.VERSION,
				Database: os.Getenv("DB_DATABASE"),
			}))
		})

		v1Routes.GET("/test", func(c *gin.Context) {
			password := []byte("admin")
			hash, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
			if err != nil {
				panic(err)
			}
			fmt.Println(string(hash))
		})

		authRoutes := v1Routes.Group("/auth")
		{
			tokenRoutes := authRoutes.Group("/token")
			{
				tokenRoutes.POST("/get", authCont.GenerateToken)
				tokenRoutes.POST("/refresh", authCont.GetRefreshToken)
			}
		}

		userRoutes := v1Routes.Group("/user")
		{
			userRoutes.GET("/:id", middlewareAuth.RequiredAuthentication(), userCont.GetUser)
			userRoutes.POST("/register", middlewareAuth.RequiredAuthentication(), userCont.Register)
			userRoutes.POST("/change-password", middlewareAuth.RequiredAuthentication(), userCont.ChangePassword)
		}

		servicePort := os.Getenv("SERVICE_PORT")
		err := r.Run(":" + servicePort)
		if err != nil {
			log.Println("Error Running on Port - " + servicePort)
			return
		}

	}

}
