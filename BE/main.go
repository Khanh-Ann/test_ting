package main

import (
	"log"
	"wan-api-kol-event/Controllers"
	"wan-api-kol-event/Initializers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func init() {
	Initializers.LoadEnvironmentVariables()
	Initializers.ConnectToDB()
}

func main() {
	r := gin.Default()

	// Enable CORS (cho frontend gọi được API)
	r.Use(cors.Default())

	// Định nghĩa route trực tiếp ở đây
	r.GET("/kols", Controllers.GetKolsController)

	// Run Gin server
	if err := r.Run(":8080"); err != nil {
		log.Println("Failed to start server")
	}
}
