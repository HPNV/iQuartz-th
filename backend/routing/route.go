package routing

import (
	"log"
	"net/http"
	"stockflow/backend/config"
	"stockflow/backend/delivery"

	"github.com/gin-gonic/gin"
)

type Route struct {
	cfg      config.ServerConfig
	engine   *gin.Engine
	delivery delivery.IDelivery
}

func NewRoute(cfg config.ServerConfig, dlv delivery.IDelivery) *Route {
	gin.SetMode(cfg.Mode)

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery(), CORSMiddleware(cfg.Origins))

	return &Route{
		cfg:      cfg,
		engine:   engine,
		delivery: dlv,
	}
}

func (r *Route) SetupRoutes() {
	r.healthRoutes()
	r.apiRoutes()
}

func (r *Route) apiRoutes() {
	api := r.engine.Group("/api", APIKeyAuth(r.cfg.APIKey))

	r.productRoutes(api)
	r.orderRoutes(api)
}

func (r *Route) Run() {
	if err := r.engine.Run(":" + r.cfg.Port); err != nil {
		log.Fatal("failed to start server: ", err)
	}
}

func (r *Route) Engine() *gin.Engine {
	return r.engine
}

func (r *Route) healthRoutes() {
	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

func (r *Route) productRoutes(g *gin.RouterGroup) {
	handler := r.delivery.Product()
	products := g.Group("/products")

	products.GET("", handler.List)
	products.POST("", handler.Create)
	products.GET("/:id", handler.Get)
	products.PUT("/:id", handler.Update)
	products.DELETE("/:id", handler.Delete)
	products.POST("/:id/stock", handler.AdjustStock)
	products.GET("/:id/movements", handler.ListMovements)
}

func (r *Route) orderRoutes(g *gin.RouterGroup) {
	handler := r.delivery.Order()
	orders := g.Group("/orders")

	orders.POST("", handler.Create)
	orders.GET("/:id", handler.Get)
	orders.POST("/:id/cancel", handler.Cancel)
}
