package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ohno104dev/livechat-api/internal/config"
	"github.com/ohno104dev/livechat-api/internal/consul"
	"github.com/ohno104dev/livechat-api/internal/gateway"
	"github.com/ohno104dev/livechat-api/internal/handler"
	"github.com/ohno104dev/livechat-api/internal/redis"
	"github.com/ohno104dev/livechat-api/internal/token"
)

func main() {
	mode := flag.String("mode", "dev", "configuration file name without .toml")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *mode); err != nil {
		slog.Error("service failed", "error", err)
		stop()

		os.Exit(1)
	}
}

func run(parent context.Context, mode string) error {
	cfg, err := config.NewConfig(mode)
	if err != nil {
		return err
	}

	consulService, err := consul.NewConsulService(&cfg.Consul)
	if err != nil {
		return fmt.Errorf("initialize Consul: %w", err)
	}
	defer consulService.CloseIdleConnections()

	redisService, err := redis.NewRedisService(&cfg.Redis)
	if err != nil {
		return fmt.Errorf("initialize Redis: %w", err)
	}
	defer func() {
		if err := redisService.Close(); err != nil {
			slog.Error("close Redis failed", "error", err)
		}
	}()

	gatewayService := gateway.NewGatewayService(cfg.Gateway.ServiceName)
	defer gatewayService.CloseIdleConnections()

	tokenService := token.NewTokenService(cfg.WSSecret)
	connectHandler := handler.NewConnectHandler(redisService, consulService, gatewayService, tokenService)
	messageHandler := handler.NewMessageHandler(redisService, consulService, gatewayService)

	ginMode := gin.ReleaseMode
	if mode == "dev" {
		ginMode = gin.DebugMode
	}
	gin.SetMode(ginMode)
	r := gin.Default()

	r.RemoteIPHeaders = []string{"X-Forwarded-For"}
	if err := r.SetTrustedProxies(cfg.Proxy); err != nil {
		return fmt.Errorf("configure trusted proxies: %w", err)
	}

	v1 := r.Group("/api/v1")
	v1.POST("/connect", connectHandler.Connect)
	v1.POST("/message", messageHandler.Message)

	server := &http.Server{
		Addr:              net.JoinHostPort("", cfg.Port),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info(fmt.Sprintf("HTTP server starting on %s", server.Addr))
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	case <-parent.Done():
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}
	return nil
}
