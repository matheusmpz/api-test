package main

import (
	"go-ping/controllers"
	"go-ping/db"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
    database := db.Connect()
    
    userCtrl := &controllers.UserController{DB: database}

    router := gin.Default()
    router.Use(cors.Default())

    router.GET("/ping", func(ctx *gin.Context) {
        ctx.JSON(200, gin.H{"message": "funcionou"})
    })

    router.POST("/login", userCtrl.Login)

    router.Run(":8080")
}