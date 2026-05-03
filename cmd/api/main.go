package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yeap96/learning-go-shop/internal/config"
	"github.com/yeap96/learning-go-shop/internal/database"
	"github.com/yeap96/learning-go-shop/internal/logger"
	"github.com/yeap96/learning-go-shop/internal/server"
)

func main() {
	log := logger.New()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Msg(err.Error())
	}

	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatal().Msg(err.Error())
	}

	mainDB, err := db.DB()
	if err != nil {
		log.Fatal().Msg(err.Error())
	}
	defer func(mainDB *sql.DB) {
		err := mainDB.Close()
		if err != nil {
			log.Fatal().Msg(err.Error())
		}
	}(mainDB)
	gin.SetMode(cfg.Server.GinMode)

	srv := server.New(cfg, db, log)
	router := srv.SetupRoutes()
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Msgf("Starting server on port %s", cfg.Server.Port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Msg(err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatal().Msg(err.Error())
	}

	log.Info().Msg("Server gracefully stopped")
}
