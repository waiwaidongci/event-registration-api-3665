package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/example/event-registration-api/internal/handler"
	"github.com/example/event-registration-api/internal/middleware"
)

func New(
	jwtSecret string,
	authHandler *handler.AuthHandler,
	eventHandler *handler.EventHandler,
	registrationHandler *handler.RegistrationHandler,
) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	if err := engine.SetTrustedProxies(nil); err != nil {
		panic(err)
	}

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := engine.Group("/api/v1")
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)

	authenticated := api.Group("")
	authenticated.Use(middleware.Auth(jwtSecret))
	authenticated.GET("/events", eventHandler.ListOpen)
	authenticated.GET("/events/:id", eventHandler.Get)
	authenticated.POST("/events/:id/registrations", registrationHandler.Register)
	authenticated.GET("/registrations", registrationHandler.ListMine)
	authenticated.DELETE("/registrations/:id", registrationHandler.Cancel)

	admin := authenticated.Group("")
	admin.Use(middleware.RequireRole("admin"))
	admin.POST("/admin/events", eventHandler.Create)
	admin.GET("/admin/events", eventHandler.ListAdmin)
	admin.GET("/admin/events/:id/registrations", registrationHandler.ListByEvent)
	admin.GET("/admin/events/:id/registrations/export", registrationHandler.ExportCSV)
	admin.DELETE("/admin/registrations/:id", registrationHandler.Cancel)

	return engine
}
