package routes

import (
	"github.com/SamuelRocca85/EventBooking/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.POST("/signup", signup)
	server.POST("/login", login)
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)

	authRoutes := server.Group("/")
	authRoutes.Use(middlewares.Authenticate)
	authRoutes.POST("/events", createEvent)
	authRoutes.PUT("/events/:id", updateEvent)
	authRoutes.DELETE("/events/:id", deleteEvent)
	authRoutes.POST("/events/:id/register", registerForEvent)
	authRoutes.DELETE("/events/:id/register", cancelRegistration)
}
