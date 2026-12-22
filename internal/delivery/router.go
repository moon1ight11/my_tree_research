package delivery

import (
	"my_tree_research/internal/app"
	"my_tree_research/internal/delivery/middleware"

	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(a *app.App) *gin.Engine {
	if a.Config.Server.Mode == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger(a.Logger))
	r.Use(middleware.CORS(a.Config.CORS))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.Static("/uploads", a.Config.Uploads.BaseDir)

	pub := r.Group("/api/v1/public")
	{
		pub.POST("/auth/register", a.Handlers.User.Register)
		pub.POST("/auth/login", a.Handlers.User.Login)
	}

	priv := r.Group("/api/v1/private")
	priv.Use(middleware.Auth(a.JWT, a.Config.JWT.CookieName, a.Logger))
	{
		priv.POST("/auth/logout", a.Handlers.User.Logout)
		priv.GET("/me", a.Handlers.User.Me)

		priv.GET("/people", a.Handlers.Person.List)
		priv.POST("/people", a.Handlers.Person.Create)
		priv.GET("/people/:id", a.Handlers.Person.Get)
		priv.PUT("/people/:id", a.Handlers.Person.Update)
		priv.DELETE("/people/:id", a.Handlers.Person.Delete)

		priv.GET("/events", a.Handlers.Event.List)
		priv.POST("/people/:id/events", a.Handlers.Event.Create)
		priv.PUT("/events/:id", a.Handlers.Event.Update)
		priv.DELETE("/events/:id", a.Handlers.Event.Delete)

		priv.POST("/people/:id/photo", a.Handlers.Photo.Upload)
		priv.DELETE("/people/:id/photo", a.Handlers.Photo.Delete)

		priv.GET("/statistics", a.Handlers.Stats.Get)

		priv.GET("/positions", a.Handlers.Position.List)
		priv.PUT("/positions/:id", a.Handlers.Position.Save)
		priv.DELETE("/positions", a.Handlers.Position.Reset)
	}

	return r
}
