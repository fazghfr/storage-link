package routes

import (
	"github.com/gin-gonic/gin"
	"link-storage-api/controllers"
	"link-storage-api/middleware"
)

func SetupRoutes(r *gin.Engine) {
	// Public routes
	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", controllers.Register)
			auth.POST("/login", controllers.Login)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			// Link routes
			protected.POST("/links", controllers.CreateLink)
			protected.GET("/links", controllers.GetLinks)
			protected.GET("/links/:id", controllers.GetLink)
			protected.PUT("/links/:id", controllers.UpdateLink)
			protected.DELETE("/links/:id", controllers.DeleteLink)
		}
	}
}
