package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/muhdanfyan/api-risethub/internal/config"
	"github.com/muhdanfyan/api-risethub/internal/handlers"
	"github.com/muhdanfyan/api-risethub/internal/middleware"
)

func Setup(r *gin.Engine, cfg *config.Config) {
	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "RisetHub API is running"})
	})

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(cfg)
	courseHandler := handlers.NewCourseHandler()
	locationHandler := handlers.NewLocationHandler()
	permitHandler := handlers.NewPermitHandler()
	testimonialHandler := handlers.NewTestimonialHandler()

	// API routes
	api := r.Group("/api")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/me", middleware.AuthMiddleware(&cfg.JWT), authHandler.Me)
			auth.PUT("/profile", middleware.AuthMiddleware(&cfg.JWT), authHandler.UpdateProfile)
		}

		// Course routes
		courses := api.Group("/courses")
		{
			courses.GET("", courseHandler.List)
			courses.GET("/highlighted", courseHandler.Highlighted)
			courses.GET("/:slug", courseHandler.GetBySlug)
			courses.POST("/:id/enroll", middleware.AuthMiddleware(&cfg.JWT), courseHandler.Enroll)
			courses.GET("/my-courses", middleware.AuthMiddleware(&cfg.JWT), courseHandler.MyCourses)
		}

		// Location routes
		locations := api.Group("/locations")
		{
			locations.GET("", locationHandler.List)
			locations.GET("/:id", locationHandler.GetByID)
			locations.POST("", middleware.AuthMiddleware(&cfg.JWT), middleware.AdminOnly(), locationHandler.Create)
			locations.PUT("/:id", middleware.AuthMiddleware(&cfg.JWT), middleware.AdminOnly(), locationHandler.Update)
			locations.DELETE("/:id", middleware.AuthMiddleware(&cfg.JWT), middleware.AdminOnly(), locationHandler.Delete)
		}

		// Permit routes
		permits := api.Group("/permits")
		permits.Use(middleware.AuthMiddleware(&cfg.JWT))
		{
			permits.GET("", permitHandler.List)
			permits.GET("/:id", permitHandler.GetByID)
			permits.POST("", permitHandler.Create)
			permits.PUT("/:id", permitHandler.Update)
			permits.PATCH("/:id/status", middleware.AdminOnly(), permitHandler.UpdateStatus)
			permits.DELETE("/:id", permitHandler.Delete)
		}

		// Testimonial routes
		testimonials := api.Group("/testimonials")
		{
			testimonials.GET("", testimonialHandler.List)
			testimonials.POST("", middleware.AuthMiddleware(&cfg.JWT), testimonialHandler.Create)
			testimonials.GET("/my-testimonials", middleware.AuthMiddleware(&cfg.JWT), testimonialHandler.MyTestimonials)
		}
	}
}
