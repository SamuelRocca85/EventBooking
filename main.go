package main

import (
	"fmt"

	"github.com/SamuelRocca85/EventBooking/db"
	"github.com/SamuelRocca85/EventBooking/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading env file")
		return
	}

	server := gin.Default()
	db.InitDB()

	routes.RegisterRoutes(server)

	server.Run(":4000")
}
