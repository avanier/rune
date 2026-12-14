package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"

	"github.com/avanier/rune/internal/config"
	"github.com/avanier/rune/internal/exporter"
	"github.com/avanier/rune/internal/httpapi"
	"github.com/avanier/rune/internal/logging"
	"github.com/avanier/rune/internal/unleashed"
)

// Set at link time via -ldflags "-X main.version=..." / "-X main.revision=...".
var (
	version  = "dev"
	revision = "unknown"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "rune",
		Short:        "Ruckus Unleashed AJAX Prometheus exporter",
		Version:      version,
		SilenceUsage: true,
		RunE:         run,
	}
	config.BindFlags(cmd.Flags())
	return cmd
}

func run(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return err
	}
	logger := logging.Setup(cfg.LogLevel, cfg.LogFormat)

	client, err := unleashed.NewClient(unleashed.Options{
		URL:         cfg.Target.URL,
		Username:    cfg.Target.Username,
		Password:    cfg.Target.Password,
		TLSInsecure: cfg.TLSInsecure,
		Timeout:     cfg.ScrapeTimeout,
	})
	if err != nil {
		return fmt.Errorf("unleashed client: %w", err)
	}
	defer client.Close()

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := client.Login(ctx); err != nil {
		return fmt.Errorf("login: %w", err)
	}

	sys, err := client.GetSystem(ctx)
	if err != nil {
		return fmt.Errorf("system info: %w", err)
	}
	reported := unleashed.NormalizeVersion(sys.Sysinfo.Version, sys.Sysinfo.VersionNum, sys.Sysinfo.BuildNum)
	if reported != cfg.ExpectedVersion && !cfg.AllowOtherVersions {
		return fmt.Errorf("firmware %q does not match expected %q (set allow_other_versions to override)", reported, cfg.ExpectedVersion)
	}
	logger.Info().
		Str("firmware", reported).
		Str("expected", cfg.ExpectedVersion).
		Str("name", sys.Identity.Name).
		Msg("connected to Unleashed controller")

	exp := exporter.New(cfg, client, logger, exporter.BuildInfo{
		Version:  version,
		Revision: revision,
	})
	api := httpapi.New(exp, logger)

	errCh := make(chan error, 2)

	go func() {
		if err := exp.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			errCh <- fmt.Errorf("exporter: %w", err)
			return
		}
		errCh <- nil
	}()

	srv := &http.Server{
		Addr:              cfg.ListenAddress,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info().Str("addr", cfg.ListenAddress).Msg("starting HTTP server")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http server: %w", err)
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		logger.Info().Msg("shutting down")
	case err := <-errCh:
		if err != nil {
			stop()
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("HTTP shutdown")
	}
	return nil
}
