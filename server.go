package main

import (
	"erp-ku/config"
	"erp-ku/controller"
	globalvar "erp-ku/global"
	"erp-ku/model/response"
	"erp-ku/repository"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (

	// inits database
	db *gorm.DB = config.SetupDatabaseConnection()

	userRepo repository.UserRepository = *repository.NewUserRepository(db)

	authCont controller.AuthController = *controller.NewAuthController(&userRepo)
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

		authRoutes := v1Routes.Group("/auth")
		{
			tokenRoutes := authRoutes.Group("/token")
			{
				tokenRoutes.POST("/get", authCont.GenerateToken)
			}
		}

		servicePort := os.Getenv("SERVICE_PORT")
		err := r.Run(":" + servicePort)
		if err != nil {
			log.Println("Error Running on Port - " + servicePort)
			return
		}

	}

}
