package main

import (
	"projectApi/db"
	"projectApi/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)
	// routes.RegisterRoutes(server)
	server.Run(":8080")
}
