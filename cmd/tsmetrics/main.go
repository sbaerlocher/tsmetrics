// Package main provides the TSMetrics application entry point.
// TSMetrics is a Tailscale device metrics collector that exposes Prometheus metrics
// for monitoring and alerting on Tailscale network devices.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/sbaerlocher/tsmetrics/internal/config"
	"github.com/sbaerlocher/tsmetrics/internal/metrics"
	"github.com/sbaerlocher/tsmetrics/internal/server"
	tsversion "tailscale.com/version"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

func setupLogger(cfg config.Config) {
	var handler slog.Handler
	level := slog.LevelInfo

	switch cfg.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	opts := &slog.HandlerOptions{Level: level}

	if cfg.LogFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
}

// performHealthCheck performs a simple health check by trying to connect to the health endpoint
func performHealthCheck() error {
	cfg := config.Load()

	// Try to connect to the health endpoint
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	// Use configurable host for health checks
	host := os.Getenv("HEALTH_CHECK_HOST")
	if host == "" {
		host = "127.0.0.1" // DevSkim: ignore DS162092 - Localhost is appropriate for health checks
	}
	healthURL := url.URL{Scheme: "http", Host: net.JoinHostPort(host, cfg.Port), Path: "/livez"}
	// #nosec G704 -- URL from local config (HEALTH_CHECK_HOST, PORT), not user input
	req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodGet, healthURL.String(), nil)
	if reqErr != nil {
		return fmt.Errorf("health check request failed: %w", reqErr)
	}
	resp, err := client.Do(req) // #nosec G704 -- same local health URL as above
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: status %d", resp.StatusCode)
	}

	return nil
}

func main() {
	var showVersion bool
	var showHelp bool
	var healthCheck bool

	flag.BoolVar(&showVersion, "version", false, "show version information")
	flag.BoolVar(&showHelp, "help", false, "show help information")
	flag.BoolVar(&healthCheck, "health-check", false, "perform health check and exit")
	flag.Parse()

	if healthCheck {
		if err := performHealthCheck(); err != nil {
			slog.Error("Health check failed", "error", err)
			os.Exit(1)
		}
		slog.Info("Health check passed")
		os.Exit(0)
	}

	if showVersion {
		fmt.Printf("tsmetrics %s (built: %s)\n", version, buildTime)

		fmt.Printf("tailscale library: %s\n", tsversion.Long())

		if info, ok := debug.ReadBuildInfo(); ok {
			fmt.Printf("build info available: yes\n")
			fmt.Printf("go version: %s\n", info.GoVersion)
		} else {
			fmt.Printf("build info available: no\n")
		}

		os.Exit(0)
	}

	if showHelp {
		fmt.Printf("TSMetrics - Tailscale device metrics collector\n\n")
		fmt.Printf("Usage: tsmetrics [options]\n\n")
		fmt.Printf("Options:\n")
		flag.PrintDefaults()
		fmt.Printf("\nEnvironment variables:\n")
		fmt.Printf("  OAUTH_CLIENT_ID       Tailscale OAuth client ID for API device discovery\n")
		fmt.Printf("  OAUTH_CLIENT_SECRET   Tailscale OAuth client secret\n")
		fmt.Printf("  OAUTH_TOKEN           Tailscale API token (alternative to OAuth client ID/secret)\n")
		fmt.Printf("  TAILNET_NAME          Tailnet name for API device discovery\n")
		fmt.Printf("  PORT                  Server port (default: 9100)\n")
		fmt.Printf("  LOG_LEVEL             Log level: debug, info, warn, error (default: info)\n")
		fmt.Printf("  LOG_FORMAT            Log format: text, json (default: text)\n")
		fmt.Printf("  USE_TSNET             Use tsnet for networking (default: false)\n")
		fmt.Printf("  TSNET_HOSTNAME        Hostname for tsnet (required when USE_TSNET=true)\n")
		fmt.Printf("  TSNET_TAGS            Comma-separated list of tags for this tsnet instance\n")
		fmt.Printf("  SCRAPE_TAG            Comma-separated tags; scrape devices carrying any of them (default: exporter)\n")
		fmt.Printf("\nFor more information, visit: https://github.com/sbaerlocher/tsmetrics\n")
		os.Exit(0)
	}

	// Apply ENV overrides for version metadata before any logging or server setup
	if v := os.Getenv("VERSION"); v != "" {
		version = v
	}
	if bt := os.Getenv("BUILD_TIME"); bt != "" {
		buildTime = bt
	}

	cfg := config.Load()

	setupLogger(cfg)

	if err := cfg.Validate(); err != nil {
		slog.Error("Configuration validation failed", "error", err)
		os.Exit(1)
	}

	server.SetVersion(version, buildTime)

	collector := metrics.NewCollector(cfg)
	// Share the collector's Tailscale API client with the HTTP handlers so
	// /health does not reconstruct an oauth2.Client on every probe.
	server.SetAPIClient(collector.APIClient())

	slog.Info("Starting tsmetrics",
		"version", version,
		"build_time", buildTime,
		"use_tsnet", cfg.UseTsnet,
		"log_level", cfg.LogLevel,
		"log_format", cfg.LogFormat)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	if cfg.UseTsnet {
		if cfg.TsnetHostname == "" {
			cfg.TsnetHostname = "tsmetrics"
		}
		slog.Info("Tailscale mode", "hostname", cfg.TsnetHostname, "port", cfg.Port)
		slog.Info("Initial scraping errors are normal during connection setup")
		err = server.RunWithTsnet(cfg, ctx, collector)
	} else {
		slog.Info("Standalone mode", "port", cfg.Port)
		err = server.RunStandalone(cfg, ctx, collector)
	}

	if err != nil {
		slog.Error("Shutdown with error", "error", err)
	} else {
		slog.Info("Shutdown complete")
	}
}
