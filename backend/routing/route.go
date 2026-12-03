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

	return &Route{
		cfg:      cfg,
		engine:   engine,
		delivery: dlv,
	}
}

func (r *Route) SetupRoutes() {
	r.healthRoutes()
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
