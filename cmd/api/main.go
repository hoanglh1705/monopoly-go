package main

import (
	"context"
	"fmt"
	"monopoly-go/config"
	patterns "monopoly-go/internal/api/patterns"
	predict "monopoly-go/internal/api/predict"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/gorm"

	"monopoly-go/internal/util/server"
	_ "monopoly-go/internal/util/swagger"

	"github.com/labstack/gommon/log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	// sqlGormDatabase := sqlormhelper.NewGormPostgresqlDB(&sqlormhelper.GormConnectionOptions{
	// 	Dsn:        cfg.DBUrl,
	// 	GormConfig: &gorm.Config{},
	// })

	// db, err := sqlGormDatabase.GetConn()
	// if err != nil {
	// 	log.Fatalf("Can't get gorm connection, err: %v", err)
	// }

	// err = autoMigration(db)
	// if err != nil {
	// 	log.Fatalf("Failed to auto migration, err: %v", err)
	// }

	// Init HTTP server
	e := New(&Config{
		Stage:        cfg.Env,
		Port:         int(cfg.HttpPort),
		AllowOrigins: cfg.AllowOrigins,
		Debug:        cfg.Debug,
	})

	Start(e)
}

// Config represents server specific config
type Config struct {
	Stage        string
	Port         int
	ReadTimeout  int
	WriteTimeout int
	Debug        bool
	AllowOrigins []string
}

// New instances new Echo server
func New(cfg *Config) *echo.Echo {
	e := echo.New()

	e.Use(middleware.RecoverWithConfig(middleware.RecoverConfig{LogLevel: log.ERROR}),
		Headers(), CORS([]string{"*"}))

	e.Static("/swaggerui", "swaggerui")

	e.GET("/health", healthCheck)
	predict.NewHTTP(e.Group("/predict"))
	patterns.NewHTTP(e.Group("/patterns"))

	e.Validator = server.NewValidator()
	e.HTTPErrorHandler = server.NewErrorHandler(e).Handle
	e.Debug = cfg.Debug

	e.Server.Addr = fmt.Sprintf(":%d", cfg.Port)
	e.Server.ReadTimeout = time.Duration(cfg.ReadTimeout) * time.Minute
	e.Server.WriteTimeout = time.Duration(cfg.WriteTimeout) * time.Minute

	return e
}

func healthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status": "ok",
	})
}

// Start starts echo server
func Start(e *echo.Echo) {
	// graceful shutdown for dev environment

	// Start server
	go func() {
		if err := e.StartServer(e.Server); err != nil {
			if err == http.ErrServerClosed {
				fmt.Println("shutting down the server")
			} else {
				fmt.Println("error shutting down the server: ", err)
			}
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 10 seconds.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}
}

// Headers adds general security headers for basic security measures
func Headers() echo.MiddlewareFunc {
	return middleware.SecureWithConfig(middleware.SecureConfig{
		XSSProtection:         "1; mode=block",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		HSTSMaxAge:            31536000,
		HSTSExcludeSubdomains: true,
	})
}

// CORS adds Cross-Origin Resource Sharing support
func CORS(allowOrigins []string) echo.MiddlewareFunc {
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     allowOrigins,
		AllowMethods:     []string{"POST", "GET", "PUT", "DELETE", "PATCH", "HEAD"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
		ExposeHeaders:    []string{"Content-Length"},
		MaxAge:           86400,
	})
}

func autoMigration(db *gorm.DB) error {
	err := db.AutoMigrate()
	if err != nil {
		return err
	}
	return nil
}
