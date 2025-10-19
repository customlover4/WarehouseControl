package web

import (
	"net/http"
	"warehouse/internal/entities/user"
	"warehouse/internal/service"
	"warehouse/internal/web/handlers"

	"github.com/wb-go/wbf/ginext"
)

const (
	MainHTML    = "index.html"
	RegHTML     = "register.html"
	LoginHTML   = "login.html"
	CreateHTML  = "create-item.html"
	ItemsHTML   = "items.html"
	ItemHTML    = "item.html"
	HistoryHTML = "history.html"
)

func SetRoutes(router *ginext.Engine, srv *service.Service) {
	router.Delims("__", "__").LoadHTMLGlob("templates/*.html")

	router.Use(ginext.Logger())

	// HTML
	router.GET("/", func(ctx *ginext.Context) {
		ctx.HTML(http.StatusOK, MainHTML, nil)
	})
	router.GET("/register", func(ctx *ginext.Context) {
		ctx.HTML(http.StatusOK, RegHTML, nil)
	})
	router.GET("/login", func(ctx *ginext.Context) {
		ctx.HTML(http.StatusOK, LoginHTML, nil)
	})
	router.GET("/create-item", func(ctx *ginext.Context) {
		ctx.HTML(http.StatusOK, CreateHTML, nil)
	})
	router.GET("/items/show", func(ctx *ginext.Context) {
		ctx.HTML(http.StatusOK, ItemsHTML, nil)
	})
	router.GET("/items/show/:id", func(ctx *ginext.Context) {
		ctx.HTML(http.StatusOK, ItemHTML, nil)
	})
	router.GET("/items/history/:id", func(ctx *ginext.Context) {
		ctx.HTML(http.StatusOK, HistoryHTML, nil)
	})

	// auth
	router.POST("/register", handlers.CreateUser(srv))
	router.POST("/login", handlers.Login(srv))
	router.POST("/logout", handlers.Logout())

	// api
	api := router.Group("/api", authenticateJWT(srv.JWTSecret))
	{
		admin := api.Group("/", Role(user.RoleAdmin))
		{
			admin.POST("/items", handlers.CreateItem(srv))
			admin.DELETE("/items/:id", handlers.DeleteItem(srv))
			admin.GET("/items/history/:id", handlers.History(srv))
			admin.GET("/items/history/export/:id", handlers.HistoryExport(srv))
		}
		manager := api.Group("/", Role(user.RoleManager))
		{
			manager.PUT("/items/:id", handlers.UpdateItem(srv))
		}

		api.GET("/items/:id", handlers.Item(srv))
		api.GET("/items", handlers.Items(srv))
	}

	// auth ping
	router.GET(
		"/me", authenticateJWT(srv.JWTSecret), func(ctx *ginext.Context) {
			ctx.JSON(http.StatusOK, nil)
		},
	)
	// admin role ping
	router.GET(
		"/adm", authenticateJWT(srv.JWTSecret), Role(user.RoleAdmin),
		func(ctx *ginext.Context) {
			ctx.JSON(http.StatusOK, nil)
		},
	)
	// manager role ping
	router.GET(
		"/manager", authenticateJWT(srv.JWTSecret), Role(user.RoleManager),
		func(ctx *ginext.Context) {
			ctx.JSON(http.StatusOK, nil)
		},
	)
}
