package routes

import (
	"example.com/events-api/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)

	authenticated := server.Group("/")

	authenticated.Use(middlewares.Authenticate)
	authenticated.POST("/events", createEvent)
		authenticated.PUT("/events/:id",middlewares.Authenticate, updateEvent)
			authenticated.DELETE("/events/:id",middlewares.Authenticate, deleteEvent)



	server.POST("/signup",signup)
	server.POST("/login",login)
}
