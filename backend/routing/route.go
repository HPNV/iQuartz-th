package routing

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stockflow/backend/config"
	"stockflow/backend/delivery"

	"github.com/gin-gonic/gin"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
)

type Route struct {
	cfg      config.ServerConfig
	engine   *gin.Engine
	delivery delivery.IDelivery
}

func NewRoute(cfg config.ServerConfig, dlv delivery.IDelivery) *Route {
	gin.SetMode(cfg.Mode)

	engine := gin.New()
	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatal("invalid TRUSTED_PROXIES configuration: ", err)
	}
	engine.Use(
		gin.Logger(),
		gin.Recovery(),
		RequestTimeout(cfg.RequestTimeout),
		CORSMiddleware(cfg.Origins),
	)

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
	server := &http.Server{
		Addr:              ":" + r.cfg.Port,
		Handler:           r.engine,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	stopSignal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-stopSignal.Done()

		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Println("graceful shutdown failed: ", err)
		}
	}()

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal("failed to start server: ", err)
	}

	log.Println("server stopped")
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

	orders.GET("", handler.List)
	orders.POST("", handler.Create)
	orders.GET("/:id", handler.Get)
	orders.POST("/:id/cancel", handler.Cancel)
}
